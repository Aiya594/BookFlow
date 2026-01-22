package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
)

type UserRepo interface {
	Create(ctx context.Context, user *models.User) error

	GetByID(ctx context.Context, id int64) (*models.User, error)

	GetByEmail(ctx context.Context, email string) (*models.User, error)

	Update(ctx context.Context, user *models.User) error
}

type UserRepoImpl struct {
	logger *slog.Logger
	db     *sql.DB
}

func NewUserRepo(db *sql.DB, logger *slog.Logger) *UserRepoImpl {
	return &UserRepoImpl{db: db, logger: logger}
}

func (u *UserRepoImpl) Create(ctx context.Context, user *models.User) error {

	exists, err := u.existsByEmail(ctx, user.Email)
	if err != nil {
		u.logger.Debug("couldnt check user existance", "error", err)
		return fmt.Errorf("couldnt check user existance: %w", err)
	}
	if exists {
		u.logger.Error("failed to create user", "error", err)
		return ErrUserAlreadyExists
	}

	_, err = u.db.ExecContext(ctx, `INSERT INTO users (name, email, password_hash,role,language) 
											VALUES ($1, $2, $3, $4, $5) `, user.Name, user.Email, user.PasswordHashed, user.Role, user.Lang)

	if err != nil {
		u.logger.Debug("failed to insert user info", "error", err)
		return fmt.Errorf("failed to insert user info: %w", err)
	}
	u.logger.Info("user created", "user", user)
	return nil
}

func (u *UserRepoImpl) existsByEmail(ctx context.Context, email string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	if err := u.db.QueryRowContext(ctx, q, email).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (u *UserRepoImpl) GetByID(ctx context.Context, id int64) (*models.User, error) {
	const q = `SELECT id, name, email, role,  language FROM users WHERE id = $1`

	user := &models.User{}

	err := u.db.QueryRowContext(ctx, q, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.Lang,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}

		u.logger.Debug("failed to execute query", "error", err)
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	u.logger.Info("user found", "user", user)

	return user, nil
}

func (u *UserRepoImpl) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `SELECT id, name, email, role,password_hash, language FROM users WHERE email = $1`

	user := &models.User{}

	err := u.db.QueryRowContext(ctx, q, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.PasswordHashed,
		&user.Lang,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}

		u.logger.Debug("failed to execute query", "error", err)
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	u.logger.Info("user found", "user", user)

	return user, nil
}

func (u *UserRepoImpl) Update(ctx context.Context, user *models.User) error {
	//TODO implement me
	panic("implement me")
}
