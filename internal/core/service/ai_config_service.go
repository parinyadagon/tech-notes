package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

const aiConfigTestTTL = 10 * time.Minute

type aiConfigTestSession struct {
	ID        string
	Type      domain.AIConfigTestType
	UserID    uint
	TargetID  string
	Provider  domain.AIProvider
	APIKey    string
	AgentID   string
	Agent     domain.SaveAIAgentConfigInput
	Hash      string
	Status    string
	ExpiresAt time.Time
}

type aiConfigService struct {
	repo        port.AIConfigRepository
	cipher      port.SecretCipher
	tester      port.AIConfigTester
	testTimeout time.Duration
	now         func() time.Time
	mu          sync.Mutex
	tests       map[string]*aiConfigTestSession
}

func NewAIConfigService(repo port.AIConfigRepository, cipher port.SecretCipher, tester port.AIConfigTester, testTimeout time.Duration) port.AIConfigService {
	if testTimeout <= 0 {
		testTimeout = 60 * time.Second
	}
	return &aiConfigService{
		repo: repo, cipher: cipher, tester: tester, testTimeout: testTimeout,
		now: time.Now, tests: make(map[string]*aiConfigTestSession),
	}
}

func (s *aiConfigService) ListCredentials(ctx context.Context) ([]domain.AICredentialProfile, error) {
	records, err := s.repo.ListCredentialRecords(ctx)
	if err != nil {
		return nil, err
	}
	profiles := make([]domain.AICredentialProfile, 0, len(records))
	for _, record := range records {
		profiles = append(profiles, record.Public())
	}
	return profiles, nil
}

func (s *aiConfigService) StartCredentialTest(ctx context.Context, input domain.StartCredentialTestInput) (*domain.AIConfigTestResult, error) {
	input.APIKey = strings.TrimSpace(input.APIKey)
	if !input.Provider.IsValid() || input.APIKey == "" {
		return nil, domain.ErrInvalidInput
	}
	if input.TargetID != "" {
		record, err := s.repo.FindCredentialRecord(ctx, input.TargetID)
		if err != nil {
			return nil, err
		}
		input.Provider = record.Provider
	}
	session := &aiConfigTestSession{
		ID: uuid.NewString(), Type: domain.AIConfigTestCredential, UserID: input.UserID,
		TargetID: input.TargetID, Provider: input.Provider, APIKey: input.APIKey,
		Status: "pending", ExpiresAt: s.now().Add(aiConfigTestTTL),
	}
	session.Hash = testSessionHash(session)
	s.putTest(session)
	result, err := s.runTest(ctx, session)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *aiConfigService) TestCredentialProfile(ctx context.Context, id string, userID uint) (*domain.AIConfigTestResult, error) {
	record, err := s.repo.FindCredentialRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptCredential(record)
	if err != nil {
		return nil, err
	}
	return s.StartCredentialTest(ctx, domain.StartCredentialTestInput{
		Provider: record.Provider,
		APIKey:   apiKey,
		UserID:   userID,
		TargetID: id,
	})
}

func (s *aiConfigService) CreateCredential(ctx context.Context, name, testID string, userID uint) (*domain.AICredentialProfile, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 {
		return nil, domain.ErrInvalidInput
	}
	session, err := s.consumeTest(testID, userID, domain.AIConfigTestCredential, "")
	if err != nil {
		return nil, err
	}
	id := uuid.NewString()
	ciphertext, nonce, err := s.cipher.Encrypt(session.APIKey, credentialAAD(id, session.Provider))
	if err != nil {
		return nil, err
	}
	record := &domain.AICredentialRecord{
		ID: id, Name: name, Provider: session.Provider,
		EncryptedAPIKey: ciphertext, EncryptionNonce: nonce,
		APIKeyLastFour: lastFour(session.APIKey),
	}
	if err := s.repo.CreateCredential(ctx, record); err != nil {
		return nil, err
	}
	profile := record.Public()
	return &profile, nil
}

func (s *aiConfigService) UpdateCredentialName(ctx context.Context, id, name string) (*domain.AICredentialProfile, error) {
	name = strings.TrimSpace(name)
	if id == "" || name == "" || len(name) > 120 {
		return nil, domain.ErrInvalidInput
	}
	if err := s.repo.UpdateCredentialName(ctx, id, name); err != nil {
		return nil, err
	}
	record, err := s.repo.FindCredentialRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	profile := record.Public()
	return &profile, nil
}

func (s *aiConfigService) ReplaceCredential(ctx context.Context, id, testID string, userID uint) (*domain.AICredentialProfile, error) {
	record, err := s.repo.FindCredentialRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	session, err := s.consumeTest(testID, userID, domain.AIConfigTestCredential, id)
	if err != nil {
		return nil, err
	}
	if session.Provider != record.Provider {
		return nil, domain.ErrInvalidInput
	}
	ciphertext, nonce, err := s.cipher.Encrypt(session.APIKey, credentialAAD(record.ID, record.Provider))
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceCredentialSecret(ctx, id, ciphertext, nonce, lastFour(session.APIKey)); err != nil {
		return nil, err
	}
	record, err = s.repo.FindCredentialRecord(ctx, id)
	if err != nil {
		return nil, err
	}
	profile := record.Public()
	return &profile, nil
}

func (s *aiConfigService) ListAgentConfigs(ctx context.Context) ([]domain.AIAgentConfig, error) {
	configured, err := s.repo.ListAgentConfigs(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]domain.AIAgentConfig, len(configured))
	for _, config := range configured {
		byID[config.AgentID] = config
	}
	result := make([]domain.AIAgentConfig, 0, len(domain.AIAgentIDs))
	for _, id := range domain.AIAgentIDs {
		config, ok := byID[id]
		if !ok {
			config = domain.AIAgentConfig{
				AgentID: id, Temperature: 0.7, Reasoning: domain.AIReasoningOff,
				RequestTimeoutSeconds: 180, MaxRetries: 2,
			}
		}
		result = append(result, config)
	}
	return result, nil
}

func (s *aiConfigService) StartAgentConfigTest(ctx context.Context, input domain.StartAgentConfigTestInput) (*domain.AIConfigTestResult, error) {
	input.AgentID = strings.TrimSpace(input.AgentID)
	input.Config.Model = strings.TrimSpace(input.Config.Model)
	if err := validateAgentConfig(input.AgentID, input.Config); err != nil {
		return nil, err
	}
	if _, err := s.repo.FindCredentialRecord(ctx, input.Config.CredentialProfileID); err != nil {
		return nil, err
	}
	session := &aiConfigTestSession{
		ID: uuid.NewString(), Type: domain.AIConfigTestAgent, UserID: input.UserID,
		TargetID: input.AgentID, AgentID: input.AgentID, Agent: input.Config,
		Status: "pending", ExpiresAt: s.now().Add(aiConfigTestTTL),
	}
	session.Hash = testSessionHash(session)
	s.putTest(session)
	return s.runTest(ctx, session)
}

func (s *aiConfigService) SaveAgentConfig(ctx context.Context, agentID, testID string, userID uint) (*domain.AIAgentConfig, error) {
	session, err := s.consumeTest(testID, userID, domain.AIConfigTestAgent, agentID)
	if err != nil {
		return nil, err
	}
	if err := validateAgentConfig(agentID, session.Agent); err != nil {
		return nil, err
	}
	config := &domain.AIAgentConfig{
		AgentID: agentID, CredentialProfileID: session.Agent.CredentialProfileID,
		Model: session.Agent.Model, Temperature: session.Agent.Temperature,
		Reasoning: session.Agent.Reasoning, RequestTimeoutSeconds: session.Agent.RequestTimeoutSeconds,
		MaxRetries: session.Agent.MaxRetries, Configured: true,
	}
	if err := s.repo.UpsertAgentConfig(ctx, config); err != nil {
		return nil, err
	}
	return s.repo.FindAgentConfig(ctx, agentID)
}

func (s *aiConfigService) RuntimeConfig(ctx context.Context) (*domain.AIRuntimeConfig, error) {
	configs, err := s.repo.ListAgentConfigs(ctx)
	if err != nil {
		return nil, err
	}
	if len(configs) != len(domain.AIAgentIDs) {
		return nil, domain.ErrAIConfigIncomplete
	}
	byID := make(map[string]domain.AIAgentConfig, len(configs))
	for _, config := range configs {
		byID[config.AgentID] = config
	}
	response := &domain.AIRuntimeConfig{
		SchemaVersion: domain.AIConfigSchemaVersion,
		Credentials:   make(map[string]domain.AIConfigCredential),
		Agents:        make(map[string]domain.AIConfigRuntimeAgent),
	}
	for _, agentID := range domain.AIAgentIDs {
		config, ok := byID[agentID]
		if !ok {
			return nil, domain.ErrAIConfigIncomplete
		}
		if _, ok := response.Credentials[config.CredentialProfileID]; !ok {
			record, err := s.repo.FindCredentialRecord(ctx, config.CredentialProfileID)
			if err != nil {
				return nil, err
			}
			apiKey, err := s.decryptCredential(record)
			if err != nil {
				return nil, err
			}
			response.Credentials[record.ID] = domain.AIConfigCredential{Provider: record.Provider, APIKey: apiKey}
		}
		response.Agents[agentID] = runtimeAgent(config)
	}
	return response, nil
}

func (s *aiConfigService) TestCandidate(ctx context.Context, testID string) (*domain.AIConfigTestCandidate, error) {
	session, err := s.getTest(testID)
	if err != nil {
		return nil, err
	}
	candidate := &domain.AIConfigTestCandidate{
		SchemaVersion: domain.AIConfigSchemaVersion, TestID: session.ID, TestType: session.Type,
	}
	if session.Type == domain.AIConfigTestCredential {
		candidate.Credential = domain.AIConfigCredential{Provider: session.Provider, APIKey: session.APIKey}
		return candidate, nil
	}
	record, err := s.repo.FindCredentialRecord(ctx, session.Agent.CredentialProfileID)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptCredential(record)
	if err != nil {
		return nil, err
	}
	agent := domain.AIConfigRuntimeAgent{
		CredentialProfileID: session.Agent.CredentialProfileID,
		Model:               session.Agent.Model, Temperature: session.Agent.Temperature,
		Reasoning: session.Agent.Reasoning, RequestTimeoutSeconds: session.Agent.RequestTimeoutSeconds,
		MaxRetries: session.Agent.MaxRetries,
	}
	candidate.Credential = domain.AIConfigCredential{Provider: record.Provider, APIKey: apiKey}
	candidate.Agent = &agent
	return candidate, nil
}

func (s *aiConfigService) runTest(ctx context.Context, session *aiConfigTestSession) (*domain.AIConfigTestResult, error) {
	if s.tester == nil {
		return nil, fmt.Errorf("%w: AI configuration tester unavailable", domain.ErrUpstream)
	}
	result, err := s.tester.TestAIConfig(ctx, domain.AIConfigTestRequest{
		SchemaVersion: domain.AIConfigSchemaVersion, TestID: session.ID, TestType: session.Type,
	}, s.testTimeout)
	if err != nil {
		return nil, err
	}
	if result == nil || result.TestID != session.ID || result.SchemaVersion != domain.AIConfigSchemaVersion {
		return nil, fmt.Errorf("%w: invalid AI configuration test response", domain.ErrUpstream)
	}
	s.mu.Lock()
	if current := s.tests[session.ID]; current != nil {
		current.Status = result.Status
	}
	s.mu.Unlock()
	return result, nil
}

func (s *aiConfigService) putTest(session *aiConfigTestSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneTestsLocked()
	s.tests[session.ID] = session
}

func (s *aiConfigService) getTest(id string) (*aiConfigTestSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneTestsLocked()
	session := s.tests[id]
	if session == nil {
		return nil, domain.ErrAIConfigTestExpired
	}
	copy := *session
	return &copy, nil
}

func (s *aiConfigService) consumeTest(id string, userID uint, kind domain.AIConfigTestType, targetID string) (*aiConfigTestSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneTestsLocked()
	session := s.tests[id]
	if session == nil {
		return nil, domain.ErrAIConfigTestExpired
	}
	if session.UserID != userID || session.Type != kind || session.TargetID != targetID || session.Status != "passed" || session.Hash != testSessionHash(session) {
		return nil, domain.ErrInvalidInput
	}
	delete(s.tests, id)
	copy := *session
	return &copy, nil
}

func (s *aiConfigService) pruneTestsLocked() {
	now := s.now()
	for id, session := range s.tests {
		if !session.ExpiresAt.After(now) {
			delete(s.tests, id)
		}
	}
}

func (s *aiConfigService) decryptCredential(record *domain.AICredentialRecord) (string, error) {
	return s.cipher.Decrypt(record.EncryptedAPIKey, record.EncryptionNonce, credentialAAD(record.ID, record.Provider))
}

func validateAgentConfig(agentID string, input domain.SaveAIAgentConfigInput) error {
	if !domain.IsAIAgentID(agentID) || strings.TrimSpace(input.CredentialProfileID) == "" || strings.TrimSpace(input.Model) == "" || len(input.Model) > 200 {
		return domain.ErrInvalidInput
	}
	if input.Temperature < 0 || input.Temperature > 2 || !input.Reasoning.IsValid() || input.RequestTimeoutSeconds < 10 || input.RequestTimeoutSeconds > 600 || input.MaxRetries < 0 || input.MaxRetries > 5 {
		return domain.ErrInvalidInput
	}
	return nil
}

func runtimeAgent(config domain.AIAgentConfig) domain.AIConfigRuntimeAgent {
	return domain.AIConfigRuntimeAgent{
		CredentialProfileID: config.CredentialProfileID, Model: config.Model,
		Temperature: config.Temperature, Reasoning: config.Reasoning,
		RequestTimeoutSeconds: config.RequestTimeoutSeconds, MaxRetries: config.MaxRetries,
	}
}

func credentialAAD(id string, provider domain.AIProvider) []byte {
	return []byte(id + ":" + string(provider))
}

func lastFour(value string) string {
	if len(value) <= 4 {
		return value
	}
	return value[len(value)-4:]
}

func testSessionHash(session *aiConfigTestSession) string {
	payload, _ := json.Marshal(struct {
		Type     domain.AIConfigTestType
		UserID   uint
		TargetID string
		Provider domain.AIProvider
		APIKey   string
		AgentID  string
		Agent    domain.SaveAIAgentConfigInput
	}{session.Type, session.UserID, session.TargetID, session.Provider, session.APIKey, session.AgentID, session.Agent})
	digest := sha256.Sum256(payload)
	return hex.EncodeToString(digest[:])
}
