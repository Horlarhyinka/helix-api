package cli

import (
	"context"
	"helix-api/internal/config"
	"helix-api/internal/db"

	"github.com/spf13/cobra"
)

var (
	forceFlag bool
	steps     int
)

var migrateCmd = cobra.Command{
	Aliases: []string{"migrate"},
	Use:     "Run DB Migration",
	Example: "migrate up",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			panic("migrate command is missing")
		}
		if len(args) > 1 {
			panic("too many arguments")
		}
		action := args[0]
		cfg := config.LoadConfig()
		if err := db.RunMigration(context.Background(), cfg.DB, action, &steps, forceFlag); err != nil {
			panic(err)
		}
	},
}

func init() {
	migrateCmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "force migration - clears dirty state")
	migrateCmd.Flags().IntVarP(&steps, "steps", "s", 1, "provides migration step")
}
