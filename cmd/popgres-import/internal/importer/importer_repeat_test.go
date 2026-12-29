package importer_test

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Robernetes/popgres/cmd/popgres-import/internal/importer"
	"github.com/Robernetes/popgres/core"
	"github.com/pocketbase/dbx"
)

// readFiles returns the content of all files of the directory by their relative path.
func readFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()

	result := map[string][]byte{}

	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(filepath.Join(dir, path))
		result[path] = raw
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func expectSameFiles(t *testing.T, expected, got map[string][]byte) {
	t.Helper()

	for path, raw := range expected {
		v, ok := got[path]
		if !ok {
			t.Errorf("Missing file %s", path)
		} else if !bytes.Equal(v, raw) {
			t.Errorf("The content of %s is different", path)
		}
	}
	for path := range got {
		if _, ok := expected[path]; !ok {
			t.Errorf("Unexpected file %s", path)
		}
	}
}

// The deleted collections of a repeated import share their files with the
// imported ones: with S3 they are the original PocketBase files.
func TestImportForceKeepsFiles(t *testing.T) {
	var requests atomic.Int32
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer s3.Close()

	pbData := copyPBData(t)

	for _, name := range []string{"local", "s3"} {
		t.Run(name, func(t *testing.T) {
			app := newEmptyApp(t)

			if _, err := importer.Import(app, pbData, importer.Options{SkipLogs: true}); err != nil {
				t.Fatal(err)
			}

			collection, err := app.FindCollectionByNameOrId("demo1")
			if err != nil {
				t.Fatal(err)
			}

			file := filepath.Join(app.DataDir(), core.LocalStorageDirName, collection.Id, "record", "test.txt")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("test"), 0o644); err != nil {
				t.Fatal(err)
			}

			if name == "s3" {
				app.Settings().S3 = core.S3Config{
					Enabled:        true,
					Endpoint:       s3.URL,
					Bucket:         "test",
					Region:         "test",
					AccessKey:      "test",
					Secret:         "test",
					ForcePathStyle: true,
				}
			}

			if _, err := importer.Import(app, pbData, importer.Options{SkipLogs: true, Force: true}); err != nil {
				t.Fatal(err)
			}

			// the files of the deleted models are removed in the background
			time.Sleep(300 * time.Millisecond)

			if total := requests.Load(); total != 0 {
				t.Errorf("Expected no S3 requests, got %d", total)
			}
			if _, err := os.Stat(file); err != nil {
				t.Errorf("Expected the storage files to be kept, got %v", err)
			}
		})
	}
}

func TestCopyStorageRepeated(t *testing.T) {
	source := t.TempDir()
	target := t.TempDir()

	write := func(dir, name, content string) {
		t.Helper()
		path := filepath.Join(dir, core.LocalStorageDirName, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(source, "c1/r1/a.txt", "a")
	write(source, "c1/r1/b.txt", "a longer content")
	if err := importer.CopyStorage(source, target); err != nil {
		t.Fatal(err)
	}

	write(source, "c1/r1/b.txt", "changed")
	write(source, "c1/r2/new.txt", "new")
	write(target, "c2/r1/other.txt", "other") // not from the source
	if err := importer.CopyStorage(source, target); err != nil {
		t.Fatalf("Expected the repeated copy to succeed, got %v", err)
	}

	expectSameFiles(t, map[string][]byte{
		"c1/r1/a.txt":     []byte("a"),
		"c1/r1/b.txt":     []byte("changed"),
		"c1/r2/new.txt":   []byte("new"),
		"c2/r1/other.txt": []byte("other"),
	}, readFiles(t, filepath.Join(target, core.LocalStorageDirName)))

	// the source as target
	before := readFiles(t, source)
	if err := importer.CopyStorage(source, source); err != nil {
		t.Fatalf("Expected no error for the same directory, got %v", err)
	}
	expectSameFiles(t, before, readFiles(t, source))
}

func TestOpenSQLiteReadOnly(t *testing.T) {
	// the special URI characters must be escaped
	dir := filepath.Join(t.TempDir(), "a b%20c#d é")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "data.db")

	db, err := dbx.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db.DB().SetMaxOpenConns(1)
	defer db.Close()
	if _, err := db.NewQuery("PRAGMA journal_mode=WAL").Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewQuery("CREATE TABLE test (id TEXT); INSERT INTO test VALUES ('a')").Execute(); err != nil {
		t.Fatal(err)
	}

	check := func(t *testing.T, dir string, expectedRows int, allowed ...string) {
		t.Helper()

		before := readFiles(t, dir)

		ro, err := importer.ExportOpenSQLite(filepath.Join(dir, "data.db"))
		if err != nil {
			t.Fatal(err)
		}

		var total int
		if err := ro.NewQuery("SELECT count(*) FROM test").Row(&total); err != nil {
			t.Fatal(err)
		}
		if total != expectedRows {
			t.Errorf("Expected %d rows, got %d", expectedRows, total)
		}
		if _, err := ro.NewQuery("INSERT INTO test VALUES ('b')").Execute(); err == nil {
			t.Error("Expected the write to fail")
		}
		if err := ro.Close(); err != nil {
			t.Fatal(err)
		}

		after := readFiles(t, dir)
		for _, name := range allowed {
			delete(before, name)
			delete(after, name)
		}
		expectSameFiles(t, before, after)
	}

	// copy of the files of a process that was not stopped cleanly
	// (the rows are only in the WAL file)
	unclean := t.TempDir()
	for _, name := range []string{"data.db", "data.db-wal"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(unclean, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("with WAL", func(t *testing.T) {
		check(t, unclean, 1, "data.db-shm")
	})

	// clean stop (the WAL file is removed)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	t.Run("without WAL", func(t *testing.T) {
		check(t, dir, 1)
	})

	t.Run("missing", func(t *testing.T) {
		if _, err := importer.ExportOpenSQLite(filepath.Join(dir, "missing.db")); err == nil {
			t.Error("Expected an error for a missing database")
		}
	})
}
