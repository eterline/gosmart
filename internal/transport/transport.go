package transport

import "github.com/rnmz/gosmart/internal/model"

// ATACommand contains the task-file registers for one ATA command.
type ATACommand struct {
	Command  uint8
	Features uint8
	LBALow   uint8
	LBAMid   uint8
	LBAHigh  uint8
	Device   uint8
}

// Backend is the platform-specific device discovery and opening interface.
type Backend interface {
	List() ([]string, error)
	Probe(path string) (model.Protocol, error)
	OpenATA(path string) (model.ATADevice, error)
	OpenNVMe(path string) (model.NVMeDevice, error)
}
