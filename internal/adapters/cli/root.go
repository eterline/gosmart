package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/rnmz/gosmart/internal/repository"
)

var (
	Version = "dev"
	Commit  = "none"
)

func NewRootCommand(repo repository.Smart) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "gosmart",
		Short:        "S.M.A.R.T. information utility",
		SilenceUsage: true,
		Version:      fmt.Sprintf("%s (%s)", Version, Commit),
	}

	nvmeHandler := NewHandlersNVMe(repo)
	ataHandler := NewHandlersATA(repo)

	rootCmd.AddCommand(
		nvmeHandler.Command(),
		ataHandler.Command(),
	)

	return rootCmd
}
