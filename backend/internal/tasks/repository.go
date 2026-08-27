package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }
func (r *Repository) Save(ctx context.Context, p Progress) error {
	payload, _ := json.Marshal(p)
	_, err := r.db.ExecContext(ctx, `INSERT INTO tasks(id,type,state,total,completed,failed,payload) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(id) DO UPDATE SET state=EXCLUDED.state,completed=EXCLUDED.completed,failed=EXCLUDED.failed,payload=EXCLUDED.payload,updated_at=now()`, p.ID, p.Type, p.State, p.Total, p.Completed, p.Failed, payload)
	return err
}
func (r *Repository) Get(ctx context.Context, id string) (Progress, error) {
	var p Progress
	var payload []byte
	err := r.db.QueryRowContext(ctx, `SELECT type,state,total,completed,failed,payload FROM tasks WHERE id=$1`, id).Scan(&p.Type, &p.State, &p.Total, &p.Completed, &p.Failed, &payload)
	if err != nil {
		return p, err
	}
	_ = json.Unmarshal(payload, &p)
	p.ID = id
	return p, nil
}
func (r *Repository) Touch(_ context.Context, _ time.Time) error { return nil }
