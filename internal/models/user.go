package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"strings"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/pkg/diff"
)

// User ...
type User struct {
	db.Base

	UUID               string             `gorm:"column:uuid;unique;type:varchar(64);comment:用户UUID"`
	Name               string             `gorm:"column:name;unique;type:varchar(64);comment:用户名"`         // 用于展示
	LowerName          string             `gorm:"column:lower_name;unique;type:varchar(64);comment:小写用户名"` // 用于搜索/校验，不区分大小写
	Avatar             string             `gorm:"column:avatar;type:varchar(128);comment:头像"`
	NickName           string             `gorm:"column:nick_name;type:varchar(64);comment:昵称"`
	Email              string             `gorm:"column:email;type:varchar(64);comment:邮箱"`
	Pwd                string             `gorm:"column:pwd;type:varchar(256);comment:密码"`
	Version            int64              `gorm:"column:version;type:bigint;default:1;comment:版本号"`
	AppleDeviceToken   string             `gorm:"column:apple_device_token;type:varchar(1024);comment:Apple 设备令牌"`
	AppleActivityToken string             `gorm:"column:apple_activity_token;type:varchar(1024);comment:Apple Live Activities 令牌"`
	AppleBundleID      string             `gorm:"column:apple_bundle_id;type:varchar(128);comment:Apple Bundle ID"`
	InviteCode         string             `gorm:"column:invite_code;unique;type:varchar(16);comment:邀请码"`
	Robot              bool               `gorm:"column:robot;not null;default:false;comment:是否为机器人"`
	Items              Items              `gorm:"column:items;type:json;serializer:json;comment:道具列表"`
	Type               constants.UserType `gorm:"column:type;type:bigint;default:0;comment:用户类型"`
	NewUser            bool               `gorm:"column:new_user;not null;default:true;comment:是否为新用户"`
	Extra              Extra              `gorm:"column:extra;type:json;serializer:json;comment:额外信息"`
	FieldHash          map[string]string  `gorm:"-" json:"-"`
}

// TableName ...
func (*User) TableName() string {
	return "users"
}

// IsRobot is robot
func (u *User) IsRobot() bool {
	return strings.HasPrefix(strings.ToLower(u.UUID), constants.RobotUUIDPrefix)
}

// IsNormal is normal user (no special flags)
func (u *User) IsNormal() bool {
	return u.Type == constants.UserTypeDefault
}

// IsAdmin is admin or super user
func (u *User) IsAdmin() bool {
	return (u.Type&constants.UserTypeAdmin) != 0 || (u.Type&constants.UserTypeSuper) != 0
}

// IsSuper is super user
func (u *User) IsSuper() bool {
	return (u.Type & constants.UserTypeSuper) != 0
}

// UserSimple user simple
type UserSimple struct {
	ID     string `json:"id" comment:"用户ID"`
	Name   string `json:"name" comment:"用户名"`
	Avatar string `json:"avatar" comment:"头像"`
}

// GetID get id
func (u *User) GetID() string {
	return u.UUID
}

// ConvertSimple convert to UserSimple
func (u *User) ConvertSimple() *UserSimple {
	if u == nil {
		return &UserSimple{
			Name: "已删除",
		}
	}
	return &UserSimple{
		ID:     u.UUID,
		Name:   u.Name,
		Avatar: u.Avatar,
	}
}

// Extra user Extra
type Extra map[string]any

// Value ...
func (e Extra) Value() (driver.Value, error) {
	return json.Marshal(e)
}

// Scan ...
func (e *Extra) Scan(value any) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, e)
}

// Copy copy
func (u *User) Copy() *User {
	tmp := User{}
	data, _ := json.Marshal(u)
	json.Unmarshal(data, &tmp)
	return &tmp
}

// GetItems get items
func (u *User) GetItems() *Items {
	if u.Items == nil {
		u.Items = make(Items)
	}
	return &u.Items
}

// GetFieldHash implements Differ interface
func (u *User) GetFieldHash() map[string]string {
	if u.FieldHash == nil {
		u.FieldHash = make(map[string]string)
	}
	return u.FieldHash
}

// SetFieldHash implements Differ interface
func (u *User) SetFieldHash(hash map[string]string) {
	u.FieldHash = hash
}

// RefreshHash refresh hash using pkg/diff
func (u *User) RefreshHash() *User {
	calculator := diff.WithGormTag()
	hash := calculator.RefreshHash(u)
	u.SetFieldHash(hash)
	return u
}

// Diff compare with old user using pkg/diff
func (u *User) Diff(old *User) map[string]interface{} {
	calculator := diff.WithGormTag()
	return calculator.DiffWithRefresh(u, old)
}
