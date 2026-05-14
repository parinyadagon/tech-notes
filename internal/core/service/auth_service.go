package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
	"personal-bloggx/utils/hasher"
)

const sessionDuration = 7 * 24 * time.Hour

type authService struct {
	userRepo    port.UserRepository
	sessionRepo port.SessionRepository
}

// NewAuthService constructs an AuthService.
func NewAuthService(userRepo port.UserRepository, sessionRepo port.SessionRepository) port.AuthService {
	return &authService{userRepo: userRepo, sessionRepo: sessionRepo}
}

func (s *authService) Login(ctx context.Context, input domain.LoginInput) (*domain.Session, *domain.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, nil, domain.ErrUnauthorized
	}
	ok, err := hasher.Verify(input.Password, user.PasswordHash)
	if err != nil || !ok {
		return nil, nil, domain.ErrUnauthorized
	}
	session := &domain.Session{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(sessionDuration),
		CreatedAt: time.Now(),
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, nil, err
	}
	return session, user, nil
}

func (s *authService) Logout(ctx context.Context, sessionID string) error {
	return s.sessionRepo.Delete(ctx, sessionID)
}

func (s *authService) GetCurrentUser(ctx context.Context, sessionID string) (*domain.User, error) {
	session, err := s.sessionRepo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	if time.Now().After(session.ExpiresAt) {
		_ = s.sessionRepo.Delete(ctx, sessionID)
		return nil, domain.ErrUnauthorized
	}
	return s.userRepo.FindByID(ctx, session.UserID)
}

func (s *authService) ListUsers(ctx context.Context) ([]*domain.User, error) {
	return s.userRepo.List(ctx)
}

func (s *authService) CreateUser(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	hash, err := hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: hash,
		Role:         input.Role,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *authService) UpdateUser(ctx context.Context, id uint, input domain.UpdateUserInput) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Username != nil {
		user.Username = *input.Username
	}
	if input.Email != nil {
		user.Email = *input.Email
	}
	passwordChanged := input.Password != nil
	if passwordChanged {
		hash, err := hasher.Hash(*input.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = hash
	}
	if input.Role != nil {
		user.Role = *input.Role
	}
	// Persist user changes first; only then invalidate sessions so the user
	// is never locked out due to a failed session-delete after a hash update.
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	if passwordChanged {
		// Invalidate all existing sessions so stolen tokens can't be reused.
		if err := s.sessionRepo.DeleteByUserID(ctx, user.ID); err != nil {
			return nil, err
		}
	}
	return user, nil
}

func (s *authService) DeleteUser(ctx context.Context, id uint) error {
	return s.userRepo.Delete(ctx, id)
}
