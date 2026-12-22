package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/aldi-ardyansah/wargareport-backend/internal/repository"
	"github.com/aldi-ardyansah/wargareport-backend/pkg/a2id"
	"github.com/aldi-ardyansah/wargareport-backend/pkg/token"
)

type Service struct {
	Repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{Repo: repo}
}

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrEmailExists  = errors.New("email already registered")
	ErrLoginFailed  = errors.New("invalid email or password")
)

type LoginResult struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
	UserID      string
	Email       string
	Role        string
}

func (s *Service) Register(ctx context.Context, name, email, password string) error {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" || email == "" || password == "" {
		return ErrInvalidInput
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return ErrInvalidInput
	}

	if len(password) < 8 {
		return ErrInvalidInput
	}

	hashConfig := a2id.NewRecommendedHashConfig()
	hashedPassword := hashConfig.GenHash(password)

	err := s.Repo.Register(ctx, name, email, hashedPassword)
	if errors.Is(err, repository.ErrEmailExists) {
		return ErrEmailExists
	}

	return err
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*LoginResult, error) {
	email = strings.TrimSpace(email)

	if email == "" || password == "" {
		return nil, ErrInvalidInput
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, ErrInvalidInput
	}

	account, err := s.Repo.Login(ctx, email)
	if errors.Is(err, repository.ErrInvalidCredentials) {
		return nil, ErrLoginFailed
	}

	if err != nil {
		return nil, err
	}

	hashConfig := a2id.NewRecommendedHashConfig()

	if err := hashConfig.ComparePwd(account.Password, password); err != nil {
		return nil, ErrLoginFailed
	}

	claims := token.NewClaims(account.UserID, account.Role)

	accessToken, err := claims.GenJWT()
	if err != nil {
		return nil, err
	}

	if claims.ExpiresAt == nil {
		return nil, errors.New("JWT expiration is missing")
	}

	err = s.Repo.SaveActiveToken(
		ctx,
		accessToken,
		account.CredentialID,
		claims.ExpiresAt.Time,
	)

	if err != nil {
		return nil, err
	}

	expiresIn := int64(time.Until(claims.ExpiresAt.Time).Seconds())

	return &LoginResult{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
		UserID:      account.UserID,
		Email:       account.Email,
		Role:        account.Role,
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return ErrInvalidInput
	}

	return s.Repo.DeleteActiveToken(ctx, rawToken)
}

func (s *Service) Query(ctx context.Context, query string, args ...any) ([]map[string]any, error) {
	return s.Repo.QueryRows(ctx, query, args...)
}
func (s *Service) Exec(ctx context.Context, query string, args ...any) error {
	return s.Repo.Exec(ctx, query, args...)
}
func (s *Service) CreateReport(ctx context.Context, userID int, data map[string]any) (string, error) {
	return s.Repo.CreateReport(ctx, userID, data)
}
