package store

import "time"

type Friend struct {
	// ID 主键：uint 是无符号整数（只能是非负整数），primaryKey 是驼峰写法
	ID uint `gorm:"primaryKey"`

	// Name 好友名称：size:255 长度限制，not null 不允许为 NULL
	Name string `gorm:"size:255;not null"`

	// SiteURL 博客主页地址：建唯一索引防止重复添加同一个博客
	SiteURL string `gorm:"size:512;not null;uniqueIndex"`

	// FeedURL RSS 订阅源地址：default:'' 表示默认空字符串（注意 default 在双引号内）
	FeedURL string `gorm:"size:512;not null;default:''"`

	// AvatarURL 头像地址：同样默认空字符串
	AvatarURL string `gorm:"size:512;not null;default:''"`

	// Enabled 是否参与抓取：bool 布尔类型（true 或 false），默认开启 true
	Enabled bool `gorm:"not null;default:true"`

	// LastFetchedAt 最近抓取时间：*time.Time 指针类型，允许为 nil（对应数据库 NULL）
	LastFetchedAt *time.Time

	// LastError 最近抓取错误原因：默认空字符串
	LastError string `gorm:"size:1024;not null;default:''"`

	// CreatedAt 创建时间：GORM 自动维护，首次插入时填当前时间
	CreatedAt time.Time

	// UpdatedAt 更新时间：GORM 自动维护，每次更新时刷新
	UpdatedAt time.Time
}
