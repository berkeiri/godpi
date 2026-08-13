//go:build !darwin && !windows && !linux

package sysproxy

import "log"

type dummyManager struct{}

func newPlatformManager() Manager {
	return &dummyManager{}
}

func (m *dummyManager) Enable(host string, port int) error {
	log.Printf("[*] Automatic system proxy not supported on this OS. Please configure manually: %s:%d", host, port)
	return nil
}

func (m *dummyManager) Disable() error {
	return nil
}
