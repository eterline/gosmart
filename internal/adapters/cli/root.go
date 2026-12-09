package cli

import (
	"github.com/spf13/cobra"

	"github.com/rnmz/gosmart/internal/repository"
)

func NewRootCommand(repo repository.Smart) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "gosmart",
		Short:        "S.M.A.R.T. information utility",
		SilenceUsage: true,
	}

	nvmeHandler := NewHandlersNVMe(repo)
	ataHandler := NewHandlersATA(repo)

	rootCmd.AddCommand(
		nvmeHandler.Command(),
		ataHandler.Command(),
	)

	return rootCmd
}
