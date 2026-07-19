package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
)

type aiConfigRepository struct {
	db *sql.DB
}

func NewAIConfigRepository(db *sql.DB) port.AIConfigRepository {
	return &aiConfigRepository{db: db}
}

func (r *aiConfigRepository) ListCredentialRecords(ctx context.Context) ([]domain.AICredentialRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, provider, encrypted_api_key, encryption_nonce, api_key_last_four, created_at, updated_at FROM ai_credential_profiles ORDER BY LOWER(name), id`)
	if err != nil {
		return nil, fmt.Errorf("list AI credentials: %w", err)
	}
	defer rows.Close()
	var records []domain.AICredentialRecord
	for rows.Next() {
		var record domain.AICredentialRecord
		if err := rows.Scan(&record.ID, &record.Name, &record.Provider, &record.EncryptedAPIKey, &record.EncryptionNonce, &record.APIKeyLastFour, &record.CreatedAt, &record.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan AI credential: %w", err)
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *aiConfigRepository) FindCredentialRecord(ctx context.Context, id string) (*domain.AICredentialRecord, error) {
	var record domain.AICredentialRecord
	err := r.db.QueryRowContext(ctx, `SELECT id, name, provider, encrypted_api_key, encryption_nonce, api_key_last_four, created_at, updated_at FROM ai_credential_profiles WHERE id=$1`, id).Scan(
		&record.ID, &record.Name, &record.Provider, &record.EncryptedAPIKey, &record.EncryptionNonce, &record.APIKeyLastFour, &record.CreatedAt, &record.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find AI credential: %w", err)
	}
	return &record, nil
}

func (r *aiConfigRepository) CreateCredential(ctx context.Context, record *domain.AICredentialRecord) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO ai_credential_profiles (id, name, provider, encrypted_api_key, encryption_nonce, api_key_last_four) VALUES ($1,$2,$3,$4,$5,$6) RETURNING created_at, updated_at`,
		record.ID, record.Name, record.Provider, record.EncryptedAPIKey, record.EncryptionNonce, record.APIKeyLastFour,
	).Scan(&record.CreatedAt, &record.UpdatedAt)
	if isUniqueViolation(err) {
		return domain.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create AI credential: %w", err)
	}
	return nil
}

func (r *aiConfigRepository) UpdateCredentialName(ctx context.Context, id, name string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE ai_credential_profiles SET name=$2, updated_at=NOW() WHERE id=$1`, id, name)
	if isUniqueViolation(err) {
		return domain.ErrConflict
	}
	if err != nil {
		return fmt.Errorf("update AI credential name: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *aiConfigRepository) ReplaceCredentialSecret(ctx context.Context, id string, ciphertext, nonce []byte, lastFour string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE ai_credential_profiles SET encrypted_api_key=$2, encryption_nonce=$3, api_key_last_four=$4, updated_at=NOW() WHERE id=$1`, id, ciphertext, nonce, lastFour)
	if err != nil {
		return fmt.Errorf("replace AI credential secret: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *aiConfigRepository) ListAgentConfigs(ctx context.Context) ([]domain.AIAgentConfig, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT c.agent_id, c.credential_profile_id, p.name, p.provider, c.model, c.temperature, c.reasoning, c.request_timeout_seconds, c.max_retries, c.updated_at FROM ai_agent_configs c JOIN ai_credential_profiles p ON p.id=c.credential_profile_id ORDER BY c.agent_id`)
	if err != nil {
		return nil, fmt.Errorf("list AI agent configs: %w", err)
	}
	defer rows.Close()
	var configs []domain.AIAgentConfig
	for rows.Next() {
		var config domain.AIAgentConfig
		if err := rows.Scan(&config.AgentID, &config.CredentialProfileID, &config.CredentialName, &config.Provider, &config.Model, &config.Temperature, &config.Reasoning, &config.RequestTimeoutSeconds, &config.MaxRetries, &config.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan AI agent config: %w", err)
		}
		config.Configured = true
		configs = append(configs, config)
	}
	return configs, rows.Err()
}

func (r *aiConfigRepository) FindAgentConfig(ctx context.Context, agentID string) (*domain.AIAgentConfig, error) {
	var config domain.AIAgentConfig
	err := r.db.QueryRowContext(ctx, `SELECT c.agent_id, c.credential_profile_id, p.name, p.provider, c.model, c.temperature, c.reasoning, c.request_timeout_seconds, c.max_retries, c.updated_at FROM ai_agent_configs c JOIN ai_credential_profiles p ON p.id=c.credential_profile_id WHERE c.agent_id=$1`, agentID).Scan(
		&config.AgentID, &config.CredentialProfileID, &config.CredentialName, &config.Provider, &config.Model, &config.Temperature, &config.Reasoning, &config.RequestTimeoutSeconds, &config.MaxRetries, &config.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find AI agent config: %w", err)
	}
	config.Configured = true
	return &config, nil
}

func (r *aiConfigRepository) UpsertAgentConfig(ctx context.Context, config *domain.AIAgentConfig) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO ai_agent_configs (agent_id, credential_profile_id, model, temperature, reasoning, request_timeout_seconds, max_retries)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (agent_id) DO UPDATE SET credential_profile_id=EXCLUDED.credential_profile_id, model=EXCLUDED.model, temperature=EXCLUDED.temperature, reasoning=EXCLUDED.reasoning, request_timeout_seconds=EXCLUDED.request_timeout_seconds, max_retries=EXCLUDED.max_retries, updated_at=NOW()
		RETURNING updated_at`, config.AgentID, config.CredentialProfileID, config.Model, config.Temperature, config.Reasoning, config.RequestTimeoutSeconds, config.MaxRetries).Scan(&config.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert AI agent config: %w", err)
	}
	return nil
}
