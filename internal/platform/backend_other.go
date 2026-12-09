//go:build !linux && !windows

package platform

import (
	"github.com/rnmz/gosmart/internal/model"
)

type unsupported struct{}

// New returns a backend that reports unsupported-platform errors.
func New() model.Backend { return unsupported{} }

func (unsupported) List() ([]string, error)                 { return nil, model.ErrUnsupportedPlatform }
func (unsupported) Probe(string) (model.Protocol, error)    { return "", model.ErrUnsupportedPlatform }
func (unsupported) OpenATA(string) (model.ATADevice, error) { return nil, model.ErrUnsupportedPlatform }
func (unsupported) OpenNVMe(string) (model.NVMeDevice, error) {
	return nil, model.ErrUnsupportedPlatform
}
