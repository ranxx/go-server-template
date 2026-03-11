package wallet

import (
	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/admin/wallet"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Wallet wallet
type Wallet struct {
}

// NewWallet new wallet
func NewWallet() *Wallet {
	return &Wallet{}
}

// List 钱包列表
// @Summary 钱包列表
// @Description 钱包列表
// @Tags wallet
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param query query types.AdminWalletListRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminWalletListResponse} "成功返回"
// @Router /wallets [get]
func (w *Wallet) List(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminWalletListRequest)
	if err := ctx.BindQuery(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return wallet.NewWallet().List(ctx, req)
}

// Delete 删除钱包
// @Summary 删除钱包
// @Description 删除钱包
// @Tags wallet
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminWalletDeleteRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminWalletDeleteResponse} "成功返回"
// @Router /wallets [delete]
func (w *Wallet) Delete(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminWalletDeleteRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return wallet.NewWallet().Delete(ctx, req)
}

// Airdrop 钱包空投
// @Summary 钱包空投
// @Description 钱包空投
// @Tags wallet
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body types.AdminWalletAirdropRequest true "请求参数"
// @Success 200 {object} errors.Response{data=types.AdminWalletAirdropResponse} "成功返回"
// @Router /wallets/airdrop [post]
func (w *Wallet) Airdrop(ctx *gin.Context) (interface{}, error) {
	req := new(types.AdminWalletAirdropRequest)
	if err := ctx.BindJSON(req); err != nil {
		log.Logrus().Errorln(err)
		return nil, errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	return wallet.NewWallet().Airdrop(ctx, req)
}
