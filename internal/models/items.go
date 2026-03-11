package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/shopspring/decimal"
)

// Item 道具
type Item struct {
	ID        constants.Item  `json:"id" bson:"id"`                           // 道具id
	Total     decimal.Decimal `json:"total" bson:"total"`                     // 数量
	ExpiredAt int64           `json:"expired_at,omitempty" bson:"expired_at"` // 过期时间
	CreatedAt int64           `json:"created_at" bson:"created_at"`           // 创建时间
}

// Items 道具列表
type Items map[constants.Item][]*Item

// Value ...
func (i Items) Value() (driver.Value, error) {
	return json.Marshal(i)
}

// Scan ...
func (i *Items) Scan(value any) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, i)
}

// NewItems items
func NewItems() Items {
	return Items{}
}

// NewItem New
func NewItem(id constants.Item, total decimal.Decimal, expiredAt int64) *Item {
	return &Item{
		ID:        id,
		Total:     total,
		ExpiredAt: expiredAt,
		CreatedAt: time.Now().Unix(),
	}
}

// Copy copy
func (i *Item) Copy() *Item {
	tmp := *i
	return &tmp
}

// Copy copy
func (i *Items) Copy() Items {
	ret := make(Items)
	if i == nil || *i == nil {
		return ret
	}
	for k, items := range *i {
		ret[k] = make([]*Item, 0, len(items))
		for _, item := range items {
			ret[k] = append(ret[k], item.Copy())
		}
	}
	return ret
}

// AddItem add item
func (i *Items) AddItem(item *Item) *Items {
	if _, ok := (*i)[item.ID]; !ok {
		(*i)[item.ID] = make([]*Item, 0)
	}
	return i.addItem(item)
}

// AddItems add items
func (i *Items) AddItems(items ...*Item) *Items {
	for _, item := range items {
		i.AddItem(item)
	}
	return i
}

// Add add
func (i *Items) Add(id constants.Item, incr decimal.Decimal, expiredAt int64) *Items {
	if _, ok := (*i)[id]; !ok {
		(*i)[id] = make([]*Item, 0)
	}
	return i.addItem(NewItem(id, incr, expiredAt))
}

func (i *Items) addItem(item *Item) *Items {
	defer func() {
		sort.Slice((*i)[item.ID], func(x, y int) bool {
			return (*i)[item.ID][x].ExpiredAt < (*i)[item.ID][y].ExpiredAt
		})
	}()
	for _, v := range (*i)[item.ID] {
		if v.ExpiredAt == item.ExpiredAt {
			v.Total = v.Total.Add(item.Total)
			return i
		}
	}
	(*i)[item.ID] = append((*i)[item.ID], item)
	return i
}

// ReduceItem reduce
func (i *Items) ReduceItem(item *Item) bool {
	if _, ok := (*i)[item.ID]; !ok {
		return item.Total.LessThanOrEqual(decimal.Zero)
	}
	return i.reduceItem(item)
}

// ReduceItems reduce
func (i *Items) ReduceItems(items ...*Item) bool {
	for _, item := range items {
		if _, ok := (*i)[item.ID]; !ok {
			return false
		}
		if i.Total(item.ID).LessThan(item.Total) {
			return false
		}
	}

	for _, item := range items {
		if _, ok := (*i)[item.ID]; !ok {
			return item.Total.LessThanOrEqual(decimal.Zero)
		}
		if !i.reduceItem(item) {
			return false
		}
	}
	return true
}

// Reduce reduce
func (i *Items) Reduce(id constants.Item, decr decimal.Decimal, expiredAt int64) bool {
	if _, ok := (*i)[id]; !ok {
		return decr.LessThanOrEqual(decimal.Zero)
	}
	return i.reduceItem(NewItem(id, decr, expiredAt))
}

func (i *Items) reduceItem(item *Item) bool {
	total := decimal.Zero
	for _, v := range (*i)[item.ID] {
		total = total.Add(v.Total)
	}
	if total.Add(item.Total).IsNegative() {
		return false
	}
	used := item.Total.Abs()

	for _, v := range (*i)[item.ID] {
		if v.Total.GreaterThanOrEqual(used) {
			v.Total = v.Total.Sub(used)
			used = decimal.Zero
		} else {
			used = used.Sub(v.Total)
			v.Total = decimal.Zero
		}
		if used.IsZero() {
			break
		}
	}

	newSlice := make([]*Item, 0, len((*i)[item.ID]))
	for _, v := range (*i)[item.ID] {
		if v.Total.IsPositive() {
			newSlice = append(newSlice, v)
		}
	}
	if len(newSlice) <= 0 {
		delete((*i), item.ID)
	} else {
		(*i)[item.ID] = newSlice
	}
	return true
}

// Change ...
func (i *Items) Change(id constants.Item, change decimal.Decimal, expiredAt int64) bool {
	if change.GreaterThanOrEqual(decimal.Zero) {
		i.Add(id, change, expiredAt)
		return true
	}
	return i.Reduce(id, change.Abs(), expiredAt)
}

// ChangeItem ...
func (i *Items) ChangeItem(item *Item) bool {
	if item.Total.GreaterThanOrEqual(decimal.Zero) {
		i.AddItem(item)
		return true
	}
	tmp := *item
	tmp.Total = tmp.Total.Abs()
	return i.ReduceItem(&tmp)
}

// ChangeItems ...
func (i *Items) ChangeItems(items ...*Item) bool {
	old := i.Copy()
	for _, v := range items {
		if v.Total.GreaterThanOrEqual(decimal.Zero) {
			old.AddItem(v)
			continue
		}
		tmp := *v
		tmp.Total = tmp.Total.Abs()
		if !old.ReduceItem(&tmp) {
			return false
		}
	}
	for _, v := range items {
		if v.Total.GreaterThanOrEqual(decimal.Zero) {
			i.AddItem(v)
			continue
		}
		tmp := *v
		tmp.Total = tmp.Total.Abs()
		if !i.ReduceItem(&tmp) {
			return false
		}
	}
	return true
}

// Total total
func (i *Items) Total(id constants.Item) (total decimal.Decimal) {
	total = decimal.Zero
	for _, v := range (*i)[id] {
		total = total.Add(v.Total)
	}
	return
}

// ItemChange item change
type ItemChange struct {
	ID     constants.Item  `json:"id"`
	Change decimal.Decimal `json:"change"`
	Total  decimal.Decimal `json:"total"`
	Reason int64           `json:"reason"`
}

// Diff diff
func (i *Items) Diff(old Items) []*ItemChange {
	diff := make([]*ItemChange, 0, 10)
	for key := range *i {
		newtotal := i.Total(key)
		oldtotal := old.Total(key)
		if newtotal.Equal(oldtotal) {
			continue
		}
		diff = append(diff, &ItemChange{ID: key, Change: newtotal.Sub(oldtotal), Total: i.Total(key)})
	}

	for key := range old {
		if len((*i)[key]) > 0 {
			continue
		}
		diff = append(diff, &ItemChange{ID: key, Change: old.Total(key).Neg(), Total: decimal.Zero})
	}
	return diff
}
