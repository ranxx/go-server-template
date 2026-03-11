package wallet

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/provider/eth"
	"github.com/ranxx/go-server-template/internal/provider/eth/base"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/shopspring/decimal"
)

func ethUSDTBalanceOf(ctx context.Context, address string) (*types.BalanceItem, error) {
	t := config.GetConfig().GetTokenByChainTypeAndCoin(constants.ChainTypeEthereum, constants.CoinTypeUSDT)
	if t != nil {
		client := eth.GetClient()
		if client == nil {
			return nil, nil
		}
		erc20, err := base.NewERC20(common.HexToAddress(t.Address), client)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		bg, err := erc20.BalanceOf(nil, common.HexToAddress(address))
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		return &types.BalanceItem{
			Chain: constants.ChainTypeEthereum,
			Asset: constants.CoinTypeUSDT,
			DisplayValues: map[string]decimal.Decimal{
				"USDT": decimal.NewFromBigInt(bg, -int32(t.Decimals)),
			},
		}, nil
	}
	return nil, nil
}

func ethUSDCBalanceOf(ctx context.Context, address string) (*types.BalanceItem, error) {
	t := config.GetConfig().GetTokenByChainTypeAndCoin(constants.ChainTypeEthereum, constants.CoinTypeUSDC)
	if t != nil {
		client := eth.GetClient()
		if client == nil {
			return nil, nil
		}
		erc20, err := base.NewERC20(common.HexToAddress(t.Address), client)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		bg, err := erc20.BalanceOf(nil, common.HexToAddress(address))
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		return &types.BalanceItem{
			Chain: constants.ChainTypeEthereum,
			Asset: constants.CoinTypeUSDC,
			DisplayValues: map[string]decimal.Decimal{
				"USDC": decimal.NewFromBigInt(bg, -int32(t.Decimals)),
			},
		}, nil
	}
	return nil, nil
}
