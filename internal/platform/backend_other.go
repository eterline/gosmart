//go:build !linux && !windows

package platform

import (
	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/transport"
)

type unsupported struct{}

// New returns a backend that reports unsupported-platform errors.
func New() transport.Backend { return unsupported{} }

func (unsupported) List() ([]string, error) { return nil, model.ErrUnsupportedPlatform }
func (unsupported) Probe(string) (model.Protocol, error) { return "", model.ErrUnsupportedPlatform }
func (unsupported) OpenATA(string) (transport.ATADevice, error) { return nil, model.ErrUnsupportedPlatform }
func (unsupported) OpenNVMe(string) (transport.NVMeDevice, error) { return nil, model.ErrUnsupportedPlatform }
