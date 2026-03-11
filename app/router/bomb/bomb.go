package bomb

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/bomb"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Bomb bomb router
type Bomb struct {
}

// NewBomb 创建炸弹路由实例
func NewBomb() *Bomb {
	return &Bomb{}
}

// Create 创建炸弹
// @Summary 创建炸弹
// @Description 创建炸弹红包
// @Tags bombs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.BombCreateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.BombCreateResponse} "成功返回"
// @Router /bombs [post]
func (b *Bomb) Create(ctx *gin.Context) (any, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	var req types.BombCreateRequest
	if err := ctx.BindJSON(&req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := bomb.NewBomb().Create(ctx, uid, &req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return resp, nil
}

// Grab 抢炸弹
// @Summary 抢炸弹
// @Description 参与抢炸弹红包
// @Tags bombs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.BombGrabRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.BombGrabResponse} "成功返回"
// @Router /bombs/grab [post]
func (b *Bomb) Grab(ctx *gin.Context) (any, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	var req types.BombGrabRequest
	if err := ctx.BindJSON(&req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := bomb.NewBomb().Grab(ctx, uid, &req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return resp, nil
}

// Get 获取炸弹信息
// @Summary 获取炸弹信息
// @Description 根据ID获取炸弹详情
// @Tags bombs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.BombGetRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.BombGetResponse} "成功返回"
// @Router /bombs [get]
func (b *Bomb) Get(ctx *gin.Context) (any, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
	}

	req := new(types.BombGetRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	if len(req.Hash) > 0 {
		resp, err := bomb.NewBomb().GetByHash(ctx, uid, req)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
		return resp, nil
	}
	resp, err := bomb.NewBomb().Get(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return resp, nil

}

// Result 获取炸弹信息
// @Summary 获取炸弹信息
// @Description 根据ID获取炸弹详情
// @Tags bombs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.BombResultRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.BombResultResponse} "成功返回"
// @Router /bombs/result [get]
func (b *Bomb) Result(ctx *gin.Context) (any, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
	}

	req := new(types.BombResultRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := bomb.NewBomb().Result(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return resp, nil
}

// Share 分享页面
func Share(ctx *gin.Context) {
	hashid := ctx.Param("id")
	if hashid == "" {
		ctx.String(http.StatusBadRequest, "Bad Request")
		return
	}

	host := ctx.Request.Host
	if host == "" {
		host = ctx.Request.URL.Host
	}

	html, err := bomb.NewBomb().GenerateShareHTML(ctx, host, hashid)
	if err != nil {
		log.Logrus().Errorln(err)
		ctx.String(http.StatusInternalServerError, "Internal Server Error")
		return
	}

	ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}
