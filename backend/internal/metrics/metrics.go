package metrics

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP request metrics
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status"},
	)

	HTTPRequestCount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	// Business metrics
	ActiveUsers = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_users",
			Help: "Number of active users",
		},
	)

	TotalBookings = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "total_bookings",
			Help: "Total number of bookings created",
		},
	)

	ActiveBookings = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_bookings",
			Help: "Number of active (pending/confirmed) bookings",
		},
	)

	TotalServices = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "total_services",
			Help: "Total number of services",
		},
	)

	TotalSlots = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "total_slots",
			Help: "Total number of slots",
		},
	)

	// Database metrics
	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Duration of database queries in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation", "table"},
	)

	DatabaseErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_errors_total",
			Help: "Total number of database errors",
		},
		[]string{"operation", "table"},
	)
)

// InitGauges initializes gauge metrics with current database values
func InitGauges(ctx context.Context, db *sql.DB, logger *slog.Logger) {
	// Count active users
	var userCount int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email_verified = true").Scan(&userCount)
	if err != nil {
		logger.Error("failed to count users for metrics", "error", err)
	} else {
		ActiveUsers.Set(float64(userCount))
	}

	// Count active bookings (pending and confirmed)
	var bookingCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bookings WHERE status IN ('pending', 'confirmed')").Scan(&bookingCount)
	if err != nil {
		logger.Error("failed to count active bookings for metrics", "error", err)
	} else {
		ActiveBookings.Set(float64(bookingCount))
	}

	// Count total services
	var serviceCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM services").Scan(&serviceCount)
	if err != nil {
		logger.Error("failed to count services for metrics", "error", err)
	} else {
		TotalServices.Set(float64(serviceCount))
	}

	// Count total slots
	var slotCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM slots").Scan(&slotCount)
	if err != nil {
		logger.Error("failed to count slots for metrics", "error", err)
	} else {
		TotalSlots.Set(float64(slotCount))
	}

	logger.Info("initialized metrics gauges", "users", userCount, "bookings", bookingCount, "services", serviceCount, "slots", slotCount)
}
