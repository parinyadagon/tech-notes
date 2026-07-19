package service

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"tech-notes/internal/core/domain"
)

type aiConfigRepoStub struct {
	credential domain.AICredentialRecord
	agent      *domain.AIAgentConfig
}

func (r *aiConfigRepoStub) ListCredentialRecords(context.Context) ([]domain.AICredentialRecord, error) {
	return []domain.AICredentialRecord{r.credential}, nil
}
func (r *aiConfigRepoStub) FindCredentialRecord(_ context.Context, id string) (*domain.AICredentialRecord, error) {
	if id != r.credential.ID {
		return nil, domain.ErrNotFound
	}
	record := r.credential
	return &record, nil
}
func (r *aiConfigRepoStub) CreateCredential(_ context.Context, record *domain.AICredentialRecord) error {
	r.credential = *record
	return nil
}
func (r *aiConfigRepoStub) UpdateCredentialName(_ context.Context, _ string, name string) error {
	r.credential.Name = name
	return nil
}
func (r *aiConfigRepoStub) ReplaceCredentialSecret(_ context.Context, _ string, ciphertext, nonce []byte, lastFour string) error {
	r.credential.EncryptedAPIKey = ciphertext
	r.credential.EncryptionNonce = nonce
	r.credential.APIKeyLastFour = lastFour
	return nil
}
func (r *aiConfigRepoStub) ListAgentConfigs(context.Context) ([]domain.AIAgentConfig, error) {
	if r.agent == nil {
		return nil, nil
	}
	return []domain.AIAgentConfig{*r.agent}, nil
}
func (r *aiConfigRepoStub) FindAgentConfig(_ context.Context, id string) (*domain.AIAgentConfig, error) {
	if r.agent == nil || r.agent.AgentID != id {
		return nil, domain.ErrNotFound
	}
	copy := *r.agent
	return &copy, nil
}
func (r *aiConfigRepoStub) UpsertAgentConfig(_ context.Context, config *domain.AIAgentConfig) error {
	copy := *config
	r.agent = &copy
	return nil
}

type aiConfigTesterStub struct{}

func (aiConfigTesterStub) TestAIConfig(_ context.Context, request domain.AIConfigTestRequest, _ time.Duration) (*domain.AIConfigTestResult, error) {
	return &domain.AIConfigTestResult{
		SchemaVersion: domain.AIConfigSchemaVersion,
		TestID:        request.TestID,
		Status:        "passed",
	}, nil
}

func newAIConfigTestService(t *testing.T) (*aiConfigService, *aiConfigRepoStub) {
	t.Helper()
	cipher, err := NewAIConfigCipher(base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	if err != nil {
		t.Fatal(err)
	}
	credentialID := "00000000-0000-0000-0000-000000000001"
	ciphertext, nonce, err := cipher.Encrypt("sk-existing", credentialAAD(credentialID, domain.AIProviderOpenAI))
	if err != nil {
		t.Fatal(err)
	}
	repo := &aiConfigRepoStub{credential: domain.AICredentialRecord{
		ID: credentialID, Name: "production", Provider: domain.AIProviderOpenAI,
		EncryptedAPIKey: ciphertext, EncryptionNonce: nonce, APIKeyLastFour: "ting",
	}}
	return NewAIConfigService(repo, cipher, aiConfigTesterStub{}, time.Second).(*aiConfigService), repo
}

func TestAgentConfigTestIsSingleUse(t *testing.T) {
	service, repo := newAIConfigTestService(t)
	input := domain.StartAgentConfigTestInput{
		AgentID: "writer", UserID: 42,
		Config: domain.SaveAIAgentConfigInput{
			CredentialProfileID: repo.credential.ID, Model: "gpt-5-mini", Temperature: 0.7,
			Reasoning: domain.AIReasoningOff, RequestTimeoutSeconds: 180, MaxRetries: 2,
		},
	}
	result, err := service.StartAgentConfigTest(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAgentConfig(context.Background(), "writer", result.TestID, 42); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAgentConfig(context.Background(), "writer", result.TestID, 42); !errors.Is(err, domain.ErrAIConfigTestExpired) {
		t.Fatalf("expected consumed test session, got %v", err)
	}
}

func TestRuntimeConfigFailsClosedWhenAgentRegistryIncomplete(t *testing.T) {
	service, _ := newAIConfigTestService(t)
	if _, err := service.RuntimeConfig(context.Background()); !errors.Is(err, domain.ErrAIConfigIncomplete) {
		t.Fatalf("expected incomplete configuration, got %v", err)
	}
}
