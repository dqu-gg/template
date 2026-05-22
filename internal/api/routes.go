package api

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/webservice/web"
)

func NewRouter(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	h := &Handler{pool: pool}

	mux.HandleFunc("GET /api/health", h.Health)
	mux.HandleFunc("GET /api/items", h.ListItems)
	mux.HandleFunc("POST /api/items", h.CreateItem)

	// Serve the React SPA for all non-API routes.
	dist, _ := fs.Sub(web.FS, "dist")
	mux.Handle("/", spaHandler(dist))

	return mux
}

// spaHandler serves files from fsys, falling back to index.html so that
// client-side routes (e.g. /dashboard) are handled by the React router.
func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fsys.Open(path); err != nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
