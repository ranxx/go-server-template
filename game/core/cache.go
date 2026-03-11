package core

import (
	"sync"

	"github.com/ranxx/go-server-template/internal/cache"
)

// UserCacher 返回值 *User 一定会有值，返回值 bool 值为false， 则证明需要走初始化逻辑
type UserCacher interface {
	Exists(id string) bool

	ShouldGet(id string) (*User, bool, error)

	Get(id string) (*User, bool)

	Del(id string)

	Range(f func(id string, user *User) bool)
}

type userCache struct {
	mm map[string]*User
	l  sync.RWMutex
}

// NewUserCacher 创建新的用户缓存器
func NewUserCacher() UserCacher {
	return &userCache{
		mm: make(map[string]*User),
		l:  sync.RWMutex{},
	}
}

func (u *userCache) Exists(id string) bool {
	u.l.RLock()
	defer u.l.RUnlock()
	_, ok := u.mm[id]
	return ok
}

func (u *userCache) ShouldGet(id string) (*User, bool, error) {
	return u.get(id, true)
}

func (u *userCache) Get(id string) (*User, bool) {
	user, ok, _ := u.get(id, false)
	return user, ok
}

func (u *userCache) get(id string, should bool) (*User, bool, error) {
	u.l.RLock()
	user, ok := u.mm[id]
	u.l.RUnlock()
	if ok {
		return user, ok, nil
	}

	u.l.Lock()
	defer u.l.Unlock()
	user, ok = u.mm[id]
	if ok {
		return user, ok, nil
	}

	_user, err := cache.GetWithShould(id, should)
	if err != nil && should {
		return nil, false, err
	}

	user = NewUser()
	if _user != nil {
		user.User = _user
	}
	u.mm[id] = user
	return user, false, nil
}

func (u *userCache) Del(id string) {
	u.l.Lock()
	defer u.l.Unlock()
	delete(u.mm, id)
}

func (u *userCache) Range(f func(id string, user *User) bool) {
	u.l.RLock()
	defer u.l.RUnlock()
	for k, v := range u.mm {
		if !f(k, v) {
			break
		}
	}
}
