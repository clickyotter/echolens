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
