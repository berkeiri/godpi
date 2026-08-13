package sysproxy

// Manager defines the interface for configuring system proxy settings.
type Manager interface {
	Enable(host string, port int) error
	Disable() error
}

// New creates the platform-specific system proxy manager.
func New() Manager {
	return newPlatformManager()
}
