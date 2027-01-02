package main

import (
	"fmt"
	"os"

	"github.com/matthiasharzer/go-pokestop-map/cmd/show"
	"github.com/matthiasharzer/go-pokestop-map/cmd/version"

	_ "github.com/matthiasharzer/service-kit/logging"
	"github.com/spf13/cobra"
)

var rootCommand = &cobra.Command{
	Use: "go-pokestop-map",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCommand.AddCommand(version.Command)
	rootCommand.AddCommand(show.Command)
}

func main() {
	err := rootCommand.Execute()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
