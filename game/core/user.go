package core

import (
	"encoding/json"

	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/network"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// User 游戏用户
type User struct {
	*cache.User
	Connection network.Connection
	RoomID     string
	Bot        bool
}

// NewUser new user
func NewUser() *User {
	return &User{}
}

// Init 初始化用户
func (u *User) Init() {
}

// GetID 获取用户ID
func (u *User) GetID() string {
	return u.UUID
}

// Send 发送消息
func (u *User) Send(msg any) error {
	if u.Connection == nil {
		return nil
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	log.Logrus().Printf("发送消息给用户 %d: %#v, %s", u.ID, msg, string(data))
	return u.Connection.Send(msg)
}

// IsClosed 判断连接是否关闭
func (u *User) IsClosed() bool {
	if u.Connection == nil {
		return true
	}
	return u.Connection.IsClosed()
}

// GetMetadata 获取元数据
func (u *User) GetMetadata(key any) (any, bool) {
	if u.Connection == nil {
		return nil, false
	}
	return u.Connection.GetMetadata(key)
}

func (u *User) Error(err error) error {
	if u.Connection == nil {
		return nil
	}
	resp := errors.Convert2Response(err)

	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}

	log.Logrus().Printf("错误消息 发送消息给用户 %s: %#v, %s", u.UUID, err, string(data))
	return u.Connection.Send(&types.GameErrorResponse{Code: errors.ErrNumber(resp.Code), Message: resp.Msg})
}
