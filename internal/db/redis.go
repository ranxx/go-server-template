package db

import (
	"context"
	"crypto/tls"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/ranxx/go-server-template/config"
)

var redisDB *redis.Client

// InitRedis init redis
func InitRedis(rc config.Redis) {
	opts := &redis.Options{
		Addr:     rc.Host,
		Password: rc.Pwd,
		DB:       rc.DB,
	}

	if rc.TLS {
		opts.TLSConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}
	redisDB = redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.TODO(), time.Second*5)
	defer cancel()
	if _, err := redisDB.Ping(ctx).Result(); err != nil {
		panic(err)
	}
}

// Redis ...
func Redis() *redis.Client {
	return redisDB
}
