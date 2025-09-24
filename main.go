package main

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0, // default DB
	})

	streamKey := "mystream"
	messages, err := rdb.XRead(ctx, &redis.XReadArgs{
		Streams: []string{streamKey, "0"},
		Count:   1,
		Block:   0, // 0 = wait indefinitely
	}).Result()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(messages)

	for _, value := range messages {
		fmt.Println(value)
	}

}
