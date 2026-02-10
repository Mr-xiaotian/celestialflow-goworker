package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Mr-xiaotian/celestialflow-goworker/internal/worker"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr      string
	Password  string
	InputKey  string
	OutputKey string
}

func parseConfig() Config {
	redisHost := flag.String("host", "127.0.0.1", "redis host")
	redisPort := flag.Int("port", 6379, "redis port")
	redisPassword := flag.String("password", "", "redis password")
	inputKey := flag.String("inputKey", "test:input", "redis input key")
	outputKey := flag.String("outputKey", "test:output", "redis output key")

	flag.Parse()

	redisAddr := net.JoinHostPort(*redisHost, strconv.Itoa(*redisPort))

	return Config{Addr: redisAddr, Password: *redisPassword, InputKey: *inputKey, OutputKey: *outputKey}
}

func main() {
	cfg := parseConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       0,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping failed: %v", err)
	}

	fmt.Println("Go Worker Start")
	defer fmt.Println("Go Worker End")

	worker.StartWorkerPool(
		ctx,
		rdb,
		cfg.InputKey,  // Redis 中任务输入的 List
		cfg.OutputKey, // Redis 中结果写入的 Hash
		worker.ParseListTask,
		worker.Fibonacci,
		4,
	)
}
