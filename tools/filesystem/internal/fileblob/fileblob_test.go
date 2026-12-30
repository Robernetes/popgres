package fileblob

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Robernetes/popgres/tools/filesystem/blob"
)

// The walk order of the directories is different from the order of the keys
// (eg. "a-b" is before "a/x", but the "a" dir is before the "a-b" file).
func TestListPagedOrder(t *testing.T) {
	dir := t.TempDir()

	keys := []string{"a-b", "a.txt", "a/b-c", "a/b/c", "a/x", "a0", "b/a", "c"}
	for _, key := range keys {
		path := filepath.Join(dir, filepath.FromSlash(key))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	drv, err := New(dir, &Options{NoTempDir: true})
	if err != nil {
		t.Fatal(err)
	}
	defer drv.Close()

	scenarios := []struct {
		name      string
		prefix    string
		delimiter string
		expected  []string
	}{
		{"all", "", "", keys},
		{"prefix", "a", "", keys[:6]},
		{"dir prefix", "a/", "", []string{"a/b-c", "a/b/c", "a/x"}},
		{"delimiter", "", "/", []string{"a-b", "a.txt", "a/", "a0", "b/", "c"}},
		{"dir prefix and delimiter", "a/", "/", []string{"a/b-c", "a/b/", "a/x"}},
	}

	for _, s := range scenarios {
		for _, size := range []int{1, 2, 3, 100} {
			t.Run(s.name, func(t *testing.T) {
				var result []string
				var token []byte

				for range 20 {
					page, err := drv.ListPaged(context.Background(), &blob.ListOptions{
						Prefix:    s.prefix,
						Delimiter: s.delimiter,
						PageSize:  size,
						PageToken: token,
					})
					if err != nil {
						t.Fatal(err)
					}
					for _, obj := range page.Objects {
						result = append(result, obj.Key)
					}
					token = page.NextPageToken
					if len(token) == 0 {
						break
					}
				}

				if !slices.Equal(result, s.expected) {
					t.Fatalf("[page size %d] Expected\n%v\ngot\n%v", size, s.expected, result)
				}
			})
		}
	}
}
