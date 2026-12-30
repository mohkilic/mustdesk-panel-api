package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
)

const maxNoteLength = 1000

func (as *AuditService) lastConn(peerId, sessionId string, connType int) (*model.AuditConn, error) {
	if peerId == "" || sessionId == "" || sessionId == "0" {
		return nil, gorm.ErrRecordNotFound
	}
	conn := &model.AuditConn{}
	// A reconnect keeps the session number, so the newest record is the current connection.
	err := DB.Where("peer_id = ? and session_id = ? and type = ?", peerId, sessionId, connType).Last(conn).Error
	return conn, err
}

func setNote(conn *model.AuditConn, note string) error {
	note = strings.TrimSpace(note)
	if r := []rune(note); len(r) > maxNoteLength {
		note = string(r[:maxNoteLength])
	}
	return DB.Model(conn).Update("note", note).Error
}

// SetConnNote stores the note written during a remote control connection.
func (as *AuditService) SetConnNote(peerId, sessionId, note string) error {
	conn, err := as.lastConn(peerId, sessionId, 0)
	if err != nil {
		return err
	}
	return setNote(conn, note)
}

// ConnNoteRef is empty until the customer has reported the connection.
// It holds the session number so that other connections cannot be guessed from it.
func (as *AuditService) ConnNoteRef(peerId, sessionId string, connType int) (string, error) {
	conn, err := as.lastConn(peerId, sessionId, connType)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d-%s", conn.Id, conn.SessionId), nil
}

func (as *AuditService) SetConnNoteByRef(ref, note string) error {
	id, sessionId, ok := strings.Cut(ref, "-")
	if !ok || sessionId == "" || sessionId == "0" {
		return gorm.ErrRecordNotFound
	}
	conn := &model.AuditConn{}
	if err := DB.Where("id = ? and session_id = ?", id, sessionId).First(conn).Error; err != nil {
		return err
	}
	return setNote(conn, note)
}