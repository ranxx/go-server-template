package version

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
)

var (
	mm = map[int64]*models.Version{}
	ss = []*models.Version{}
	rw = sync.RWMutex{}
)

// Init 初始化 version 模块
func Init() {
	_, items, err := dao.GetVersion().List(context.Background(), nil, -1, -1)
	if err != nil {
		return
	}
	rw.Lock()
	defer rw.Unlock()
	mm = make(map[int64]*models.Version)
	ss = make([]*models.Version, 0, len(items))
	for _, v := range items {
		mm[v.ID] = v
		ss = append(ss, v)
	}
}

// CheckUpdate 检查版本更新
// 返回值: bool(是否需要更新), bool(版本是否无效), error
func CheckUpdate(version string, build int64) (bool, bool, error) {
	rw.RLock()
	defer rw.RUnlock()

	var current *models.Version
	var latest *models.Version

	for _, v := range ss {
		// 1. 匹配当前版本记录
		// 如果是内部版本，只要 version 匹配即可
		if v.Version == version {
			if v.Internal {
				current = v
			} else if v.Build == build {
				if current == nil || !current.Internal {
					current = v
				}
			}
		}

		// 2. 寻找最新已发布的正式版本（非内部、非失效）
		if v.Publish && !v.Internal && !v.Invalid {
			if latest == nil {
				latest = v
			} else {
				// 先比 version 字符串，再比 build
				cmp := compareVersion(v.Version, latest.Version)
				if cmp > 0 {
					latest = v
				} else if cmp == 0 && v.Build > latest.Build {
					latest = v
				}
			}
		}
	}

	// 1. 判断当前版本是否已被禁用
	if current != nil && current.Invalid {
		return false, true, nil
	}

	// 2. 如果当前是内部版本，不提示更新到公版
	if current != nil && current.Internal {
		return false, false, nil
	}

	// 3. 检查是否存在更高版本需要更新
	if latest != nil {
		needUpdate := false
		cmp := compareVersion(latest.Version, version)

		if cmp > 0 {
			// 最新版 Version 字符串更大
			needUpdate = true
		} else if cmp == 0 && latest.Build > build {
			// Version 相同，但最新版 Build 更高
			needUpdate = true
		}

		// 如果需要更新，且最新版没有设置“可跳过”，则触发强制/提示更新
		if needUpdate && !latest.Skip {
			return true, false, nil
		}
	}

	return false, false, nil
}

// compareVersion 比较版本号 "1.0.0" 这种格式
func compareVersion(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		p1 := 0
		if i < len(parts1) {
			p1, _ = strconv.Atoi(parts1[i])
		}
		p2 := 0
		if i < len(parts2) {
			p2, _ = strconv.Atoi(parts2[i])
		}

		if p1 > p2 {
			return 1
		}
		if p1 < p2 {
			return -1
		}
	}
	return 0
}

// Get 获取版本信息
func Get(id int64) (*models.Version, bool) {
	rw.RLock()
	defer rw.RUnlock()
	u, ok := mm[id]
	return u, ok
}

// GetV2 获取版本信息
func GetV2(id int64) (*models.Version, error) {
	rw.RLock()
	defer rw.RUnlock()
	u, ok := mm[id]
	if !ok {
		return nil, errors.NewErrCode(errors.ErrVersionNotFound, "version not found")
	}
	return u, nil
}

// GetAll 获取所有版本信息
func GetAll() []*models.Version {
	return ss
}

// Add 添加版本信息
func Add(v *models.Version) {
	rw.Lock()
	defer rw.Unlock()
	_, ok := mm[v.ID]
	mm[v.ID] = v
	if !ok {
		ss = append(ss, v)
	}
}

// Update 更新版本信息
func Update(v *models.Version) {
	rw.Lock()
	defer rw.Unlock()
	_, ok := mm[v.ID]
	mm[v.ID] = v
	if !ok {
		ss = append(ss, v)
		return
	}
}

// Delete 删除版本信息
func Delete(ids ...int64) {
	rw.Lock()
	defer rw.Unlock()
	for _, id := range ids {
		delete(mm, id)
	}
	newSS := []*models.Version{}
	for _, id := range ids {
		v, ok := mm[id]
		if ok {
			newSS = append(newSS, v)
		}
	}
	ss = newSS
}
