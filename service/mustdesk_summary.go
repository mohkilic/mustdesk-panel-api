package service

import (
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
	"gorm.io/gorm"
)

const (
	// The client reports every 15 s and the panel stores it at most every 30 s.
	summaryOnlineWindow = 90 * time.Second
	summaryLostAfter    = 7 * 24 * time.Hour
	summaryDays         = 7
	summaryRows         = 6
)

type MustDeskDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type MustDeskCustomer struct {
	Id             string `json:"id"`
	Alias          string `json:"alias"`
	Hostname       string `json:"hostname"`
	LastOnlineTime int64  `json:"last_online_time"`
}

// MustDeskSummary is what the panel's home page shows.
type MustDeskSummary struct {
	Customers       int64               `json:"customers"`
	CustomersOnline int64               `json:"customers_online"`
	CustomersLost   int64               `json:"customers_lost"`
	Technicians     int64               `json:"technicians"`
	SessionsToday   int                 `json:"sessions_today"`
	Days            []*MustDeskDay      `json:"days"`
	NewCustomers    []*MustDeskCustomer `json:"new_customers"`
	Lost            []*MustDeskCustomer `json:"lost"`
	Sessions        []*model.AuditConn  `json:"sessions"`
	ListId          uint                `json:"list_id"`
	ListUserId      uint                `json:"list_user_id"`
	// WithoutList names the technicians who do not see the customer list in their program.
	WithoutList []string `json:"without_list"`
}

func (s *AddressBookService) MustDeskSummary(now time.Time) (*MustDeskSummary, error) {
	res := &MustDeskSummary{
		NewCustomers: []*MustDeskCustomer{},
		Lost:         []*MustDeskCustomer{},
		Sessions:     []*model.AuditConn{},
		WithoutList:  []string{},
	}
	list, err := s.presetBook(DefaultPresetBook)
	if err != nil {
		return nil, err
	}
	res.ListId = list.Id
	res.ListUserId = list.UserId

	var technicians []*model.User
	if err := DB.Where("is_admin = ? and status = ?", false, model.COMMON_STATUS_ENABLE).Order("id").Find(&technicians).Error; err != nil {
		return nil, err
	}
	res.Technicians = int64(len(technicians))
	for _, u := range technicians {
		if !s.CheckUserReadPrivilege(u, list.UserId, list.Id) {
			res.WithoutList = append(res.WithoutList, u.Username)
		}
	}

	if err := s.summaryCustomers(res, list.Id, now); err != nil {
		return nil, err
	}
	return res, s.summarySessions(res, now)
}

func (s *AddressBookService) summaryCustomers(res *MustDeskSummary, listId uint, now time.Time) error {
	if err := DB.Model(&model.AddressBook{}).Where("collection_id = ?", listId).Count(&res.Customers).Error; err != nil {
		return err
	}
	inList := DB.Model(&model.AddressBook{}).Select("id").Where("collection_id = ?", listId)
	online := now.Add(-summaryOnlineWindow).Unix()
	if err := DB.Model(&model.Peer{}).Where("last_online_time > ? and id in (?)", online, inList).Count(&res.CustomersOnline).Error; err != nil {
		return err
	}
	lost := now.Add(-summaryLostAfter).Unix()
	const lostWhere = "last_online_time > 0 and last_online_time < ? and id in (?)"
	if err := DB.Model(&model.Peer{}).Where(lostWhere, lost, inList).Count(&res.CustomersLost).Error; err != nil {
		return err
	}
	var lostPeers []*model.Peer
	if err := DB.Where(lostWhere, lost, inList).Order("last_online_time").Limit(summaryRows).Find(&lostPeers).Error; err != nil {
		return err
	}
	var added []*model.AddressBook
	if err := DB.Where("collection_id = ?", listId).Order("row_id desc").Limit(summaryRows).Find(&added).Error; err != nil {
		return err
	}
	ids := make([]string, 0, len(added)+len(lostPeers))
	for _, ab := range added {
		ids = append(ids, ab.Id)
	}
	for _, p := range lostPeers {
		ids = append(ids, p.Id)
	}
	var peers []*model.Peer
	if err := DB.Select("id, last_online_time").Where("id in ?", ids).Find(&peers).Error; err != nil {
		return err
	}
	seen := make(map[string]int64, len(peers))
	for _, p := range peers {
		seen[p.Id] = p.LastOnlineTime
	}
	aliases, err := s.aliasesInList(listId, ids)
	if err != nil {
		return err
	}
	for _, ab := range added {
		res.NewCustomers = append(res.NewCustomers, &MustDeskCustomer{Id: ab.Id, Alias: ab.Alias, Hostname: ab.Hostname, LastOnlineTime: seen[ab.Id]})
	}
	for _, p := range lostPeers {
		res.Lost = append(res.Lost, &MustDeskCustomer{Id: p.Id, Alias: aliases[p.Id], Hostname: p.Hostname, LastOnlineTime: p.LastOnlineTime})
	}
	return nil
}

func (s *AddressBookService) summarySessions(res *MustDeskSummary, now time.Time) error {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	first := today.AddDate(0, 0, 1-summaryDays)
	byDate := make(map[string]*MustDeskDay, summaryDays)
	for i := 0; i < summaryDays; i++ {
		day := &MustDeskDay{Date: first.AddDate(0, 0, i).Format("2006-01-02")}
		res.Days = append(res.Days, day)
		byDate[day.Date] = day
	}
	var week []*model.AuditConn
	if err := DB.Select("created_at").Where("created_at >= ?", first).Find(&week).Error; err != nil {
		return err
	}
	for _, conn := range week {
		if day := byDate[time.Time(conn.CreatedAt).In(now.Location()).Format("2006-01-02")]; day != nil {
			day.Count++
		}
	}
	res.SessionsToday = res.Days[summaryDays-1].Count

	if err := DB.Order("id desc").Limit(summaryRows).Find(&res.Sessions).Error; err != nil {
		return err
	}
	return s.NameConns(res.Sessions)
}

// NameConns fills in the customer names of logged connections.
func (s *AddressBookService) NameConns(conns []*model.AuditConn) error {
	ids := make([]string, 0, len(conns))
	for _, c := range conns {
		ids = append(ids, c.PeerId)
	}
	aliases, err := s.customerNames(ids)
	for _, c := range conns {
		c.Alias = aliases[c.PeerId]
	}
	return err
}

// NameFiles fills in the customer names of logged file transfers.
func (s *AddressBookService) NameFiles(files []*model.AuditFile) error {
	ids := make([]string, 0, len(files))
	for _, f := range files {
		ids = append(ids, f.PeerId)
	}
	aliases, err := s.customerNames(ids)
	for _, f := range files {
		f.Alias = aliases[f.PeerId]
	}
	return err
}

// CustomerIds selects the IDs in the shared list whose name contains q.
func (s *AddressBookService) CustomerIds(q string) *gorm.DB {
	list := DB.Model(&model.AddressBookCollection{}).Select("id").Where("name = ?", DefaultPresetBook)
	return DB.Model(&model.AddressBook{}).Select("id").Where("collection_id in (?) and alias like ?", list, "%"+q+"%")
}

func (s *AddressBookService) customerNames(ids []string) (map[string]string, error) {
	list, err := s.presetBook(DefaultPresetBook)
	if err != nil {
		return nil, err
	}
	return s.aliasesInList(list.Id, ids)
}

func (s *AddressBookService) aliasesInList(listId uint, ids []string) (map[string]string, error) {
	var entries []*model.AddressBook
	if err := DB.Select("id, alias").Where("collection_id = ? and id in ?", listId, ids).Find(&entries).Error; err != nil {
		return nil, err
	}
	aliases := make(map[string]string, len(entries))
	for _, e := range entries {
		aliases[e.Id] = e.Alias
	}
	return aliases, nil
}
