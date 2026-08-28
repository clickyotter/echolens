package storage

import (
	"context"
	"database/sql"
	"fmt"
)

const schema = `CREATE TABLE IF NOT EXISTS creators (uid TEXT PRIMARY KEY, name TEXT NOT NULL, avatar_url TEXT, readiness TEXT NOT NULL DEFAULT 'initializing', created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS videos (bvid TEXT PRIMARY KEY, aid BIGINT, cid BIGINT, creator_uid TEXT NOT NULL REFERENCES creators(uid), title TEXT NOT NULL, duration_seconds INT NOT NULL DEFAULT 0, feedback_count INT NOT NULL DEFAULT 0, score NUMERIC(4,2), status TEXT NOT NULL DEFAULT 'pending', published_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS reports (run_id TEXT PRIMARY KEY, bvid TEXT NOT NULL REFERENCES videos(bvid), score NUMERIC(4,2), summary TEXT NOT NULL, payload JSONB NOT NULL DEFAULT '{}', created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS corpus_artifacts (id BIGSERIAL PRIMARY KEY, bvid TEXT NOT NULL REFERENCES videos(bvid) ON DELETE CASCADE, kind TEXT NOT NULL, source TEXT NOT NULL, content TEXT NOT NULL, content_hash TEXT NOT NULL, collected_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE UNIQUE INDEX IF NOT EXISTS corpus_artifacts_dedupe_idx ON corpus_artifacts(bvid, kind, content_hash);`

func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("schema migration: %w", err)
	}
	return nil
}
