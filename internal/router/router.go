package router

import (
	"net/http"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
)

func Router(auth *handlers.AuthHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST  /api/auth/register", auth.Register)
	mux.HandleFunc("POST  /api/auth/login", auth.Login)

	return mux
}
