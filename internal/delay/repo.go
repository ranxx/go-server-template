package delay

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-redis/redis/v8"
)

// Repoer repo
type Repoer interface {
	Add(ctx context.Context, rk string, score float64, data string) error

	Pop(ctx context.Context, rk string, min, max float64, limit int) ([]string, error)
}

// repo ...
type repo struct {
	rd redis.Cmdable
}

// NewRepoer new repo
func NewRepoer(rd redis.Cmdable) Repoer {
	return &repo{
		rd: rd,
	}
}

// Add 新增
func (r *repo) Add(ctx context.Context, rk string, score float64, data string) error {
	return r.rd.ZAdd(ctx, rk, &redis.Z{Score: score, Member: data}).Err()
}

// Pop 弹出
func (r *repo) Pop(ctx context.Context, rk string, min, max float64, limit int) ([]string, error) {
	slice, err := r.rd.ZRangeByScoreWithScores(ctx, rk, &redis.ZRangeBy{
		Min:   strconv.FormatFloat(min, 'f', -1, 64),
		Max:   strconv.FormatFloat(max, 'f', -1, 64),
		Count: int64(limit),
	}).Result()
	if err != nil {
		return nil, err
	}
	ret := make([]string, 0, len(slice))
	for _, v := range slice {
		str, ok := v.Member.(string)
		if !ok {
			return nil, fmt.Errorf("member not string")
		}
		r.zrem(ctx, rk, []byte(str))
		ret = append(ret, str)
	}
	return ret, nil
}

func (r *repo) zrem(ctx context.Context, rk string, data []byte) error {
	return r.rd.ZRem(ctx, rk, data).Err()
}

func (r *repo) Remove(ctx context.Context, rk string, max int64) error {
	reslut := r.rd.ZCard(ctx, rk)
	if reslut.Val() > max {
		return r.rd.ZRemRangeByRank(ctx, rk, 0, 0-(max+1)).Err()
	}
	return nil
}
