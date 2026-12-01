package main

import (
	"context"
	"io"

	"github.com/moond4rk/hackbrowserdata/internal/app"
	"github.com/moond4rk/hackbrowserdata/internal/log"
)

func runDefaultDump(ctx context.Context, stderr io.Writer) error {
	options, err := app.ValidateDump(app.DumpFlags{
		Browser:    "all",
		Categories: "password",
		Output: app.OutputFlags{
			Format:          "json",
			Dir:             "results",
			MaxStorageValue: app.DefaultMaxStorageValue,
		},
	})
	if err != nil {
		return err
	}
	options.KeychainPassword = func(context.Context) (string, error) { return "", nil }
	discovery, summary, err := app.Dump(ctx, options)
	if err != nil {
		return err
	}
	if len(discovery.Dirs) == 0 {
		printDirFailures(stderr, discovery.DirFailures)
		log.Warnf("no browsers found")
		return nil
	}
	// A stopped run says nothing of the keychain: the stop itself may be what left it locked.
	if summary.KeychainErr != nil && ctx.Err() == nil {
		log.Warnf("%v; keychain-protected data was exported as metadata only", summary.KeychainErr)
	}
	printExportedFiles(stderr, summary.Exported)
	if ctx.Err() == nil {
		printSummary(stderr, summary)
	}
	return summary.Err
}
