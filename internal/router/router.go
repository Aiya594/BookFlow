package router

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
)

func Router(auth *handlers.AuthHandler, users *handlers.UserHandler, jwtSecret string, logger *slog.Logger) http.Handler {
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

	authMW := middleware.AuthJWT(jwtSecret, logger)

	mux.Handle("/api/v1/users/me",
		middleware.Method(http.MethodGet)(
			middleware.Chain(http.HandlerFunc(users.Me), authMW),
		),
	)

	//mux.HandleFunc("POST  /api/auth/register", auth.Register)
	//mux.HandleFunc("POST  /api/auth/login", auth.Login)
	mux.Handle("/static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))),
	)

	// /js/... -> ./web/js/...
	mux.Handle("/js/",
		http.StripPrefix("/js/", http.FileServer(http.Dir("./web/js"))),
	)

	//HTML pages
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Не отдаём HTML на путях, где должны быть API/ассеты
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

		// Прямой доступ к страницам: /login.html -> ./web/login.html
		http.ServeFile(w, r, "./web"+path)
	})

	return middleware.Logging(logger)(mux)
}
