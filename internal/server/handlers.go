package server

import (
	"io/fs"
	"net/http"

	api "go-web-app-template/internal/api"
	web "go-web-app-template/web"
)

// newRouter registers all HTTP routes and returns the resulting handler
func newRouter() http.Handler {
	mux := http.NewServeMux()

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		panic(err)
	}

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.FS(staticFS)),
		),
	)
	mux.HandleFunc("/", pageHandler("/", "templates/index.html"))
	mux.HandleFunc("/api/healthz", api.HealthzHandler)
	return mux
}

// pageHandler serves a page based on a URL path and a filepath
func pageHandler(path, file string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		http.ServeFileFS(w, r, web.FS, file)
	}
}
