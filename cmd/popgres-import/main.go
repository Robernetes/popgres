// Command popgres-import imports a PocketBase pb_data directory
// (data.db, auxiliary.db and the local storage files) into a popgres database.
//
// It is a separate binary so that the main popgres binary doesn't link any SQLite driver.
//
// Usage:
//
//	DATABASE_URL=postgres://... popgres-import [flags] <pb_data dir>
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Robernetes/popgres/cmd/popgres-import/internal/importer"
	"github.com/Robernetes/popgres/core"

	_ "github.com/Robernetes/popgres/migrations"
)

// The exit codes of the command.
const (
	exitSuccess       = 0
	exitError         = 1
	exitUsage         = 2
	exitManualChanges = 3 // imported, but something in the report needs manual changes
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command and returns its exit code.
//
// note: os.Exit and log.Fatal must not be used here because they skip the deferred cleanup.
func run(args []string, stdout io.Writer, stderr io.Writer) int {
	var (
		databaseURL   string
		dataDir       string
		encryptionEnv string
		skipLogs      bool
		force         bool
		debug         bool
	)

	flags := flag.NewFlagSet("popgres-import", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&databaseURL, "db", "", "the target popgres database connection string (default "+core.DatabaseURLEnv+")")
	flags.StringVar(&dataDir, "dir", "", "the target popgres_data directory where the storage files will be copied (the files are not copied if empty)")
	flags.StringVar(&encryptionEnv, "encryptionEnv", "", "the env variable with the encryption key of the PocketBase settings (if they were encrypted)")
	flags.BoolVar(&skipLogs, "skipLogs", false, "skip the import of the request logs")
	flags.BoolVar(&force, "force", false, "import into a database that already has collections (the imported collections and records are replaced, so the import can be repeated)")
	flags.BoolVar(&debug, "debug", false, "print the executed SQL statements")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "Usage: popgres-import [flags] <pb_data dir>\n\n")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitSuccess
		}
		return exitUsage
	}

	if flags.NArg() != 1 {
		flags.Usage()
		return exitUsage
	}
	pbDataDir := flags.Arg(0)

	if databaseURL == "" {
		databaseURL = os.Getenv(core.DatabaseURLEnv)
	}

	fail := func(err error) int {
		fmt.Fprintln(stderr, "Error:", err)
		return exitError
	}

	if databaseURL == "" {
		return fail(errors.New("missing target database: set the DATABASE_URL env variable or the -db flag"))
	}

	tempDir, err := os.MkdirTemp("", "popgres_import_")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(tempDir)

	appDataDir := dataDir
	if appDataDir == "" {
		appDataDir = tempDir
	}

	app := core.NewBaseApp(core.BaseAppConfig{
		DataDir:       appDataDir,
		DatabaseURL:   databaseURL,
		EncryptionEnv: encryptionEnv,
		IsDev:         debug,
	})
	defer app.ClearBootstrap()
	if err := app.Bootstrap(); err != nil {
		return fail(err)
	}

	report, err := importer.Import(app, pbDataDir, importer.Options{
		SkipLogs: skipLogs,
		Force:    force,
	})
	if err != nil {
		return fail(err)
	}

	var copyErr error
	if dataDir != "" {
		copyErr = importer.CopyStorage(pbDataDir, dataDir)

		if copyErr == nil && report.Storage != "" && !app.Settings().S3.Enabled {
			report.Storage = "local storage, copied to " + dataDir
		}
	}

	fmt.Fprint(stdout, report.String())

	if copyErr != nil {
		return fail(fmt.Errorf("the database was imported but the storage files were not copied (fix the error and repeat the import with -force): %w", copyErr))
	}

	if report.HasManualChanges() {
		return exitManualChanges
	}

	return exitSuccess
}
