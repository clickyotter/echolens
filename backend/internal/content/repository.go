package content

import (
	"context"
	"database/sql"
	"encoding/json"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }
func (r *Repository) SaveCreator(ctx context.Context, c Creator) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO creators(uid,name,avatar_url,readiness) VALUES($1,$2,$3,$4) ON CONFLICT(uid) DO UPDATE SET name=EXCLUDED.name,avatar_url=EXCLUDED.avatar_url,readiness=EXCLUDED.readiness,updated_at=now()`, c.UID, c.Name, c.AvatarURL, c.Readiness)
	return err
}
func (r *Repository) SaveVideo(ctx context.Context, v Video) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO videos(bvid,aid,cid,creator_uid,title,duration_seconds,feedback_count,score,status) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(bvid) DO UPDATE SET aid=EXCLUDED.aid,cid=EXCLUDED.cid,title=EXCLUDED.title,feedback_count=EXCLUDED.feedback_count,score=EXCLUDED.score,status=EXCLUDED.status`, v.BVID, v.AID, v.CID, v.CreatorUID, v.Title, v.Duration, v.FeedbackCount, v.Score, v.Status)
	return err
}
func (r *Repository) SaveReport(ctx context.Context, v Report) error {
	payload, _ := json.Marshal(v)
	_, err := r.db.ExecContext(ctx, `INSERT INTO reports(run_id,bvid,score,summary,payload) VALUES($1,$2,$3,$4,$5) ON CONFLICT(run_id) DO UPDATE SET score=EXCLUDED.score,summary=EXCLUDED.summary,payload=EXCLUDED.payload`, v.RunID, v.BVID, v.Score, v.Summary, payload)
	return err
}
