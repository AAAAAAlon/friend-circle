package api

import "time"

type Friend struct {
	ID      int64  `json:"id,omitempty"`
	Name    string `json:"name"`
	Avatar  string `json:"avatar,omitempty"`
	SiteURL string `json:"site_url,omitempty"`
}

type Article struct {
	ID int `json:"id,omitempty"`

	// Title 文章标题：限制 512 字符长度，非空（不设置 default 时，Go 的零值 "" 也会被当作空串插入）
	Title string `json:"title"`

	// URL 原文链接：非空（链接最长可能到 1024）
	URL string `json:"url"`

	// Excerpt 文章纯文本摘要：type:text 指定数据库列类型为 TEXT，适合存大段文字
	Excerpt string `json:"ecxerpt"`

	// PublishedAt 文章发布时间：非空，并单独建普通索引（以后按时间倒序查文章流会用到索引加速）
	PublishedAt time.Time `json:"published_at"`

	Friend Friend `json:"friend"`
}

// ArticleListResponse 是 GET /v1/articles 的响应体结构。
type ArticleListResponse struct {
	// 【重点】Articles 绝不能加 omitempty！
	// 空切片 + omitempty 会被序列化整个省略掉，前端拿到的就是 undefined；
	// 我们必须保证空列表也输出 "articles": []
	Articles []Article `json:"articles"`

	// 下一页游标：空字符串表示没有更多。同样不能加 omitempty（键必须存在）
	NextCursor string `json:"next_cursor"`
}
