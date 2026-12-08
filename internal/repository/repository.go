// Package repository combines device discovery, platform transports and SMART parsers.
package repository

import (
	"fmt"

	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/platform/parser/ata"
	"github.com/rnmz/gosmart/internal/platform/parser/nvme"
	"github.com/rnmz/gosmart/internal/transport"
)

// Repository reads SMART data from devices exposed by a platform backend.
type Repository interface {
	List() ([]string, error)
	Probe(path string) (model.Protocol, error)
	Read(path string) (*model.Info, error)
}

// SMARTRepository is the default Repository implementation.
type SMARTRepository struct {
	backend transport.Backend
}

// New creates a repository backed by the supplied platform implementation.
func New(backend transport.Backend) *SMARTRepository {
	return &SMARTRepository{backend: backend}
}

// List returns the device paths discovered by the platform backend.
func (r *SMARTRepository) List() ([]string, error) {
	return r.backend.List()
}

// Probe detects the protocol used by the specified device.
func (r *SMARTRepository) Probe(path string) (model.Protocol, error) {
	return r.backend.Probe(path)
}

// Read collects SMART data from one device. Partial data is returned with an error
// when the device was opened and identification succeeded before a later command failed.
func (r *SMARTRepository) Read(path string) (*model.Info, error) {
	protocol, err := r.backend.Probe(path)
	if err != nil {
		return nil, err
	}

	switch protocol {
	case model.ProtocolATA:
		dev, err := r.backend.OpenATA(path)
		if err != nil {
			return nil, err
		}
		defer dev.Close()
		info, err := ata.Collect(dev)
		if err != nil {
			return info, model.NewDeviceError(path, "read ATA SMART", err)
		}
		return info, nil
	case model.ProtocolNVME:
		dev, err := r.backend.OpenNVMe(path)
		if err != nil {
			return nil, err
		}
		defer dev.Close()
		info, err := nvme.Collect(dev)
		if err != nil {
			return info, model.NewDeviceError(path, "read NVMe SMART", err)
		}
		return info, nil
	default:
		return nil, fmt.Errorf("%w: unknown protocol %q", model.ErrInvalidData, protocol)
	}
}
