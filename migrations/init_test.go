package migrations_test

import (
	"testing"

	"github.com/Robernetes/popgres/core"
	_ "github.com/Robernetes/popgres/migrations"
	"github.com/Robernetes/popgres/tests"
)

func TestInitMigrationDown(t *testing.T) {
	db, err := tests.NewTestDatabase()
	if err != nil {
		t.Fatal(err)
	}
	defer tests.DropTestDatabase(db.Name)

	app := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir(), DatabaseURL: db.URL})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	defer app.ClearBootstrap()

	for _, m := range core.SystemMigrations.Items() {
		if m.File != "1640988000_init.go" {
			continue
		}

		if err := app.RunInTransaction(m.Down); err != nil {
			t.Fatal(err)
		}

		for _, table := range []string{
			"users",
			core.CollectionNameSuperusers,
			core.CollectionNameMFAs,
			core.CollectionNameOTPs,
			core.CollectionNameExternalAuths,
			core.CollectionNameAuthOrigins,
			"_params",
			"_collections",
		} {
			if app.HasTable(table) {
				t.Errorf("Expected the table %q to be deleted", table)
			}
		}

		return
	}

	t.Fatal("Missing init migration")
}
