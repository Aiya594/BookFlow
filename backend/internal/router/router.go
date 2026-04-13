package router

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/handlers"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Router(auth *handlers.AuthHandler, users *handlers.UserHandler, services *handlers.ServiceHandler, slots *handlers.SlotHandler, bookings *handlers.BookingHandler, jwtSecret string, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// Metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	//public APIs for authorization
	//register
	mux.Handle("/api/v1/auth/register",
		middleware.Method(http.MethodPost)(
			middleware.RequireJSON()(http.HandlerFunc(auth.Register)),
		),
	)
	//login
	mux.Handle("/api/v1/auth/login",
		middleware.Method(http.MethodPost)(
			middleware.RequireJSON()(http.HandlerFunc(auth.Login))),
	)

	// TODO: Email verification disabled - uncomment routes to re-enable
	// email verification
	// mux.Handle("/api/v1/auth/verify",
	// 	middleware.Method(http.MethodPost)(
	// 		middleware.RequireJSON()(http.HandlerFunc(auth.VerifyEmail)),
	// 	),
	// )
	// mux.Handle("/api/v1/auth/resend-verification",
	// 	middleware.Method(http.MethodPost)(
	// 		middleware.RequireJSON()(http.HandlerFunc(auth.ResendVerification)),
	// 	),
	// )

	//for private api
	authMW := middleware.AuthJWT(jwtSecret, logger)
	adminOnly := middleware.RequireRole("admin")
	//to get user profile for frontend
	mux.Handle("/api/v1/users/me",
		middleware.Method(http.MethodGet)(
			middleware.Chain(http.HandlerFunc(users.Me), authMW),
		),
	)
	// logout - user must be authenticated
	mux.Handle("/api/v1/auth/logout",
		middleware.Method(http.MethodPost)(
			middleware.Chain(
				http.HandlerFunc(auth.Logout),
				authMW,
			),
		),
	)

	// ADMIN
	mux.HandleFunc("/api/v1/admin/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h := middleware.Chain(
				http.HandlerFunc(users.AdminList),
				authMW,
				adminOnly,
			)
			h.ServeHTTP(w, r)
			return
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	mux.HandleFunc("/api/v1/admin/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodDelete:
			h := middleware.Chain(
				http.HandlerFunc(users.AdminDelete),
				authMW,
				adminOnly,
			)
			h.ServeHTTP(w, r)
			return
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})

	//SERVICES
	//protected (for provider only)
	providerOnly := middleware.RequireRole("provider")
	mux.HandleFunc("/api/v1/services", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		//GET
		case http.MethodGet:
			// PUBLIC	GET /api/v1/services  - for clients to get all services
			services.List(w, r)
			return

		case http.MethodPost:
			// PROVIDER ONLY  	POST /api/v1/services  - only providers can create new services
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(services.Create)),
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

	mux.HandleFunc("/api/v1/services/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			//	GET /api/v1/services/{id} - users can see service details
			services.Get(w, r)
			return

		case http.MethodPatch:
			//	PATCH /api/v1/services/{id} - only service providers can partly update service info
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(services.Update)),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return

		case http.MethodDelete:
			// 	DELETE /api/v1/services/{id} - only servicce owner can delete service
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

	//SLOTS (and services)
	mux.HandleFunc("/api/v1/services/{serviceId}/slots", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			// PUBLIC: only available=true  GET /api/v1/services/{serviceId}/slots - users may get list of all available slots for concrette service
			slots.ListPublic(w, r)
			return
		case http.MethodPost:
			// PROVIDER ONLY (owner)  POST /api/v1/services/{serviceId}/slots - only providers can create new slots for their service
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
		//case http.MethodPatch:
		//	//PATCH /api/v1/services/{serviceId}/slots/{slotId} - only providers can oartially update slot details of their service
		//	h := middleware.Chain(
		//		middleware.RequireJSON()(http.HandlerFunc(slots.Update)),
		//		authMW,
		//		providerOnly,
		//	)
		//	h.ServeHTTP(w, r)
		//	return
		case http.MethodDelete:
			//DELETE /api/v1/services/{serviceId}/slots/{slotId} - onlyy providers can delete slots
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

	//BOOKING

	clientOnly := middleware.RequireRole("client")

	// CLIENT ONLY
	// POST /api/v1/bookings -
	mux.Handle("/api/v1/bookings",
		middleware.Method(http.MethodPost)(
			middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(bookings.Create)),
				authMW,
				clientOnly,
			),
		),
	)

	// CLIENT ONLY
	// GET /api/v1/bookings/me
	mux.Handle("/api/v1/bookings/me",
		middleware.Method(http.MethodGet)(
			middleware.Chain(
				http.HandlerFunc(bookings.GetMy),
				authMW,
				clientOnly,
			),
		),
	)
	// POST /api/v1/bookings/{id}/confirm
	mux.Handle("/api/v1/bookings/{id}/confirm",
		middleware.Method(http.MethodPost)(
			middleware.Chain(
				http.HandlerFunc(bookings.Confirm),
				authMW,
				clientOnly,
			),
		),
	)

	// PROVIDER ONLY
	mux.HandleFunc("/api/v1/provider/bookings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h := middleware.Chain(
				http.HandlerFunc(bookings.GetForProvider),
				authMW,
				providerOnly,
			)
			h.ServeHTTP(w, r)
			return
		case http.MethodPost:
			//POST /api/v1/provider/bookings - provider creates a booking for a client by email
			h := middleware.Chain(
				middleware.RequireJSON()(http.HandlerFunc(bookings.CreateForClient)),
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

	// PROVIDER ONLY
	// PUT /api/v1/bookings/{id}/status
	//mux.Handle("/api/v1/bookings/{id}/status",
	//	middleware.Method(http.MethodPut)(
	//		middleware.Chain(
	//			middleware.RequireJSON()(http.HandlerFunc(bookings.UpdateStatus)),
	//			authMW,
	//			providerOnly,
	//		),
	//	),
	//)

	//for frontend
	jsFS := http.StripPrefix("/js/", http.FileServer(http.Dir("./web/js")))
	staticFS := http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static")))

	mux.Handle("/js/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// заставляем браузер всегда revalidate без Ctrl+F5
		w.Header().Set("Cache-Control", "no-cache")
		jsFS.ServeHTTP(w, r)
	}))

	mux.Handle("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		staticFS.ServeHTTP(w, r)
	}))

	//HTML pages
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if strings.HasPrefix(path, "/api/") ||
			strings.HasPrefix(path, "/static/") ||
			strings.HasPrefix(path, "/js/") {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Cache-Control", "no-cache")

		if path == "/" {
			http.ServeFile(w, r, "./web/index.html")
			return
		}

		http.ServeFile(w, r, "./web"+path)
	})

	return middleware.Logging(logger)(middleware.MetricsMiddleware(mux))
}
