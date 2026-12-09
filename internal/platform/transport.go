package platform

import "github.com/rnmz/gosmart/internal/model"

// Backend is the platform-specific device discovery and opening interface.
type Backend interface {
	List() ([]string, error)
	Probe(path string) (model.Protocol, error)
	OpenATA(path string) (model.ATADevice, error)
	OpenNVMe(path string) (model.NVMeDevice, error)
}
