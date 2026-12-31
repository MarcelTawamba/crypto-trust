package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// spaFileHandler serves static frontend assets for non-API routes with strict
// cache hygiene: HTML/SPA entrypoints are never cached, while content-hashed
// /assets/* bundles are cached immutably.
func spaFileHandler(staticDir string) http.Handler {
	absDir, err := filepath.Abs(staticDir)
	if err != nil {
		return http.NotFoundHandler()
	}
	fileServer := http.FileServer(http.Dir(absDir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqPath := r.URL.Path
		if strings.HasPrefix(reqPath, "/api/") || reqPath == "/health" {
			http.NotFound(w, r)
			return
		}

		clean := filepath.Clean("/" + reqPath)
		target := filepath.Join(absDir, strings.TrimPrefix(clean, "/"))
		if !strings.HasPrefix(target, absDir+string(filepath.Separator)) && target != absDir {
			http.NotFound(w, r)
			return
		}

		if info, statErr := os.Stat(target); statErr == nil && !info.IsDir() {
			if strings.HasPrefix(clean, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if clean == "/" || clean == "/index.html" || strings.HasSuffix(clean, ".html") {
				w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			}
			fileServer.ServeHTTP(w, r)
			return
		}

		indexPath := filepath.Join(absDir, "index.html")
		data, readErr := os.ReadFile(indexPath)
		if readErr != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	})
}
