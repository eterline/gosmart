package model

// Info contains the SMART information collected from one device.
type Info struct {
	Protocol       Protocol    `json:"protocol"`
	Model          string      `json:"model"`
	Serial         string      `json:"serial"`
	Firmware       string      `json:"firmware"`
	CapacityBytes  uint64      `json:"capacity_bytes"`
	RotationRate   uint16      `json:"rotation_rate,omitempty"`
	SMARTSupported bool        `json:"smart_supported"`
	Health         Health      `json:"health"`
	TemperatureC   *int        `json:"temperature_c,omitempty"`
	PowerOnHours   uint64      `json:"power_on_hours"`
	PowerCycles    uint64      `json:"power_cycles"`
	Attributes     []Attribute `json:"attributes,omitempty"`
	NVMe           *NVMeHealth `json:"nvme,omitempty"`
}

// Attribute is one ATA SMART attribute and its normalized threshold values.
type Attribute struct {
	ID        uint8  `json:"id"`
	Name      string `json:"name"`
	Flags     uint16 `json:"flags"`
	PreFail   bool   `json:"pre_fail"`
	Current   uint8  `json:"current"`
	Worst     uint8  `json:"worst"`
	Threshold uint8  `json:"threshold"`
	Raw       uint64 `json:"raw"`
}

// Failing reports whether a pre-fail attribute crossed its threshold.
func (a Attribute) Failing() bool {
	return a.PreFail && a.Threshold > 0 && a.Current <= a.Threshold
}
