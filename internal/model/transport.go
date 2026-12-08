package model

// ATACommand contains the task-file registers for one ATA command.
type ATACommand struct {
	Command  uint8
	Features uint8
	LBALow   uint8
	LBAMid   uint8
	LBAHigh  uint8
	Device   uint8
}

// ATADevice executes ATA commands against an opened device.
type ATADevice interface {
	ReadATA(command ATACommand) ([]byte, error)
	Close() error
}

// NVMeDevice executes the NVMe admin commands required by the SMART reader.
type NVMeDevice interface {
	Identify(cns uint8) ([]byte, error)
	LogPage(lid uint8, nsid uint32, size int) ([]byte, error)
	Close() error
}

// DiskRepository is the platform boundary used by the SMART reader.
type DiskRepository interface {
	List() ([]string, error)
	Probe(path string) (Protocol, error)
	OpenATA(path string) (ATADevice, error)
	OpenNVMe(path string) (NVMeDevice, error)
}

// Backend is kept as the concise name used by platform implementations.
type Backend = DiskRepository
