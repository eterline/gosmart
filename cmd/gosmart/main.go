package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/platform"
	"github.com/spf13/cobra"
)

var root = &cobra.Command{
	Use:   "gosmart",
	Short: "Golang S.M.A.R.T. info collector and analyzer. SATA/ATA/NVME",
	Long:  "Golang S.M.A.R.T. info collector and analyzer. SATA/ATA/NVME",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Print(strings.Join(args, ", "))
	},
}

func main() {

	disks := platform.New()

	drives, err := disks.List()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	if err := root.Execute(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	for _, drive := range drives {
		proto, err := disks.Probe(drive)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		switch proto {
		case model.ProtocolATA:
			disks.OpenATA(drive)
			ata.
		case model.ProtocolNVMe:
			disks.OpenNVMe(drive)
		}
	}
}
