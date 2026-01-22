package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
)

type AuthSVC interface {
	Register(ctx context.Context, userInp *RegisterInputs) error
}

type AuthSVCImpl struct {
	repo   repositories.UserRepo
	logger *slog.Logger
}

type RegisterInputs struct {
	Name      string      `json:"name"`
	Email     string      `json:"email"`
	Password  string      `json:"password"`
	Role      models.Role `json:"role"`
	Lang      string      `json:"lang"`
	CreatedAt time.Time   `json:"created_at"`
}

func NewAuthSVCImpl(repo repositories.UserRepo, logger *slog.Logger) *AuthSVCImpl {
	return &AuthSVCImpl{repo: repo, logger: logger}
}

func (us *AuthSVCImpl) Register(ctx context.Context, userInp *RegisterInputs) error {
	email := strings.ToLower(strings.TrimSpace(userInp.Email))
	name := strings.TrimSpace(userInp.Name)
	password := strings.TrimSpace(userInp.Password)
	role := userInp.Role

	if email == "" || name == "" || password == "" {
		us.logger.Error("name, email or password is empty", "email", email, "name", name, "role", role)
		return fmt.Errorf("name, email or password is empty:%w", ErrInvalidInput)
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		us.logger.Error("email is invalid", "email", email, "name", name, "role", role)
		return fmt.Errorf("email is invalid:%w", ErrInvalidInput)
	}

	var rl models.Role

	switch role {

	case "client":
		rl = models.Customer
	case "provider":
		rl = models.Provider
	default:
		us.logger.Error("invalid role", "role", role)
		return fmt.Errorf("invalid role, must be \"client\" or \"provider\":%w", ErrInvalidInput)
	}

	//hashing password
	pswd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		us.logger.Debug("failed to hash password", "error", err)
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Name:           name,
		Email:          email,
		PasswordHashed: string(pswd),
		Role:           rl,
		CreatedAt:      time.Now(),
	}

	return us.repo.Create(ctx, user)
}
