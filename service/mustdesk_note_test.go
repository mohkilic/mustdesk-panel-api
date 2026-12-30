package service

import (
	"testing"

	"github.com/lejianwen/rustdesk-api/v2/model"
)

func noteOf(t *testing.T, id uint) string {
	t.Helper()
	return AllService.AuditService.ConnInfoById(id).Note
}

func TestNoteIsStoredOnTheCurrentConnection(t *testing.T) {
	newListingDB(t)
	as := AllService.AuditService
	old := &model.AuditConn{PeerId: "KASA1", ConnId: 1001, SessionId: "77", CloseTime: 5}
	now := &model.AuditConn{PeerId: "KASA1", ConnId: 1001, SessionId: "77"}
	files := &model.AuditConn{PeerId: "KASA1", ConnId: 1002, SessionId: "77", Type: 1}
	for _, c := range []*model.AuditConn{old, now, files} {
		if err := as.CreateAuditConn(c); err != nil {
			t.Fatal(err)
		}
	}
	if got := as.InfoByPeerIdAndConnId("KASA1", 1001).Id; got != now.Id {
		t.Errorf("reused connection number found record %d, want %d", got, now.Id)
	}
	if err := as.SetConnNote("KASA1", "77", "Yazıcı ayarlandı"); err != nil {
		t.Fatal(err)
	}
	if noteOf(t, now.Id) != "Yazıcı ayarlandı" || noteOf(t, old.Id) != "" || noteOf(t, files.Id) != "" {
		t.Error("the note is not on the current connection only")
	}
	if err := as.SetConnNote("KASA1", "78", "x"); err == nil {
		t.Error("a note for an unknown connection was accepted")
	}

	ref, err := as.ConnNoteRef("KASA1", "77", 0)
	if err != nil || ref == "" {
		t.Fatalf("ref %q, err %v", ref, err)
	}
	if err := as.SetConnNoteByRef(ref, "İş bitti"); err != nil {
		t.Fatal(err)
	}
	if got := noteOf(t, now.Id); got != "İş bitti" {
		t.Errorf("note is %q", got)
	}
	if err := as.SetConnNoteByRef("1-99", "x"); err == nil {
		t.Error("a wrong reference was accepted")
	}
	if ref, err := as.ConnNoteRef("KASA1", "78", 0); err != nil || ref != "" {
		t.Errorf("unknown connection: ref %q, err %v", ref, err)
	}
}

func TestNoteColumnIsAddedToAnExistingDatabase(t *testing.T) {
	newListingDB(t)
	if err := DB.Migrator().DropColumn(&model.AuditConn{}, "note"); err != nil {
		t.Fatal(err)
	}
	if err := DB.Exec("insert into audit_conns (peer_id, session_id) values ('KASA1', '77')").Error; err != nil {
		t.Fatal(err)
	}
	if err := DB.AutoMigrate(&model.AuditConn{}); err != nil {
		t.Fatal(err)
	}
	if err := AllService.AuditService.SetConnNote("KASA1", "77", "not"); err != nil {
		t.Fatal(err)
	}
}