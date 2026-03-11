package game

import (
	"context"
	"time"

	"github.com/ranxx/go-server-template/app/items"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/bot"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/delay"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/shopspring/decimal"
)

// BombBunny 炸弹兔
type BombBunny struct {
}

// NewBombBunny 创建炸弹兔
func NewBombBunny() *BombBunny {
	return &BombBunny{}
}

// Init init
func Init() {
	delay.Get().Register(delay.NewTask(constants.DelayTaskBombEnd, delay.HandleWarp(NewBombBunny().handleBombEnd)))
}

func (b *BombBunny) handleBombEnd(Type string, id int64, event string) error {
	grad, err := dao.GetBombGrab().Get(context.Background(), event)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}
	if grad == nil {
		log.Logrus().Warnln("bomb grab not found:", event)
		return nil
	}
	if grad.Win != nil {
		log.Logrus().Warnln("game result already submitted:", event)
		return nil
	}

	if err := dao.GetBombGrab().UpdateWin(context.Background(), grad.ID, false); err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	return nil
}

// Start 开始炸弹兔游戏
func (b *BombBunny) Start(ctx context.Context, uid string, req *types.GameBombBunnyRequest) (*types.GameBombBunnyResponse, error) {
	grad, err := dao.GetBombGrab().GetByBombIDAndUserID(ctx, req.ID, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if grad == nil {
		err := errors.NewErrCode(errors.ErrNotFound, "bomb grab not found")
		log.Logrus().Errorln(err)
		return nil, err
	}
	if grad.Win != nil {
		err := errors.NewErrCode(errors.ErrGameAlreadySubmitted, "game result already submitted")
		log.Logrus().Errorln(err)
		return nil, err
	}

	users := bot.GetRandoms(2)

	resp := &types.GameBombBunnyResponse{
		Users: make([]*models.UserSimple, 0, 3),
	}

	resp.Users = append(resp.Users, middleware.GetUserItemFromCtx1(ctx).ConvertSimple())
	resp.Users = append(resp.Users, users[0].ConvertSimple())
	resp.Users = append(resp.Users, users[1].ConvertSimple())

	delay.Get().Add(ctx, constants.DelayTaskBombEnd, 0, float64(time.Now().Add(time.Second*45).Unix()), grad.ID)
	return resp, nil
}

func getNotDefault(a, def int64) int64 {
	if def != 0 {
		return def
	}
	return a
}

// Config 获取炸弹兔配置
func (b *BombBunny) Config(ctx context.Context, uid string, req *types.GameBombBunnyConfigRequest) (*types.GameBombBunnyConfigResponse, error) {
	resp := &types.GameBombBunnyConfigResponse{
		Round1DurationMin:     getNotDefault(10, config.GetConfig().BombRunny.Round1DurationMin),
		Round1DurationMax:     getNotDefault(15, config.GetConfig().BombRunny.Round1DurationMax),
		Round2DurationMin:     getNotDefault(5, config.GetConfig().BombRunny.Round2DurationMin),
		Round2DurationMax:     getNotDefault(10, config.GetConfig().BombRunny.Round2DurationMax),
		BombTrajectoryTimeMin: getNotDefault(300, config.GetConfig().BombRunny.BombTrajectoryTimeMin),
		BombTrajectoryTimeMax: getNotDefault(300, config.GetConfig().BombRunny.BombTrajectoryTimeMax),
		BotReactionTimeMin:    getNotDefault(300, config.GetConfig().BombRunny.BotReactionTimeMin),
		BotReactionTimeMax:    getNotDefault(1000, config.GetConfig().BombRunny.BotReactionTimeMax),
	}
	return resp, nil
}

// Result 提交炸弹兔结果
func (b *BombBunny) Result(ctx context.Context, uid string, req *types.GameBombBunnyResultRequest) (*types.GameBombBunnyResultResponse, error) {
	grad, err := dao.GetBombGrab().GetByBombIDAndUserID(ctx, req.ID, uid)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if grad == nil {
		err := errors.NewErrCode(errors.ErrNotFound, "bomb grab not found")
		log.Logrus().Errorln(err)
		return nil, err
	}
	if grad.Win != nil {
		err := errors.NewErrCode(errors.ErrGameAlreadySubmitted, "game result already submitted")
		log.Logrus().Errorln(err)
		return nil, err
	}

	if err := dao.GetBombGrab().UpdateWin(ctx, grad.ID, req.Win); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if req.Win {
		// 发送 coin
		if err := items.ChangeItems(ctx, uid, constants.BalanceReasonBombGrab, models.NewItem(constants.ItemDiamond, *grad.Amount, 0),
			models.NewItem(constants.ItemDiamond, decimal.NewFromInt(config.GetConfig().Game.Score), 0)); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		// if err := balance.NewBalance().InternalChangePromoBalance(ctx, middleware.GetUserItemFromCtx1(ctx), *grad.Amount, constants.BalanceReasonBombGrab, 0, constants.GameTypeBombBunny); err != nil {
		// 	log.Logrus().Errorln(err)
		// 	return nil, err
		// }
		// if _, err := dao.GetUser().Incr(ctx, uid, middleware.GetUserItemFromCtx1(ctx).Version, map[string]interface{}{"score": config.GetConfig().Game.Score}); err != nil {
		// 	log.Logrus().Errorln(err)
		// 	return nil, err
		// }

		if err := dao.GetActivity().Create(ctx, &models.Activity{
			Type:     constants.ActivityTypeBombGrab,
			UserID:   uid,
			Score:    config.GetConfig().Game.Score,
			GameType: constants.GameTypeBombBunny,
			ItemID:   constants.ItemDiamond,
			// Item: constants.ItemDiamond,
			Balance: grad.Amount,
		}); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	} else {
		// 发送 coin
		if err := items.ChangeItems(ctx, uid, constants.BalanceReasonBombGrab, models.NewItem(constants.ItemDiamond, decimal.NewFromInt(config.GetConfig().Game.Score), 0)); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}

		// if _, err := dao.GetUser().Incr(ctx, uid, middleware.GetUserItemFromCtx1(ctx).Version, map[string]interface{}{"score": config.GetConfig().Game.Score}); err != nil {
		// 	log.Logrus().Errorln(err)
		// 	return nil, err
		// }

		if err := dao.GetActivity().Create(ctx, &models.Activity{
			Type:     constants.ActivityTypeBombGrab,
			UserID:   uid,
			Score:    config.GetConfig().Game.Score,
			GameType: constants.GameTypeBombBunny,
			ItemID:   constants.ItemUnknown,
			// Item: constants.ItemUnknown,
			Balance: &decimal.Zero,
		}); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	}

	return &types.GameBombBunnyResultResponse{}, nil
}
