//go:build darwin

package sysproxy

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type darwinManager struct {
	mu             sync.Mutex
	activeServices []string
}

func newPlatformManager() Manager {
	return &darwinManager{}
}

func (m *darwinManager) getServices() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return []string{"Wi-Fi", "Ethernet", "Thunderbolt Bridge", "iPhone USB"}
	}

	lines := strings.Split(string(out), "\n")
	var services []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Ignore empty lines, header instructions, and asterisk (*) marked disabled services
		if line == "" || strings.HasPrefix(line, "An asterisk") || strings.HasPrefix(line, "*") {
			continue
		}
		services = append(services, line)
	}

	if len(services) == 0 {
		return []string{"Wi-Fi", "Ethernet", "Thunderbolt Bridge", "iPhone USB"}
	}
	return services
}

func (m *darwinManager) Enable(host string, port int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	services := m.getServices()
	portStr := strconv.Itoa(port)
	m.activeServices = nil

	var wg sync.WaitGroup
	var mu sync.Mutex
	var active []string

	for _, s := range services {
		serviceName := s
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Set HTTP proxy
			cmdHTTP := exec.CommandContext(ctx, "networksetup", "-setwebproxy", serviceName, host, portStr)
			if err := cmdHTTP.Run(); err != nil {
				return
			}

			// Set HTTPS proxy
			cmdHTTPS := exec.CommandContext(ctx, "networksetup", "-setsecurewebproxy", serviceName, host, portStr)
			_ = cmdHTTPS.Run()

			// Enable proxy states
			_ = exec.CommandContext(ctx, "networksetup", "-setwebproxystate", serviceName, "on").Run()
			_ = exec.CommandContext(ctx, "networksetup", "-setsecurewebproxystate", serviceName, "on").Run()

			mu.Lock()
			active = append(active, serviceName)
			mu.Unlock()
		}()
	}

	wg.Wait()
	m.activeServices = active

	if len(m.activeServices) > 0 {
		log.Printf("[+] macOS System Proxy enabled on: %s (%s:%d)", strings.Join(m.activeServices, ", "), host, port)
		return nil
	}

	return fmt.Errorf("failed to enable proxy on any network service")
}

func (m *darwinManager) Disable() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	services := m.activeServices
	if len(services) == 0 {
		services = m.getServices()
	}

	var wg sync.WaitGroup
	for _, s := range services {
		serviceName := s
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Turn off HTTP proxy
			_ = exec.CommandContext(ctx, "networksetup", "-setwebproxystate", serviceName, "off").Run()
			// Turn off HTTPS proxy
			_ = exec.CommandContext(ctx, "networksetup", "-setsecurewebproxystate", serviceName, "off").Run()
			// Turn off SOCKS proxy just in case
			_ = exec.CommandContext(ctx, "networksetup", "-setsocksfirewallproxystate", serviceName, "off").Run()
			// Turn off Auto Proxy (PAC) just in case
			_ = exec.CommandContext(ctx, "networksetup", "-setautoproxystate", serviceName, "off").Run()
		}()
	}

	wg.Wait()
	m.activeServices = nil

	log.Printf("[+] macOS System Proxy disabled cleanly on all network services")
	return nil
}
