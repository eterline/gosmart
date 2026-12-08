package model

type DiskRepository interface {
	List() ([]string, error)
	Probe(path string) (Protocol, error)
	GetATA(path string) (*SmartDevice[SmartATA], error)
	GetNVMe(path string) (*SmartDevice[SmartNVMe], error)
}
