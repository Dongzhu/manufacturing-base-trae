package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Redis连接失败: %v\n", err)
		return
	}
	fmt.Println("✓ Redis连接成功")

	keys, err := rdb.Keys(ctx, "*").Result()
	if err != nil {
		fmt.Printf("获取keys失败: %v\n", err)
		return
	}

	fmt.Printf("\nRedis中的键数量: %d\n", len(keys))
	if len(keys) > 0 {
		fmt.Println("键列表:")
		for i, key := range keys {
			fmt.Printf("  %d. %s\n", i+1, key)
		}

		fmt.Println("\n清空Redis缓存...")
		err = rdb.FlushAll(ctx).Err()
		if err != nil {
			fmt.Printf("清空缓存失败: %v\n", err)
		} else {
			fmt.Println("✓ Redis缓存已清空")
		}
	} else {
		fmt.Println("Redis中没有数据")
	}
}
