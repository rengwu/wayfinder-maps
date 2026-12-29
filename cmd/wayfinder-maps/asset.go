package main

import (
	"bytes"
	"encoding/base64"
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type assetDoc struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"` // empty when no such file is in assets/
}

var assetMarkdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

// assetBase is the URL prefix an effort's assets are served under. The effort's
// path is one opaque segment, so relative links between assets still resolve.
func assetBase(effort string) string {
	return "/asset/" + base64.RawURLEncoding.EncodeToString([]byte(effort)) + "/"
}

// assetFile resolves an assets: entry to its real path and its path inside the
// effort's assets/ folder. An entry may be relative to assets/, to the ticket
// (../assets/x.md), or to the repo (.plan/<slug>/assets/x.md). A file outside
// assets/, by symlink included, is refused.
func assetFile(effort, name string) (file, rel string, ok bool) {
	root, err := filepath.EvalSymlinks(filepath.Join(effort, "assets"))
	if err != nil {
		return "", "", false
	}
	name = filepath.FromSlash(name)
	candidates := []string{filepath.Join(root, name)}
	for dir := filepath.Clean(effort); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == ".plan" {
			candidates = append(candidates, filepath.Join(filepath.Dir(dir), name))
			break
		}
	}
	for _, c := range candidates {
		file, err := filepath.EvalSymlinks(c)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(root, file)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		if fi, err := os.Stat(file); err == nil && fi.Mode().IsRegular() {
			return file, filepath.ToSlash(rel), true
		}
	}
	return "", "", false
}

// assetDocs turns a ticket's assets: entries into links for the detail panel.
func assetDocs(effort string, names []string) []assetDoc {
	var out []assetDoc
	for _, n := range names {
		n = strings.Trim(n, `"'`)
		if strings.HasSuffix(n, "/") {
			if files := assetsIn(effort, n); len(files) > 0 {
				out = append(out, assetDocs(effort, files)...)
				continue
			}
		}
		d := assetDoc{Name: n}
		if _, rel, ok := assetFile(effort, n); ok {
			d.Name = rel
			d.URL = assetBase(effort) + (&url.URL{Path: rel}).EscapedPath()
		}
		out = append(out, d)
	}
	return out
}

// assetsIn lists the files directly inside a listed folder such as "evidence/".
func assetsIn(effort, dir string) []string {
	entries, err := os.ReadDir(filepath.Join(effort, "assets", filepath.FromSlash(dir)))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() {
			out = append(out, dir+e.Name())
		}
	}
	return out
}

func serveAsset(w http.ResponseWriter, r *http.Request) {
	effort, err := base64.RawURLEncoding.DecodeString(r.PathValue("effort"))
	if err != nil || !isEffort(string(effort)) {
		http.NotFound(w, r)
		return
	}
	file, rel, ok := assetFile(string(effort), r.PathValue("path"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	// A prototype may run its own scripts, but must not reach this server's API.
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-forms allow-modals allow-popups allow-popups-to-escape-sandbox")
	if !strings.EqualFold(filepath.Ext(file), ".md") {
		http.ServeFile(w, r, file)
		return
	}
	src, err := os.ReadFile(file)
	if err != nil {
		http.Error(w, "cannot read asset", http.StatusInternalServerError)
		return
	}
	var body bytes.Buffer
	if err := assetMarkdown.Convert(src, &body); err != nil {
		http.Error(w, "cannot render asset", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>` +
		html.EscapeString(rel) + `</title><link rel="stylesheet" href="/asset.css"></head><body>`))
	w.Write(body.Bytes())
	w.Write([]byte("</body></html>"))
}
