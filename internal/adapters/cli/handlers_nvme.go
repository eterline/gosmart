package cli

import (
	"fmt"

	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/repository"
	"github.com/rnmz/gosmart/internal/tools"
	"github.com/spf13/cobra"
)

type HandlersNVMe struct {
	repo repository.Smart
}

func NewHandlersNVMe(repo repository.Smart) *HandlersNVMe {
	return &HandlersNVMe{
		repo: repo,
	}
}

func (h *HandlersNVMe) Command() *cobra.Command {
	return &cobra.Command{
		Use:   "nvme <all|zabbix|device>",
		Short: "NVMe commands",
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

func (h *HandlersNVMe) GetZabbix() error {
	disks, err := h.getNVMeDisks()
	if err != nil {
		return err
	}

	res := buildDeviceMacros(disks)

	return PrintJSON(res, false)
}

func (h *HandlersNVMe) GetAll() error {
	disks, err := h.getNVMeDisks()
	if err != nil {
		return err
	}

	result := make([]*model.Info, 0, len(disks))

	for _, disk := range disks {
		info, err := h.repo.Read(disk)
		if err != nil {
			return fmt.Errorf("read NVMe device %s: %w", disk, err)
		}

		result = append(result, info)
	}

	return PrintJSON(result, false)
}

func (h *HandlersNVMe) GetByName(path string) error {
	proto, err := h.repo.Probe(path)
	if err != nil {
		return fmt.Errorf("NVMe probe failed: %w", err)
	}

	if proto != model.ProtocolNVMe {
		return ErrIncorrectProtocol
	}

	info, err := h.repo.Read(path)
	if err != nil {
		return fmt.Errorf("read NVMe device %s: %w", path, err)
	}

	return PrintJSON(info, false)
}

func (h *HandlersNVMe) getNVMeDisks() ([]string, error) {
	disks, err := h.repo.List()
	if err != nil {
		return nil, fmt.Errorf("NVMe list failed: %w", err)
	}

	disks = tools.Filter(disks, func(disk string) bool {
		proto, err := h.repo.Probe(disk)
		if err != nil {
			return false
		}

		return proto == model.ProtocolNVMe
	})

	return disks, nil
}
