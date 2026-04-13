package services

import (
	"context"
	// TODO: Email verification disabled - uncomment to re-enable
	// "crypto/rand"
	// "encoding/binary"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/Aiya594/aitu-ap-FinalProject/internal/metrics"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/middleware"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/models"
	"github.com/Aiya594/aitu-ap-FinalProject/internal/repositories"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthSVC interface {
	Register(ctx context.Context, userInp *RegisterInputs) error
	Login(ctx context.Context, email, password string) (string, *models.User, error)
	// TODO: Email verification disabled - uncomment to re-enable
	// VerifyEmail(ctx context.Context, email, code string) error
	// ResendVerification(ctx context.Context, email string) error
}

type AuthSVCImpl struct {
	repo        repositories.UserRepo
	logger      *slog.Logger
	jwtSecret   string
	emailSender EmailSender
	appName     string
	codeTTL     time.Duration
}

type RegisterInputs struct {
	Name      string      `json:"name"`
	Email     string      `json:"email"`
	Password  string      `json:"password"`
	Role      models.Role `json:"role"`
	Lang      string      `json:"language"`
	CreatedAt time.Time   `json:"created_at"`
}

func NewAuthSVCImpl(repo repositories.UserRepo, logger *slog.Logger, jwtSecret string, emailSender EmailSender, appName string) *AuthSVCImpl {
	if strings.TrimSpace(appName) == "" {
		appName = "Service"
	}
	return &AuthSVCImpl{repo: repo, logger: logger, jwtSecret: jwtSecret, emailSender: emailSender, appName: appName, codeTTL: 10 * time.Minute}
}

func (us *AuthSVCImpl) Register(ctx context.Context, userInp *RegisterInputs) error {
	email := strings.ToLower(strings.TrimSpace(userInp.Email))
	name := strings.TrimSpace(userInp.Name)
	password := strings.TrimSpace(userInp.Password)
	lang := strings.TrimSpace(userInp.Lang)

	role := userInp.Role

	if email == "" || name == "" || password == "" {
		us.logger.Error("name, email or password is empty", "email", email, "name", name, "role", role)
		return fmt.Errorf("name, email or password is empty:%w", ErrInvalidInput)
	}
	if lang == "" {
		lang = "en"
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
		Lang:           lang,
		CreatedAt:      time.Now(),
	}

	if err := us.repo.Create(ctx, user); err != nil {
		return err
	}

	// Increment metrics
	metrics.ActiveUsers.Inc()

	// TODO: Email verification disabled - uncomment to re-enable
	// err = us.issueAndSendVerificationCode(ctx, user)
	return nil
}

func (us *AuthSVCImpl) Login(ctx context.Context, email, password string) (string, *models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	if email == "" || password == "" {
		us.logger.Error("email or password is empty")
		return "", nil, ErrInvalidInput
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		us.logger.Error("email is invalid", "email", email)
		return "", nil, fmt.Errorf("email is invalid:%w", ErrInvalidInput)
	}

	user, err := us.repo.GetByEmail(ctx, email)
	if err != nil {
		us.logger.Debug("failed to get user by email", "email", email, "error", err)
		return "", nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	// TODO: Email verification disabled - uncomment to re-enable
	// if !user.EmailVerified {
	// 	return "", nil, ErrEmailNotVerified
	// }

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHashed), []byte(password))
	if err != nil {
		us.logger.Debug("failed to compare password", "error", err)
		return "", nil, fmt.Errorf("failed to login: %w", ErrInvalidPassword)
	}

	userData, err := us.repo.GetByID(ctx, user.ID)
	if err != nil {
		us.logger.Debug("failed to get user by id", "id", user.ID, "error", err)
		return "", nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	claims := middleware.Claims{
		UserID: user.ID,
		Role:   string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenStr, err := token.SignedString([]byte(us.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	us.logger.Info("user data received")

	return tokenStr, userData, nil
}

// TODO: Email verification disabled - uncomment to re-enable
// func (us *AuthSVCImpl) VerifyEmail(ctx context.Context, email, code string) error {
// 	email = strings.ToLower(strings.TrimSpace(email))
// 	code = strings.TrimSpace(code)
// 	if email == "" || code == "" {
// 		return ErrInvalidInput
// 	}
// 	_, err := mail.ParseAddress(email)
// 	if err != nil {
// 		return fmt.Errorf("email is invalid:%w", ErrInvalidInput)
// 	}
// 	user, err := us.repo.GetByEmail(ctx, email)
// 	if err != nil {
// 		return err
// 	}
// 	if user.EmailVerified {
// 		return nil
// 	}
// 	if user.EmailVerificationCodeHash == "" || user.EmailVerificationExpires == nil {
// 		return ErrVerificationInvalid
// 	}
// 	if time.Now().After(*user.EmailVerificationExpires) {
// 		return ErrVerificationExpired
// 	}
// 	if err := bcrypt.CompareHashAndPassword([]byte(user.EmailVerificationCodeHash), []byte(code)); err != nil {
// 		return ErrVerificationInvalid
// 	}
// 	return us.repo.MarkEmailVerified(ctx, user.ID)
// }

// TODO: Email verification disabled - uncomment to re-enable
// func (us *AuthSVCImpl) ResendVerification(ctx context.Context, email string) error {
// 	email = strings.ToLower(strings.TrimSpace(email))
// 	if email == "" {
// 		return ErrInvalidInput
// 	}
// 	_, err := mail.ParseAddress(email)
// 	if err != nil {
// 		return fmt.Errorf("email is invalid:%w", ErrInvalidInput)
// 	}
// 	user, err := us.repo.GetByEmail(ctx, email)
// 	if err != nil {
// 		return err
// 	}
// 	if user.EmailVerified {
// 		return nil
// 	}
// 	return us.issueAndSendVerificationCode(ctx, user)
// }

// TODO: Email verification disabled - uncomment to re-enable
// func (us *AuthSVCImpl) issueAndSendVerificationCode(ctx context.Context, user *models.User) error {
// 	code, err := generate6DigitCode()
// 	if err != nil {
// 		us.logger.Debug("failed to generate verification code", "error", err)
// 		return err
// 	}
// 	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
// 	if err != nil {
// 		return err
// 	}
// 	expiresAt := time.Now().Add(us.codeTTL)
// 	if err := us.repo.SetEmailVerification(ctx, user.ID, string(hash), expiresAt); err != nil {
// 		return err
// 	}
//
// 	subject := fmt.Sprintf("%s email verification code", us.appName)
// 	body := fmt.Sprintf("Your verification code is: %s\n\nThis code expires at %s.", code, expiresAt.Format(time.RFC1123))
//
// 	if err := us.emailSender.Send(user.Email, subject, body); err != nil {
// 		us.logger.Error("failed to send verification email", "error", err)
// 		return nil
// 	}
//
// 	if _, ok := us.emailSender.(*SMTPEmailSender); ok {
// 		if strings.TrimSpace((us.emailSender.(*SMTPEmailSender)).Host) == "" {
// 			us.logger.Info("verification code (SMTP disabled)", "email", user.Email, "code", code)
// 		}
// 	}
//
// 	return nil
// }
//
// TODO: Email verification disabled - uncomment to re-enable
// func generate6DigitCode() (string, error) {
// 	var b [8]byte
// 	if _, err := rand.Read(b[:]); err != nil {
// 		return "", err
// 	}
// 	n := binary.BigEndian.Uint64(b[:]) % 1000000
// 	return fmt.Sprintf("%06d", n), nil
// }
