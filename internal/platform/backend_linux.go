//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"

	"github.com/rnmz/gosmart/internal/model"
)

var reDisk = regexp.MustCompile(`^(sd[a-z]+\d*|hd[a-z]+\d*|vd[a-z]+\d*|nvme\d+n\d+(p\d+)?)$`)

type BackendLinux struct{ sysBlock string }

func New() *BackendLinux { return &BackendLinux{sysBlock: "/sys/block"} }

// List returns block devices recognized by the Linux backend.
func (b *BackendLinux) List() ([]string, error) {
	ents, err := os.ReadDir(b.sysBlock)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if reDisk.MatchString(e.Name()) {
			out = append(out, "/dev/"+e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Probe determines the protocol from the Linux block-device name.
func (b *BackendLinux) Probe(path string) (model.Protocol, error) {
	if strings.HasPrefix(filepath.Base(path), "nvme") {
		return model.ProtocolNVMe, nil
	}
	return model.ProtocolATA, nil
}

// OpenATA opens a Linux block device for ATA commands.
func (b *BackendLinux) OpenATA(path string) (model.ATADevice, error) {
	f, err := openDev(path)
	if err != nil {
		return nil, err
	}
	return &ataDevice{path: path, f: f}, nil
}

// OpenNVMe opens a Linux block device for NVMe admin commands.
func (b *BackendLinux) OpenNVMe(path string) (model.NVMeDevice, error) {
	f, err := openDev(path)
	if err != nil {
		return nil, err
	}
	return &nvmeDevice{path: path, f: f}, nil
}

func openDev(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, model.NewDeviceError(path, "open", err)
	}
	return f, nil
}
