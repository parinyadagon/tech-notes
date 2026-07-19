package domain

import "time"

const AIConfigSchemaVersion = "article-config.v1"

type AIProvider string

const (
	AIProviderOpenAI   AIProvider = "openai"
	AIProviderGemini   AIProvider = "gemini"
	AIProviderDeepSeek AIProvider = "deepseek"
)

func (p AIProvider) IsValid() bool {
	return p == AIProviderOpenAI || p == AIProviderGemini || p == AIProviderDeepSeek
}

type AIReasoning string

const (
	AIReasoningOff    AIReasoning = "off"
	AIReasoningLow    AIReasoning = "low"
	AIReasoningMedium AIReasoning = "medium"
	AIReasoningHigh   AIReasoning = "high"
)

func (r AIReasoning) IsValid() bool {
	return r == AIReasoningOff || r == AIReasoningLow || r == AIReasoningMedium || r == AIReasoningHigh
}

var AIAgentIDs = []string{
	"suggestion",
	"brief",
	"researcher",
	"outline",
	"writer",
	"editor",
	"reviewer",
	"seo",
}

func IsAIAgentID(value string) bool {
	for _, id := range AIAgentIDs {
		if value == id {
			return true
		}
	}
	return false
}

type AICredentialProfile struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Provider     AIProvider `json:"provider"`
	MaskedAPIKey string     `json:"masked_api_key"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type AICredentialRecord struct {
	ID              string
	Name            string
	Provider        AIProvider
	EncryptedAPIKey []byte
	EncryptionNonce []byte
	APIKeyLastFour  string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (r AICredentialRecord) Public() AICredentialProfile {
	return AICredentialProfile{
		ID:           r.ID,
		Name:         r.Name,
		Provider:     r.Provider,
		MaskedAPIKey: "••••••••" + r.APIKeyLastFour,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

type AIAgentConfig struct {
	AgentID               string      `json:"agent_id"`
	CredentialProfileID   string      `json:"credential_profile_id"`
	CredentialName        string      `json:"credential_name,omitempty"`
	Provider              AIProvider  `json:"provider,omitempty"`
	Model                 string      `json:"model"`
	Temperature           float64     `json:"temperature"`
	Reasoning             AIReasoning `json:"reasoning"`
	RequestTimeoutSeconds int         `json:"request_timeout_seconds"`
	MaxRetries            int         `json:"max_retries"`
	Configured            bool        `json:"configured"`
	UpdatedAt             time.Time   `json:"updated_at,omitempty"`
}

type SaveAIAgentConfigInput struct {
	CredentialProfileID   string      `json:"credential_profile_id"`
	Model                 string      `json:"model"`
	Temperature           float64     `json:"temperature"`
	Reasoning             AIReasoning `json:"reasoning"`
	RequestTimeoutSeconds int         `json:"request_timeout_seconds"`
	MaxRetries            int         `json:"max_retries"`
}

type AIConfigTestType string

const (
	AIConfigTestCredential AIConfigTestType = "credential"
	AIConfigTestAgent      AIConfigTestType = "agent"
)

type AIConfigTestRequest struct {
	SchemaVersion string           `json:"schema_version"`
	TestID        string           `json:"test_id"`
	TestType      AIConfigTestType `json:"test_type"`
}

type AIConfigTestResult struct {
	SchemaVersion string `json:"schema_version"`
	TestID        string `json:"test_id"`
	Status        string `json:"status"`
	ErrorCode     string `json:"error_code"`
	Error         string `json:"error"`
}

type AIConfigCredential struct {
	Provider AIProvider `json:"provider"`
	APIKey   string     `json:"api_key"`
}

type AIConfigRuntimeAgent struct {
	CredentialProfileID   string      `json:"credential_profile_id"`
	Model                 string      `json:"model"`
	Temperature           float64     `json:"temperature"`
	Reasoning             AIReasoning `json:"reasoning"`
	RequestTimeoutSeconds int         `json:"request_timeout_seconds"`
	MaxRetries            int         `json:"max_retries"`
}

type AIRuntimeConfig struct {
	SchemaVersion string                          `json:"schema_version"`
	Credentials   map[string]AIConfigCredential   `json:"credentials"`
	Agents        map[string]AIConfigRuntimeAgent `json:"agents"`
}

type AIConfigTestCandidate struct {
	SchemaVersion string                `json:"schema_version"`
	TestID        string                `json:"test_id"`
	TestType      AIConfigTestType      `json:"test_type"`
	Credential    AIConfigCredential    `json:"credential"`
	Agent         *AIConfigRuntimeAgent `json:"agent,omitempty"`
}

type StartCredentialTestInput struct {
	Provider AIProvider
	APIKey   string
	UserID   uint
	TargetID string
}

type StartAgentConfigTestInput struct {
	AgentID string
	Config  SaveAIAgentConfigInput
	UserID  uint
}
