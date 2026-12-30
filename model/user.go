package model

import "strings"

type User struct {
	IdModel
	Username string `json:"username" gorm:"default:'';not null;uniqueIndex"`
	Email    string `json:"email" gorm:"default:'';not null;index"`
	// Email	string     	`json:"email" `
	Password string     `json:"-" gorm:"default:'';not null;"`
	Nickname string     `json:"nickname" gorm:"default:'';not null;"`
	Avatar   string     `json:"avatar" gorm:"default:'';not null;"`
	GroupId  uint       `json:"group_id" gorm:"default:0;not null;index"`
	IsAdmin  *bool      `json:"is_admin" gorm:"default:0;not null;"`
	Status   StatusCode `json:"status" gorm:"default:1;not null;"`
	Remark   string     `json:"remark" gorm:"default:'';not null;"`
	// MustDesk: comma-separated actions the technician program greys out for this user.
	Restrictions *string `json:"restrictions" gorm:"default:'camera,terminal,tunnel';not null;"`
	TimeModel
}

// MustDeskDefaultRestrictions applies to a user with no stored restrictions.
const MustDeskDefaultRestrictions = "camera,terminal,tunnel"

// DeniedActions lists the technician-program actions this user may not use. Admins may use all.
func (u *User) DeniedActions() []string {
	denied := []string{}
	if u == nil || (u.IsAdmin != nil && *u.IsAdmin) {
		return denied
	}
	stored := MustDeskDefaultRestrictions
	if u.Restrictions != nil {
		stored = *u.Restrictions
	}
	for _, action := range strings.Split(stored, ",") {
		if action = strings.TrimSpace(action); action != "" {
			denied = append(denied, action)
		}
	}
	return denied
}

// BeforeSave 钩子用于确保 email 字段有合理的默认值
//func (u *User) BeforeSave(tx *gorm.DB) (err error) {
//	// 如果 email 为空，设置为默认值
//	if u.Email == "" {
//		u.Email = fmt.Sprintf("%s@example.com", u.Username)
//	}
//	return nil
//}

type UserList struct {
	Users []*User `json:"list,omitempty"`
	Pagination
}

var UserRouteNames = []string{
	"Home", "Help", "MyTagList", "MyAddressBookList", "MyInfo", "MyAddressBookCollection", "MyPeer", "MyShareRecordList", "MyLoginLog",
}
var AdminRouteNames = []string{"*"}
