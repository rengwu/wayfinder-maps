package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListMapsLayouts(t *testing.T) {
	root := t.TempDir()
	put := func(p string) {
		p = filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Join(p, "tickets"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "map.md"), []byte("# M\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("flat/.plan/a")
	put("chartr/.plan/maps/b")
	put("both/.plan/a")
	put("both/.plan/maps/b")
	put("named/.plan/maps") // an effort whose slug happens to be "maps"
	if err := os.MkdirAll(filepath.Join(root, "both/.plan/handoffs"), 0o755); err != nil {
		t.Fatal(err)
	}

	for open, want := range map[string][]string{
		"flat":              {"flat/.plan/a"},
		"chartr":            {"chartr/.plan/maps/b"},
		"chartr/.plan":      {"chartr/.plan/maps/b"},
		"chartr/.plan/maps": {"chartr/.plan/maps/b"},
		"both":              {"both/.plan/a", "both/.plan/maps/b"},
		"named":             {"named/.plan/maps"},
	} {
		var got []string
		for _, m := range listMaps(filepath.Join(root, open)) {
			rel, _ := filepath.Rel(root, m.Path)
			got = append(got, filepath.ToSlash(rel))
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("listMaps(%s) = %v, want %v", open, got, want)
		}
	}
}
