package dao

import (
	"strings"

	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IUser interface
type IUser interface {
	Get(ctx context.Context, id string) (*models.User, error)

	GetByInviteCode(ctx context.Context, inviteCode string) (*models.User, error)

	GetByIds(ctx context.Context, id ...string) ([]*models.User, error)

	GetByName(ctx context.Context, name string) (*models.User, error)

	SearchByKeyword(ctx context.Context, keyword string) ([]*models.User, error)

	Create(ctx context.Context, user *models.User) error

	Update(ctx context.Context, id string, version int64, updates map[string]any) error

	UpdateByID(ctx context.Context, id int64, version int64, updates map[string]any) error

	GetVersion(ctx context.Context, id string) (int64, error)

	UpdateName(ctx context.Context, id string, version int64, name string) error

	UpdateNickName(ctx context.Context, id string, version int64, nickName string) error

	UpdateAvatar(ctx context.Context, id string, version int64, avatar string) error

	UpdateEmail(ctx context.Context, id string, version int64, email string) error

	List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.User, int64, error)

	Incr(ctx context.Context, id string, version int64, updates map[string]interface{}) (*models.User, error)

	Delete(ctx context.Context, ids ...string) error
}

var (
	_user IUser = &user{}
)

type user struct {
}

// GetUser get user dao
func GetUser() IUser {
	if _user != nil {
		return _user
	}
	_user = &user{}
	return _user
}

func (u *user) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (u *user) Get(ctx context.Context, id string) (*models.User, error) {
	db := u.getDB(ctx)

	var user models.User

	err := db.WithContext(ctx).Model(&models.User{}).Where("uuid = ?", id).First(&user).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrUserNotFound)
	}

	return &user, nil
}

func (u *user) GetByInviteCode(ctx context.Context, inviteCode string) (*models.User, error) {
	db := u.getDB(ctx)

	var user models.User

	err := db.WithContext(ctx).Model(&models.User{}).Where("invite_code = ?", inviteCode).First(&user).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrUserNotFound)
	}

	return &user, nil
}

func (u *user) GetByIds(ctx context.Context, ids ...string) ([]*models.User, error) {
	if len(ids) == 0 {
		return []*models.User{}, nil
	}

	db := u.getDB(ctx)

	var users []*models.User
	err := db.WithContext(ctx).Model(&models.User{}).Where("uuid IN ?", ids).Find(&users).Error
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (u *user) GetByName(ctx context.Context, name string) (*models.User, error) {
	db := u.getDB(ctx)

	var user models.User
	err := db.WithContext(ctx).Model(&models.User{}).Where("lower_name = ?", strings.ToLower(name)).First(&user).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrUserNotFound)
	}
	return &user, nil
}

func (u *user) SearchByKeyword(ctx context.Context, keyword string) ([]*models.User, error) {
	db := u.getDB(ctx)

	var users []*models.User
	err := db.WithContext(ctx).Model(&models.User{}).Where("name LIKE ? OR nick_name LIKE ? OR phone LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%").Find(&users).Error
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (u *user) Create(ctx context.Context, user *models.User) error {
	db := u.getDB(ctx)

	return db.WithContext(ctx).Model(&models.User{}).Create(user).Error
}

func (u *user) Update(ctx context.Context, id string, version int64, updates map[string]any) error {
	db := u.getDB(ctx)

	updates["version"] = version + 1

	ret := db.WithContext(ctx).Model(&models.User{}).Where("uuid = ? and version = ?", id, version).Updates(updates)
	if ret.Error != nil {
		return ret.Error
	}
	return nil
}

func (u *user) UpdateByID(ctx context.Context, id int64, version int64, updates map[string]any) error {
	db := u.getDB(ctx)

	updates["version"] = version + 1

	ret := db.WithContext(ctx).Model(&models.User{}).Where("id = ? and version = ?", id, version).Updates(updates)
	if ret.Error != nil {
		return ret.Error
	}
	return nil
}

func (u *user) GetVersion(ctx context.Context, id string) (int64, error) {
	db := u.getDB(ctx)

	var version int64
	err := db.WithContext(ctx).Model(&models.User{}).Select("version").Where("uuid = ?", id).First(&version).Error
	if err != nil {
		return 0, err
	}
	return version, nil
}

func (u *user) UpdateName(ctx context.Context, id string, version int64, name string) error {
	return u.Update(ctx, id, version, map[string]any{"name": name})
}

func (u *user) UpdateNickName(ctx context.Context, id string, version int64, nickName string) error {
	return u.Update(ctx, id, version, map[string]any{"nick_name": nickName})
}

func (u *user) UpdateAvatar(ctx context.Context, id string, version int64, avatar string) error {
	return u.Update(ctx, id, version, map[string]any{"avatar": avatar})
}

func (u *user) UpdateEmail(ctx context.Context, id string, version int64, email string) error {
	return u.Update(ctx, id, version, map[string]any{"email": email})
}

func (u *user) List(ctx context.Context, filter map[string]interface{}, page, size int64) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	query := u.getDB(ctx).WithContext(ctx).Model(&models.User{})
	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	var err error
	if len(filter) == 0 {
		err = u.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'users'").Scan(&total).Error
	} else {
		err = query.Count(&total).Error
	}

	if err != nil {
		return nil, 0, err
	}

	err = db.Pager(query.Order("id desc"), page, size).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (u *user) Incr(ctx context.Context, id string, version int64, updates map[string]interface{}) (*models.User, error) {
	db := u.getDB(ctx)

	// 构建自增表达式
	expressions := make(map[string]interface{})
	for field, value := range updates {
		expressions[field] = gorm.Expr(field+" + ?", value)
	}

	ret := db.WithContext(ctx).Model(&models.User{}).Where("uuid = ? and version = ?", id, version).Updates(expressions)
	if ret.Error != nil {
		return nil, ret.Error
	}

	// 查询更新后的字段值
	fields := make([]string, 0, len(updates))
	for field := range updates {
		fields = append(fields, field)
	}

	var result models.User
	err := db.WithContext(ctx).Model(&models.User{}).Select(fields).Where("uuid = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (u *user) Delete(ctx context.Context, ids ...string) error {
	db := u.getDB(ctx)

	return db.WithContext(ctx).Model(&models.User{}).Where("uuid IN ?", ids).Delete(nil).Error
}
