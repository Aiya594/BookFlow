package router

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
)

func Router(auth *handlers.AuthHandler, users *handlers.UserHandler, services *handlers.ServiceHandler, slots *handlers.SlotHandler, jwtSecret string, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	//public api s
	mux.Handle("/api/v1/auth/register",
		middleware.Method(http.MethodPost)(
			middleware.RequireJSON()(http.HandlerFunc(auth.Register)),
		),
	)

	mux.Handle("/api/v1/auth/login",
		middleware.Method(http.MethodPost)(
			middleware.RequireJSON()(http.HandlerFunc(auth.Login))),
	)

	//for private api
	authMW := middleware.AuthJWT(jwtSecret, logger)

	mux.Handle("/api/v1/users/me",
		middleware.Method(http.MethodGet)(
			middleware.Chain(http.HandlerFunc(users.Me), authMW),
		),
	)

	//protected (provider)
	providerOnly := middleware.RequireRole("provider")
	mux.HandleFunc("/api/v1/services", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case http.MethodGet:
			// PUBLIC
			services.List(w, r)
			return

		case http.MethodPost:
			// PROVIDER ONLY
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(services.Create)),
				authMW,
				middleware.RequireRole("provider"),
			)
			h.ServeHTTP(w, r)
			return

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.HandleFunc("/api/v1/services/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			services.Get(w, r)
			return

		case http.MethodPatch:
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(services.Update)),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return

		case http.MethodDelete:
			h := middleware.Chain(
				http.HandlerFunc(services.Delete),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.HandleFunc("/api/v1/services/{serviceId}/slots", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			// PUBLIC: only available=true
			slots.ListPublic(w, r)
			return
		case http.MethodPost:
			// PROVIDER ONLY (owner)
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(slots.Create)),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.HandleFunc("/api/v1/services/{serviceId}/slots/{slotId}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(slots.Update)),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return
		case http.MethodDelete:
			h := middleware.Chain(
				http.HandlerFunc(slots.Delete),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.Handle("/static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))),
	)

	mux.Handle("/js/",
		http.StripPrefix("/js/", http.FileServer(http.Dir("./web/js"))),
	)

	//HTML pages
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if strings.HasPrefix(path, "/api/") ||
			strings.HasPrefix(path, "/static/") ||
			strings.HasPrefix(path, "/js/") {
			http.NotFound(w, r)
			return
		}

		if path == "/" {
			http.ServeFile(w, r, "./web/index.html")
			return
		}

		http.ServeFile(w, r, "./web"+path)
	})

	return middleware.Logging(logger)(mux)
}
