package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"godpi/pkg/doh"
	"godpi/pkg/dpi"
	"godpi/pkg/proxy"
	"godpi/pkg/sysproxy"
)

// AppConfig represents persistent application settings.
type AppConfig struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Mode        string `json:"mode"`
	ChunkSize   int    `json:"chunkSize"`
	DelayMs     int    `json:"delayMs"`
	SplitOffset int    `json:"splitOffset"`
	FakePacket  bool   `json:"fakePacket"`
	DoHURL      string `json:"dohUrl"`
	EnableDoH   bool   `json:"enableDoh"`
	AutoProxy   bool   `json:"autoProxy"`
	AutoStart   bool   `json:"autoStart"`
}

// LogEntry is a formatted log item sent to the GUI.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"` // "info", "success", "warning", "bypass", "error"
	Target    string `json:"target"`
	Message   string `json:"message"`
}

// AppStatus reflects the current state of GoDPI.
type AppStatus struct {
	IsRunning   bool      `json:"isRunning"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Mode        string    `json:"mode"`
	DoHURL      string    `json:"dohUrl"`
	EnableDoH   bool      `json:"enableDoh"`
	AutoProxy   bool      `json:"autoProxy"`
	StartedAt   time.Time `json:"startedAt"`
	UptimeSec   int64     `json:"uptimeSec"`
}

// App struct
type App struct {
	ctx         context.Context
	mu          sync.RWMutex
	server      *proxy.Server
	sysProxy    sysproxy.Manager
	config      AppConfig
	isRunning   bool
	startedAt   time.Time
	logs        []LogEntry
	maxLogs     int
	configPath  string
	stopTicker  chan struct{}
}

// NewApp creates a new App application struct
func NewApp() *App {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	appDir := filepath.Join(cfgDir, "godpi")
	_ = os.MkdirAll(appDir, 0755)

	app := &App{
		sysProxy:   sysproxy.New(),
		maxLogs:    500,
		configPath: filepath.Join(appDir, "config.json"),
		config: AppConfig{
			Host:        "127.0.0.1",
			Port:        8080,
			Mode:        "chunked",
			ChunkSize:   20,
			DelayMs:     2,
			SplitOffset: 0,
			FakePacket:  false,
			DoHURL:      "https://1.1.1.1/dns-query",
			EnableDoH:   true,
			AutoProxy:   true,
			AutoStart:   false,
		},
	}

	app.loadConfig()
	return app
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.addLog("info", "System", fmt.Sprintf("GoDPI Desktop v%s initialized", Version))

	if a.config.AutoStart {
		go func() {
			time.Sleep(300 * time.Millisecond)
			_, _ = a.StartProxy(a.config)
		}()
	} else {
		// Clean up any stale leftover proxy settings from a previous crash or abnormal exit
		go func() {
			_ = a.sysProxy.Disable()
		}()
	}

	// Stats emitter ticker
	a.stopTicker = make(chan struct{})
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.stopTicker:
				return
			case <-ticker.C:
				if a.ctx != nil {
					runtime.EventsEmit(a.ctx, "stats-updated", a.GetStats())
					runtime.EventsEmit(a.ctx, "status-updated", a.GetStatus())
				}
			}
		}
	}()
}

// shutdown is called when the app terminates
func (a *App) shutdown(ctx context.Context) {
	if a.stopTicker != nil {
		close(a.stopTicker)
	}
	_ = a.StopProxy()
	_ = a.sysProxy.Disable()
}

// beforeClose is called right before window closes
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	_ = a.StopProxy()
	_ = a.sysProxy.Disable()
	return false
}

func (a *App) loadConfig() {
	data, err := os.ReadFile(a.configPath)
	if err == nil {
		_ = json.Unmarshal(data, &a.config)
	}
}

func (a *App) saveConfigToFile() {
	data, err := json.MarshalIndent(a.config, "", "  ")
	if err == nil {
		_ = os.WriteFile(a.configPath, data, 0644)
	}
}

func (a *App) addLog(logType, target, message string) {
	entry := LogEntry{
		Timestamp: time.Now().Format("15:04:05"),
		Type:      logType,
		Target:    target,
		Message:   message,
	}

	a.mu.Lock()
	a.logs = append(a.logs, entry)
	if len(a.logs) > a.maxLogs {
		a.logs = a.logs[len(a.logs)-a.maxLogs:]
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "new-log", entry)
	}
}

// GetConfig returns current application settings
func (a *App) GetConfig() AppConfig {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.config
}

// SaveConfig saves updated settings
func (a *App) SaveConfig(cfg AppConfig) error {
	a.mu.Lock()
	a.config = cfg
	a.saveConfigToFile()
	a.mu.Unlock()
	a.addLog("info", "Settings", "Settings saved successfully")
	return nil
}

// StartProxy starts the proxy engine and sets system proxy
func (a *App) StartProxy(cfg AppConfig) (AppStatus, error) {
	a.mu.Lock()
	if a.isRunning {
		a.mu.Unlock()
		return a.getStatusLocked(), nil
	}

	a.config = cfg
	a.saveConfigToFile()

	// Configure DPI options
	dpiOpts := dpi.DefaultOptions()
	switch cfg.Mode {
	case "header":
		dpiOpts.Mode = dpi.ModeHeaderSplit
	case "chunked":
		dpiOpts.Mode = dpi.ModeChunked
		dpiOpts.ChunkSize = cfg.ChunkSize
	default:
		dpiOpts.Mode = dpi.ModeSNISplit
	}
	dpiOpts.SplitOffset = cfg.SplitOffset
	dpiOpts.Delay = time.Duration(cfg.DelayMs) * time.Millisecond
	dpiOpts.FakePacket = cfg.FakePacket

	// Initialize DoH resolver
	resolver := doh.NewResolver(cfg.DoHURL, cfg.EnableDoH)

	addr := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))
	server := proxy.NewServer(addr, resolver, dpiOpts)

	server.OnEvent = func(eventType, target, message string) {
		logType := "bypass"
		if eventType == "dns_error" || eventType == "dial_error" {
			logType = "error"
		}
		a.addLog(logType, target, message)
	}

	a.server = server
	a.isRunning = true
	a.startedAt = time.Now()
	a.mu.Unlock()

	// Start server in background
	go func() {
		if err := server.Start(); err != nil {
			a.addLog("error", "Proxy", fmt.Sprintf("Proxy server stopped: %v", err))
			_ = a.StopProxy()
		}
	}()

	a.addLog("success", "Proxy", fmt.Sprintf("GoDPI active on %s (Mode: %s)", addr, cfg.Mode))

	// Enable system proxy if configured
	if cfg.AutoProxy {
		if err := a.sysProxy.Enable(cfg.Host, cfg.Port); err != nil {
			a.addLog("warning", "System Proxy", fmt.Sprintf("Could not configure system proxy automatically: %v", err))
		} else {
			a.addLog("success", "System Proxy", fmt.Sprintf("System proxy configured -> %s:%d", cfg.Host, cfg.Port))
		}
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "status-updated", a.GetStatus())
	}

	return a.GetStatus(), nil
}

// StopProxy stops the proxy engine and restores system settings
func (a *App) StopProxy() error {
	a.mu.Lock()
	server := a.server
	wasRunning := a.isRunning
	a.isRunning = false
	a.server = nil
	a.mu.Unlock()

	if server != nil {
		_ = server.Close()
	}

	// Always restore system proxy settings when stopping to ensure internet is never blocked
	if err := a.sysProxy.Disable(); err != nil {
		a.addLog("error", "System Proxy", fmt.Sprintf("Failed to restore system proxy: %v", err))
	} else if wasRunning {
		a.addLog("info", "System Proxy", "System proxy restored cleanly")
	}

	if wasRunning {
		a.addLog("info", "Proxy", "GoDPI protection stopped")
	}

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "status-updated", a.GetStatus())
	}

	return nil
}

// RestoreNetwork explicitly restores and disables all system proxy settings
func (a *App) RestoreNetwork() error {
	_ = a.StopProxy()
	err := a.sysProxy.Disable()
	if err != nil {
		a.addLog("error", "System Proxy", fmt.Sprintf("Failed to restore proxy: %v", err))
		return err
	}
	a.addLog("success", "System Proxy", "System network proxy settings successfully restored")
	return nil
}

// GetStatus returns the current running status
func (a *App) GetStatus() AppStatus {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.getStatusLocked()
}

func (a *App) getStatusLocked() AppStatus {
	uptime := int64(0)
	if a.isRunning && !a.startedAt.IsZero() {
		uptime = int64(time.Since(a.startedAt).Seconds())
	}

	return AppStatus{
		IsRunning: a.isRunning,
		Host:      a.config.Host,
		Port:      a.config.Port,
		Mode:      a.config.Mode,
		DoHURL:    a.config.DoHURL,
		EnableDoH: a.config.EnableDoH,
		AutoProxy: a.config.AutoProxy,
		StartedAt: a.startedAt,
		UptimeSec: uptime,
	}
}

// GetStats returns real-time proxy traffic statistics
func (a *App) GetStats() proxy.Stats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.server != nil {
		return a.server.GetStats()
	}
	return proxy.Stats{}
}

// GetLogs returns the accumulated log entries
func (a *App) GetLogs() []LogEntry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	res := make([]LogEntry, len(a.logs))
	copy(res, a.logs)
	return res
}

// ClearLogs clears existing log entries
func (a *App) ClearLogs() {
	a.mu.Lock()
	a.logs = make([]LogEntry, 0)
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "logs-cleared", true)
	}
}
