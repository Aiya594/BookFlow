package seeds

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

func SeedStaticAdmin(ctx context.Context, db *sql.DB, userRepo repositories.UserRepo, logger *slog.Logger) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	pass := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	lang := strings.TrimSpace(os.Getenv("ADMIN_LANGUAGE"))

	if email == "" || pass == "" {
		return nil // seeding disabled
	}
	if name == "" {
		name = "Main Admin"
	}
	if lang == "" {
		lang = "en"
	}

	u, err := userRepo.GetByEmail(ctx, email)
	if err == nil {
		if string(u.Role) != string(models.Admin) {
			_, e := db.ExecContext(ctx, `UPDATE users SET role = 'admin' WHERE id = $1`, u.ID)
			if e != nil {
				return e
			}
		}
		// TODO: Email verification disabled - uncomment to re-enable
		// if !u.EmailVerified {
		// 	_ = userRepo.MarkEmailVerified(ctx, u.ID)
		// }
		logger.Info("static admin ready", "email", email)
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	newUser := &models.User{
		Name:           name,
		Email:          email,
		PasswordHashed: string(hash),
		Role:           models.Admin,
		Lang:           lang,
		CreatedAt:      time.Now(),
	}
	if err := userRepo.Create(ctx, newUser); err != nil {
		return err
	}
	// TODO: Email verification disabled - uncomment to re-enable with created variable
	// created, err := userRepo.GetByEmail(ctx, email)
	// if err != nil {
	// 	return err
	// }
	// if err := userRepo.MarkEmailVerified(ctx, created.ID); err != nil {
	// 	return err
	// }
	logger.Info("static admin created", "email", email)
	return nil
}
