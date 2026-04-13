package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/metrics"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type BookingRepo interface {
	Create(ctx context.Context, booking *models.Booking) error      //POST /bookings
	GetById(ctx context.Context, id int64) (*models.Booking, error) //Get //bookings/id

	GetAllForClient(ctx context.Context, clientID int64) ([]*models.Booking, error)     //GET /bookings/me
	GetAllForProvider(ctx context.Context, providerID int64) ([]*models.Booking, error) //GET /provider/bookings

	UpdateBooking(ctx context.Context, booking *models.Booking) error //PUT /bookings/id
	UpdateStatus(ctx context.Context, id int64, status models.BookStatus) error

	ProviderOwnsBooking(ctx context.Context, providerID, bookingID int64) (bool, error)
	ProviderOwnsServiceSlot(ctx context.Context, providerID, serviceID, slotID int64) (bool, error)
	HasActiveBookings(ctx context.Context, serviceID int64) (bool, error)

	// Background processing: cancel stale pending bookings and unlock their slots.
	// Returns number of cancelled bookings.
	CancelExpiredPending(ctx context.Context, olderThan time.Duration) (int64, error)
}

type BookingRepoImpl struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewBookingRepoPG(db *sql.DB, logger *slog.Logger) *BookingRepoImpl {
	return &BookingRepoImpl{db: db, logger: logger}
}

func (r *BookingRepoImpl) Create(ctx context.Context, b *models.Booking) error {
	start := time.Now()
	log := r.logger.With(
		"layer", "repo",
		"op", "booking.create",
		"service_id", b.ServiceID,
		"slot_id", b.SlotID,
		"user_id", b.UserID,
	)

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		log.Error("begin tx failed", "err", err)
		metrics.DatabaseQueryDuration.WithLabelValues("insert", "bookings").Observe(time.Since(start).Seconds())
		metrics.DatabaseErrors.WithLabelValues("insert", "bookings").Inc()
		return err
	}
	defer func() { _ = tx.Rollback() }()

	err = tx.QueryRowContext(ctx, `
       INSERT INTO bookings (service_id, slot_id, user_id, status)
       VALUES ($1,$2,$3,$4)
       RETURNING id
    `, b.ServiceID, b.SlotID, b.UserID, string(b.Status)).Scan(&b.ID)
	if err != nil {
		log.Error("insert booking failed", "err", err)
		metrics.DatabaseQueryDuration.WithLabelValues("insert", "bookings").Observe(time.Since(start).Seconds())
		metrics.DatabaseErrors.WithLabelValues("insert", "bookings").Inc()
		return fmt.Errorf("failed creating booking: %w", err)
	}

	res, err := tx.ExecContext(ctx, `
       UPDATE slots
       SET is_available = false
       WHERE id = $1 AND is_available = true
    `, b.SlotID)
	if err != nil {
		log.Error("update slot availability failed", "err", err)
		metrics.DatabaseQueryDuration.WithLabelValues("update", "slots").Observe(time.Since(start).Seconds())
		metrics.DatabaseErrors.WithLabelValues("update", "slots").Inc()
		return err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		log.Warn("slot is already locked/unavailable", "err", ErrSlotLocked)
		return fmt.Errorf("failed to book the slot %d: %w", b.SlotID, ErrSlotLocked)
	}

	if err := tx.Commit(); err != nil {
		log.Error("commit failed", "err", err)
		metrics.DatabaseQueryDuration.WithLabelValues("commit", "bookings").Observe(time.Since(start).Seconds())
		metrics.DatabaseErrors.WithLabelValues("commit", "bookings").Inc()
		return err
	}

	metrics.DatabaseQueryDuration.WithLabelValues("create", "bookings").Observe(time.Since(start).Seconds())
	log.Info("booking created", "booking_id", b.ID)
	return nil
}

func (r *BookingRepoImpl) GetById(ctx context.Context, id int64) (*models.Booking, error) {
	log := r.logger.With("layer", "repo", "op", "booking.get_by_id", "booking_id", id)

	var b models.Booking
	err := r.db.QueryRowContext(ctx, `
       SELECT id, service_id, slot_id, user_id, status
       FROM bookings
       WHERE id = $1
    `, id).Scan(&b.ID, &b.ServiceID, &b.SlotID, &b.UserID, &b.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Debug("booking not found")
			return nil, ErrNotFound
		}
		log.Error("select failed", "err", err)
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepoImpl) GetAllForClient(ctx context.Context, clientID int64) ([]*models.Booking, error) {
	log := r.logger.With("layer", "repo", "op", "booking.get_all_for_client", "client_id", clientID)

	rows, err := r.db.QueryContext(ctx, `
       SELECT id, service_id, slot_id, user_id, status
       FROM bookings
       WHERE user_id = $1
       ORDER BY id DESC
    `, clientID)
	if err != nil {
		log.Error("query failed", "err", err)
		return nil, err
	}
	defer rows.Close()

	var out []*models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.ServiceID, &b.SlotID, &b.UserID, &b.Status); err != nil {
			log.Error("scan failed", "err", err)
			return nil, err
		}
		out = append(out, &b)
	}
	if err := rows.Err(); err != nil {
		log.Error("rows iteration failed", "err", err)
		return nil, err
	}
	return out, nil
}

func (r *BookingRepoImpl) GetAllForProvider(ctx context.Context, providerID int64) ([]*models.Booking, error) {
	log := r.logger.With("layer", "repo", "op", "booking.get_all_for_provider", "provider_id", providerID)

	rows, err := r.db.QueryContext(ctx, `
       SELECT b.id, b.service_id, b.slot_id, b.user_id, b.status
       FROM bookings b
       JOIN services s ON s.id = b.service_id
       WHERE s.provider_id = $1
       ORDER BY b.id DESC
    `, providerID)
	if err != nil {
		log.Error("query failed", "err", err)
		return nil, err
	}
	defer rows.Close()

	var out []*models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.ServiceID, &b.SlotID, &b.UserID, &b.Status); err != nil {
			log.Error("scan failed", "err", err)
			return nil, err
		}
		out = append(out, &b)
	}
	if err := rows.Err(); err != nil {
		log.Error("rows iteration failed", "err", err)
		return nil, err
	}
	return out, nil
}

func (r *BookingRepoImpl) UpdateBooking(ctx context.Context, b *models.Booking) error {
	log := r.logger.With("layer", "repo", "op", "booking.update", "booking_id", b.ID)

	res, err := r.db.ExecContext(ctx, `
       UPDATE bookings
       SET service_id=$1, slot_id=$2, user_id=$3, status=$4
       WHERE id=$5
    `, b.ServiceID, b.SlotID, b.UserID, string(b.Status), b.ID)
	if err != nil {
		log.Error("update failed", "err", err)
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		log.Debug("booking not found")
		return ErrNotFound
	}
	return nil
}

func (r *BookingRepoImpl) UpdateStatus(ctx context.Context, id int64, status models.BookStatus) error {
	log := r.logger.With("layer", "repo", "op", "booking.update_status", "booking_id", id, "new_status", string(status))

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		log.Error("begin tx failed", "err", err)
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var slotID int64

	var oldStatus string
	err = tx.QueryRowContext(ctx, `
       SELECT slot_id, status
       FROM bookings
       WHERE id = $1
       FOR UPDATE
    `, id).Scan(&slotID, &oldStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Debug("booking not found")
			return ErrNotFound
		}
		log.Error("select for update failed", "err", err)
		return err
	}

	_, err = tx.ExecContext(ctx, `UPDATE bookings SET status=$1 WHERE id=$2`, string(status), id)
	if err != nil {
		log.Error("status update failed", "err", err)
		return err
	}

	if status == models.Cancelled {
		_, err = tx.ExecContext(ctx, `UPDATE slots SET is_available=true WHERE id=$1`, slotID)
		if err != nil {
			log.Error("slot unlock failed", "err", err, "slot_id", slotID)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("commit failed", "err", err)
		return err
	}

	log.Info("status updated", "old_status", oldStatus, "slot_id", slotID)
	return nil
}

func (r *BookingRepoImpl) ProviderOwnsBooking(ctx context.Context, providerID, bookingID int64) (bool, error) {
	log := r.logger.With("layer", "repo", "op", "booking.provider_owns_booking", "provider_id", providerID, "booking_id", bookingID)

	var exists bool
	err := r.db.QueryRowContext(ctx, `
       SELECT EXISTS (
          SELECT 1
          FROM bookings b
          JOIN services s ON s.id = b.service_id
          WHERE b.id = $1 AND s.provider_id = $2
       )
    `, bookingID, providerID).Scan(&exists)
	if err != nil {
		log.Error("exists query failed", "err", err)
		return false, fmt.Errorf("failed checking booking ownership: %w", err)
	}
	return exists, nil
}

func (r *BookingRepoImpl) ProviderOwnsServiceSlot(ctx context.Context, providerID, serviceID, slotID int64) (bool, error) {
	log := r.logger.With("layer", "repo", "op", "booking.provider_owns_service_slot", "provider_id", providerID, "service_id", serviceID, "slot_id", slotID)

	var exists bool
	err := r.db.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM services s
            JOIN slots sl ON sl.service_id = s.id
            WHERE s.id = $1
              AND sl.id = $2
              AND s.provider_id = $3
        )
    `, serviceID, slotID, providerID).Scan(&exists)
	if err != nil {
		log.Error("exists query failed", "err", err)
		return false, fmt.Errorf("failed checking service/slot ownership: %w", err)
	}
	return exists, nil
}

func (r *BookingRepoImpl) HasActiveBookings(ctx context.Context, serviceID int64) (bool, error) {
	now := time.Now().UTC()

	const q = `
		SELECT EXISTS (
			SELECT 1
			FROM bookings b
			JOIN slots s ON s.id = b.slot_id
			WHERE b.service_id = $1
			  AND b.status <> 'cancelled'
			  AND s.end_time > $2
			LIMIT 1
		)
	`

	var exists bool
	if err := r.db.QueryRowContext(ctx, q, serviceID, now).Scan(&exists); err != nil {
		r.logger.Error("has active bookings query failed",
			"layer", "repo",
			"op", "booking.has_active_bookings",
			"service_id", serviceID,
			"err", err,
		)
		return false, err
	}

	return exists, nil
}

func (r *BookingRepoImpl) CancelExpiredPending(ctx context.Context, olderThan time.Duration) (int64, error) {
	log := r.logger.With(
		"layer", "repo",
		"op", "booking.cancel_expired_pending",
		"older_than", olderThan.String(),
	)

	res, err := r.db.ExecContext(ctx, `
		WITH expired AS (
			UPDATE bookings
			SET status = $1
			WHERE status = $2
			  AND created_at < (now() - $3::interval)
			RETURNING slot_id
		)
		UPDATE slots
		SET is_available = true
		WHERE id IN (SELECT slot_id FROM expired)
	`, string(models.Cancelled), string(models.Pending), fmt.Sprintf("%f seconds", olderThan.Seconds()))
	if err != nil {
		log.Error("cleanup query failed", "err", err)
		return 0, err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		log.Warn("rows affected unknown", "err", err)
		return 0, nil
	}

	if aff > 0 {
		log.Info("expired pending bookings cancelled", "count", aff)
	}
	return aff, nil
}
