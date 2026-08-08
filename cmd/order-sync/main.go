package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/infrai-examples/ecommerce-job-failure-alerts/infrai"
	"github.com/infrai-examples/ecommerce-job-failure-alerts/scheduledjob"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: order-sync command [args...]")
		os.Exit(2)
	}

	client, err := infrai.NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	runner := scheduledjob.NewRunner(client)
	err = runner.Run(ctx, "order-sync", func(ctx context.Context) error {
		command := exec.CommandContext(ctx, os.Args[1], os.Args[2:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				return fmt.Errorf("%s exited with status %d", strings.Join(os.Args[1:], " "), exitErr.ExitCode())
			}
			return fmt.Errorf("run %s: %w", os.Args[1], err)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
