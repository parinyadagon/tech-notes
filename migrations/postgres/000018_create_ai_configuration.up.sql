CREATE TABLE IF NOT EXISTS ai_credential_profiles (
    id                UUID PRIMARY KEY,
    name              VARCHAR(120) NOT NULL,
    provider          VARCHAR(20) NOT NULL CHECK (provider IN ('openai', 'gemini', 'deepseek')),
    encrypted_api_key BYTEA NOT NULL,
    encryption_nonce  BYTEA NOT NULL,
    api_key_last_four VARCHAR(4) NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_credential_profiles_name_lower
    ON ai_credential_profiles (LOWER(name));

CREATE TABLE IF NOT EXISTS ai_agent_configs (
    agent_id                  VARCHAR(32) PRIMARY KEY CHECK (agent_id IN (
        'suggestion', 'brief', 'researcher', 'outline',
        'writer', 'editor', 'reviewer', 'seo'
    )),
    credential_profile_id     UUID NOT NULL,
    model                     VARCHAR(200) NOT NULL,
    temperature               DOUBLE PRECISION NOT NULL DEFAULT 0.7 CHECK (temperature >= 0.0 AND temperature <= 2.0),
    reasoning                 VARCHAR(10) NOT NULL DEFAULT 'off' CHECK (reasoning IN ('off', 'low', 'medium', 'high')),
    request_timeout_seconds   INTEGER NOT NULL DEFAULT 180 CHECK (request_timeout_seconds >= 10 AND request_timeout_seconds <= 600),
    max_retries               INTEGER NOT NULL DEFAULT 2 CHECK (max_retries >= 0 AND max_retries <= 5),
    created_at                TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_ai_agent_configs_credential
        FOREIGN KEY (credential_profile_id) REFERENCES ai_credential_profiles(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_ai_agent_configs_credential_profile_id
    ON ai_agent_configs(credential_profile_id);
