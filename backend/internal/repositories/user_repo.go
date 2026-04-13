package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	// TODO: Email verification disabled - uncomment to re-enable with time package
	// "time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
)

type UserRepo interface {
	Create(ctx context.Context, user *models.User) error

	GetByID(ctx context.Context, id int64) (*models.User, error)

	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// TODO: Email verification disabled - uncomment to re-enable
	// SetEmailVerification(ctx context.Context, userID int64, codeHash string, expiresAt time.Time) error
	// MarkEmailVerified(ctx context.Context, userID int64) error

	List(ctx context.Context, search string, limit, offset int) ([]*models.User, error)
	DeleteByID(ctx context.Context, id int64) error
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
	const q = `SELECT id, name, email, role, language, email_verified FROM users WHERE id = $1`

	user := &models.User{}

	err := u.db.QueryRowContext(ctx, q, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.Lang,
		&user.EmailVerified,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("failed to retrieve user info:%w", ErrNotFound)
		}

		u.logger.Debug("failed to execute query", "error", err)
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	u.logger.Info("user found", "user", user)

	return user, nil
}

func (u *UserRepoImpl) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `SELECT id, name, email, role, password_hash, language, email_verified,
		COALESCE(email_verification_code_hash, ''), email_verification_expires_at
		FROM users WHERE email = $1`

	user := &models.User{}

	err := u.db.QueryRowContext(ctx, q, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Role,
		&user.PasswordHashed,
		&user.Lang,
		&user.EmailVerified,
		&user.EmailVerificationCodeHash,
		&user.EmailVerificationExpires,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("failed to get user by email=%s: %w", email, ErrNotFound)
		}

		u.logger.Debug("failed to execute query", "error", err)
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	u.logger.Info("user found", "user", user)

	return user, nil
}

// TODO: Email verification disabled - uncomment to re-enable
// func (u *UserRepoImpl) SetEmailVerification(ctx context.Context, userID int64, codeHash string, expiresAt time.Time) error {
// 	const q = `UPDATE users
// 		SET email_verification_code_hash = $1, email_verification_expires_at = $2
// 		WHERE id = $3`
// 	res, err := u.db.ExecContext(ctx, q, codeHash, expiresAt, userID)
// 	if err != nil {
// 		u.logger.Debug("failed to set email verification", "error", err)
// 		return fmt.Errorf("failed to set email verification: %w", err)
// 	}
// 	rows, _ := res.RowsAffected()
// 	if rows == 0 {
// 		return ErrNotFound
// 	}
// 	return nil
// }

// TODO: Email verification disabled - uncomment to re-enable
// func (u *UserRepoImpl) MarkEmailVerified(ctx context.Context, userID int64) error {
// 	const q = `UPDATE users
// 		SET email_verified = true,
// 			email_verification_code_hash = NULL,
// 			email_verification_expires_at = NULL
// 		WHERE id = $1`
// 	res, err := u.db.ExecContext(ctx, q, userID)
// 	if err != nil {
// 		u.logger.Debug("failed to mark email verified", "error", err)
// 		return fmt.Errorf("failed to mark email verified: %w", err)
// 	}
// 	rows, _ := res.RowsAffected()
// 	if rows == 0 {
// 		return ErrNotFound
// 	}
// 	return nil
// }

// List returns users for the admin panel. If search is not empty it matches name/email.
func (u *UserRepoImpl) List(ctx context.Context, search string, limit, offset int) ([]*models.User, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	base := `SELECT id, name, email, role, language, email_verified FROM users`
	args := []any{}
	where := ""
	if search != "" {
		where = ` WHERE (name ILIKE $1 OR email ILIKE $1)`
		args = append(args, "%"+search+"%")
	}

	q := base + where + fmt.Sprintf(` ORDER BY id DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := u.db.QueryContext(ctx, q, args...)
	if err != nil {
		u.logger.Debug("failed to list users", "error", err)
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var out []*models.User
	for rows.Next() {
		usr := &models.User{}
		if err := rows.Scan(&usr.ID, &usr.Name, &usr.Email, &usr.Role, &usr.Lang, &usr.EmailVerified); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		out = append(out, usr)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return out, nil
}

func (u *UserRepoImpl) DeleteByID(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	res, err := u.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		u.logger.Debug("failed to delete user", "error", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
