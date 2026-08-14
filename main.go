package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"godpi/pkg/doh"
	"godpi/pkg/dpi"
	"godpi/pkg/proxy"
	"godpi/pkg/sysproxy"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	Version = "1.0.0"
	Banner  = `
  ██████╗  ██████╗ ██████╗ ██████╗ ██╗
 ██╔════╝ ██╔═══██╗██╔══██╗██╔══██╗██║
 ██║  ███╗██║   ██║██║  ██║██████╔╝██║
 ██║   ██║██║   ██║██║  ██║██╔═══╝ ██║
 ╚██████╔╝╚██████╔╝██████╔╝██║     ██║
  ╚═════╝  ╚═════╝ ╚═════╝ ╚═╝     ╚═╝
  GoDPI - Cross-Platform DPI Bypass Tool v%s (%s/%s)
  Windows & macOS & Linux Native
`
)

func main() {
	cliMode := flag.Bool("cli", false, "Run in command-line interface (CLI) mode without GUI")
	restoreProxy := flag.Bool("restore", false, "Emergency restore and disable all system proxy settings")
	host := flag.String("host", "127.0.0.1", "Proxy listen address")
	port := flag.Int("port", 8080, "Proxy listen port")
	dohURL := flag.String("dns", "https://1.1.1.1/dns-query", "DoH provider URL (Cloudflare/Google)")
	noDoH := flag.Bool("no-doh", false, "Disable DNS-over-HTTPS and use system DNS")
	autoProxy := flag.Bool("auto-proxy", true, "Automatically configure system proxy settings")
	modeStr := flag.String("mode", "chunked", "DPI bypass mode: 'chunked' (recommended), 'sni', 'header'")
	splitOffset := flag.Int("split-offset", 0, "Custom byte offset to split ClientHello (0 = auto)")
	chunkSize := flag.Int("chunk-size", 20, "Chunk size for chunked mode (in bytes)")
	delayMs := flag.Int("delay", 2, "Delay between packet splits in milliseconds")
	fakePacket := flag.Bool("fake", false, "Send fake packet with low TTL/junk before real payload")
	showVersion := flag.Bool("version", false, "Show version and exit")

	flag.Parse()

	if *showVersion {
		fmt.Printf("GoDPI (GoodbyeDPI Cross-Platform) v%s\n", Version)
		return
	}

	// Emergency proxy reset flag
	if *restoreProxy {
		sysProxyMgr := sysproxy.New()
		if err := sysProxyMgr.Disable(); err != nil {
			log.Fatalf("[-] Failed to restore system proxy: %v", err)
		}
		fmt.Println("[+] System proxy settings successfully restored and disabled.")
		return
	}

	// If CLI flag was given or CLI parameters explicitly provided, run CLI mode
	if *cliMode {
		runCLI(*host, *port, *dohURL, *noDoH, *autoProxy, *modeStr, *splitOffset, *chunkSize, *delayMs, *fakePacket)
		return
	}

	// Launch GUI Desktop Application by default
	runGUI()
}

func runGUI() {
	app := NewApp()

	// Guarantee cleanup on exit or panic
	defer func() {
		_ = app.StopProxy()
		_ = sysproxy.New().Disable()
	}()

	// Capture termination signals (Ctrl+C in terminal, SIGTERM, SIGHUP, SIGQUIT)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		<-sigChan
		log.Println("[*] Termination signal received. Restoring system network proxy...")
		_ = app.StopProxy()
		_ = sysproxy.New().Disable()
		os.Exit(0)
	}()

	err := wails.Run(&options.App{
		Title:     "GoDPI - DPI Bypass Tool",
		Width:     920,
		Height:    680,
		MinWidth:  780,
		MinHeight: 580,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 9, G: 13, B: 22, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarDefault(),
			Appearance:           mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			About: &mac.AboutInfo{
				Title:   "GoDPI",
				Message: "GoDPI v1.0.0 - Next-Gen DPI Bypass Tool",
			},
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			BackdropType:         windows.Mica,
			Theme:                windows.Dark,
		},
	})

	if err != nil {
		log.Fatalf("Error running GUI: %v", err)
	}
}

func runCLI(host string, port int, dohURL string, noDoH bool, autoProxy bool, modeStr string, splitOffset int, chunkSize int, delayMs int, fakePacket bool) {
	fmt.Printf(Banner, Version, runtime.GOOS, runtime.GOARCH)
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("[*] Proxy Address      : %s:%d\n", host, port)
	if noDoH {
		fmt.Println("[*] DNS Resolution     : System DNS")
	} else {
		fmt.Printf("[*] DNS over HTTPS     : %s\n", dohURL)
	}
	fmt.Printf("[*] DPI Bypass Mode    : %s (Delay: %dms)\n", modeStr, delayMs)
	if splitOffset > 0 {
		fmt.Printf("[*] Split Offset       : %d bytes\n", splitOffset)
	}
	if fakePacket {
		fmt.Println("[*] Fake Packet Evasion: Enabled")
	}
	fmt.Printf("[*] Auto System Proxy  : %v\n", autoProxy)
	fmt.Println("------------------------------------------------------------")

	// Configure DPI options
	dpiOpts := dpi.DefaultOptions()
	switch modeStr {
	case "header":
		dpiOpts.Mode = dpi.ModeHeaderSplit
	case "chunked":
		dpiOpts.Mode = dpi.ModeChunked
		dpiOpts.ChunkSize = chunkSize
	default:
		dpiOpts.Mode = dpi.ModeSNISplit
	}
	dpiOpts.SplitOffset = splitOffset
	dpiOpts.Delay = time.Duration(delayMs) * time.Millisecond
	dpiOpts.FakePacket = fakePacket

	// Initialize DoH resolver
	resolver := doh.NewResolver(dohURL, !noDoH)

	// Initialize system proxy manager
	sysProxyMgr := sysproxy.New()

	// Guarantee cleanup on exit
	defer func() {
		if autoProxy {
			_ = sysProxyMgr.Disable()
		}
	}()

	// Initialize proxy server
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	server := proxy.NewServer(addr, resolver, dpiOpts)

	// Set up graceful shutdown channel
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	go func() {
		<-sigChan
		fmt.Println("\n[*] Shutting down and restoring network settings...")

		if autoProxy {
			if err := sysProxyMgr.Disable(); err != nil {
				log.Printf("[-] Failed to restore system proxy: %v", err)
			}
		}

		_ = server.Close()
		fmt.Println("[+] Goodbye!")
		os.Exit(0)
	}()

	// Enable system proxy if requested
	if autoProxy {
		if err := sysProxyMgr.Enable(host, port); err != nil {
			log.Printf("[!] Warning: Could not set system proxy automatically: %v", err)
			log.Printf("[!] You can configure your browser/system proxy manually to %s:%d", host, port)
		} else {
			fmt.Println("[+] System proxy successfully configured.")
		}
	}

	fmt.Println("[+] Running! Press Ctrl+C to stop and restore network settings.")

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("[-] Server failed: %v", err)
	}
}
