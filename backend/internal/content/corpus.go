package content

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"
)

type CorpusArtifact struct {
	ID          int64     `json:"id"`
	BVID        string    `json:"bvid"`
	Kind        string    `json:"kind"`
	Source      string    `json:"source"`
	Content     string    `json:"content"`
	ContentHash string    `json:"contentHash"`
	CollectedAt time.Time `json:"collectedAt"`
}

func NewCorpusArtifact(bvid, kind, source, text string) CorpusArtifact {
	sum := sha256.Sum256([]byte(text))
	return CorpusArtifact{BVID: bvid, Kind: kind, Source: source, Content: text, ContentHash: hex.EncodeToString(sum[:])}
}

type CorpusRepository struct{ db *sql.DB }

func NewCorpusRepository(db *sql.DB) *CorpusRepository { return &CorpusRepository{db: db} }
func (r *CorpusRepository) Save(ctx context.Context, a CorpusArtifact) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO corpus_artifacts(bvid,kind,source,content,content_hash) VALUES($1,$2,$3,$4,$5) ON CONFLICT(bvid,kind,content_hash) DO NOTHING`, a.BVID, a.Kind, a.Source, a.Content, a.ContentHash)
	return err
}
func (r *CorpusRepository) List(ctx context.Context, bvid, kind string) ([]CorpusArtifact, error) {
	query := `SELECT id,bvid,kind,source,content,content_hash,collected_at FROM corpus_artifacts WHERE bvid=$1`
	args := []any{bvid}
	if kind != "" {
		query += " AND kind=$2"
		args = append(args, kind)
	}
	query += " ORDER BY collected_at DESC LIMIT 1000"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CorpusArtifact, 0)
	for rows.Next() {
		var item CorpusArtifact
		if err := rows.Scan(&item.ID, &item.BVID, &item.Kind, &item.Source, &item.Content, &item.ContentHash, &item.CollectedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
