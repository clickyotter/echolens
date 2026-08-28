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

CREATE TABLE IF NOT EXISTS creators (uid TEXT PRIMARY KEY, name TEXT NOT NULL, avatar_url TEXT, readiness TEXT NOT NULL DEFAULT 'initializing', created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS videos (bvid TEXT PRIMARY KEY, aid BIGINT, cid BIGINT, creator_uid TEXT NOT NULL REFERENCES creators(uid), title TEXT NOT NULL, duration_seconds INT NOT NULL DEFAULT 0, feedback_count INT NOT NULL DEFAULT 0, score NUMERIC(4,2), status TEXT NOT NULL DEFAULT 'pending', published_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS videos_creator_idx ON videos(creator_uid, published_at DESC);
CREATE TABLE IF NOT EXISTS reports (run_id TEXT PRIMARY KEY, bvid TEXT NOT NULL REFERENCES videos(bvid), score NUMERIC(4,2), summary TEXT NOT NULL, payload JSONB NOT NULL DEFAULT '{}', created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS personas (persona_id TEXT NOT NULL, creator_uid TEXT NOT NULL REFERENCES creators(uid), name TEXT NOT NULL, share NUMERIC(5,4) NOT NULL DEFAULT 0, payload JSONB NOT NULL DEFAULT '{}', PRIMARY KEY(persona_id, creator_uid));
CREATE TABLE IF NOT EXISTS conversations (id TEXT PRIMARY KEY, creator_uid TEXT NOT NULL REFERENCES creators(uid), persona_id TEXT NOT NULL, focus_bvid TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS conversation_messages (id BIGSERIAL PRIMARY KEY, conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE, role TEXT NOT NULL, content TEXT NOT NULL, provider TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS conversation_messages_idx ON conversation_messages(conversation_id, created_at);
CREATE TABLE IF NOT EXISTS corpus_artifacts (id BIGSERIAL PRIMARY KEY, bvid TEXT NOT NULL REFERENCES videos(bvid) ON DELETE CASCADE, kind TEXT NOT NULL, source TEXT NOT NULL, content TEXT NOT NULL, content_hash TEXT NOT NULL, collected_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE UNIQUE INDEX IF NOT EXISTS corpus_artifacts_dedupe_idx ON corpus_artifacts(bvid, kind, content_hash);
CREATE INDEX IF NOT EXISTS corpus_artifacts_video_kind_idx ON corpus_artifacts(bvid, kind, collected_at DESC);
