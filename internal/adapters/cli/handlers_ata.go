package cli

import (
	"fmt"

	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/repository"
	"github.com/rnmz/gosmart/internal/tools"
	"github.com/spf13/cobra"
)

type HandlersATA struct {
	repo repository.Smart
}

func NewHandlersATA(repo repository.Smart) *HandlersATA {
	return &HandlersATA{
		repo: repo,
	}
}

func (h *HandlersATA) Command() *cobra.Command {
	return &cobra.Command{
		Use:   "ata <all|zabbix|device>",
		Short: "ATA commands",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "all":
				return h.GetAll()

			case "zabbix":
				return h.GetZabbix()

			default:
				return h.GetByName(args[0])
			}
		},
	}
}

// GetAll reads SMART information from all ATA devices.
func (h *HandlersATA) GetAll() error {
	disks, err := h.getATADisks()
	if err != nil {
		return err
	}

	result := make([]*model.Info, 0, len(disks))

	for _, disk := range disks {
		info, err := h.repo.Read(disk)
		if err != nil {
			return fmt.Errorf("read ATA device %s: %w", disk, err)
		}

		result = append(result, info)
	}

	return PrintJSON(result, false)
}

// GetByName reads SMART information from one ATA device.
func (h *HandlersATA) GetByName(path string) error {
	proto, err := h.repo.Probe(path)
	if err != nil {
		return fmt.Errorf("ATA probe failed: %w", err)
	}

	if proto != model.ProtocolATA {
		return fmt.Errorf("ATA device %s: %w", path, ErrIncorrectProtocol)
	}

	info, err := h.repo.Read(path)
	if err != nil {
		return fmt.Errorf("read ATA device %s: %w", path, err)
	}

	return PrintJSON(info, false)
}

// GetZabbix returns the list of ATA devices for Zabbix discovery.
func (h *HandlersATA) GetZabbix() error {
	disks, err := h.getATADisks()
	if err != nil {
		return err
	}

	res := buildDeviceMacros(disks)

	return PrintJSON(res, false)
}

func (h *HandlersATA) getATADisks() ([]string, error) {
	disks, err := h.repo.List()
	if err != nil {
		return nil, fmt.Errorf("ATA list failed: %w", err)
	}

	disks = tools.Filter(disks, func(disk string) bool {
		proto, err := h.repo.Probe(disk)
		if err != nil {
			return false
		}

		return proto == model.ProtocolATA
	})

	return disks, nil
}
