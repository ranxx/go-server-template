package version

import (
	"context"

	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	vcache "github.com/ranxx/go-server-template/internal/version"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Version version
type Version struct {
}

// NewVersion new version
func NewVersion() *Version {
	return &Version{}
}

// Create create version
func (v *Version) Create(ctx context.Context, req *types.AdminVersionCreateRequest) (*types.AdminVersionCreateResponse, error) {
	item := &models.Version{
		Version:  req.Version,
		Build:    req.Build,
		Skip:     req.Skip,
		Publish:  req.Publish,
		Invalid:  req.Invalid,
		Internal: req.Internal,
	}

	// verify if version+build already exists
	if old, err := dao.GetVersion().GetByVersionAndBuild(ctx, req.Version, req.Build); err == nil && old != nil {
		err := errors.NewErrCode(errors.ErrVersionExists, "version and build already exists")
		log.Logrus().Errorln(err)
		return nil, err
	}

	if err := dao.GetVersion().Create(ctx, item); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	vcache.Add(item)

	return &types.AdminVersionCreateResponse{}, nil
}

// List list versions
func (v *Version) List(ctx context.Context, req *types.AdminVersionListRequest) (*types.AdminVersionListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		filter["version like ?"] = "%" + req.Keyword + "%"
	}
	if req.Skip != nil {
		filter["skip = ?"] = *req.Skip
	}
	if req.Publish != nil {
		filter["publish = ?"] = *req.Publish
	}
	if req.Invalid != nil {
		filter["invalid = ?"] = *req.Invalid
	}
	if req.Internal != nil {
		filter["internal = ?"] = *req.Internal
	}

	total, items, err := dao.GetVersion().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.Version, 0, len(items))
	for _, item := range items {
		list = append(list, &types.Version{
			ID:        item.ID,
			Version:   item.Version,
			Build:     item.Build,
			Skip:      item.Skip,
			Publish:   item.Publish,
			Invalid:   item.Invalid,
			Internal:  item.Internal,
			CreatedAt: item.CreatedAt.Unix(),
		})
	}

	return &types.AdminVersionListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Update update version
func (v *Version) Update(ctx context.Context, req *types.AdminVersionUpdateRequest) (*types.AdminVersionUpdateResponse, error) {
	old, err := vcache.GetV2(req.ID)
	item := *old
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if req.Version != nil || req.Build != nil {
		newVer := old.Version
		if req.Version != nil {
			newVer = *req.Version
		}
		newBuild := old.Build
		if req.Build != nil {
			newBuild = *req.Build
		}

		if newVer != old.Version || newBuild != old.Build {
			if old, err := dao.GetVersion().GetByVersionAndBuild(ctx, newVer, newBuild); err == nil && old != nil && old.ID != req.ID {
				err := errors.NewErrCode(errors.ErrVersionExists, "version and build already exists")
				log.Logrus().Errorln(err)
				return nil, err
			}
		}
	}

	updates := make(map[string]interface{})
	if req.Version != nil {
		updates["version"] = *req.Version
		old.Version = *req.Version
	}
	if req.Build != nil {
		updates["build"] = *req.Build
		old.Build = *req.Build
	}
	if req.Skip != nil {
		updates["skip"] = *req.Skip
		old.Skip = *req.Skip
	}
	if req.Publish != nil {
		updates["publish"] = *req.Publish
		old.Publish = *req.Publish
	}
	if req.Invalid != nil {
		updates["invalid"] = *req.Invalid
		old.Invalid = *req.Invalid
	}
	if req.Internal != nil {
		updates["internal"] = *req.Internal
		old.Internal = *req.Internal
	}

	if err := dao.GetVersion().Update(ctx, req.ID, updates); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	item = *old
	vcache.Update(&item)

	return &types.AdminVersionUpdateResponse{}, nil
}

// Delete delete version
func (v *Version) Delete(ctx context.Context, req *types.AdminVersionDeleteRequest) (*types.AdminVersionDeleteResponse, error) {
	if err := dao.GetVersion().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	vcache.Delete(req.Ids...)

	return &types.AdminVersionDeleteResponse{}, nil
}
