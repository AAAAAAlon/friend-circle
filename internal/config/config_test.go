package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv(EnvHTTPAddr, "")
	t.Setenv(EnvDBPath, "")
	t.Setenv(EnvCrawlWorkers, "")
	t.Setenv(EnvCrawlTimeout, "")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("默认配置下 Load 不应报错，实际错误: %v", err)
	}

	if cfg.HTTPAddr != "127.0.0.1:18081" {
		t.Errorf("HTTPAddr 默认值错误，期望 127.0.0.1:18081，实际 %q", cfg.HTTPAddr)
	}
	if cfg.DBPath != "./data/friend-circle.db" {
		t.Errorf("DBPath 默认值错误，期望 ./data/friend-circle.db，实际 %q", cfg.DBPath)
	}
	if cfg.CrawlWorkers != 5 {
		t.Errorf("CrawlWorkers 默认值错误，期望 5，实际 %d", cfg.CrawlWorkers)
	}
	if cfg.CrawlTimeout != 10*time.Second {
		t.Errorf("CrawlTimeout 默认值错误，期望 10s，实际 %s", cfg.CrawlTimeout)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv(EnvHTTPAddr, "0.0.0.0:19090")
	t.Setenv(EnvDBPath, "/tmp/custom.db")
	t.Setenv(EnvCrawlWorkers, "8")
	t.Setenv(EnvCrawlTimeout, "1500ms")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("合法环境变量下 Load 不应报错，实际错误: %v", err)
	}

	if cfg.HTTPAddr != "0.0.0.0:19090" {
		t.Errorf("HTTPAddr 应被环境变量覆盖为 0.0.0.0:19090，实际 %q", cfg.HTTPAddr)
	}
	if cfg.DBPath != "/tmp/custom.db" {
		t.Errorf("DBPath 应被环境变量覆盖为 /tmp/custom.db，实际 %q", cfg.DBPath)
	}
	if cfg.CrawlWorkers != 8 {
		t.Errorf("CrawlWorkers 应被环境变量覆盖为 8，实际 %d", cfg.CrawlWorkers)
	}
	if cfg.CrawlTimeout != 1500*time.Millisecond {
		t.Errorf("CrawlTimeout 应被环境变量覆盖为 1500ms，实际 %s", cfg.CrawlTimeout)
	}
}

func TestLoadInvalid(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"工人数非数字", EnvCrawlWorkers, "abc"}, // 字符串转整数必失败
		{"工人数为零", EnvCrawlWorkers, "0"},    // 0 不符合 > 0
		{"工人数为负数", EnvCrawlWorkers, "-3"},  // 负数不符合 > 0
		{"超时格式非法", EnvCrawlTimeout, "ten"}, // 缺少 s/ms 单位，解析必失败
		{"超时为零", EnvCrawlTimeout, "0s"},    // 0 秒不符合 > 0
		{"超时为负数", EnvCrawlTimeout, "-2s"},  // 负时长不符合 > 0
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(EnvHTTPAddr, "")
			t.Setenv(EnvDBPath, "")
			t.Setenv(EnvCrawlWorkers, "")
			t.Setenv(EnvCrawlTimeout, "")
			t.Setenv(tc.key, tc.value)

			_, err := Load()
			if err == nil {
				t.Errorf("当 %s=%q 时 Load 应返回错误，实际返回了 nil", tc.key, tc.value)
			}
		})
	}
}

func TestLoadFriendsURL(t *testing.T) {
	t.Run("合法地址", func(t *testing.T) {
		// 清空其他变量，只设置本用例关心的
		t.Setenv(EnvHTTPAddr, "")
		t.Setenv(EnvDBPath, "")
		t.Setenv(EnvCrawlWorkers, "")
		t.Setenv(EnvCrawlTimeout, "")
		t.Setenv(EnvFriendsURL, "https://blog.alon.com/friends.json")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("合法地址不应报错: %v", err)
		}
		if cfg.FriendsURL != "https://blog.alon.com/friends.json" {
			t.Errorf("FriendsURL 解析不对: %q", cfg.FriendsURL)
		}
	})

	t.Run("非法地址", func(t *testing.T) {
		t.Setenv(EnvHTTPAddr, "")
		t.Setenv(EnvDBPath, "")
		t.Setenv(EnvCrawlWorkers, "")
		t.Setenv(EnvCrawlTimeout, "")
		t.Setenv(EnvFriendsURL, "not-a-url") // 没有 http/https scheme

		if _, err := Load(); err == nil {
			t.Error("非法地址应报错")
		}
	})

	t.Run("默认不启用", func(t *testing.T) {
		t.Setenv(EnvHTTPAddr, "")
		t.Setenv(EnvDBPath, "")
		t.Setenv(EnvCrawlWorkers, "")
		t.Setenv(EnvCrawlTimeout, "")
		t.Setenv(EnvFriendsURL, "")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("空串不应报错: %v", err)
		}
		if cfg.FriendsURL != "" {
			t.Errorf("未配置时应为空串，实际: %q", cfg.FriendsURL)
		}
	})
}
