package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDist(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
	}
	write("index.html", "<!doctype html>INDEX")
	write("assets/app-1a2b.js", "console.log(1)")
	write("theme-init.js", "/*theme*/")
	write(".env", "SECRET=1")
	return dir
}

func TestSPAHandler(t *testing.T) {
	h := newSPAHandler(newTestDist(t))

	tests := []struct {
		name, method, path string
		code               int
		body, cache, ctype string
	}{
		{"корень → index", http.MethodGet, "/", 200, "INDEX", cacheNoCache, "text/html"},
		{"страница приложения → index", http.MethodGet, "/people", 200, "INDEX", cacheNoCache, "text/html"},
		{"вложенная страница → index", http.MethodGet, "/chats/1", 200, "INDEX", cacheNoCache, "text/html"},
		{"/index.html → index без редиректа", http.MethodGet, "/index.html", 200, "INDEX", cacheNoCache, "text/html"},
		{"ассет с хешем — навсегда", http.MethodGet, "/assets/app-1a2b.js", 200, "console.log(1)", cacheImmutable, "javascript"},
		{"файл не из assets — no-cache", http.MethodGet, "/theme-init.js", 200, "/*theme*/", cacheNoCache, "javascript"},
		{"нет ассета → 404, не index", http.MethodGet, "/assets/old-9999.js", 404, "", "", ""},
		{"скрытый файл не отдаём", http.MethodGet, "/.env", 404, "", "", ""},
		{"выход из каталога не работает", http.MethodGet, "/../../go.mod", 404, "", "", ""},
		{"HEAD можно", http.MethodHead, "/people", 200, "", cacheNoCache, "text/html"},
		{"POST нельзя", http.MethodPost, "/people", 405, "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			require.Equal(t, tt.code, w.Code)
			if tt.body != "" {
				assert.Contains(t, w.Body.String(), tt.body)
			}
			if tt.code == 404 {
				assert.NotContains(t, w.Body.String(), "INDEX")
				assert.NotContains(t, w.Body.String(), "SECRET")
			}
			assert.Equal(t, tt.cache, w.Header().Get("Cache-Control"))
			if tt.ctype != "" {
				assert.Contains(t, w.Header().Get("Content-Type"), tt.ctype)
			}
		})
	}
}

func TestRootHandler(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("API")) })
	h := newRootHandler(api, newSPAHandler(newTestDist(t)))

	for path, want := range map[string]string{
		"/api":                "API",
		"/api/person":         "API",
		"/api/no-such":        "API", // неизвестный путь API — 404 JSON от шлюза, не страница сайта
		"/":                   "INDEX",
		"/apix":               "INDEX",
		"/calendar":           "INDEX",
		"/assets/app-1a2b.js": "console.log(1)",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		assert.Contains(t, w.Body.String(), want, path)
	}
}

func TestNewSPAHandlerWithoutDist(t *testing.T) {
	t.Chdir(t.TempDir()) // ни ./web-dist, ни ./web/dist
	w := httptest.NewRecorder()
	NewSPAHandler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}
