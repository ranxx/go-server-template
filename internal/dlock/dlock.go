package dlock

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

var _lock Locker

type emptyLock struct{}

// NewEmptyLock ...
func NewEmptyLock() Locker {
	return &emptyLock{}
}

// 拿不到锁，直接返回
func (l emptyLock) GetLocker(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error) {
	return func() {}, true, nil
}

// 拿不到锁，等待d秒在返回
func (l emptyLock) GetLockerWithWait(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error) {
	return func() {}, true, nil
}

// 拿不到锁，等待d秒在返回
func (l emptyLock) LoopGetLocker(ctx context.Context, key string, value interface{}, expiration, loopTimeout time.Duration) (func(), bool, error) {
	return func() {}, true, nil
}

type lock struct {
	redisCli redis.Cmdable
}

// NewLocker ...
func NewLocker(redis redis.UniversalClient) Locker {
	return &lock{redisCli: redis}
}

// InitLocker ...
func InitLocker(redis redis.UniversalClient) {
	_lock = &lock{redisCli: redis}
}

// GetLockerInstance ...
func GetLockerInstance() Locker {
	return _lock
}

// 拿不到锁，直接返回
func (l lock) GetLocker(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error) {
	return GetLocker(ctx, l.redisCli, key, value, d)
}

// 拿不到锁，等待d秒在返回
func (l lock) GetLockerWithWait(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error) {
	return GetLockerWithWait(ctx, l.redisCli, key, value, d)
}

// 拿不到锁，等待d秒在返回
func (l lock) LoopGetLocker(ctx context.Context, key string, value interface{}, expiration, loopTimeout time.Duration) (func(), bool, error) {
	return LoopGetLocker(ctx, l.redisCli, key, value, expiration, loopTimeout)
}

// Locker ...
type Locker interface {
	// 拿不到锁，直接返回
	GetLocker(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error)
	// 拿不到锁，等待d秒在返回
	GetLockerWithWait(ctx context.Context, key string, value interface{}, d time.Duration) (func(), bool, error)
	// 拿不到锁，等待d秒在返回
	LoopGetLocker(ctx context.Context, key string, value interface{}, expiration, loopTimeout time.Duration) (func(), bool, error)
}

// GetLocker 拿不到锁，直接返回
func GetLocker(ctx context.Context, redisCli redis.Cmdable, key string, value interface{}, d time.Duration) (func(), bool, error) {
	cancel := func() {}
	ok, err := redisCli.SetNX(ctx, key, value, d).Result()
	if err != nil {
		return cancel, false, err
	}
	if ok {
		return func() {
			redisCli.Del(ctx, key)
		}, true, nil
	}
	return cancel, false, nil
}

// GetLockerWithWait 拿不到锁，等待d秒在返回
func GetLockerWithWait(ctx context.Context, redisCli redis.Cmdable, key string, value interface{}, d time.Duration) (func(), bool, error) {
	cancel := func() {}
	ok, err := redisCli.SetNX(ctx, key, value, d).Result()
	if err != nil {
		return cancel, false, err
	}
	if ok {
		return func() {
			redisCli.Del(ctx, key)
		}, true, nil
	}
	time.Sleep(d)
	return cancel, false, nil
}

// LoopGetLocker 拿不到锁，等待d秒在返回
func LoopGetLocker(ctx context.Context, redisCli redis.Cmdable, key string, value interface{}, expiration, loopTimeout time.Duration) (func(), bool, error) {
	cancel := func() {}
	timeout := time.After(loopTimeout)
	ok, err := false, (error)(nil)
	for !ok {
		select {
		case <-timeout:
			ok = true
		default:
			ok, err = redisCli.SetNX(ctx, key, value, expiration).Result()
			if err != nil {
				return cancel, false, err
			}
			if !ok {
				time.Sleep(time.Millisecond * 300)
			}
		}
	}
	if err != nil {
		return cancel, false, err
	}
	if ok {
		return func() {
			redisCli.Del(ctx, key)
		}, true, nil
	}
	return cancel, false, nil
}
