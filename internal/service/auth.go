package service

import (
	"errors"
	"sociomile/internal/domain"
	"sociomile/internal/repository"
	"sociomile/pkg/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(email, password, role, tenantID string) error
	Login(email, password string) (string, string, *domain.User, error)
	Logout(token string) error
	RefreshToken(refreshToken string) (string, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo}
}

func (s *authService) Register(email, password, role, tenantID string) error {

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return err
	}

	user := domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
		TenantID:     uuid.MustParse(tenantID),
	}

	return s.userRepo.Create(user)
}

func (s *authService) Login(email, password string) (string, string, *domain.User, error) {

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", "", nil, errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return "", "", nil,errors.New("invalid email or password")
	}

	accessToken, err := jwt.GenerateToken(user.ID.String(), user.Role)
	if err != nil {
		return "", "", nil, err
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.ID.String())
	if err != nil {
		return "", "", nil, err
	}

	return accessToken, refreshToken, user, nil
}

func (s *authService) Logout(token string) error {
	// untuk sekarang tidak perlu proses apa-apa
	// karena JWT stateless
	return nil
}

func (s *authService) RefreshToken(refreshToken string) (string, error) {

	claims, err := jwt.ValidateToken(refreshToken)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	userID := claims.UserID
	role := claims.Role

	newToken, err := jwt.GenerateToken(userID, role)
	if err != nil {
		return "", err
	}

	return newToken, nil
}