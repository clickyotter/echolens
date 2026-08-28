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
