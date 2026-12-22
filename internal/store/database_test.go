package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/gorm"
)

func mustOpenDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(path)
	if err != nil {
		t.Fatalf("打开数据库失败：%v", err)
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return db, path
}

func TestOpenCreatesTables(t *testing.T) {
	db, path := mustOpenDB(t)
	var count int
	err := db.Raw("select count(*) from sqlite_master where type = 'table' and name in ('friends','articles','sync_runs');").Scan(&count).Error
	if err != nil {
		t.Fatalf("查询表清单失败: %v", err)
	}
	if count != 3 {
		t.Errorf("应建出 friends/articles/sync_runs 三张表，实际查到 %d 张", count)
	}

	// 检查数据库文件真的落盘了（Open 会自动创建 ./data 这类目录，这里直接验证文件存在）
	if _, err := os.Stat(path); err != nil {
		t.Errorf("数据库文件应已创建在 %s，实际 stat 报错: %v", path, err)
	}

	// 幂等验证：对同一个文件再 Open 一次（内部的 AutoMigrate 应跳过已存在的表）
	db2, err := Open(path)
	if err != nil {
		t.Fatalf("重复打开同一数据库不应报错，实际: %v", err)
	}
	if sqlDB, err := db2.DB(); err == nil {
		_ = sqlDB.Close()
	}
}

// TestUniqueIndexAndForeignKey 验证：联合唯一索引和外键约束真实生效。
func TestUniqueIndexAndForeignKey(t *testing.T) {
	db, _ := mustOpenDB(t)
	now := time.Now().UTC() // 时间统一 UTC，与生产代码约定一致

	// 插入一个好友：db.Create 是 GORM 的“新增记录”方法，传模型指针
	f := Friend{
		Name:    "测试好友",
		SiteURL: "https://blog.example.com/",
		FeedURL: "https://blog.example.com/feed.xml",
	}
	if err := db.Create(&f).Error; err != nil {
		t.Fatalf("创建好友失败: %v", err)
	}
	if f.ID == 0 {
		t.Fatal("插入成功后 GORM 应把自增主键回填到 f.ID，实际仍为 0")
	}

	// 给这个好友插入一篇文章
	a := Article{
		FriendID:    f.ID,
		Title:       "你好世界",
		URL:         "https://blog.example.com/hello",
		Excerpt:     "测试摘要",
		PublishedAt: now,
		DedupKey:    "guid-1",
		FirstSeenAt: now,
	}
	if err := db.Create(&a).Error; err != nil {
		t.Fatalf("创建文章失败: %v", err)
	}

	// 场景 1：同一好友、同一 dedup_key 再插一条，应触发 (friend_id, dedup_key) 唯一索引冲突
	dup := a   // 复制一份文章数据
	dup.ID = 0 // 主键归零：GORM 凭 ID 判断“新增还是更新”，ID 为 0 才会执行 INSERT
	dup.Title = "重复文章"
	if err := db.Create(&dup).Error; err == nil {
		t.Error("相同 friend_id + dedup_key 应违反唯一索引，但实际插入成功")
	}

	// 场景 2：friend_id 指向不存在的好友（999），应触发外键约束错误
	orphan := Article{
		FriendID:    999,
		Title:       "孤儿文章",
		URL:         "https://blog.example.com/orphan",
		PublishedAt: now,
		DedupKey:    "guid-x",
		FirstSeenAt: now,
	}
	if err := db.Create(&orphan).Error; err == nil {
		t.Error("friend_id=999 不存在时应违反外键约束，但实际插入成功")
	}
}

// TestGormAutoTimestamps 验证：GORM 自动维护时间戳、可空字段保持 nil。
func TestGormAutoTimestamps(t *testing.T) {
	db, _ := mustOpenDB(t)

	// 故意不填 CreatedAt / UpdatedAt / LastFetchedAt，看 GORM 怎么处理
	f := Friend{
		Name:    "自动时间好友",
		SiteURL: "https://auto.example.com/",
	}
	if err := db.Create(&f).Error; err != nil {
		t.Fatalf("创建好友失败: %v", err)
	}

	// 用主键回查这条记录：db.First(&目标变量, 主键值)
	var got Friend
	if err := db.First(&got, f.ID).Error; err != nil {
		t.Fatalf("按主键回查好友失败: %v", err)
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreatedAt 应由 GORM 自动填充为当前时间，实际仍为零值")
	}
	if got.UpdatedAt.IsZero() {
		t.Error("UpdatedAt 应由 GORM 自动填充为当前时间，实际仍为零值")
	}
	if got.LastFetchedAt != nil {
		t.Error("LastFetchedAt 未赋值时应保持 nil，实际却非 nil")
	}
}
