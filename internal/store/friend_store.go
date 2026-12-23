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
