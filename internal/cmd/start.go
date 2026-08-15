package cmd

import (
	"errors"
	"fmt"

	"github.com/amiftachulh/pal-manager/internal/config"
	"github.com/amiftachulh/pal-manager/internal/palserver"
	"github.com/amiftachulh/pal-manager/internal/webserver"
	"github.com/amiftachulh/pal-manager/web"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(startCmd)
}

var startCmd = &cobra.Command{
	Use:          "start",
	Short:        "Start the Pal Manager",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			if errors.Is(err, config.ErrNotFound) {
				fmt.Println("Run 'pal-manager init' to create a new configuration file.")
			}
			return err
		}

		palsvr, err := palserver.New(cfg.Server)
		if err != nil {
			return err
		}
		hub := webserver.NewHub()
		palsvr.OnStatus(func(st palserver.ServerStatus) {
			_ = hub.BroadcastStatus("", st)
		})
		palsvr.PollMetrics(cmd.Context())

		websvr := webserver.New(cfg.Web, palsvr, hub, web.DistDirFS)

		return websvr.Start(cmd.Context())
	},
}
