//go:build linux

package sysproxy

import (
	"log"
	"os/exec"
	"strconv"
)

type linuxManager struct{}

func newPlatformManager() Manager {
	return &linuxManager{}
}

func (m *linuxManager) Enable(host string, port int) error {
	portStr := strconv.Itoa(port)

	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "manual").Run()
	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "host", host).Run()
	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy.http", "port", portStr).Run()
	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "host", host).Run()
	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy.https", "port", portStr).Run()

	log.Printf("[+] Linux GNOME Proxy set to %s:%d", host, port)
	return nil
}

func (m *linuxManager) Disable() error {
	_ = exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "none").Run()
	log.Printf("[+] Linux GNOME Proxy disabled")
	return nil
}
