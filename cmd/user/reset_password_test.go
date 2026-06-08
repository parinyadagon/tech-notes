package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"tech-notes/internal/core/domain"
	"tech-notes/utils/hasher"
)

type resetPasswordRecorder struct {
	email    string
	password string
	err      error
	called   bool
}

func (r *resetPasswordRecorder) reset(_ context.Context, email, password string) error {
	r.called = true
	r.email = email
	r.password = password
	return r.err
}

type promptSequence struct {
	values []string
	err    error
	calls  int
}

func (p *promptSequence) read(string) (string, error) {
	p.calls++
	if p.err != nil {
		return "", p.err
	}
	if len(p.values) == 0 {
		return "", errors.New("no prompt value")
	}
	value := p.values[0]
	p.values = p.values[1:]
	return value, nil
}

func TestRunResetPasswordRequiresEmail(t *testing.T) {
	var stdout, stderr bytes.Buffer
	recorder := &resetPasswordRecorder{}

	code := run([]string{"reset-password", "-password", "password123"}, &stdout, &stderr, cliEnv{resetPassword: recorder.reset})

	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if recorder.called {
		t.Fatal("reset should not be called without email")
	}
	if !strings.Contains(stderr.String(), "email is required") {
		t.Fatalf("expected email error, got %q", stderr.String())
	}
}

func TestRunResetPasswordRejectsShortPassword(t *testing.T) {
	var stdout, stderr bytes.Buffer
	recorder := &resetPasswordRecorder{}

	code := run([]string{"reset-password", "-email", "admin@example.com", "-password", "short"}, &stdout, &stderr, cliEnv{resetPassword: recorder.reset})

	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if recorder.called {
		t.Fatal("reset should not be called for a short password")
	}
	if !strings.Contains(stderr.String(), "password must be at least 8 characters") {
		t.Fatalf("expected password length error, got %q", stderr.String())
	}
}

func TestRunResetPasswordRejectsPromptConfirmationMismatch(t *testing.T) {
	var stdout, stderr bytes.Buffer
	recorder := &resetPasswordRecorder{}
	prompts := &promptSequence{values: []string{"password123", "different123"}}

	code := run([]string{"reset-password", "-email", "admin@example.com"}, &stdout, &stderr, cliEnv{
		resetPassword: recorder.reset,
		readPassword:  prompts.read,
	})

	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if prompts.calls != 2 {
		t.Fatalf("expected two prompts, got %d", prompts.calls)
	}
	if recorder.called {
		t.Fatal("reset should not be called when confirmation mismatches")
	}
	if !strings.Contains(stderr.String(), "password confirmation does not match") {
		t.Fatalf("expected confirmation error, got %q", stderr.String())
	}
}

func TestRunResetPasswordReportsUserNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer
	recorder := &resetPasswordRecorder{err: domain.ErrNotFound}

	code := run([]string{"reset-password", "-email", "missing@example.com", "-password", "password123"}, &stdout, &stderr, cliEnv{resetPassword: recorder.reset})

	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
	if !recorder.called {
		t.Fatal("reset should be called")
	}
	if !strings.Contains(stderr.String(), "user not found: email=missing@example.com") {
		t.Fatalf("expected not found error, got %q", stderr.String())
	}
}

func TestRunResetPasswordSucceedsWithPasswordFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	var gotEmail, gotPassword string

	code := run([]string{"reset-password", "-email", " admin@example.com ", "-password", "password123"}, &stdout, &stderr, cliEnv{
		resetPassword: func(_ context.Context, email, password string) error {
			gotEmail = email
			gotPassword = password
			return nil
		},
	})

	if code != 0 {
		t.Fatalf("expected zero exit, got %d stderr=%q", code, stderr.String())
	}
	if gotEmail != "admin@example.com" || gotPassword != "password123" {
		t.Fatalf("unexpected reset args email=%q password=%q", gotEmail, gotPassword)
	}
	if strings.Contains(stdout.String(), "password123") {
		t.Fatalf("stdout should not leak password: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "password reset: email=admin@example.com") {
		t.Fatalf("expected success output, got %q", stdout.String())
	}
}

func TestResetPasswordUsesAuthServiceAndClearsSessions(t *testing.T) {
	oldHash, err := hasher.Hash("old-password")
	if err != nil {
		t.Fatalf("hash old password: %v", err)
	}
	userRepo := &userRepoFake{
		user: &domain.User{
			ID:           9,
			Username:     "admin",
			Email:        "admin@example.com",
			PasswordHash: oldHash,
			Role:         domain.RoleAdmin,
		},
	}
	sessionRepo := &sessionRepoFake{}

	if err := resetPassword(context.Background(), "admin@example.com", "new-password", userRepo, sessionRepo); err != nil {
		t.Fatalf("resetPassword returned error: %v", err)
	}

	if userRepo.findByEmail != "admin@example.com" {
		t.Fatalf("expected lookup by email, got %q", userRepo.findByEmail)
	}
	if userRepo.updated == nil {
		t.Fatal("expected user update")
	}
	if userRepo.updated.PasswordHash == oldHash {
		t.Fatal("expected password hash to change")
	}
	ok, err := hasher.Verify("new-password", userRepo.updated.PasswordHash)
	if err != nil || !ok {
		t.Fatalf("expected new password to verify, ok=%v err=%v", ok, err)
	}
	if sessionRepo.deletedByUserID != 9 {
		t.Fatalf("expected sessions deleted for user 9, got %d", sessionRepo.deletedByUserID)
	}
}

type userRepoFake struct {
	user        *domain.User
	updated     *domain.User
	findByEmail string
}

func (r *userRepoFake) FindByID(context.Context, uint) (*domain.User, error) {
	if r.user == nil {
		return nil, domain.ErrNotFound
	}
	userCopy := *r.user
	return &userCopy, nil
}

func (r *userRepoFake) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	r.findByEmail = email
	if r.user == nil || r.user.Email != email {
		return nil, domain.ErrNotFound
	}
	userCopy := *r.user
	return &userCopy, nil
}

func (r *userRepoFake) List(context.Context) ([]*domain.User, error) {
	return nil, nil
}

func (r *userRepoFake) Create(context.Context, *domain.User) error {
	return nil
}

func (r *userRepoFake) Update(_ context.Context, user *domain.User) error {
	userCopy := *user
	r.updated = &userCopy
	r.user = &userCopy
	return nil
}

func (r *userRepoFake) Delete(context.Context, uint) error {
	return nil
}

type sessionRepoFake struct {
	deletedByUserID uint
}

func (r *sessionRepoFake) Create(context.Context, *domain.Session) error {
	return nil
}

func (r *sessionRepoFake) FindByID(context.Context, string) (*domain.Session, error) {
	return &domain.Session{ExpiresAt: time.Now().Add(time.Hour)}, nil
}

func (r *sessionRepoFake) Delete(context.Context, string) error {
	return nil
}

func (r *sessionRepoFake) DeleteByUserID(_ context.Context, userID uint) error {
	r.deletedByUserID = userID
	return nil
}

func (r *sessionRepoFake) DeleteExpired(context.Context) error {
	return nil
}
