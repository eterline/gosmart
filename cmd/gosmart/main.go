package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/rnmz/gosmart/internal/adapters"
	"github.com/rnmz/gosmart/internal/platform"
)

func main() {
	repo := adapters.NewSmartReader(platform.New())
	paths := flag.Args()
	if len(paths) == 0 {
		var err error
		paths, err = repo.List()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	disks, err := repo.List()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, disk := range disks {
		info, err := repo.Read(disk)
		if err != nil {
			adapters.PrintError(err)
			continue
		}
		adapters.PrintJSON(info, true)
	}
}
