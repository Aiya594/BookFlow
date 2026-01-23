package router

import (
	"log/slog"
	"net/http"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
)

func Router(auth *handlers.AuthHandler, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/api/auth/register",
		middleware.Method(http.MethodPost)(
			middleware.RequireJSON()(http.HandlerFunc(auth.Register)),
		),
	)

	mux.Handle("/api/auth/login",
		middleware.Method(http.MethodPost)(
			http.HandlerFunc(auth.Login)),
	)

	//mux.HandleFunc("POST  /api/auth/register", auth.Register)
	//mux.HandleFunc("POST  /api/auth/login", auth.Login)
	fs := http.FileServer(http.Dir("./web"))
	mux.Handle("/static/", fs)

	//HTML pages
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./web/index.html")
			return
		}
		http.ServeFile(w, r, "./web"+r.URL.Path)
	})

	return middleware.Logging(logger)(mux)
}
