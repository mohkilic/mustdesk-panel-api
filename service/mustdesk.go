package service

import (
	"encoding/json"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/model/custom_types"
)

// MustDesk: a customer client reports in its sysinfo the shared address book it belongs to
// (preset-address-book-*). The device is added to that collection, so technicians see it in
// their list as soon as it is installed and can connect without typing the password.
type PresetPeer struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Hostname string `json:"hostname"`
	Os       string `json:"os"`
	Book     string `json:"preset-address-book-name"`
	Alias    string `json:"preset-address-book-alias"`
	Tag      string `json:"preset-address-book-tag"`
	Password string `json:"preset-address-book-password"`
}

const presetTagColor = 0xFF2563EB

// UpsertPresetPeer adds the reporting device to its collection, or refreshes it there.
// Alias and tags are only set when the entry is created, so technicians' edits are kept;
// the password always follows the device, since a reinstall sets a new one.
func (s *AddressBookService) UpsertPresetPeer(p *PresetPeer) error {
	if p.Id == "" || p.Book == "" {
		return nil
	}
	c := &model.AddressBookCollection{}
	DB.Where("name = ?", p.Book).Order("id").First(c)
	if c.Id == 0 {
		return nil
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
