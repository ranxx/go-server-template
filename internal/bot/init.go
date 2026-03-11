package bot

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/utils"
)

var (
	mm = map[string]*models.User{}
	ss = []*models.User{}
)

// Init 初始化 bot 模块
func Init() {
	items, _, err := dao.GetUser().List(context.Background(), map[string]any{"robot": true}, -1, -1)
	if err != nil {
		panic(err)
	}
	for _, v := range items {
		mm[v.GetID()] = v
		ss = append(ss, v)
	}
}

// Get 获取机器人用户信息
func Get(id string) (*models.User, bool) {
	u, ok := mm[id]
	return u, ok
}

// GetV2 获取机器人用户信息
func GetV2(id string) (*models.User, error) {
	u, ok := mm[id]
	if !ok {
		return nil, errors.NewErrCode(errors.ErrUserNotFound, "user not found")
	}
	return u, nil
}

// GetRandom 获取随机机器人
func GetRandom() *models.User {
	if len(ss) == 0 {
		return nil
	}
	return ss[utils.Intn()%len(ss)]
}

// GetRandoms 获取多个随机机器人
func GetRandoms(n int64) []*models.User {
	result := []*models.User{}
	if int64(len(ss)) <= n {
		return ss
	}
	perm := utils.Perm(len(ss))
	for _, v := range perm[:n] {
		result = append(result, ss[v])
	}
	return result
}
