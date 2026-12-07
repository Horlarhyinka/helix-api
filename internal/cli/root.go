package cli

import "github.com/spf13/cobra"

var RootCmd = cobra.Command{}

func init() {
	RootCmd.AddCommand(&apiCmd)
	RootCmd.AddCommand(&migrateCmd)
}
