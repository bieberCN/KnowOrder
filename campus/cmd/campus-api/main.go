package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"knoworder/campus/internal/campus"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	cfg.MaxConns = 8
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer db.Close()

	// 初始化 Redis 客户端
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatal("invalid redis configuration")
	}
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	// 测试 Redis 连接
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("redis unavailable")
	}

	client := &http.Client{Timeout: 110 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	engine := &campus.Engine{BaseURL: os.Getenv("KNOWLEDGE_ENGINE_URL"), Email: os.Getenv("ENGINE_SERVICE_EMAIL"), Password: os.Getenv("ENGINE_SERVICE_PASSWORD"), Client: client}
	server := &campus.Server{DB: db, Redis: rdb, Engine: engine, BootstrapEmail: os.Getenv("BOOTSTRAP_ADMIN_EMAIL"), BootstrapID: os.Getenv("BOOTSTRAP_ADMIN_ID")}
	if err = server.Migrate(ctx); err != nil {
		log.Fatal(err)
	}
	if err = server.InitialGrant(ctx, os.Getenv("BOOTSTRAP_ADMIN_ID"), os.Getenv("BOOTSTRAP_ADMIN_EMAIL"), os.Getenv("BOOTSTRAP_ADMIN_NAME"), os.Getenv("SCHOOL_NAME")); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8091"
	}
	httpServer := &http.Server{Addr: addr, Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 120 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	go func() {
		<-ctx.Done()
		stop, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(stop)
	}()
	log.Printf("campus foundation listening on %s", addr)
	if err = httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
