package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"myapp/internal/config"
)

func New(cfg *config.RedisConfig) (*redis.Client, error) {
	// 創建客戶端
	// 注意：NewClient 不會立刻連接（懶連接），所以下面要主動 Ping 一次。
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// 主動 Ping 一次驗證連接（fail fast）。
	// go-redis v9 每個命令第一個參數都是 context。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return client, nil
}
