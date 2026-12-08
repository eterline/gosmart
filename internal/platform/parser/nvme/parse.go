package nvme

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/rnmz/gosmart/internal/model"
)

const (
	CNSController = 0x01
	LogSMART = 0x02
	NSIDAll = 0xFFFFFFFF
	HealthLogSize = 512
)

type Controller struct {
	Serial, Model, Firmware string
	TotalCapacity uint64
}

func ParseIdentifyController(b []byte) (Controller, error) {
	if len(b) < 72 {
		return Controller{}, fmt.Errorf("%w: Identify Controller shorter than 72 bytes (%d)", model.ErrInvalidData, len(b))
	}
	c := Controller{Serial: str(b[4:24]), Model: str(b[24:64]), Firmware: str(b[64:72])}
	if len(b) >= 296 {
		c.TotalCapacity = binary.LittleEndian.Uint64(b[280:])
	}
	return c, nil
}

type HealthLog struct {
	Health model.NVMeHealth
	TemperatureK uint16
	PowerCycles uint64
	PowerOnHours uint64
}

func ParseHealthLog(b []byte) (HealthLog, error) {
	if len(b) < 192 {
		return HealthLog{}, fmt.Errorf("%w: SMART log shorter than 192 bytes (%d)", model.ErrInvalidData, len(b))
	}
	u64 := func(off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }
	var read, written [16]byte
	copy(read[:], b[32:48])
	copy(written[:], b[48:64])
	return HealthLog{
		TemperatureK: binary.LittleEndian.Uint16(b[1:3]),
		PowerCycles: u64(112),
		PowerOnHours: u64(128),
		Health: model.NVMeHealth{
			CriticalWarning: b[0],
			TemperatureKelvin: binary.LittleEndian.Uint16(b[1:3]),
			AvailableSpare: b[3],
			AvailableSpareThreshold: b[4],
			PercentageUsed: b[5],
			DataUnitsRead: read,
			DataUnitsWritten: written,
			HostReadCommands: u64(64),
			HostWriteCommands: u64(80),
			ControllerBusyTime: u64(96),
			PowerCycles: u64(112),
			PowerOnHours: u64(128),
			UnsafeShutdowns: u64(144),
			MediaErrors: u64(160),
			ErrorLogEntries: u64(176),
		},
	}, nil
}

func str(b []byte) string { return strings.TrimSpace(strings.Trim(string(b), "\x00")) }
