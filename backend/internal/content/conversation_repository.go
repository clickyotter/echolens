package content

import (
	"context"
	"database/sql"
)

type ConversationRecord struct {
	ID         string
	CreatorUID string
	PersonaID  string
	FocusBVID  string
}
type MessageRecord struct {
	ConversationID string
	Role           string
	Content        string
	Provider       string
}
type ConversationRepository struct{ db *sql.DB }

func NewConversationRepository(db *sql.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}
func (r *ConversationRepository) SaveConversation(ctx context.Context, c ConversationRecord) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO conversations(id,creator_uid,persona_id,focus_bvid) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO UPDATE SET updated_at=now()`, c.ID, c.CreatorUID, c.PersonaID, c.FocusBVID)
	return err
}
func (r *ConversationRepository) SaveMessage(ctx context.Context, m MessageRecord) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO conversation_messages(conversation_id,role,content,provider) VALUES($1,$2,$3,$4)`, m.ConversationID, m.Role, m.Content, m.Provider)
	return err
}
func (r *ConversationRepository) ListMessages(ctx context.Context, id string) ([]MessageRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT conversation_id,role,content,COALESCE(provider,'') FROM conversation_messages WHERE conversation_id=$1 ORDER BY created_at ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]MessageRecord, 0)
	for rows.Next() {
		var item MessageRecord
		if err := rows.Scan(&item.ConversationID, &item.Role, &item.Content, &item.Provider); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
