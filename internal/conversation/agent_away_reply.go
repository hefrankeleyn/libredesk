package conversation

import (
	"database/sql"
	"errors"
	"time"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/stringutil"
)

func (m *Manager) queueAgentAwayReply(conv models.Conversation, receivedAt time.Time) {
	content, ok := m.automation.AgentAwayReply(conv)
	if !ok {
		return
	}
	if err := m.insertAgentAwayReply(conv, receivedAt, content); err != nil {
		m.lo.Error("queuing agent away reply", "conversation_uuid", conv.UUID, "error", err)
	}
}

// The claim and queued message commit together so a failed insert never consumes the reply.
func (m *Manager) insertAgentAwayReply(conv models.Conversation, receivedAt time.Time, content string) error {
	system, err := m.userStore.GetSystemUser()
	if err != nil {
		return err
	}
	rendered := m.RenderStaffTemplate(conv.UUID, system.ID, content)
	tx, err := m.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var round time.Time
	if err := tx.Stmtx(m.q.ActiveAgentAwayRound).Get(&round, receivedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	claim, err := tx.Stmtx(m.q.ClaimAgentAwayReply).Exec(conv.ID, round, stringutil.HTML2Text(rendered))
	if err != nil {
		return err
	}
	claimed, err := claim.RowsAffected()
	if err != nil || claimed == 0 {
		return err
	}
	message := models.Message{
		ConversationID: conv.ID, ConversationUUID: conv.UUID,
		SenderID: system.ID, UploadUserID: system.ID,
		Type: models.MessageOutgoing, SenderType: models.SenderTypeAgent,
		Status: models.MessageStatusPending, Content: rendered, ContentType: models.ContentTypeHTML,
		MessageReceiverID: conv.ContactID, Meta: []byte(`{"is_automated":true}`),
	}
	inline, err := m.InsertMessageTx(tx, &message)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	m.AfterMessageInsert(&message, inline)
	return nil
}
