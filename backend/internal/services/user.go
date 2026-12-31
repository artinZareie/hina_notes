package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/artinZareie/hina_notes/backend/internal/dto"
	"github.com/artinZareie/hina_notes/backend/internal/models"
	"github.com/artinZareie/hina_notes/backend/internal/repositories"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

var (
	ErrTOTPAlreadyEnabled = errors.New("two-factor authentication is already enabled")
	ErrTOTPNotEnabled     = errors.New("two-factor authentication is not enabled")
	ErrInvalidTOTPCode    = errors.New("invalid two-factor or recovery code")
	ErrNoPendingTOTP      = errors.New("no pending two-factor setup found")
)

var ErrSamePassword = errors.New("new password must be different from current password")

type UserService struct {
	users                *repositories.UserRepository
	profiles             *repositories.ProfileRepository
	aesKey               []byte
	verificationTokenTTL time.Duration
}

func NewUserService(users *repositories.UserRepository, profiles *repositories.ProfileRepository, totpKey string, verificationTokenTTL time.Duration) (*UserService, error) {
	key, err := ParseAES256Key(totpKey)
	if err != nil {
		return nil, err
	}
	if verificationTokenTTL <= 0 {
		verificationTokenTTL = 24 * time.Hour
	}
	return &UserService{
		users:                users,
		profiles:             profiles,
		aesKey:               key,
		verificationTokenTTL: verificationTokenTTL,
	}, nil
}

func (s *UserService) Register(ctx context.Context, req dto.RegisterRequest) (*models.User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	_, err := s.users.FindByEmail(ctx, email)
	if err == nil {
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := &models.User{
		Email: email,
		Name:  name,
	}

	if err := user.SetPassword(req.Password); err != nil {
		return nil, err
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, req dto.LoginRequest) (*models.User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !user.CheckPassword(req.Password) {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) SetupTOTP(ctx context.Context, userID uint) (secret string, otpauthURL string, err error) {
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return "", "", err
	}
	if user.TOTPEnabled {
		return "", "", ErrTOTPAlreadyEnabled
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "HinaNotes",
		AccountName: user.Email,
	})
	if err != nil {
		return "", "", err
	}

	return key.Secret(), key.URL(), nil
}

func (s *UserService) EnableTOTP(ctx context.Context, userID uint, pendingSecret, code string) ([]string, error) {
	if strings.TrimSpace(pendingSecret) == "" {
		return nil, ErrNoPendingTOTP
	}

	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.TOTPEnabled {
		return nil, ErrTOTPAlreadyEnabled
	}

	if !ValidateTOTPWithSkew(strings.TrimSpace(code), pendingSecret, 1) {
		return nil, ErrInvalidTOTPCode
	}

	encryptedSecret, err := EncryptSecret(s.aesKey, pendingSecret)
	if err != nil {
		return nil, err
	}

	plainCodes, hashedCodes, err := GenerateRecoveryCodes(recoveryCodeCount)
	if err != nil {
		return nil, err
	}

	if err := s.users.EnableTOTP(ctx, user.ID, encryptedSecret, hashedCodes, time.Now().UTC()); err != nil {
		return nil, err
	}

	return plainCodes, nil
}

func (s *UserService) VerifyTOTPOrRecovery(ctx context.Context, userID uint, code string) error {
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if !user.TOTPEnabled {
		return ErrTOTPNotEnabled
	}

	secret, err := DecryptSecret(s.aesKey, user.TOTPSecretEncrypted)
	if err != nil {
		return err
	}

	trimmed := strings.TrimSpace(code)
	if ValidateTOTPWithSkew(trimmed, secret, 1) {
		return nil
	}

	normalized := NormalizeRecoveryCode(trimmed)
	codes, err := s.users.FindUnusedBackupCodes(ctx, user.ID)
	if err != nil {
		return err
	}

	for _, c := range codes {
		if bcrypt.CompareHashAndPassword([]byte(c.CodeHash), []byte(normalized)) == nil {
			rows, err := s.users.MarkBackupCodeUsed(ctx, c.ID, user.ID, time.Now().UTC())
			if err != nil {
				return err
			}
			if rows == 1 {
				return nil
			}
		}
	}

	return ErrInvalidTOTPCode
}

func (s *UserService) DisableTOTP(ctx context.Context, userID uint, password, code string) error {
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if !user.TOTPEnabled {
		return ErrTOTPNotEnabled
	}
	if !user.CheckPassword(password) {
		return ErrInvalidCredentials
	}
	if err := s.VerifyTOTPOrRecovery(ctx, user.ID, code); err != nil {
		return err
	}

	return s.users.DisableTOTP(ctx, user.ID)
}

func (s *UserService) DeleteUser(ctx context.Context, userID uint) error {
	return s.users.DeleteCascade(ctx, userID)
}

func (s *UserService) UpdateName(ctx context.Context, userID uint, name string) (*models.User, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, errors.New("name cannot be empty")
	}

	if err := s.users.UpdateName(ctx, userID, trimmed); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, userID)
}

func (s *UserService) ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error {
	user, err := s.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !user.CheckPassword(currentPassword) {
		return ErrInvalidCredentials
	}

	if currentPassword == newPassword {
		return ErrSamePassword
	}

	if err := user.SetPassword(newPassword); err != nil {
		return err
	}

	return s.users.UpdatePassword(ctx, user.ID, user.Password)
}
