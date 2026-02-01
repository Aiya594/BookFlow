package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/lib/pq"
)

type SlotsRepo interface {
	Create(ctx context.Context, serviceID int64, slot *models.Slot) error //POST /services/{serviceId}/slots
	Update(ctx context.Context, id int64, slot *models.Slot) error        //PATCH /slots/{slotId}
	GetSlots(ctx context.Context, serviceID int64) ([]*models.Slot, error)
	GetSlotByID(ctx context.Context, serviceID int64, slotID int64) (*models.Slot, error)
	Delete(ctx context.Context, id int64) error
}

type SlotRepoImpl struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewSlotRepo(db *sql.DB, logger *slog.Logger) *SlotRepoImpl {
	if logger == nil {
		logger = slog.Default()
	}
	return &SlotRepoImpl{db: db, logger: logger}
}

func (r *SlotRepoImpl) Create(ctx context.Context, serviceID int64, slot *models.Slot) error {
	if slot == nil {
		return fmt.Errorf("create slot: %w", errors.New("nil slot"))
	}

	// normalize date (stored as YYYY-MM-DD 00:00:00 UTC)
	d := slot.Date
	if d.IsZero() && !slot.StartTime.IsZero() {
		d = slot.StartTime
	}
	if d.IsZero() {
		d = time.Now()
	}
	dateOnly := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)

	// app-level check (nice 409) — DB constraint still required to prevent races
	exists, err := r.existsSameStart(ctx, serviceID, slot.StartTime)
	if err != nil {
		return fmt.Errorf("check duplicate slot: %w", err)
	}
	if exists {
		return ErrSlotDuplicateStart
	}

	const q = `
		INSERT INTO slots (service_id, date, start_time, end_time, is_available)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err = r.db.QueryRowContext(ctx, q,
		serviceID,
		dateOnly,
		slot.StartTime,
		slot.EndTime,
		slot.IsAvailable,
	).Scan(&slot.ID)
	if err != nil {
		// protect against concurrent requests (unique constraint violation)
		if isUniqueViolation(err) {
			return ErrSlotDuplicateStart
		}
		r.logger.Error("create slot failed", "error", err)
		return fmt.Errorf("create slot: %w", err)
	}

	slot.ServiceID = serviceID
	slot.Date = dateOnly
	return nil
}

// PUBLIC: only available=true
func (r *SlotRepoImpl) GetSlots(ctx context.Context, serviceID int64) ([]*models.Slot, error) {
	const q = `
		SELECT id, service_id, date, start_time, end_time, is_available
		FROM slots
		WHERE service_id = $1 AND is_available = true
		ORDER BY start_time ASC
	`
	rows, err := r.db.QueryContext(ctx, q, serviceID)
	if err != nil {
		return nil, fmt.Errorf("get slots: %w", err)
	}
	defer rows.Close()

	var items []*models.Slot
	for rows.Next() {
		s := &models.Slot{}
		if err := rows.Scan(&s.ID, &s.ServiceID, &s.Date, &s.StartTime, &s.EndTime, &s.IsAvailable); err != nil {
			return nil, fmt.Errorf("scan slots: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows slots: %w", err)
	}
	return items, nil
}

func (r *SlotRepoImpl) GetSlotByID(ctx context.Context, serviceID int64, slotID int64) (*models.Slot, error) {
	const q = `
		SELECT id, service_id, date, start_time, end_time, is_available
		FROM slots
		WHERE id = $1 AND service_id = $2
	`
	s := &models.Slot{}
	err := r.db.QueryRowContext(ctx, q, slotID, serviceID).Scan(
		&s.ID, &s.ServiceID, &s.Date, &s.StartTime, &s.EndTime, &s.IsAvailable,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("couldnt find the slot with id=%v for service id=%v: %w", slotID, serviceID, ErrNotFound)
		}
		return nil, fmt.Errorf("get slot by id: %w", err)
	}
	return s, nil
}

func (r *SlotRepoImpl) Update(ctx context.Context, id int64, slot *models.Slot) error {
	if slot == nil {
		return fmt.Errorf("update slot: %w", errors.New("nil slot"))
	}

	const q = `
		UPDATE slots
		SET date = $1, start_time = $2, end_time = $3, is_available = $4
		WHERE id = $5
		  AND NOT EXISTS (
			  SELECT 1 FROM bookings b
			  WHERE b.slot_id = $5 AND b.status = 'confirmed'
		  )
	`

	d := slot.Date
	if d.IsZero() && !slot.StartTime.IsZero() {
		d = slot.StartTime
	}
	if d.IsZero() {
		d = time.Now()
	}
	dateOnly := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)

	res, err := r.db.ExecContext(ctx, q, dateOnly, slot.StartTime, slot.EndTime, slot.IsAvailable, id)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrSlotDuplicateStart
		}
		return fmt.Errorf("update slot: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		const existsQ = `SELECT 1 FROM slots WHERE id = $1`
		var one int
		err := r.db.QueryRowContext(ctx, existsQ, id).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to update slot: %w", ErrNotFound)
		}
		return ErrSlotLocked
	}
	return nil
}

func (r *SlotRepoImpl) Delete(ctx context.Context, id int64) error {
	const q = `
		DELETE FROM slots
		WHERE id = $1
		  AND NOT EXISTS (
			  SELECT 1 FROM bookings b
			  WHERE b.slot_id = $1 AND b.status = 'confirmed'
		  )
	`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete slot: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		const existsQ = `SELECT 1 FROM slots WHERE id = $1`
		var one int
		err := r.db.QueryRowContext(ctx, existsQ, id).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to delete slot=%v: %w", id, ErrNotFound)
		}
		return ErrSlotLocked
	}
	return nil
}

func (r *SlotRepoImpl) existsSameStart(ctx context.Context, serviceID int64, start time.Time) (bool, error) {
	const q = `SELECT EXISTS (
		SELECT 1 FROM slots
		WHERE service_id = $1 AND start_time = $2
	)`
	var ok bool
	if err := r.db.QueryRowContext(ctx, q, serviceID, start).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
