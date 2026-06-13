// Package manager provides interfaces and implementations for firmware management.
package manager

import (
	"net"

	"github.com/metal3-community/uefi-firmware-manager/efi"
)

// NetworkSettings contains network-related UEFI settings.
type NetworkSettings struct {
	MacAddress  string
	IPAddress   string
	SubnetMask  string
	Gateway     string
	DNSServers  []string
	EnableIPv6  bool
	EnableDHCP  bool
	VLANEnabled bool
	VLANID      string
}

// BootEntry represents a single UEFI boot entry.
type BootEntry struct {
	ID       string
	Name     string
	DevPath  string
	Enabled  bool
	OptData  string
	Position int
}

// SystemInfo contains firmware and system information.
type SystemInfo map[string]string

// FirmwareManager provides methods to manipulate UEFI firmware variables.
type FirmwareManager interface {
	// Boot Order Management
	GetBootOrder() ([]string, error)
	SetBootOrder([]string) error
	GetBootEntries() ([]BootEntry, error)
	AddBootEntry(entry BootEntry) error
	UpdateBootEntry(id string, entry BootEntry) error
	DeleteBootEntry(id string) error

	GetVarList() (efi.EfiVarList, error)

	SetBootLast(BootEntry) error
	GetBootLast() (*BootEntry, error)
	SetBootNext(index uint16) error
	GetBootNext() (uint16, error)
	DeleteBootNext() error

	// Network Management
	GetNetworkSettings() (NetworkSettings, error)
	SetNetworkSettings(settings NetworkSettings) error
	GetMacAddress() (net.HardwareAddr, error)
	SetMacAddress(mac net.HardwareAddr) error

	// UEFI Variable Management
	GetVariable(name string) (*efi.EfiVar, error)
	SetVariable(name string, value *efi.EfiVar) error
	DeleteVariable(name string) error
	ListVariables() (map[string]*efi.EfiVar, error)

	// Enhanced Variable Management with Type Conversion
	GetVariableAsType(name string) (any, error)
	ListVariablesWithTypes() (map[string]any, error)
	SetVariableFromType(name string, value any) error

	// Boot Configuration
	EnablePXEBoot(enable bool) error
	EnableHTTPBoot(enable bool) error
	SetFirmwareTimeoutSeconds(seconds int) error

	// Device Specific Settings
	SetConsoleConfig(consoleName string, baudRate int) error
	GetSystemInfo() (SystemInfo, error)

	// Firmware Updates
	UpdateFirmware(firmwareData []byte) error
	GetFirmwareVersion() (string, error)

	// Operations
	SaveChanges() error
	RevertChanges() error
	ResetToDefaults() error
}
