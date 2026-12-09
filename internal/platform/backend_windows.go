//go:build windows

package platform

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"syscall"
	"unsafe"

	"github.com/rnmz/gosmart/internal/model"
)

const (
	maxDrives                 = 64
	ioctlStorageQueryProperty = 0x002D1400
	storageDeviceProperty     = 0
	propertyStandardQuery     = 0
	busTypeNvme               = 17
)

type BackendWindows struct{}

func New() *BackendWindows { return &BackendWindows{} }

func drivePath(i int) string { return fmt.Sprintf(`\\.\PhysicalDrive%d`, i) }

// List returns physical-drive paths visible to the current process.
func (b *BackendWindows) List() ([]string, error) {
	var paths []string
	for i := 0; i < maxDrives; i++ {
		path := drivePath(i)
		h, err := openPhysical(path, 0)
		if err == nil {
			_ = syscall.CloseHandle(h)
			paths = append(paths, path)
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) &&
			!errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) &&
			!errors.Is(err, syscall.ERROR_PATH_NOT_FOUND) {
			return nil, model.NewDeviceError(path, "open", err)
		}
	}
	return paths, nil
}

// Probe detects the transport protocol exposed by a physical drive.
func (b *BackendWindows) Probe(path string) (model.Protocol, error) {
	h, err := openPhysical(path, 0)
	if err != nil {
		return "", model.NewDeviceError(path, "open", err)
	}
	defer syscall.CloseHandle(h) //nolint:errcheck

	query := make([]byte, 12)
	binary.LittleEndian.PutUint32(query[0:], storageDeviceProperty)
	binary.LittleEndian.PutUint32(query[4:], propertyStandardQuery)
	out := make([]byte, 1024)
	n, err := deviceIoControl(h, ioctlStorageQueryProperty,
		unsafe.Pointer(&query[0]), uint32(len(query)),
		unsafe.Pointer(&out[0]), uint32(len(out)))
	if err != nil {
		return "", model.NewDeviceError(path, "query device property", err)
	}
	if n < 32 {
		return "", model.NewDeviceError(path, "query device property",
			fmt.Errorf("%w: storage descriptor is shorter than 32 bytes", model.ErrInvalidData))
	}
	if binary.LittleEndian.Uint32(out[28:32]) == busTypeNvme {
		return model.ProtocolNVMe, nil
	}
	return model.ProtocolATA, nil
}

// OpenATA opens a physical drive for ATA pass-through commands.
func (b *BackendWindows) OpenATA(path string) (model.ATADevice, error) {
	h, err := openPhysical(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE)
	if err != nil {
		return nil, model.NewDeviceError(path, "open ATA device", err)
	}
	return &ataDevice{path: path, h: h}, nil
}

// OpenNVMe opens a physical drive for NVMe protocol queries.
func (b *BackendWindows) OpenNVMe(path string) (model.NVMeDevice, error) {
	h, err := openPhysical(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE)
	if err != nil {
		return nil, model.NewDeviceError(path, "open NVMe device", err)
	}
	return &nvmeDevice{path: path, h: h}, nil
}
