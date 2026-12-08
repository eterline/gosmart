package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/rnmz/gosmart/internal/platform"
	"github.com/rnmz/gosmart/internal/repository"
)

func main() {
	jsonOutput := flag.Bool("json", false, "write JSON output")
	flag.Parse()

	repo := repository.New(platform.New())
	paths := flag.Args()
	if len(paths) == 0 {
		var err error
		paths, err = repo.List()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	failed := false
	if *jsonOutput {
		results := make([]any, 0, len(paths))
		for _, path := range paths {
			info, err := repo.Read(path)
			results = append(results, map[string]any{"path": path, "info": info, "error": errorString(err)})
			if err != nil { failed = true }
		}
		if err := json.NewEncoder(os.Stdout).Encode(results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		for _, path := range paths {
			info, err := repo.Read(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				failed = true
				if info == nil { continue }
			}
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", path, info.Protocol, info.Model, info.Serial, info.Health)
		}
	}
	if failed { os.Exit(1) }
}

func errorString(err error) string {
	if err == nil { return "" }
	return err.Error()
}
