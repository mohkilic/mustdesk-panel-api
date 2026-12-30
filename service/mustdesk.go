package service

import (
	"encoding/json"
	"sync"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/model/custom_types"
)

// MustDesk: a customer client reports in its sysinfo the shared address book it belongs to
// (preset-address-book-*). The device is added to that collection, so technicians see it in
// their list as soon as it is installed and can connect without typing the password.
type PresetPeer struct {
	Id       string `json:"id"`
	Uuid     string `json:"uuid"`
	Username string `json:"username"`
	Hostname string `json:"hostname"`
	Os       string `json:"os"`
	Book     string `json:"preset-address-book-name"`
	Alias    string `json:"preset-address-book-alias"`
	Tag      string `json:"preset-address-book-tag"`
	Password string `json:"preset-address-book-password"`
}

const presetTagColor = 0xFF2563EB

// DefaultPresetBook is the list customer builds report to unless built with another name.
const DefaultPresetBook = "Musteriler"

var presetBookLock sync.Mutex

// presetBook finds the shared list by name. The default list is created, owned by the first
// admin, when it is missing: otherwise customers installed before it exists are never listed.
// Other names come from an unauthenticated report, so they are not created.
func (s *AddressBookService) presetBook(name string) (*model.AddressBookCollection, error) {
	presetBookLock.Lock()
	defer presetBookLock.Unlock()
	c := &model.AddressBookCollection{}
	DB.Where("name = ?", name).Order("id").First(c)
	if c.Id != 0 || name != DefaultPresetBook {
		return c, nil
	}
	admin := &model.User{}
	DB.Where("is_admin = ?", true).Order("id").First(admin)
	if admin.Id == 0 {
		return c, nil
	}
	c.Name = name
	c.UserId = admin.Id
	return c, s.CreateCollection(c)
}

// dropInterimEntries removes what the same computer reported under its generated ID before the
// installer gave it the final one. Entries with a name or tag are kept: a technician may have
// entered them. Cloned disks share the uuid, so the computer name has to match as well.
func (s *AddressBookService) dropInterimEntries(p *PresetPeer, c *model.AddressBookCollection) error {
	if p.Uuid == "" || p.Hostname == "" || p.Alias == "" {
		return nil
	}
	var ids []string
	err := DB.Model(&model.Peer{}).
		Where("uuid = ? and hostname = ? and id <> ?", p.Uuid, p.Hostname, p.Id).
		Pluck("id", &ids).Error
	if err != nil {
		return err
	}
	for _, id := range ids {
		ab := s.InfoByUserIdAndIdAndCid(c.UserId, id, c.Id)
		if ab.RowId == 0 || ab.Alias != "" || hasTags(ab.Tags) {
			continue
		}
		if err := DB.Delete(ab).Error; err != nil {
			return err
		}
		if err := DB.Where("id = ? and uuid = ?", id, p.Uuid).Delete(&model.Peer{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// UpsertPresetPeer adds the reporting device to its collection, or refreshes it there.
// Alias and tags are only set when the entry is created, so technicians' edits are kept;
// the password always follows the device, since a reinstall sets a new one.
func (s *AddressBookService) UpsertPresetPeer(p *PresetPeer) error {
	if p.Id == "" || p.Book == "" {
		return nil
	}
	c, err := s.presetBook(p.Book)
	if err != nil {
		return err
	}
	if c.Id == 0 {
		return nil
	}
	if err := s.dropInterimEntries(p, c); err != nil {
		return err
	}
	ab := s.InfoByUserIdAndIdAndCid(c.UserId, p.Id, c.Id)
	isNew := ab.RowId == 0
	ab.Id = p.Id
	ab.UserId = c.UserId
	ab.CollectionId = c.Id
	ab.Username = p.Username
	ab.Hostname = p.Hostname
	ab.Platform = s.PlatformFromOs(p.Os)
	if p.Password != "" {
		ab.Password = p.Password
	}
	// The service reports once before the installer has set the alias and tag, so an
	// entry without them is filled later; anything a technician entered is kept.
	if ab.Alias == "" {
		ab.Alias = p.Alias
	}
	if !isNew && (p.Tag == "" || hasTags(ab.Tags)) {
		return DB.Save(ab).Error
	}
	tags := []string{}
	if p.Tag != "" {
		tags = append(tags, p.Tag)
		if t := AllService.TagService.InfoByUserIdAndNameAndCollectionId(c.UserId, p.Tag, c.Id); t.Id == 0 {
			if err := AllService.TagService.Create(&model.Tag{Name: p.Tag, UserId: c.UserId, CollectionId: c.Id, Color: presetTagColor}); err != nil {
				return err
			}
		}
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return err
	}
	ab.Tags = custom_types.AutoJson(b)
	if !isNew {
		return DB.Save(ab).Error
	}
	return DB.Create(ab).Error
}

func hasTags(t custom_types.AutoJson) bool {
	var tags []string
	return json.Unmarshal(t, &tags) == nil && len(tags) > 0
}
