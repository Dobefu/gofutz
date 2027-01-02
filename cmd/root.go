package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dobefu/gofutz/internal/server"
	"github.com/Dobefu/gofutz/internal/websocket"
	"github.com/spf13/cobra"
)

var (
	port            int
	excludePatterns []string
	cliTestFlags    []string
	verbose         bool
)

var rootCmd = &cobra.Command{ //nolint:exhaustruct_v5
	Use:   "gofutz",
	Short: "Run tests incrementally and interactively",
	Run:   runRootCmd,
}

// Execute executes the root command.
func Execute() {
	err := rootCmd.Execute()

	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().IntVarP(
		&port,
		"port",
		"p",
		7357,
		"The port to run the test server on",
	)

	rootCmd.PersistentFlags().StringArrayVar(
		&excludePatterns,
		"exclude",
		[]string{},
		"A directory or file pattern to exclude, e.g. vendor/ or *.gen.go. Can be repeated",
	)

	rootCmd.PersistentFlags().StringArrayVar(
		&cliTestFlags,
		"test-flag",
		[]string{},
		"An extra flag for go test, e.g. -race. Can be repeated",
	)

	rootCmd.PersistentFlags().BoolVarP(
		&verbose,
		"verbose",
		"v",
		false,
		"Log excluded paths",
	)
}

func runRootCmd(_ *cobra.Command, _ []string) {
	s, err := loadSettings()

	if err != nil {
		slog.Error(fmt.Sprintf("Could not load the configuration: %s", err.Error()))
		os.Exit(1)
	}

	websocket.SetExcluder(s.excluder)
	websocket.SetCoverageSources(s.sources)
	websocket.SetGoTestFlags(s.testFlags)
	websocket.SetCoverageThreshold(s.threshold)

	srv := server.NewServer("127.0.0.1", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- srv.Start()
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			slog.Error(fmt.Sprintf("Could not start server: %s", err.Error()))
			os.Exit(1)
		}
	case sig := <-sigChan:
		slog.Info(fmt.Sprintf("Received shutdown signal: %s", sig.String()))

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		websocket.CloseAll()
		err := srv.Shutdown(ctx)

		if err != nil {
			slog.Error(fmt.Sprintf("Server shutdown error: %s", err.Error()))
			defer os.Exit(1)
		}
	}
}
