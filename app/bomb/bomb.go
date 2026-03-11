package bomb

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/ranxx/go-server-template/app/common"
	"github.com/ranxx/go-server-template/app/items"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/cache"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/dlock"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/internal/types"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
	"github.com/shopspring/decimal"
)

// Bomb 炸弹业务逻辑
type Bomb struct {
}

// NewBomb 创建炸弹业务逻辑实例
func NewBomb() *Bomb {
	return &Bomb{}
}

func GenerateBombLink(id string) string {
	return fmt.Sprintf("%s/%s", config.GetConfig().Bomb.ShareHost, id)
}

func (b *Bomb) convertBomb(ctx context.Context, item *models.Bomb) *types.Bomb {
	if item == nil {
		return nil
	}

	resp := &types.Bomb{
		ID:        item.ID,
		Amount:    *item.Amount,
		Total:     item.Total,
		GameType:  item.GameType,
		TxID:      item.TxID,
		Grab:      item.Grab,
		Link:      GenerateBombLink(item.HashID),
		CreatedAt: item.CreatedAt.Unix(),
	}
	return resp
}

// Create 创建炸弹
func (b *Bomb) Create(ctx context.Context, uid string, req *types.BombCreateRequest) (*types.BombCreateResponse, error) {
	id := utils.GenerateUUID()
	pay := req.Amount.Div(decimal.NewFromInt(4))
	item := &models.Bomb{
		BaseV2: db.BaseV2{
			ID: id,
		},
		HashID:   utils.Hash(id),
		UserID:   uid,
		Amount:   &req.Amount,
		Pay:      &pay,
		PayType:  constants.PayTypeCrypto,
		Total:    req.Total,
		GameType: req.GameType,
		// ChainType: req.ChainType,
		// CoinType:  req.CoinType,
	}

	if err := dao.GetBomb().Create(ctx, item); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if err := items.Change(ctx, uid, constants.BalanceReasonBombCreate, constants.ItemDiamond, pay.Neg(), 0); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// if err := wallet.NewWallet().DecrStablecoin(ctx, uid, &types.WalletDecrStablecoinRequest{
	// 	Amount:  pay,
	// 	Chain:   req.ChainType,
	// 	Coin:    req.CoinType,
	// 	Balance: constants.ItemDiamond,
	// 	Token:   req.Token,
	// 	Reason:  constants.BalanceReasonBombCreate,
	// 	Rid:     fmt.Sprintf("%v", item.ID),
	// }); err != nil {
	// 	log.Logrus().Errorln(err)
	// 	return nil, errors.NewErrCode(errors.ErrBadRequest, "Something went wrong (Privy). Please restart the app and try again.")
	// }

	user := middleware.GetUserItemFromCtx1(ctx)

	// generate image
	go b.GenerateShareImage(context.Background(), user, item)

	payNeg := pay.Neg()

	if err := dao.GetActivity().Create(ctx, &models.Activity{
		Type:     constants.ActivityTypeBombCreate,
		UserID:   uid,
		Score:    0,
		ItemID:   constants.ItemDiamond,
		Balance:  &payNeg,
		GameType: item.GameType,
		RID:      fmt.Sprintf("%v", item.ID),
	}); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	return &types.BombCreateResponse{
		ID:   item.ID,
		Link: GenerateBombLink(item.HashID),
	}, nil
}

// Get 获取炸弹内容
func (b *Bomb) Get(ctx context.Context, uid string, req *types.BombGetRequest) (*types.BombGetResponse, error) {
	item, err := dao.GetBomb().Get(ctx, req.ID)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// 3. 检查是否还有剩余名额
	_, total, err := dao.GetBombGrab().List(ctx, map[string]any{"bomb_id = ?": req.ID}, -1, -1)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	item.Grab = int64(total)

	return &types.BombGetResponse{
		Item: b.convertBomb(ctx, item),
		Owner: func() *models.UserSimple {
			user, err := dao.GetUser().Get(ctx, item.UserID)
			if err != nil {
				log.Logrus().Errorln(err)
				return nil
			}
			return user.ConvertSimple()
		}(),
	}, nil
}

// GetByHash 获取炸弹内容
func (b *Bomb) GetByHash(ctx context.Context, uid string, req *types.BombGetRequest) (*types.BombGetResponse, error) {
	item, err := dao.GetBomb().GetByHashID(ctx, req.Hash)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	// 3. 检查是否还有剩余名额
	_, total, err := dao.GetBombGrab().List(ctx, map[string]any{"bomb_id = ?": req.ID}, -1, -1)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	item.Grab = int64(total)

	return &types.BombGetResponse{
		Item: b.convertBomb(ctx, item),
		Owner: func() *models.UserSimple {
			user, err := dao.GetUser().Get(ctx, item.UserID)
			if err != nil {
				log.Logrus().Errorln(err)
				return nil
			}
			return user.ConvertSimple()
		}(),
	}, nil
}

// Grab 抢炸弹
func (b *Bomb) Grab(ctx context.Context, uid string, req *types.BombGrabRequest) (*types.BombGrabResponse, error) {
	cancel, ok, err := dlock.GetLockerInstance().LoopGetLocker(ctx, constants.RedisKeyBombGrabLock+req.ID, uid, 5*time.Second, 5*time.Second)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}
	if !ok {
		err = errors.NewErrCode(errors.ErrFrequentRequests, "too many requests")
		log.Logrus().Errorln(err)
		return nil, err
	}
	defer cancel()

	// 1. 获取炸弹
	item, err := dao.GetBomb().Get(ctx, req.ID)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if item.UserID == uid {
		err = errors.NewErrCode(errors.ErrBombCannotGrabOwn, "cannot grab your own bomb")
		log.Logrus().Errorln(err)
		return nil, err
	}

	user := middleware.GetUserItemFromCtx1(ctx)

	if item.IsNewUserOnly() {
		ok, err = common.IsNewUser(ctx, user)
		if err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
		if !ok {
			err = errors.NewErrCode(errors.ErrBombActivityNewUserOnly, "this bomb is only for new users")
			log.Logrus().Errorln(err)
			return nil, err
		}
	}

	// 2. 检查是否已经抢过
	_, err = dao.GetBombGrab().GetByBombIDAndUserID(ctx, req.ID, uid)
	if err == nil {
		err = errors.NewErrCode(errors.ErrBombAlreadyGrabbed, "already grabbed this bomb")
		log.Logrus().Errorln(err)
		return nil, err
	}

	// 3. 检查是否还有剩余名额
	grabs, _, err := dao.GetBombGrab().List(ctx, map[string]any{"bomb_id = ?": req.ID}, -1, -1)
	if err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if int64(len(grabs)) >= item.Total {
		err = errors.NewErrCode(errors.ErrBombEmpty, "bomb is empty")
		log.Logrus().Errorln(err)
		return nil, err
	}

	// 计算当前已抢总额
	currentGrabbedAmount := decimal.Zero
	for _, g := range grabs {
		currentGrabbedAmount = currentGrabbedAmount.Add(*g.Amount)
	}

	// 计算本次应抢金额
	amount := b.calculateAmount(*item.Amount, item.Total, int64(len(grabs)), currentGrabbedAmount)

	// 4. 创建抢记录
	grab := &models.BombGrab{
		BaseV2: db.BaseV2{
			ID: utils.GenerateUUID(),
		},
		BombID: req.ID,
		UserID: uid,
		Amount: &amount,
		Win:    nil,
	}

	if err := dao.GetBombGrab().Create(ctx, grab); err != nil {
		log.Logrus().Errorln(err)
		return nil, err
	}

	if item.IsNewUserOnly() {
		if err = dao.GetUser().Update(ctx, user.GetID(), user.Version, map[string]any{"new_user": false}); err != nil {
			log.Logrus().Errorln(err)
			return nil, err
		}
	}

	return &types.BombGrabResponse{
		Success: true,
		Win:     false,
		Amount:  amount,
	}, nil
}

// List 获取炸弹列表
func (b *Bomb) List(ctx context.Context, uid string, req *types.BombListRequest) (*types.BombListResponse, error) {
	return &types.BombListResponse{}, nil
}

// Result 获取某个炸弹的所有抢记录
func (b *Bomb) Result(ctx context.Context, uid string, req *types.BombResultRequest) (*types.BombResultResponse, error) {
	items, total, err := dao.GetBombGrab().List(ctx, map[string]any{"bomb_id = ?": req.ID}, req.Page, req.Size)
	if err != nil {
		return nil, err
	}

	resp := &types.BombResultResponse{
		Total: total,
		Items: make([]*types.BombResultItem, 0, len(items)),
	}

	if len(items) <= 0 {
		return resp, nil
	}

	uids := make([]string, 0, len(items))
	for _, item := range items {
		uids = append(uids, item.UserID)
	}
	userMap, _ := cache.BatchGetUsersByIds(ctx, uids...)

	for _, item := range items {
		if item.Win == nil {
			continue
		}
		tmp := &types.BombResultItem{
			User:      userMap[item.UserID].ConvertSimple(),
			Amount:    *item.Amount,
			CreatedAt: item.CreatedAt.Unix(),
		}
		resp.Items = append(resp.Items, tmp)
		if item.Win == nil || !*item.Win {
			tmp.Amount = decimal.Zero
		}
	}
	return resp, nil
}

// calculateAmount 计算抢炸弹金额 (二倍均值算法)
func (b *Bomb) calculateAmount(totalAmount decimal.Decimal, totalCount int64, currentCount int64, currentGrabbedAmount decimal.Decimal) decimal.Decimal {
	remainingCount := totalCount - currentCount
	if remainingCount <= 1 {
		return totalAmount.Sub(currentGrabbedAmount)
	}

	remainingAmount := totalAmount.Sub(currentGrabbedAmount)

	// 剩余金额除以剩余人数，得到平均值
	avg := remainingAmount.Div(decimal.NewFromInt(remainingCount))

	// 最大值为平均值的 2 倍
	// 这样可以保证随机出来的金额波动比较均匀
	max := avg.Mul(decimal.NewFromInt(2))

	// 保证每个人最少能抢到 1
	min := decimal.NewFromFloat(0.01)

	// 随机一个比例 [0, 1]
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	randomRatio := decimal.NewFromFloat(r.Float64())

	// 随机金额 = min + randomRatio * (max - min)
	amount := min.Add(randomRatio.Mul(max.Sub(min)))

	// 保留 2 位小数
	amount = amount.Round(2)

	// 边界检查：不能超过剩余金额，也不能让后面的人没得抢
	// 预留给剩下的人最小金额
	minTotalRemaining := min.Mul(decimal.NewFromInt(remainingCount - 1))
	if remainingAmount.Sub(amount).LessThan(minTotalRemaining) {
		amount = remainingAmount.Sub(minTotalRemaining)
	}

	if amount.LessThanOrEqual(decimal.Zero) {
		amount = min
	}

	return amount
}
