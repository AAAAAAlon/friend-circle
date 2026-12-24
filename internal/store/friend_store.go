package store

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type FriendStore struct {
	db *gorm.DB
}

func NewFriendStore(db *gorm.DB) *FriendStore {
	return &FriendStore{db: db}
}

func (s *FriendStore) List() ([]Friend, error) {
	var friends []Friend
	if err := s.db.Order("created_at asc").Find(&friends).Error; err != nil {
		return nil, fmt.Errorf("查询友链列表失败: %w", err)
	}
	return friends, nil
}

func (s *FriendStore) GetByID(id uint) (*Friend, error) {
	var f Friend
	if err := s.db.First(&f, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("查询友链 %v 失败：%w", id, err)
	}
	return &f, nil
}

func (s *FriendStore) Create(f *Friend) error {
	if err := s.db.Create(f).Error; err != nil {
		return fmt.Errorf("创建友链失败：%w", err)
	}
	return nil
}

func (s *FriendStore) Update(f *Friend) error {
	if err := s.db.Save(f).Error; err != nil {
		return fmt.Errorf("更新友链 %d失败：%w", f.ID, err)
	}
	return nil
}

func (s *FriendStore) Delete(id uint) error {
	result := s.db.Delete(&Friend{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除友链失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *FriendStore) GetBySiteURL(siteURL string) (*Friend, error) {
	var f Friend
	err := s.db.Where("site_url = ?", siteURL).Take(&f).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("按站点查询友链失败： %w", err)
	}
	return &f, nil
}

// UpsertBySiteURL 按 site_url 对齐单条友链记录：
//   - 已存在 → 保留原 ID 与抓取历史，仅更新名单属性（name/feed_url/avatar_url），并重新启用，返回 created=false
//   - 不存在 → 插入新记录，返回 created=true
//
// 返回值语义：err 表示操作成败（nil=成功）；created 表示"是否新建记录"（不是"是否成功"）
// 调用方约定：f 传入指针，函数结束时写回完整记录（含原 ID）
func (s *FriendStore) UpsertBySiteURL(friend *Friend) (bool, error) {
	exist, err := s.GetBySiteURL(friend.SiteURL)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := s.db.Create(friend).Error; err != nil {
			return false, fmt.Errorf("插入友链失败: %w", err)
		}
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("查询友链失败：%w", err)
	}
	exist.Name = friend.Name
	exist.AvatarURL = friend.AvatarURL
	exist.FeedURL = friend.FeedURL
	exist.Enabled = true
	if err := s.db.Save(exist).Error; err != nil {
		return false, fmt.Errorf("更新友链失败%w", err)
	}
	*friend = *exist
	return false, nil
}

func (s *FriendStore) DisableMissing(siteURLs []string) (int, error) {
	if len(siteURLs) == 0 {
		return 0, nil
	}

	result := s.db.Model(&Friend{}).
		Where("enabled = ?", true).
		Where("site_url NOT In ?", siteURLs).
		Update("enabled", false)
	if result.Error != nil {
		return 0, fmt.Errorf("停用缺失友链失败%w", result.Error)
	}
	return int(result.RowsAffected), nil
}
