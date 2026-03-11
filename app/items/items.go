package items

import (
	"context"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/middleware"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/shopspring/decimal"
)

// Change change
func Change(ctx context.Context, uid string, reason constants.BalanceReason, id constants.Item, change decimal.Decimal, expiredAt int64) (err error) {
	return ChangeItem(ctx, uid, reason, models.NewItem(id, change, expiredAt))
}

// ChangeItem change item
func ChangeItem(ctx context.Context, uid string, reason constants.BalanceReason, item *models.Item) error {
	return ChangeItems(ctx, uid, reason, item)
}

// ChangeItems change items
func ChangeItems(ctx context.Context, uid string, reason constants.BalanceReason, items ...*models.Item) error {
	user, err := middleware.GetUserItemFromCtx(ctx)
	if err != nil {
		user, err = dao.GetUser().Get(ctx, uid)
		if err != nil {
			log.Logrus().Errorln(err)
			return err
		}
	}

	org := user.GetItems()
	old := org.Copy()
	if !org.ChangeItems(items...) {
		err = errors.NewErrCode(errors.ErrInsufficientBalance, "insufficient balance")
		log.Logrus().Errorln(err)
		return err
	}

	if err := dao.GetUser().Update(ctx, uid, user.Version, map[string]any{
		"Items": user.Items,
	}); err != nil {
		log.Logrus().Errorln(err)
		return err
	}
	user.Version++

	diffs := org.Diff(old)
	histories := make([]*models.ItemsHistory, 0, len(diffs))
	for _, v := range diffs {
		histories = append(histories, &models.ItemsHistory{
			UserID: uid,
			Change: v.Change,
			Reason: reason,
			ItemID: v.ID,
		})
	}

	if err := dao.GetItemsHistory().Creates(ctx, histories...); err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	return nil
}
