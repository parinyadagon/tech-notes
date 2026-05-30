package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"personal-bloggx/internal/core/domain"
	"personal-bloggx/utils/hasher"
)

type userRepositoryRecorder struct {
	user       *domain.User
	updated    *domain.User
	updateErr  error
	findByIDID uint
}

func (r *userRepositoryRecorder) FindByID(_ context.Context, id uint) (*domain.User, error) {
	r.findByIDID = id
	if r.user == nil {
		return nil, domain.ErrNotFound
	}
	return r.user, nil
}

func (r *userRepositoryRecorder) FindByEmail(context.Context, string) (*domain.User, error) {
	if r.user == nil {
		return nil, domain.ErrNotFound
	}
	return r.user, nil
}

func (r *userRepositoryRecorder) List(context.Context) ([]*domain.User, error) {
	return []*domain.User{r.user}, nil
}

func (r *userRepositoryRecorder) Create(_ context.Context, user *domain.User) error {
	r.user = user
	return nil
}

func (r *userRepositoryRecorder) Update(_ context.Context, user *domain.User) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	copy := *user
	r.updated = &copy
	return nil
}

func (r *userRepositoryRecorder) Delete(context.Context, uint) error {
	return nil
}

type sessionRepositoryRecorder struct {
	session         *domain.Session
	created         *domain.Session
	deletedID       string
	deletedByUserID uint
	events          []string
}

func (r *sessionRepositoryRecorder) Create(_ context.Context, session *domain.Session) error {
	r.created = session
	r.events = append(r.events, "create-session")
	return nil
}

func (r *sessionRepositoryRecorder) FindByID(context.Context, string) (*domain.Session, error) {
	if r.session == nil {
		return nil, domain.ErrNotFound
	}
	return r.session, nil
}

func (r *sessionRepositoryRecorder) Delete(_ context.Context, id string) error {
	r.deletedID = id
	r.events = append(r.events, "delete-session")
	return nil
}

func (r *sessionRepositoryRecorder) DeleteByUserID(_ context.Context, userID uint) error {
	r.deletedByUserID = userID
	r.events = append(r.events, "delete-user-sessions")
	return nil
}

func (r *sessionRepositoryRecorder) DeleteExpired(context.Context) error {
	return nil
}

func TestAuthServiceLoginRejectsInvalidPasswordWithoutCreatingSession(t *testing.T) {
	hash, err := hasher.Hash("correct-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	userRepo := &userRepositoryRecorder{
		user: &domain.User{ID: 7, Email: "admin@example.com", PasswordHash: hash, Role: domain.RoleAdmin},
	}
	sessionRepo := &sessionRepositoryRecorder{}
	svc := NewAuthService(userRepo, sessionRepo)

	session, user, err := svc.Login(context.Background(), domain.LoginInput{
		Email:    "admin@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
	if session != nil || user != nil {
		t.Fatalf("expected nil session/user, got %#v/%#v", session, user)
	}
	if sessionRepo.created != nil {
		t.Fatal("session should not be created for invalid password")
	}
}

func TestAuthServiceUpdateUserInvalidatesSessionsAfterPasswordChange(t *testing.T) {
	oldHash, err := hasher.Hash("old-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	userRepo := &userRepositoryRecorder{
		user: &domain.User{ID: 7, Username: "admin", Email: "admin@example.com", PasswordHash: oldHash, Role: domain.RoleAdmin},
	}
	sessionRepo := &sessionRepositoryRecorder{}
	svc := NewAuthService(userRepo, sessionRepo)
	nextPassword := "new-password"

	user, err := svc.UpdateUser(context.Background(), 7, domain.UpdateUserInput{Password: &nextPassword})
	if err != nil {
		t.Fatalf("UpdateUser returned error: %v", err)
	}

	if userRepo.updated == nil {
		t.Fatal("user should be updated")
	}
	if userRepo.updated.PasswordHash == oldHash {
		t.Fatal("password hash should change")
	}
	ok, err := hasher.Verify(nextPassword, user.PasswordHash)
	if err != nil || !ok {
		t.Fatalf("new password should verify against stored hash, ok=%v err=%v", ok, err)
	}
	if sessionRepo.deletedByUserID != 7 {
		t.Fatalf("expected sessions deleted for user 7, got %d", sessionRepo.deletedByUserID)
	}
}

func TestAuthServiceUpdateUserDoesNotInvalidateSessionsWhenPasswordUnchanged(t *testing.T) {
	hash, err := hasher.Hash("current-password")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	userRepo := &userRepositoryRecorder{
		user: &domain.User{ID: 7, Username: "admin", Email: "admin@example.com", PasswordHash: hash, Role: domain.RoleAdmin},
	}
	sessionRepo := &sessionRepositoryRecorder{}
	svc := NewAuthService(userRepo, sessionRepo)
	nextEmail := "new@example.com"

	if _, err := svc.UpdateUser(context.Background(), 7, domain.UpdateUserInput{Email: &nextEmail}); err != nil {
		t.Fatalf("UpdateUser returned error: %v", err)
	}
	if sessionRepo.deletedByUserID != 0 {
		t.Fatalf("sessions should not be deleted when password is unchanged, got user id %d", sessionRepo.deletedByUserID)
	}
	if userRepo.updated.Email != nextEmail {
		t.Fatalf("expected email update, got %q", userRepo.updated.Email)
	}
}

func TestAuthServiceGetCurrentUserDeletesExpiredSession(t *testing.T) {
	userRepo := &userRepositoryRecorder{
		user: &domain.User{ID: 7, Email: "admin@example.com", Role: domain.RoleAdmin},
	}
	sessionRepo := &sessionRepositoryRecorder{
		session: &domain.Session{ID: "expired", UserID: 7, ExpiresAt: time.Now().Add(-time.Minute)},
	}
	svc := NewAuthService(userRepo, sessionRepo)

	user, err := svc.GetCurrentUser(context.Background(), "expired")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
	if user != nil {
		t.Fatalf("expected nil user, got %#v", user)
	}
	if sessionRepo.deletedID != "expired" {
		t.Fatalf("expected expired session deleted, got %q", sessionRepo.deletedID)
	}
	if userRepo.findByIDID != 0 {
		t.Fatalf("expired session should not load user, got id %d", userRepo.findByIDID)
	}
}
