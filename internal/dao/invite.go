package dao

import (
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"gorm.io/gorm"
)

// IInvite interface
type IInvite interface {
	// 基本 CRUD 操作
	Get(ctx context.Context, id int64) (*models.Invite, error)

	Create(ctx context.Context, invite *models.Invite) error

	Update(ctx context.Context, id, version int64, updates map[string]any) error

	Delete(ctx context.Context, ids ...int64) error

	// 查询操作
	GetByInviteCode(ctx context.Context, inviteCode string) (*models.Invite, error)

	GetByUserID(ctx context.Context, userID string) ([]*models.Invite, error)

	GetByInvitedUserID(ctx context.Context, invitedUserID string) (*models.Invite, error)

	// 列表查询
	List(ctx context.Context, query map[string]any, page, size int64) (int64, []*models.Invite, error)

	// 统计操作
	CountByUserID(ctx context.Context, userID string) (int64, error)

	// 检查操作
	ExistsByInviteCode(ctx context.Context, inviteCode string) (bool, error)

	ExistsByUserAndInvitedUser(ctx context.Context, userID, invitedUserID string) (bool, error)
}

var (
	_invite IInvite = &invite{}
)

type invite struct {
}

// GetInvite get invite dao
func GetInvite() IInvite {
	if _invite != nil {
		return _invite
	}
	_invite = &invite{}
	return _invite
}

func (i *invite) getDB(ctx context.Context) *gorm.DB {
	return context.GetDB(ctx)
}

func (i *invite) Get(ctx context.Context, id int64) (*models.Invite, error) {
	db := i.getDB(ctx)

	var invite models.Invite

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("id = ?", id).First(&invite).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrInviteNotFound)
	}

	return &invite, nil
}

func (i *invite) Create(ctx context.Context, invite *models.Invite) error {
	db := i.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Invite{}).Create(invite).Error
}

func (i *invite) Update(ctx context.Context, id, version int64, updates map[string]any) error {
	db := i.getDB(ctx)

	updates["version"] = version + 1

	ret := db.WithContext(ctx).Model(&models.Invite{}).Where("id = ? and version = ?", id, version).Updates(updates)
	if ret.Error != nil {
		return ret.Error
	}

	if ret.RowsAffected == 0 {
		return errors.NewCode(errors.ErrInviteVersionConflict)
	}

	return nil
}

func (i *invite) Delete(ctx context.Context, ids ...int64) error {
	if len(ids) <= 0 {
		return nil
	}

	db := i.getDB(ctx)

	return db.WithContext(ctx).Model(&models.Invite{}).Where("id IN ?", ids).Delete(nil).Error
}

func (i *invite) GetByInviteCode(ctx context.Context, inviteCode string) (*models.Invite, error) {
	db := i.getDB(ctx)

	var invite models.Invite

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("invite_code = ?", inviteCode).First(&invite).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrInviteNotFound)
	}

	return &invite, nil
}

func (i *invite) GetByUserID(ctx context.Context, userID string) ([]*models.Invite, error) {
	db := i.getDB(ctx)

	var invites []*models.Invite

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("user_id = ?", userID).Order("created_at DESC").Find(&invites).Error
	if err != nil {
		return nil, err
	}

	return invites, nil
}

func (i *invite) GetByInvitedUserID(ctx context.Context, invitedUserID string) (*models.Invite, error) {
	db := i.getDB(ctx)

	var invite models.Invite

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("invited_user_id = ?", invitedUserID).First(&invite).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	if err == gorm.ErrRecordNotFound {
		return nil, errors.NewCode(errors.ErrInviteNotFound)
	}

	return &invite, nil
}

func (i *invite) List(ctx context.Context, filter map[string]any, page, size int64) (int64, []*models.Invite, error) {
	query := i.getDB(ctx)

	var invites []*models.Invite
	var count int64

	query = query.WithContext(ctx).Model(&models.Invite{})

	// 构建查询条件
	for k, v := range filter {
		switch vs := v.(type) {
		case []interface{}:
			query = query.Where(k, vs...)
		default:
			query = query.Where(k, v)
		}
	}

	// 获取总数
	var err error
	if len(filter) == 0 {
		err = i.getDB(ctx).WithContext(ctx).Raw("SELECT table_rows FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'invites'").Scan(&count).Error
	} else {
		err = query.Count(&count).Error
	}

	if err != nil {
		return 0, nil, err
	}

	if count <= 0 {
		return 0, invites, nil
	}

	// 获取分页数据
	err = db.Pager(query.Order("created_at DESC"), page, size).Find(&invites).Error
	if err != nil {
		return 0, nil, err
	}

	return count, invites, nil
}

func (i *invite) CountByUserID(ctx context.Context, userID string) (int64, error) {
	db := i.getDB(ctx)

	var count int64

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (i *invite) ExistsByInviteCode(ctx context.Context, inviteCode string) (bool, error) {
	db := i.getDB(ctx)

	var count int64

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("invite_code = ?", inviteCode).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (i *invite) ExistsByUserAndInvitedUser(ctx context.Context, userID, invitedUserID string) (bool, error) {
	db := i.getDB(ctx)

	var count int64

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("user_id = ? AND invited_user_id = ?", userID, invitedUserID).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (i *invite) ExistsByInvitedUserAndCode(ctx context.Context, invitedUserID string, inviteCode string) (bool, error) {
	db := i.getDB(ctx)

	var count int64

	err := db.WithContext(ctx).Model(&models.Invite{}).Where("invited_user_id = ? AND invite_code = ?", invitedUserID, inviteCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
