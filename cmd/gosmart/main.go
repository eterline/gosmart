package main

import (
	"fmt"
	"os"

	"github.com/rnmz/gosmart/internal/model"
	"github.com/rnmz/gosmart/internal/platform"
)

func main() {
	backend := platform.New()
	paths, err := backend.List()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, path := range paths {
		protocol, err := backend.Probe(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			continue
		}

		switch protocol {
		case model.ProtocolATA:
			dev, err := backend.OpenATA(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				continue
			}
			_ = dev.Close()
		case model.ProtocolNVMe:
			dev, err := backend.OpenNVMe(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				continue
			}
			_ = dev.Close()
		}
		fmt.Printf("%s\t%s\n", path, protocol)
	}
}
