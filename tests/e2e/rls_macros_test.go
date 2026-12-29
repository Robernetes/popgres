package e2e

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Robernetes/popgres/core"
	"github.com/Robernetes/popgres/tests"
	"github.com/Robernetes/popgres/tools/types"
)

// TestRLSTimeMacros checks that the time macros of the rules are evaluated on
// each query and not when the policies are compiled: a record must expire
// without any collection change.
func TestRLSTimeMacros(t *testing.T) {
	app, err := tests.NewTestAppWithConfig(core.BaseAppConfig{
		EncryptionEnv: "pb_test_env",
		RLSStrict:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	parents := core.NewBaseCollection("rls_macro_parents")
	parents.Fields.Add(&core.DateField{Name: "expires"})
	if err := app.Save(parents); err != nil {
		t.Fatal(err)
	}

	// table name -> list and view rule
	rules := map[string]string{
		"rls_macro_inline":   "expires > @now",
		"rls_macro_function": "parent.expires > @now",
		"rls_macro_json":     "data.expires > @now",
		"rls_macro_text":     "text_expires > @now",
	}

	// enough for the setup and the first checks also on a slow server
	const ttl = 6 * time.Second
	expires := types.NowDateTime().Add(ttl)
	future := types.NowDateTime().Add(time.Hour)

	for name, rule := range rules {
		collection := core.NewBaseCollection(name)
		collection.Fields.Add(
			&core.TextField{Name: "title"},
			&core.TextField{Name: "text_expires"},
			&core.DateField{Name: "expires"},
			&core.JSONField{Name: "data"},
			&core.RelationField{Name: "parent", CollectionId: parents.Id, MaxSelect: 1},
		)
		collection.ListRule = types.Pointer(rule)
		collection.ViewRule = types.Pointer(rule)
		if err := app.Save(collection); err != nil {
			t.Fatal(err)
		}

		for title, date := range map[string]types.DateTime{"short": expires, "long": future} {
			parent := core.NewRecord(parents)
			parent.Set("expires", date)
			if err := app.Save(parent); err != nil {
				t.Fatal(err)
			}

			record := core.NewRecord(collection)
			record.Set("title", title)
			record.Set("text_expires", date.String())
			record.Set("expires", date)
			record.Set("data", map[string]any{"expires": date.String()})
			record.Set("parent", parent.Id)
			if err := app.Save(record); err != nil {
				t.Fatal(err)
			}
		}
	}

	client := newAPIClient(t, app)

	check := func(stage string, expected []string) {
		t.Helper()

		for name := range rules {
			// direct SQL client
			err := tests.RunWithRLSRole(app, core.RLSAnonRole, "", func(txApp core.App) error {
				var titles []string
				if err := txApp.DB().Select("title").From(name).OrderBy("title").Column(&titles); err != nil {
					return err
				}
				if !slices.Equal(titles, expected) {
					t.Errorf("[%s %s] Expected the visible records %v, got %v", stage, name, expected, titles)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("[%s %s] %v", stage, name, err)
			}

			// API in strict mode
			list := client.mustDo(200, http.MethodGet, "/api/collections/"+name+"/records", nil)
			if total := fmt.Sprint(list["totalItems"]); total != fmt.Sprint(len(expected)) {
				t.Errorf("[%s %s] Expected %d API records, got %s", stage, name, len(expected), total)
			}
		}
	}

	check("before", []string{"long", "short"})
	if time.Now().After(expires.Time()) {
		t.Fatalf("The checks took more than %v", ttl)
	}

	time.Sleep(time.Until(expires.Time()) + 100*time.Millisecond)

	check("after", []string{"long"})
}
