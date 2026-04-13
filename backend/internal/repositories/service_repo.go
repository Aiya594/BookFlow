package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type ServiceRepo interface {
	CreateService(ctx context.Context, m *models.ServiceProvider) error
	GetServices(ctx context.Context, filter *models.ServiceFilter) ([]*models.ServiceProvider, error)
	GetServiceByID(ctx context.Context, serviceID int64) (*models.ServiceProvider, error)
	UpdateService(ctx context.Context, id int64, service *models.ServiceProvider) error //PATCH /services/{serviceId}
	GetServicesByProviderID(ctx context.Context, providerID int64) ([]models.ServiceProvider, error)
	Delete(ctx context.Context, id int64) error
}

type ServiceRepoImpl struct {
	logger *slog.Logger
	db     *sql.DB
}

func (r *ServiceRepoImpl) GetServicesByProviderID(ctx context.Context, providerID int64) ([]models.ServiceProvider, error) {
	const op = "repo.service.get_by_provider_id"
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id,
			provider_id,
			name,
			type,
			description,
			price,
			location,
			created_at
		FROM services
		WHERE provider_id = $1
		ORDER BY created_at DESC
	`, providerID)
	if err != nil {
		r.logger.Error("query failed",
			"op", op,
			"provider_id", providerID,
			"err", err,
		)
		return nil, err
	}
	defer rows.Close()

	services := make([]models.ServiceProvider, 0)

	for rows.Next() {
		var s models.ServiceProvider

		if err := rows.Scan(
			&s.ID,
			&s.ProviderID,
			&s.Name,
			&s.Type,
			&s.Description,
			&s.Price,
			&s.Location,
			&s.CreatedAt,
		); err != nil {
			r.logger.Error("scan failed",
				"op", op,
				"err", err,
			)
			return nil, err
		}

		services = append(services, s)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("rows error",
			"op", op,
			"err", err,
		)
		return nil, err
	}

	r.logger.Info("services fetched",
		"op", op,
		"provider_id", providerID,
		"count", len(services),
	)

	return services, nil
}

func NewServiceRepo(db *sql.DB, logger *slog.Logger) *ServiceRepoImpl {
	return &ServiceRepoImpl{db: db, logger: logger}
}

func (r *ServiceRepoImpl) CreateService(ctx context.Context, s *models.ServiceProvider) error {
	const q = `
		INSERT INTO services (provider_id, name, type, description, price, location)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, q,
		s.ProviderID, s.Name, s.Type, s.Description, s.Price, s.Location,
	).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		r.logger.Error("create service failed", "error", err)
		return fmt.Errorf("create service: %w", err)
	}
	return nil
}

func (r *ServiceRepoImpl) GetServiceByID(ctx context.Context, id int64) (*models.ServiceProvider, error) {
	const q = `
		SELECT id, provider_id, name, type, description, price, location, created_at
		FROM services
		WHERE id = $1
	`
	s := &models.ServiceProvider{}
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&s.ID, &s.ProviderID, &s.Name, &s.Type, &s.Description, &s.Price, &s.Location, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get service by id: %w", err)
	}
	return s, nil
}

func (r *ServiceRepoImpl) GetServices(ctx context.Context, f *models.ServiceFilter) ([]*models.ServiceProvider, error) {
	// defaults
	limit := 20
	offset := 0
	if f != nil {
		if f.Limit > 0 && f.Limit <= 100 {
			limit = f.Limit
		}
		if f.Offset >= 0 {
			offset = f.Offset
		}
	}

	var sb strings.Builder
	sb.WriteString(`
		SELECT id, provider_id, name, type, description, price, location, created_at
		FROM services
		WHERE 1=1
	`)

	args := make([]any, 0, 10)
	argN := 1

	// filters
	if f != nil {
		if f.Query != nil && *f.Query != "" {
			sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argN, argN))
			args = append(args, "%"+*f.Query+"%")
			argN++
		}
		if f.Type != nil && *f.Type != "" {
			sb.WriteString(fmt.Sprintf(" AND type = $%d", argN))
			args = append(args, *f.Type)
			argN++
		}
		if f.Location != nil && *f.Location != "" {
			sb.WriteString(fmt.Sprintf(" AND location ILIKE $%d", argN))
			args = append(args, "%"+*f.Location+"%")
			argN++
		}
		if f.ProviderID != nil && *f.ProviderID > 0 {
			sb.WriteString(fmt.Sprintf(" AND provider_id = $%d", argN))
			args = append(args, *f.ProviderID)
			argN++
		}
		if f.MinPrice != nil {
			sb.WriteString(fmt.Sprintf(" AND price >= $%d", argN))
			args = append(args, *f.MinPrice)
			argN++
		}
		if f.MaxPrice != nil {
			sb.WriteString(fmt.Sprintf(" AND price <= $%d", argN))
			args = append(args, *f.MaxPrice)
			argN++
		}
	}

	sb.WriteString(" ORDER BY created_at DESC ")
	sb.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", argN, argN+1))
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("get services: %w", err)
	}
	defer rows.Close()

	var items []*models.ServiceProvider
	for rows.Next() {
		s := &models.ServiceProvider{}
		if err := rows.Scan(
			&s.ID, &s.ProviderID, &s.Name, &s.Type, &s.Description, &s.Price, &s.Location, &s.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan services: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows services: %w", err)
	}

	return items, nil
}

func (r *ServiceRepoImpl) UpdateService(ctx context.Context, id int64, s *models.ServiceProvider) error {
	const q = `
		UPDATE services
		SET name = $1, type = $2, description = $3, price = $4, location = $5
		WHERE id = $6
	`
	res, err := r.db.ExecContext(ctx, q, s.Name, s.Type, s.Description, s.Price, s.Location, id)
	if err != nil {
		return fmt.Errorf("update service: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ServiceRepoImpl) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM services WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrNotFound
	}
	return nil
}
