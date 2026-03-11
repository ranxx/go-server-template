package wallet

import (
	"context"
	"sync"
	"time"

	"github.com/ranxx/go-server-template/app/wallet"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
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

// List list wallets
func (w *Wallet) List(ctx context.Context, req *types.AdminWalletListRequest) (*types.AdminWalletListResponse, error) {
	filter := make(map[string]interface{})
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		filter["chain_type like ? or provider like ?"] = []interface{}{keyword, keyword, keyword, keyword, keyword}
	}
	if req.Address != nil && len(*req.Address) > 0 {
		filter["address = ?"] = *req.Address
	}
	if req.ChainType != nil && req.ChainType.IsValid() {
		filter["chain_type = ?"] = *req.ChainType
	}
	if len(req.UserIds) > 0 {
		filter["user_id in ?"] = req.UserIds
	}

	items, total, err := dao.GetWallet().List(ctx, filter, req.Page, req.PageSize)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	list := make([]*types.Wallet, 0, len(items))
	wg := sync.WaitGroup{}
	for _, item := range items {
		list = append(list, &types.Wallet{
			ID:            item.ID,
			UserID:        item.UserID,
			Address:       item.Address,
			ChainType:     item.ChainType,
			LastAirdropAt: item.LastAirdropAt,
			CreatedAt:     item.CreatedAt.Unix(),
			Balances:      make([]*types.BalanceItem, 0, 2),
		})

		if time.Now().Unix()-item.LastAirdropAt > config.GetConfig().GetTokenByChainType(constants.ChainTypeDefault).AirdropInterval {
			list[len(list)-1].CanAirdrop = true
		}

		wg.Add(1)
		go func(item *types.Wallet) {
			defer wg.Done()
			wallet.NewWallet().GetBalances(ctx, constants.ChainTypeDefault, []*types.Wallet{item})
		}(list[len(list)-1])
	}
	wg.Wait()

	return &types.AdminWalletListResponse{
		Total: total,
		Items: list,
	}, nil
}

// Delete delete wallets
func (w *Wallet) Delete(ctx context.Context, req *types.AdminWalletDeleteRequest) (*types.AdminWalletDeleteResponse, error) {
	if err := dao.GetWallet().Delete(ctx, req.Ids...); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	return &types.AdminWalletDeleteResponse{}, nil
}

// Airdrop airdrop to wallet
func (w *Wallet) Airdrop(ctx context.Context, req *types.AdminWalletAirdropRequest) (*types.AdminWalletAirdropResponse, error) {
	item, err := dao.GetWallet().Get(ctx, req.ID)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	_ = item

	return &types.AdminWalletAirdropResponse{}, nil
}
