// Package repository combines device discovery, platform transports and SMART parsers.
package repository

import (
	"github.com/rnmz/gosmart/internal/model"
)

// Repository reads SMART data from devices exposed by a platform backend.
type Repository interface {
	List() ([]string, error)
	Probe(path string) (model.Protocol, error)
	Read(path string) (*model.Info, error)
}
