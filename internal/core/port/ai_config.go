package port

import (
	"context"
	"time"

	"tech-notes/internal/core/domain"
)

type AIConfigService interface {
	ListCredentials(ctx context.Context) ([]domain.AICredentialProfile, error)
	StartCredentialTest(ctx context.Context, input domain.StartCredentialTestInput) (*domain.AIConfigTestResult, error)
	TestCredentialProfile(ctx context.Context, id string, userID uint) (*domain.AIConfigTestResult, error)
	CreateCredential(ctx context.Context, name, testID string, userID uint) (*domain.AICredentialProfile, error)
	UpdateCredentialName(ctx context.Context, id, name string) (*domain.AICredentialProfile, error)
	ReplaceCredential(ctx context.Context, id, testID string, userID uint) (*domain.AICredentialProfile, error)
	ListAgentConfigs(ctx context.Context) ([]domain.AIAgentConfig, error)
	StartAgentConfigTest(ctx context.Context, input domain.StartAgentConfigTestInput) (*domain.AIConfigTestResult, error)
	SaveAgentConfig(ctx context.Context, agentID, testID string, userID uint) (*domain.AIAgentConfig, error)
	RuntimeConfig(ctx context.Context) (*domain.AIRuntimeConfig, error)
	TestCandidate(ctx context.Context, testID string) (*domain.AIConfigTestCandidate, error)
}

type AIConfigRepository interface {
	ListCredentialRecords(ctx context.Context) ([]domain.AICredentialRecord, error)
	FindCredentialRecord(ctx context.Context, id string) (*domain.AICredentialRecord, error)
	CreateCredential(ctx context.Context, record *domain.AICredentialRecord) error
	UpdateCredentialName(ctx context.Context, id, name string) error
	ReplaceCredentialSecret(ctx context.Context, id string, ciphertext, nonce []byte, lastFour string) error
	ListAgentConfigs(ctx context.Context) ([]domain.AIAgentConfig, error)
	FindAgentConfig(ctx context.Context, agentID string) (*domain.AIAgentConfig, error)
	UpsertAgentConfig(ctx context.Context, config *domain.AIAgentConfig) error
}

type AIConfigTester interface {
	TestAIConfig(ctx context.Context, request domain.AIConfigTestRequest, timeout time.Duration) (*domain.AIConfigTestResult, error)
}

type SecretCipher interface {
	Encrypt(plaintext string, associatedData []byte) (ciphertext, nonce []byte, err error)
	Decrypt(ciphertext, nonce, associatedData []byte) (string, error)
}
