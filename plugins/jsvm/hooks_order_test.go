package jsvm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Robernetes/popgres/plugins/jsvm"
	"github.com/Robernetes/popgres/tests"
)

func TestHooksFilesOrder(t *testing.T) {
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	hooksDir := t.TempDir()
	expected := ""
	for i := range 20 {
		name := fmt.Sprintf("%02d.pb.js", i)
		expected += name + ";"
		content := fmt.Sprintf(`$app.store().set("order", ($app.store().get("order") || "") + "%s;")`, name)
		if err := os.WriteFile(filepath.Join(hooksDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	err = jsvm.Register(app, jsvm.Config{
		HooksDir:      hooksDir,
		MigrationsDir: t.TempDir(),
		TypesDir:      t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}

	if order := app.Store().Get("order"); order != expected {
		t.Fatalf("Expected the hooks to be loaded in the order\n%s\ngot\n%v", expected, order)
	}
}
