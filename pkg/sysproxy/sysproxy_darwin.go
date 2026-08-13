//go:build darwin

package sysproxy

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"strconv"
	"strings"
)

type darwinManager struct {
	activeServices []string
}

func newPlatformManager() Manager {
	return &darwinManager{}
}

func (m *darwinManager) getServices() []string {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return []string{"Wi-Fi", "Ethernet"}
	}

	lines := strings.Split(string(out), "\n")
	var services []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "An asterisk") {
			continue
		}
		// Test if this service actually has hardware port / exists
		info, err := exec.Command("networksetup", "-getinfo", line).Output()
		if err == nil && len(info) > 0 && !bytes.Contains(info, []byte("is not a valid")) {
			services = append(services, line)
		}
	}
	if len(services) == 0 {
		return []string{"Wi-Fi", "Ethernet"}
	}
	return services
}

func (m *darwinManager) Enable(host string, port int) error {
	services := m.getServices()
	portStr := strconv.Itoa(port)
	m.activeServices = nil

	for _, s := range services {
		// Set HTTP proxy
		cmdHTTP := exec.Command("networksetup", "-setwebproxy", s, host, portStr)
		if err := cmdHTTP.Run(); err != nil {
			continue
		}

		// Set HTTPS proxy
		cmdHTTPS := exec.Command("networksetup", "-setsecurewebproxy", s, host, portStr)
		_ = cmdHTTPS.Run()

		m.activeServices = append(m.activeServices, s)
	}

	if len(m.activeServices) > 0 {
		log.Printf("[+] macOS System Proxy enabled on: %s (%s:%d)", strings.Join(m.activeServices, ", "), host, port)
		return nil
	}

	return fmt.Errorf("failed to enable proxy on any network service")
}

func (m *darwinManager) Disable() error {
	services := m.activeServices
	if len(services) == 0 {
		services = m.getServices()
	}

	for _, s := range services {
		_ = exec.Command("networksetup", "-setwebproxystate", s, "off").Run()
		_ = exec.Command("networksetup", "-setsecurewebproxystate", s, "off").Run()
	}

	log.Printf("[+] macOS System Proxy disabled")
	return nil
}
