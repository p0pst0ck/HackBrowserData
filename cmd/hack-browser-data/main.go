package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/moond4rk/hackbrowserdata/internal/log"
	"github.com/spf13/cobra"
)

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "hack-browser-data",
		Short: "Decrypt and export browser passwords",
		Long: `hack-browser-data decrypts and exports passwords from Chromium-based
browsers, Firefox, and Safari on Windows, macOS, and Linux.

GitHub: https://github.com/moonD4rk/HackBrowserData`,
		Args: cobra.NoArgs,
	}

	root.CompletionOptions.HiddenDefaultCmd = true
	root.DisableFlagsInUseLine = true

	root.RunE = func(command *cobra.Command, args []string) error {
		return runDefaultDump(command.Context(), command.ErrOrStderr())
	}

	for _, command := range root.Commands() {
		silenceWhenStopped(command)
	}
	silenceWhenStopped(root)
	return root
}

// silenceWhenStopped keeps a stopped run's error and usage off the screen; main then ends the process by the signal.
func silenceWhenStopped(command *cobra.Command) {
	run := command.RunE
	if run == nil {
		return
	}
	command.RunE = func(invoked *cobra.Command, args []string) error {
		err := run(invoked, args)
		if err != nil && invoked.Context().Err() != nil {
			invoked.SilenceErrors, invoked.SilenceUsage = true, true
		}
		return err
	}
}

// stopSignals end the process by default; each first cancels the run, so its temporary copies are removed.
var stopSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}

type stopError struct{ received os.Signal }

func (e stopError) Error() string { return "stopped by " + e.received.String() }

func main() {
	configureDoubleClickMode()
	ctx, cancel := context.WithCancelCause(context.Background())
	signals := make(chan os.Signal, 1)
	for _, received := range stopSignals {
		if !signal.Ignored(received) { // nohup and background jobs keep ignoring what they ignore today
			signal.Notify(signals, received)
		}
	}
	go func() {
		received := <-signals
		signal.Stop(signals) // a second signal ends the process at once
		if received == os.Interrupt {
			log.Warnf("Interrupted; cleaning up (press Ctrl-C again to quit at once)")
		} else {
			log.Warnf("Stopping; cleaning up")
		}
		cancel(stopError{received})
	}()
	err := newRootCommand().ExecuteContext(ctx)
	var stop stopError
	if errors.As(context.Cause(ctx), &stop) {
		exitBy(stop.received)
	}
	if err != nil {
		os.Exit(1)
	}
}
