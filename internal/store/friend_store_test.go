package store

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

// seedFriend 测试辅助：快速造一条友链入库
func seedFriend(t *testing.T, db *gorm.DB, name, siteURL string) Friend {
	t.Helper()
	f := Friend{Name: name, SiteURL: siteURL, Enabled: true}
	if err := db.Create(&f).Error; err != nil {
		t.Fatalf("造测试数据失败: %v", err)
	}
	return f
}

// TestFriendStoreGetBySiteURL 按站点查询：命中 / 未命中
func TestFriendStoreGetBySiteURL(t *testing.T) {
	db, _ := mustOpenDB(t)
	fs := NewFriendStore(db)

	seedFriend(t, db, "阿龙", "https://a.example.com")

	// 命中：字段完整且 ID 正确
	got, err := fs.GetBySiteURL("https://a.example.com")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if got.Name != "阿龙" || got.ID == 0 {
		t.Errorf("结果不对: %+v", got)
	}

	// 未命中：必须是 ErrRecordNotFound（上层靠它分诊 404）
	_, err = fs.GetBySiteURL("https://not-exist.example.com")
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("应返回 ErrRecordNotFound，实际: %v", err)
	}
}

// TestFriendStoreUpsertBySiteURL 同步对齐的三条路径
func TestFriendStoreUpsertBySiteURL(t *testing.T) {
	db, _ := mustOpenDB(t)
	fs := NewFriendStore(db)

	t.Run("新面孔插入", func(t *testing.T) {
		f := Friend{Name: "新人", SiteURL: "https://new.example.com", FeedURL: "https://new.example.com/feed"}
		created, err := fs.UpsertBySiteURL(&f)
		if err != nil {
			t.Fatalf("upsert 失败: %v", err)
		}
		if !created {
			t.Error("新记录应返回 created=true")
		}
		if f.ID == 0 {
			t.Error("插入后 ID 应写回 f")
		}
	})

	t.Run("同 URL 更新保 ID", func(t *testing.T) {
		old := seedFriend(t, db, "旧名", "https://b.example.com")
		oldID := old.ID

		f := Friend{Name: "新名", SiteURL: "https://b.example.com", AvatarURL: "https://b.example.com/a.png"}
		created, err := fs.UpsertBySiteURL(&f)
		if err != nil {
			t.Fatalf("upsert 失败: %v", err)
		}
		if created {
			t.Error("已存在应返回 created=false")
		}
		if f.ID != oldID {
			t.Errorf("ID 必须保留：期望 %d，实际 %d", oldID, f.ID)
		}
		if f.Name != "新名" || f.AvatarURL != "https://b.example.com/a.png" {
			t.Errorf("属性未更新: %+v", f)
		}
		// 库里也应只有一条（没产生重复）
		var count int64
		db.Model(&Friend{}).Where("site_url = ?", "https://b.example.com").Count(&count)
		if count != 1 {
			t.Errorf("同 URL 应只有一条记录，实际 %d 条", count)
		}
	})

	t.Run("停用后重新出现应被启用", func(t *testing.T) {
		// 造一个停用状态的
		f := seedFriend(t, db, "消失过", "https://c.example.com")
		db.Model(&Friend{}).Where("id = ?", f.ID).Update("enabled", false)

		incoming := Friend{Name: "消失过", SiteURL: "https://c.example.com"}
		_, err := fs.UpsertBySiteURL(&incoming)
		if err != nil {
			t.Fatalf("upsert 失败: %v", err)
		}
		if !incoming.Enabled {
			t.Error("名单里出现的友链必须被重新启用")
		}
	})
}

// TestFriendStoreDisableMissing 停用不在名单里的友链
func TestFriendStoreDisableMissing(t *testing.T) {
	t.Run("空名单不动任何人", func(t *testing.T) {
		db, _ := mustOpenDB(t) // 独立数据库
		fs := NewFriendStore(db)

		seedFriend(t, db, "甲", "https://a.example.com")
		n, err := fs.DisableMissing(nil) // 空切片/ nil 都不能误伤
		if err != nil {
			t.Fatalf("不应报错: %v", err)
		}
		if n != 0 {
			t.Errorf("空名单应停用 0 条，实际 %d", n)
		}
		var stillEnabled bool
		db.Model(&Friend{}).Select("enabled").Where("site_url = ?", "https://a.example.com").Scan(&stillEnabled)
		if !stillEnabled {
			t.Error("空名单不得停用任何友链")
		}
	})

	t.Run("只停用名单外的", func(t *testing.T) {
		db, _ := mustOpenDB(t) // 独立数据库（不复用①的库）
		fs := NewFriendStore(db)

		seedFriend(t, db, "乙", "https://b.example.com")
		seedFriend(t, db, "丙", "https://c.example.com")

		n, err := fs.DisableMissing([]string{"https://b.example.com"})
		if err != nil {
			t.Fatalf("不应报错: %v", err)
		}
		if n != 1 {
			t.Errorf("应停用 1 条，实际 %d", n)
		}

		var bEnabled, cEnabled bool
		db.Model(&Friend{}).Select("enabled").Where("site_url = ?", "https://b.example.com").Scan(&bEnabled)
		db.Model(&Friend{}).Select("enabled").Where("site_url = ?", "https://c.example.com").Scan(&cEnabled)
		if !bEnabled {
			t.Error("名单内的乙不应被停用")
		}
		if cEnabled {
			t.Error("名单外的丙应被停用")
		}
	})
}
