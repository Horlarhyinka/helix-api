package cli

import (
	"helix-api/internal/api"
	"helix-api/internal/config"

	"github.com/spf13/cobra"
)

var apiCmd = cobra.Command{
	Aliases: []string{"api"},
	Use:     "Run helix-api http server",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := config.LoadConfig()
		api.StartServer(cfg)
	},
}
