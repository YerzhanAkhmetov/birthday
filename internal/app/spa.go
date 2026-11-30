package app

import (
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Шаг 7: Go сам раздаёт собранный фронт (Vue SPA) на том же порту, что и /api —
// один адрес, cookie и проверка Origin работают без CORS (решение 26).
// По образцу pickup `spa.go`, отличия:
//   - /assets/* (имена с хешем от vite) кэшируются навсегда, index.html и прочее — no-cache:
//     новая версия сайта доходит сразу после выкладки;
//   - нет файла с расширением (опечатка, старый ассет) → 404, а не index.html под видом скрипта;
//   - только GET/HEAD; скрытые файлы (.что-то) не отдаём.

// webDistCandidates — где искать сборку: в docker-образе — ./web-dist, локально из корня репо — web/dist.
var webDistCandidates = []string{"./web-dist", "./web/dist"}

const (
	cacheImmutable = "public, max-age=31536000, immutable"
	cacheNoCache   = "no-cache"
)

// NewSPAHandler — раздача сборки фронта. Сборки нет → 404 на всё, кроме /api (API работает).
func NewSPAHandler() http.Handler {
	dir := resolveFirstExistingDir(webDistCandidates...)
	if dir == "" {
		slog.Warn("spa: сборка фронта не найдена — сайт отдаёт 404, API работает", "candidates", webDistCandidates)
		return http.NotFoundHandler()
	}
	slog.Info("spa: раздаём фронт", "dir", dir)
	return newSPAHandler(dir)
}

func newSPAHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	index := filepath.Join(dir, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// path.Clean от "/" — «..» не выведет за пределы каталога
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if hasHiddenPart(p) {
			http.NotFound(w, r)
			return
		}

		if p != "" && p != "index.html" {
			if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", cacheImmutable)
				} else {
					w.Header().Set("Cache-Control", cacheNoCache)
				}
				files.ServeHTTP(w, r)
				return
			}
			// есть расширение, а файла нет — это не страница приложения
			if path.Ext(p) != "" {
				http.NotFound(w, r)
				return
			}
		}

		// страница приложения (/, /people, /chats …) → index.html, роутинг на стороне Vue
		serveIndex(w, r, index)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, index string) {
	f, err := os.Open(index)
	if err != nil {
		slog.Error("spa: нет index.html", "error", err)
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", cacheNoCache)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", st.ModTime(), f)
}

// hasHiddenPart — есть ли в пути часть, начинающаяся с точки (.env, .git …).
func hasHiddenPart(p string) bool {
	for part := range strings.SplitSeq(p, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

func resolveFirstExistingDir(paths ...string) string {
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

// newRootHandler — /api/* → шлюз (неизвестный путь там же даст JSON 404), остальное → фронт.
func newRootHandler(api, spa http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/api", api)
	mux.Handle("/", spa)
	return mux
}
