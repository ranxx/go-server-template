package wallet

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/app/wallet"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Wallet 设备路由
type Wallet struct {
}

// NewWallet 创建钱包路由实例
func NewWallet() *Wallet {
	return &Wallet{}
}

// Create 钱包创建
// @Summary 钱包创建
// @Description 钱包创建
// @Tags wallet
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.WalletCreateRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.WalletCreateResponse} "成功返回"
// @Router /wallets [post]
func (w *Wallet) Create(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.WalletCreateRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := wallet.NewWallet().Create(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// List 钱包列表
// @Summary 钱包列表
// @Description 钱包列表
// @Tags wallet
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.WalletListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.WalletListResponse} "成功返回"
// @Router /wallets [get]
func (w *Wallet) List(ctx *gin.Context) (interface{}, error) {
	uid, err := middleware.GetUserIDFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	req := new(types.WalletListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}

	resp, err := wallet.NewWallet().List(ctx, uid, req)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}
