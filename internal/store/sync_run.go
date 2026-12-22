package store

import "time"

type SyncRun struct {
	ID uint `gorm:"primaryKey"`

	StartedAt *time.Time `gorm:"not null;index"`

	FinishedAt *time.Time

	Status string `gorm:"size:16;not null;default:running;index"`

	TotalFriends int `gorm:"not null;default:0"`

	SuccessFriends int `gorm:"not null;default:0"`

	FailedFriends int `gorm:"not null;default:0"`

	NewArticles int `gorm:"not null;default:0"`

	ErrorMessage string `gorm:"type:text"`
}
