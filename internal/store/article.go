package store

import "time"

type Article struct {
	ID uint `gorm:"primaryKey"`

	// FriendID 所属好友的外键列（存的是 friends 表的 id 值）：
	// uniqueIndex:idx_friend_dedup 表示它参与一个叫 idx_friend_dedup 的联合唯一索引
	FriendID uint `gorm:"not null;uniqueIndex:idx_friend_dedup"`

	// Title 文章标题：限制 512 字符长度，非空（不设置 default 时，Go 的零值 "" 也会被当作空串插入）
	Title string `gorm:"size:512;not null"`

	// URL 原文链接：非空（链接最长可能到 1024）
	URL string `gorm:"size:1024;not null"`

	// Excerpt 文章纯文本摘要：type:text 指定数据库列类型为 TEXT，适合存大段文字
	Excerpt string `gorm:"type:text;not null"`

	// PublishedAt 文章发布时间：非空，并单独建普通索引（以后按时间倒序查文章流会用到索引加速）
	PublishedAt time.Time `gorm:"not null;index"`

	// DedupKey 去重键：优先存 RSS 的 guid，没有 guid 时存规范化后的原文链接。
	// 它和上面的 FriendID 写了同一个索引名 idx_friend_dedup，GORM 会把这两列合并建一个联合唯一索引
	DedupKey string `gorm:"size:512;not null;uniqueIndex:idx_friend_dedup"`

	// FirstSeenAt 我们第一次抓到这篇文章的时间：用于统计“这次同步新发现了多少篇”
	FirstSeenAt time.Time `gorm:"not null"`

	// CreatedAt 记录创建时间（GORM 自动填入当前时间）
	CreatedAt time.Time

	// UpdatedAt 记录更新时间（GORM 自动刷新）
	UpdatedAt time.Time

	// Friend 关联对象字段（不产生数据库列）：
	// 左边 Friend 是字段名（以后访问写法是 a.Friend.Name），右边 Friend 是 friend.go 里定义的结构体类型名
	Friend Friend `gorm:"foreignKey:FriendID"`
}
