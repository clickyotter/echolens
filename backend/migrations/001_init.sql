CREATE TABLE IF NOT EXISTS ai_provider_accounts (
  id UUID PRIMARY KEY, user_id UUID, provider_type TEXT NOT NULL, display_name TEXT NOT NULL,
  encrypted_api_key BYTEA NOT NULL, key_fingerprint TEXT NOT NULL, base_url TEXT NOT NULL,
  model TEXT NOT NULL, enabled BOOLEAN NOT NULL DEFAULT TRUE, last_error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY, user_id UUID, type TEXT NOT NULL, state TEXT NOT NULL, total INT NOT NULL DEFAULT 0,
  completed INT NOT NULL DEFAULT 0, failed INT NOT NULL DEFAULT 0, payload JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS tasks_user_state_idx ON tasks(user_id, state);
