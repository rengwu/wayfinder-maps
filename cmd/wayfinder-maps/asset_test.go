package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssets(t *testing.T) {
	root := t.TempDir()
	put := func(p, s string) {
		p = filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(".plan/m/map.md", "# M\n\n## Destination\nx\n")
	put(".plan/m/tickets/01-a.md", "---\ntype: task\nassets: [spec.md, ../assets/r/b.md, .plan/m/assets/p.html, gone.md, ../map.md, r/]\n---\n# A\n\n## Question\nq\n")
	put(".plan/m/assets/spec.md", "# Spec\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n<script>x</script>\n")
	put(".plan/m/assets/r/b.md", "b")
	put(".plan/m/assets/p.html", "<p>proto</p>")
	put("nomap/assets/x.md", "secret")
	put("secret.md", "secret")
	if err := os.Symlink(filepath.Join(root, "secret.md"), filepath.Join(root, ".plan/m/assets/link.md")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	h := newServer("") // no start path: assets must work for a folder picked later
	get := func(u string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", u, nil))
		return w
	}

	effort := filepath.Join(root, ".plan", "m")
	base := assetBase(effort)
	var g graphDoc
	if err := json.Unmarshal(get("/api/graph?effort="+url.QueryEscape(effort)).Body.Bytes(), &g); err != nil {
		t.Fatal(err)
	}
	want := []assetDoc{
		{"spec.md", base + "spec.md"},
		{"r/b.md", base + "r/b.md"},
		{"p.html", base + "p.html"},
		{"gone.md", ""},
		{"../map.md", ""},
		{"r/b.md", base + "r/b.md"},
	}
	if len(g.Nodes) != 1 || len(g.Nodes[0].Assets) != len(want) {
		t.Fatalf("nodes = %+v", g.Nodes)
	}
	for i, a := range g.Nodes[0].Assets {
		if a != want[i] {
			t.Errorf("asset %d = %+v, want %+v", i, a, want[i])
		}
	}

	if w := get(base + "spec.md"); w.Code != 200 || !strings.Contains(w.Body.String(), "<table>") || strings.Contains(w.Body.String(), "<script>") {
		t.Errorf("markdown: %d %s", w.Code, w.Body)
	}
	if w := get(base + "p.html"); w.Code != 200 || w.Body.String() != "<p>proto</p>" || !strings.HasPrefix(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("html: %d %v %s", w.Code, w.Header(), w.Body)
	}
	for _, u := range []string{
		base + "link.md", base + "%2e%2e/map.md", base + "..%2f..%2f..%2fsecret.md", base + "secret.md", base + "r", base,
		assetBase(filepath.Join(root, "nomap")) + "x.md", "/asset/not-base64!/spec.md",
	} {
		if w := get(u); w.Code == 200 || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s served: %d %s", u, w.Code, w.Body)
		}
	}
}
