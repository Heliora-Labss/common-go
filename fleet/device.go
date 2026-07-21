// Package fleet models the device tables in `heliora_fleet`.
package fleet

type Device struct {
	DeviceID  string
	Model     string
	FleetID   string
	Firmware  string
	LastSeenAt int64
}

// TableName mirrors the devices table in the heliora_fleet database.
func (Device) TableName() string { return "devices" }
