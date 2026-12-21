package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	EnvHttpAddr     = "HTTP_ADDR"
	EnvDBPath       = "DB_PATH"
	EnvCrawlWorkers = "CRAWL_WORKERS"
	EnvCrawlTimeout = "CRAWL_TIMEOUT"
)

type Config struct {
	HTTPAddr     string
	DBPath       string
	CrawlWorkers int
	CrawlTimeout time.Duration
}

func getEnvOrDefault(key, defaultValue string) string {
	v := os.Getenv(key)
	if v != "" {
		return v
	}
	return defaultValue
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:     getEnvOrDefault(EnvHttpAddr, "127.0.0.1:18081"),
		DBPath:       getEnvOrDefault(EnvDBPath, "./data/friend-circle.db"),
		CrawlWorkers: 5,
		CrawlTimeout: 10 * time.Second,
	}

	if raw := os.Getenv(EnvCrawlWorkers); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("配置项 %s=%q 不是合法整数: %w", EnvCrawlWorkers, raw, err)
		}
		if n <= 0 {
			return Config{}, fmt.Errorf("配置项 %s 必须大于 0，当前值为 %d", EnvCrawlWorkers, n)
		}
		cfg.CrawlWorkers = n
	}

	if raw := os.Getenv(EnvCrawlTimeout); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("配置项 %s=%q 时长格式无效: %w", EnvCrawlTimeout, d, err)
		}
		if d <= 0 {
			return Config{}, fmt.Errorf("配置项 %s 必须大于 0，当前值为 %s", EnvCrawlTimeout, d)
		}
		cfg.CrawlTimeout = d
	}
	return cfg, nil
}
