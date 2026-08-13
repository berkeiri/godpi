//go:build windows

package sysproxy

import (
	"fmt"
	"log"
	"syscall"
	"unsafe"
)

type windowsManager struct{}

func newPlatformManager() Manager {
	return &windowsManager{}
}

const (
	HKEY_CURRENT_USER = 0x80000001

	KEY_WRITE = 0x20006
	KEY_READ  = 0x20019

	REG_SZ    = 1
	REG_DWORD = 4

	INTERNET_OPTION_SETTINGS_CHANGED = 39
	INTERNET_OPTION_REFRESH          = 37
)

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	regOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	regSetValueExW  = advapi32.NewProc("RegSetValueExW")
	regCloseKey     = advapi32.NewProc("RegCloseKey")

	wininet                  = syscall.NewLazyDLL("wininet.dll")
	internetSetOptionW       = wininet.NewProc("InternetSetOptionW")
)

func (m *windowsManager) Enable(host string, port int) error {
	serverStr := fmt.Sprintf("%s:%d", host, port)

	if err := setRegistryValues(1, serverStr); err != nil {
		return err
	}
	notifyWininet()
	log.Printf("[+] Windows System Proxy enabled (%s)", serverStr)
	return nil
}

func (m *windowsManager) Disable() error {
	if err := setRegistryValues(0, ""); err != nil {
		return err
	}
	notifyWininet()
	log.Printf("[+] Windows System Proxy disabled")
	return nil
}

func setRegistryValues(enable uint32, server string) error {
	subKey, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Internet Settings`)
	var hKey syscall.Handle

	ret, _, _ := regOpenKeyExW.Call(
		uintptr(HKEY_CURRENT_USER),
		uintptr(unsafe.Pointer(subKey)),
		0,
		uintptr(KEY_WRITE),
		uintptr(unsafe.Pointer(&hKey)),
	)
	if ret != 0 {
		return fmt.Errorf("RegOpenKeyExW failed with code %d", ret)
	}
	defer regCloseKey.Call(uintptr(hKey))

	// Set ProxyEnable
	enableValName, _ := syscall.UTF16PtrFromString("ProxyEnable")
	ret, _, _ = regSetValueExW.Call(
		uintptr(hKey),
		uintptr(unsafe.Pointer(enableValName)),
		0,
		uintptr(REG_DWORD),
		uintptr(unsafe.Pointer(&enable)),
		uintptr(4),
	)
	if ret != 0 {
		return fmt.Errorf("failed to set ProxyEnable: code %d", ret)
	}

	if enable == 1 && server != "" {
		serverValName, _ := syscall.UTF16PtrFromString("ProxyServer")
		serverUTF16, _ := syscall.UTF16FromString(server)
		ret, _, _ = regSetValueExW.Call(
			uintptr(hKey),
			uintptr(unsafe.Pointer(serverValName)),
			0,
			uintptr(REG_SZ),
			uintptr(unsafe.Pointer(&serverUTF16[0])),
			uintptr(len(serverUTF16)*2),
		)
		if ret != 0 {
			return fmt.Errorf("failed to set ProxyServer: code %d", ret)
		}
	}

	return nil
}

func notifyWininet() {
	internetSetOptionW.Call(0, uintptr(INTERNET_OPTION_SETTINGS_CHANGED), 0, 0)
	internetSetOptionW.Call(0, uintptr(INTERNET_OPTION_REFRESH), 0, 0)
}
