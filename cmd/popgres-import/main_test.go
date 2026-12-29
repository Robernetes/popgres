package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Robernetes/popgres/core"
	"github.com/Robernetes/popgres/tests"
	"github.com/pocketbase/dbx"
	_ "modernc.org/sqlite"
)

func TestRun(t *testing.T) {
	testDB, err := tests.NewTestDatabase()
	if err != nil {
		t.Fatal(err)
	}
	defer tests.DropTestDatabase(testDB.Name)

	// the temp directory of the command
	temp := t.TempDir()
	for _, env := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(env, temp)
	}
	t.Setenv(core.DatabaseURLEnv, testDB.URL)

	// a copy of the test data with an index that needs manual changes
	source := filepath.Join("..", "..", "tests", "data")
	pbData := t.TempDir()
	for _, name := range []string{"data.db", "auxiliary.db"} {
		raw, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pbData, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src, err := dbx.Open("sqlite", filepath.Join(pbData, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = src.NewQuery(`UPDATE _collections SET indexes = json_insert(indexes, '$[#]', 'CREATE INDEX idx_test ON demo2 (json_extract(title, ''$.a''))') WHERE name = 'demo2'`).Execute()
	src.Close()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(pbData, core.LocalStorageDirName), os.DirFS(filepath.Join(source, core.LocalStorageDirName))); err != nil {
		t.Fatal(err)
	}

	dataDir := t.TempDir()

	// a file that can't be replaced
	invalidDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(invalidDir, core.LocalStorageDirName), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	scenarios := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"help", []string{"-h"}, exitSuccess, "", "Usage:"},
		{"no args", nil, exitUsage, "", "Usage:"},
		{"invalid flag", []string{"-missing", pbData}, exitUsage, "", "-missing"},
		{"missing source", []string{t.TempDir()}, exitError, "", "missing SQLite database"},
		{"import", []string{"-dir", dataDir, pbData}, exitManualChanges, "copied to " + dataDir, ""},
		{"repeated without force", []string{"-dir", dataDir, pbData}, exitError, "", "force"},
		{"repeated", []string{"-force", "-dir", dataDir, pbData}, exitManualChanges, "copied to " + dataDir, ""},
		{"failed copy", []string{"-force", "-dir", invalidDir, pbData}, exitError, "collections:", "the database was imported"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if code := run(s.args, &stdout, &stderr); code != s.code {
				t.Fatalf("Expected exit code %d, got %d\n%s%s", s.code, code, stdout.String(), stderr.String())
			}
			if !strings.Contains(stdout.String(), s.stdout) {
				t.Errorf("Expected stdout to contain %q, got\n%s", s.stdout, stdout.String())
			}
			if !strings.Contains(stderr.String(), s.stderr) {
				t.Errorf("Expected stderr to contain %q, got\n%s", s.stderr, stderr.String())
			}
			// the usage must not show the credentials of the env variable
			if strings.Contains(stderr.String(), testDB.URL) {
				t.Error("Expected the database URL not to be printed")
			}

			entries, err := filepath.Glob(filepath.Join(temp, "popgres_import_*"))
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) > 0 {
				t.Errorf("Expected the temp directories to be removed, got %v", entries)
			}
		})
	}

	// all files are copied after the repeated import
	total := 0
	err = filepath.WalkDir(filepath.Join(pbData, core.LocalStorageDirName), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		total++
		rel, err := filepath.Rel(pbData, path)
		if err != nil {
			return err
		}
		expected, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if got, err := os.ReadFile(filepath.Join(dataDir, rel)); err != nil || !bytes.Equal(got, expected) {
			t.Errorf("Expected a copy of %s (%v)", rel, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if total == 0 {
		t.Fatal("Expected test files")
	}
}
