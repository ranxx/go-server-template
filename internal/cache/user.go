package cache

import (
	"context"
	"strings"
	"time"

	"github.com/ranxx/go-server-template/internal/bot"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// User 用户缓存结构体
type User struct {
	models.User

	Init0d bool

	old models.User
}

// Init0 init
func (u *User) Init0() error {
	u.Init0d = true
	// u.GetItems()
	u.old = *u.User.Copy()
	return nil
}

// SaveDiff save
func (u *User) SaveDiff() error {
	updates := u.User.Diff(&u.old)
	if len(updates) <= 0 {
		return nil
	}

	log.Logrus().WithField("updates", updates).WithField("userId", u.ID).Println("SaveDiff")

	if err := dao.GetUser().Update(context.Background(), u.GetID(), u.Version, updates); err != nil {
		log.Logrus().WithField("updates", updates).WithField("userId", u.ID).WithField("err", err).Errorf("SaveDiff err")
		// 更新一下 Version
		u.Version, _ = dao.GetUser().GetVersion(context.Background(), u.GetID())
		return err
	}

	u.Version++
	u.old = *u.Copy()
	return nil
}

// GetWithShould 从redis获取用户信息
func GetWithShould(id string, should bool) (_ *User, e error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	user, err := dao.GetUser().Get(ctx, id)
	if err != nil && errors.IsCode(err, errors.ErrUserNotFound) {
		return nil, err
	}
	u := &User{}

	defer func() {
		if e == nil {
			u.Init0()
		}
	}()

	if should && err != nil {
		return nil, err
	}

	if user != nil {
		u.User = *user
	}
	return u, nil
}

// 根据所有用户ID填充用户信息,配置成[]*pb.User
func fillUserSimplesInfo(ids []string, fillNot bool, userMap map[string]*models.User) []*models.UserSimple {
	ret := make([]*models.UserSimple, 0, len(ids))
	for _, v := range ids {
		user := userMap[v]
		if user == nil {
			if fillNot {
				ret = append(ret, &models.UserSimple{
					Name: "已删除",
				})
			}
			continue
		}
		ret = append(ret, user.ConvertSimple())
	}
	return ret
}

// 根据所有用户ID填充用户信息,配置成[]*pb.User
func fillUsersMapInfo(ids []string, fillNot bool, userMap map[string]*models.User) map[string]*models.User {
	ret := make(map[string]*models.User, len(ids))
	for _, v := range ids {
		user := userMap[v]
		if user == nil {
			if fillNot {
				ret[v] = &models.User{
					Name: "已删除",
				}
			}
			continue
		}
		ret[v] = user
	}
	return ret
}

// 根据单个用户ID填充用户信息，配置成 UserSimple
func fillUserSimpleInfo(id string, fillNot bool, userMap map[string]*models.User) *models.UserSimple {
	user := userMap[id]
	if user == nil {
		if fillNot {
			return &models.UserSimple{
				Name: "已删除",
			}
		}
		return &models.UserSimple{}
	}
	return user.ConvertSimple()
}

// FillUserSimplesByIds 从redis或者DB中查询用户数据，填充用户信息
func FillUserSimplesByIds(ids ...string) []*models.UserSimple {
	if len(ids) <= 0 {
		return make([]*models.UserSimple, 0)
	}

	m := BatchGetUsersByIdsV1(context.Background(), ids...)
	if len(m) == 0 {
		return []*models.UserSimple{}
	}

	return fillUserSimplesInfo(ids, true, m)
}

// FillUserSimpleByID 从redis或者DB中查询单个用户数据，填充用户信息
func FillUserSimpleByID(id string) *models.UserSimple {
	m := BatchGetUsersByIdsV1(context.Background(), id)
	return fillUserSimpleInfo(id, true, m)
}

// GetUserByID 从redis或者DB中查询用户数据，返回完整用户信息
func GetUserByID(id string) *models.User {
	return BatchGetUsersByIdsV1(context.Background(), id)[id]
}

// BatchGetUsersByIdsV1 ...
func BatchGetUsersByIdsV1(ctx context.Context, ids ...string) map[string]*models.User {
	r, err := BatchGetUsersByIds(ctx, ids...)
	if err != nil {
		return map[string]*models.User{}
	}
	return r
}

// BatchGetUsersByIds 批量获取用户信息，返回 map[string]*models.User
func BatchGetUsersByIds(ctx context.Context, ids ...string) (map[string]*models.User, error) {
	if len(ids) <= 0 {
		return map[string]*models.User{}, nil
	}

	usersMap := map[string]*models.User{}
	_ids := make([]string, 0, len(ids))
	for _, id := range ids {
		if strings.HasPrefix(id, constants.RobotUUIDPrefix) {
			usersMap[id], _ = bot.Get(id)
		} else {
			_ids = append(_ids, id)
		}
	}

	users, err := dao.GetUser().GetByIds(ctx, _ids...)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		usersMap[user.GetID()] = user
	}

	return fillUsersMapInfo(ids, true, usersMap), nil
}

// Get 从db获取用户信息
func Get(ctx context.Context, id string) (*models.User, error) {
	if utils.IsRobot(id) {
		return bot.GetV2(id)
	}
	return dao.GetUser().Get(ctx, id)
}
