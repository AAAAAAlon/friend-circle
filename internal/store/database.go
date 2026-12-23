package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(dbPath string) (*gorm.DB, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, fmt.Errorf("数据库文件路径 dbPath 不能为空")
	}

	dir := filepath.Dir(dbPath)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("创建数据库目录 %s 失败: %w", dir, err)
		}
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Warn),
		TranslateError: true, //把数据库错误翻译成 gorm.ErrDuplicatedKey 等标准错误
	})
	if err != nil {
		return nil, fmt.Errorf("打开SQLite 数据库失败：%w", err)
	}

	if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		return nil, fmt.Errorf("开启外键约束失败： %w", err)
	}
	if err := db.Exec("PRAGMA journal_mode = WAL;").Error; err != nil {
		return nil, fmt.Errorf("设置 WAL 模式失败：%w", err)
	}
	if err := db.Exec("PRAGMA busy_timeout = 5000;").Error; err != nil {
		return nil, fmt.Errorf("设置 busy_timeout 失败：%w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层数据库连接池失败: %w", err)
	}
	// SQLite 是“多读者、单写者”模型，简单自托管服务限制单连接：
	// 1. 天然串行化写入，避免锁冲突；2. 保证上面 PRAGMA 设置始终生效（PRAGMA 只对单个连接有效）
	sqlDB.SetMaxOpenConns(1)    // 连接池最多同时开 1 个连接
	sqlDB.SetMaxIdleConns(1)    // 空闲时也保留这 1 个连接
	sqlDB.SetConnMaxLifetime(0) // 0 = 连接永不过期（配合上面保证单连接常驻）

	// AutoMigrate（自动迁移）：按我们三个模型结构体的定义自动建表、建索引、建外键。
	// 参数前面的 & 是“取地址”：&Friend{} 表示临时造一个空的 Friend 并取它的内存指针。
	// 括号里可以连续传多个模型（这叫“可变参数”写法，...any），一次把三张表全建了
	if err := db.AutoMigrate(&Friend{}, &Article{}, &SyncRun{}); err != nil {
		return nil, fmt.Errorf("自动迁移建表失败: %w", err)
	}

	return db, nil
}
