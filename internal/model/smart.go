package model

type SmartATA struct {
	Identify   ATAIdentify    `json:"identify"`
	Health     ATAHealth      `json:"health"`
	Attributes []ATAAttribute `json:"attributes"`

	ErrorLog  []ATAError    `json:"error_log,omitempty"`
	SelfTests []ATASelfTest `json:"self_tests,omitempty"`
}

type ATAIdentify struct {
	SerialNumber     string `json:"serial_number"`
	ModelNumber      string `json:"model_number"`
	FirmwareRevision string `json:"firmware_revision"`

	WWN                string `json:"wwn,omitempty"`
	CapacityBytes      uint64 `json:"capacity_bytes"`
	LogicalSectorSize  uint32 `json:"logical_sector_size"`
	PhysicalSectorSize uint32 `json:"physical_sector_size"`

	RotationRate uint16 `json:"rotation_rate"`
	FormFactor   uint16 `json:"form_factor"`

	SMARTSupported bool `json:"smart_supported"`
	SMARTEnabled   bool `json:"smart_enabled"`
}

type ATAHealth struct {
	Passed bool `json:"passed"`

	PowerOnHours    uint64 `json:"power_on_hours"`
	PowerCycleCount uint64 `json:"power_cycle_count"`

	TemperatureC *int `json:"temperature_c,omitempty"`
}

type ATAAttribute struct {
	ID    uint8  `json:"id"`
	Flags uint16 `json:"flags"`

	Value     uint8 `json:"value"`
	Worst     uint8 `json:"worst"`
	Threshold uint8 `json:"threshold"`

	RawValue uint64  `json:"raw_value"`
	RawBytes [6]byte `json:"raw_bytes"`

	Name string `json:"name,omitempty"`
}

type ATAError struct {
	Number        uint8  `json:"number"`
	LifetimeHours uint16 `json:"lifetime_hours"`

	DeviceStatus uint8 `json:"device_status"`
	DeviceError  uint8 `json:"device_error"`

	LBA uint64 `json:"lba"`
}

type ATASelfTest struct {
	Number uint8 `json:"number"`
	Type   uint8 `json:"type"`
	Status uint8 `json:"status"`

	LifetimeHours uint16 `json:"lifetime_hours"`
	LBA           uint32 `json:"lba"`
}

type SmartNVMe struct {
	Controller NVMeController `json:"controller"`
	Namespace  NVMeNamespace  `json:"namespace"`

	Health    NVMeHealth     `json:"health"`
	ErrorLog  []NVMeError    `json:"error_log,omitempty"`
	SelfTests []NVMESelfTest `json:"self_tests,omitempty"`
}

type NVMeController struct {
	VendorID    uint16 `json:"vendor_id"`
	SubsystemID uint16 `json:"subsystem_id"`

	SerialNumber     string `json:"serial_number"`
	ModelNumber      string `json:"model_number"`
	FirmwareRevision string `json:"firmware_revision"`

	ControllerID uint16 `json:"controller_id"`
	Version      uint32 `json:"version"`

	IEEEIdentifier [3]byte `json:"ieee_identifier"`
}

type NVMeNamespace struct {
	NSID uint32 `json:"nsid"`

	CapacityBytes    uint64 `json:"capacity_bytes"`
	UtilizationBytes uint64 `json:"utilization_bytes"`

	LogicalBlockSize  uint32 `json:"logical_block_size"`
	PhysicalBlockSize uint32 `json:"physical_block_size"`
}

type NVMeHealth struct {
	CriticalWarning uint8 `json:"critical_warning"`

	TemperatureKelvin uint16 `json:"temperature_kelvin"`
	TemperatureC      int16  `json:"temperature_c"`

	AvailableSpare          uint8 `json:"available_spare"`
	AvailableSpareThreshold uint8 `json:"available_spare_threshold"`
	PercentageUsed          uint8 `json:"percentage_used"`

	DataUnitsRead    [16]byte `json:"data_units_read"`
	DataUnitsWritten [16]byte `json:"data_units_written"`

	HostReadCommands  uint64 `json:"host_read_commands"`
	HostWriteCommands uint64 `json:"host_write_commands"`

	ControllerBusyTime uint64 `json:"controller_busy_time"`
	PowerCycles        uint64 `json:"power_cycles"`
	PowerOnHours       uint64 `json:"power_on_hours"`
	UnsafeShutdowns    uint64 `json:"unsafe_shutdowns"`

	MediaErrors     uint64 `json:"media_errors"`
	ErrorLogEntries uint64 `json:"error_log_entries"`

	WarningTempTime  uint32 `json:"warning_temp_time"`
	CriticalTempTime uint32 `json:"critical_temp_time"`

	TemperatureSensors [8]uint16 `json:"temperature_sensors"`
}

type NVMeError struct {
	ErrorCount uint64 `json:"error_count"`

	SQID      uint16 `json:"sqid"`
	CommandID uint16 `json:"command_id"`

	StatusField       uint16 `json:"status_field"`
	ParameterLocation uint16 `json:"parameter_location"`

	LBA  uint64 `json:"lba"`
	NSID uint32 `json:"nsid"`
}

type NVMESelfTest struct {
	Code   uint8 `json:"code"`
	Result uint8 `json:"result"`

	Segment uint8 `json:"segment"`

	ValidDiagnosticInfo uint8  `json:"valid_diagnostic_info"`
	PowerOnHours        uint64 `json:"power_on_hours"`
}

type Protocol string

const (
	ProtocolATA  Protocol = "ata"
	ProtocolNVME Protocol = "nvme"
	ProtocolNVMe Protocol = ProtocolNVME
)

type Health string

const (
	HealthUnknown Health = "unknown"
	HealthOK      Health = "ok"
	HealthWarning Health = "warning"
	HealthFailing Health = "failing"
)

type SmartDevice[D SmartATA | SmartNVMe] struct {
	ID           string   `json:"id"`
	Path         string   `json:"path"`
	HealthStatus Health   `json:"health_status"`
	Protocol     Protocol `json:"protocol"`
	Data         D        `json:"data"`
}
