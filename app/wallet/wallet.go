package wallet

import (
	"context"
	"time"

	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Wallet 钱包路由
type Wallet struct {
}

// NewWallet 创建钱包路由实例
func NewWallet() *Wallet {
	return &Wallet{}
}

func convertToWallet(m *models.Wallet) *types.Wallet {
	return &types.Wallet{
		Address:       m.Address,
		ChainType:     m.ChainType,
		LastAirdropAt: m.LastAirdropAt,
	}
}

// Init init wallet
func (w *Wallet) Init(ctx context.Context, user *models.User, req *types.WalletCreateRequest) error {
	return nil
}

// Create 创建钱包
func (w *Wallet) Create(ctx context.Context, uid string, req *types.WalletCreateRequest) (*types.WalletCreateResponse, error) {
	return nil, nil
}

// List 获取钱包列表
func (w *Wallet) List(ctx context.Context, uid string, req *types.WalletListRequest) (*types.WalletListResponse, error) {
	user, err := middleware.GetUserItemFromCtx(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	wallets, err := dao.GetWallet().GetByUserID(ctx, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	resp := &types.WalletListResponse{
		Wallets: make([]*types.Wallet, 0, len(wallets)),
		Items:   user.Items,
	}
	for _, v := range wallets {
		resp.Wallets = append(resp.Wallets, convertToWallet(v))
		if time.Now().Unix()-v.LastAirdropAt > config.GetConfig().GetTokenByChainType(req.ChainType).AirdropInterval {
			resp.Wallets[len(resp.Wallets)-1].CanAirdrop = true
		}
	}

	if err := w.GetBalances(ctx, req.ChainType, resp.Wallets); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return resp, nil
}

// GetBalances 获取余额
func (w *Wallet) GetBalances(ctx context.Context, chainType constants.ChainType, wallets []*types.Wallet) error {
	return nil
	// for _, wallet := range wallets {
	// 	wallet.Balances = make([]*types.BalanceItem, 0, 3)
	// 	switch wallet.ChainType {
	// 	case constants.ChainTypeEthereum:
	// 		{
	// 			item, err := ethUSDCBalanceOf(ctx, wallet.Address)
	// 			if err != nil {
	// 				log.Logrus().Errorln(err)
	// 				return err
	// 			}
	// 			if item != nil {
	// 				wallet.Balances = append(wallet.Balances, item)
	// 			}
	// 		}

	// 		{
	// 			item, err := ethUSDTBalanceOf(ctx, wallet.Address)
	// 			if err != nil {
	// 				log.Logrus().Errorln(err)
	// 				return err
	// 			}
	// 			if item != nil {
	// 				wallet.Balances = append(wallet.Balances, item)
	// 			}
	// 		}
	// 	}
	// }
}
