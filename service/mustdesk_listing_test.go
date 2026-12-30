package service

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newListingDB(t *testing.T) *AddressBookService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Peer{}, &model.Tag{}, &model.AddressBook{},
		&model.AddressBookCollection{}, &model.AddressBookCollectionRule{}, &model.AuditConn{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if conn, err := db.DB(); err == nil {
			conn.Close()
		}
	})
	New(nil, db, nil, nil, nil)
	yes := true
	if err := db.Create(&model.User{Username: "admin", IsAdmin: &yes, Status: model.COMMON_STATUS_ENABLE, GroupId: 1}).Error; err != nil {
		t.Fatal(err)
	}
	return AllService.AddressBookService
}

func report(t *testing.T, s *AddressBookService, p *PresetPeer) {
	t.Helper()
	if err := DB.Create(&model.Peer{Id: p.Id, Uuid: p.Uuid, Hostname: p.Hostname, LastOnlineTime: time.Now().Unix()}).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.UpsertPresetPeer(p); err != nil {
		t.Fatal(err)
	}
}

func listed(t *testing.T) []string {
	t.Helper()
	ids := []string{}
	if err := DB.Model(&model.AddressBook{}).Order("id").Pluck("id", &ids).Error; err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestCustomerIsListedEvenWithoutTheList(t *testing.T) {
	s := newListingDB(t)
	report(t, s, &PresetPeer{Id: "KASA1", Uuid: "u1", Hostname: "PC1", Book: DefaultPresetBook, Alias: "Firma - Kasa", Tag: "FIRMA"})
	report(t, s, &PresetPeer{Id: "BASKA", Uuid: "u2", Hostname: "PC2", Book: "Bilinmeyen", Alias: "Baska"})
	if got := listed(t); len(got) != 1 || got[0] != "KASA1" {
		t.Fatalf("listed %v, want only KASA1", got)
	}
}

func TestInterimEntryIsReplacedByTheFinalID(t *testing.T) {
	s := newListingDB(t)
	report(t, s, &PresetPeer{Id: "123456789", Uuid: "u1", Hostname: "PC1", Book: DefaultPresetBook})
	report(t, s, &PresetPeer{Id: "KASA1", Uuid: "u1", Hostname: "PC1", Book: DefaultPresetBook, Alias: "Firma - Kasa", Tag: "FIRMA"})
	// A clone of the same disk has the same uuid; a renamed or named computer is another customer.
	report(t, s, &PresetPeer{Id: "KASA2", Uuid: "u1", Hostname: "PC2", Book: DefaultPresetBook, Alias: "Firma - Kasa 2", Tag: "FIRMA"})
	report(t, s, &PresetPeer{Id: "KASA3", Uuid: "u1", Hostname: "PC1", Book: DefaultPresetBook, Alias: "Firma - Kasa 3", Tag: "FIRMA"})
	got := listed(t)
	want := []string{"KASA1", "KASA2", "KASA3"}
	if len(got) != len(want) {
		t.Fatalf("listed %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("listed %v, want %v", got, want)
		}
	}
}

func TestSummaryNamesTechniciansWithoutTheList(t *testing.T) {
	s := newListingDB(t)
	no := false
	for i, name := range []string{"ali", "veli"} {
		if err := DB.Create(&model.User{Username: name, IsAdmin: &no, Status: model.COMMON_STATUS_ENABLE, GroupId: uint(i + 1)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	report(t, s, &PresetPeer{Id: "KASA1", Uuid: "u1", Hostname: "PC1", Book: DefaultPresetBook, Alias: "Firma - Kasa"})
	if err := DB.Create(&model.AuditConn{PeerId: "KASA1", FromName: "ali"}).Error; err != nil {
		t.Fatal(err)
	}
	list, err := s.presetBook(DefaultPresetBook)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateRule(&model.AddressBookCollectionRule{UserId: list.UserId, CollectionId: list.Id, Rule: model.ShareAddressBookRuleRuleRead, Type: model.ShareAddressBookRuleTypeGroup, ToId: 1}); err != nil {
		t.Fatal(err)
	}
	sum, err := s.MustDeskSummary(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.WithoutList) != 1 || sum.WithoutList[0] != "veli" {
		t.Errorf("without list: %v, want [veli]", sum.WithoutList)
	}
	if sum.Customers != 1 || sum.CustomersOnline != 1 || sum.Technicians != 2 || sum.SessionsToday != 1 {
		t.Errorf("unexpected counts: %+v", sum)
	}
	if len(sum.Sessions) != 1 || sum.Sessions[0].Alias != "Firma - Kasa" {
		t.Errorf("session is not named after its customer: %+v", sum.Sessions)
	}
}
