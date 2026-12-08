// Package transport defines the internal contracts shared by protocol and platform code.
package transport

import "github.com/rnmz/gosmart/internal/model"

type Backend = model.DiskRepository
type ATADevice = model.ATADevice
type NVMeDevice = model.NVMeDevice
type ATACommand = model.ATACommand
type Protocol = model.Protocol
