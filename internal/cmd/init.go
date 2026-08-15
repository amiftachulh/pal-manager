package cmd

import (
	"github.com/amiftachulh/pal-manager/internal/config"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:          "init",
	Short:        "Initialize the configuration file for Pal Manager",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return config.Initialize()
	},
}
