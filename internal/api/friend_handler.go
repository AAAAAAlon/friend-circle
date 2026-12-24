package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/AAAAAAlon/friend-circle/internal/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createFriendRequest struct {
	Name      string `json:"name" binding:"required"`
	SiteURL   string `json:"site_url" binding:"required"`
	FeedURL   string `json:"feed_url"`
	AvatarURL string `json:"avatar"`
}

type friendFileEntry struct {
	Name   string `json:"name" binding:"required"`
	URL    string `json:"url" binding:"required"`
	Feed   string `json:"feed"`
	Avatar string `json:"avatar"`
}

func toFriendDTO(f store.Friend) Friend {
	return Friend{
		ID:      int64(f.ID),
		Name:    f.Name,
		Avatar:  f.AvatarURL,
		SiteURL: f.SiteURL,
	}
}

func parseID(s string) (uint, error) {
	n, err := strconv.ParseUint(s, 10, 64) // 十进制、最大 64 位
	if err != nil || n == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(n), nil
}

// validateFriendURLs 校验三个 URL 字段；返回空串表示通过
func validateFriendURLs(req createFriendRequest) string {
	if msg := checkURL(req.SiteURL); msg != "" {
		return msg
	}
	if msg := checkURL(req.FeedURL); msg != "" {
		return msg
	}
	return checkURL(req.AvatarURL)
}

// checkURL 必须是合法的 http/https 地址；空串视为"未填"直接通过
func checkURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "URL 格式非法（需 http/https）: " + raw
	}
	return ""
}

func (h *Handler) listFriends(c *gin.Context) {
	friends, err := h.friends.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取友链失败"})
		return
	}
	res := make([]Friend, 0, len(friends))

	for _, friend := range friends {
		res = append(res, toFriendDTO(friend))
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *Handler) getFriend(c *gin.Context) {
	id, err := parseID(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的id"})
		return
	}
	f, err := h.friends.GetByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "友链不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取友链失败"})
		return
	}
	c.JSON(http.StatusOK, toFriendDTO(*f))
}

func (h *Handler) createFriend(c *gin.Context) {
	var req createFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": bindErrorMessage(err)})
		return
	}
	validate := validateFriendURLs(req)
	if validate != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": validate})
		return
	}
	friend := store.Friend{
		Name:      req.Name,
		SiteURL:   req.SiteURL,
		AvatarURL: req.AvatarURL,
		FeedURL:   req.FeedURL,
		Enabled:   true,
	}
	if err := h.friends.Create(&friend); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) { // 唯一索引冲突 = 站点已存在
			c.JSON(http.StatusConflict, gin.H{"error": "该站点已添加过"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建友链失败"})
		return
	}
	c.JSON(http.StatusCreated, toFriendDTO(friend))
}

func (h *Handler) updateFriend(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的id"})
		return
	}
	var req createFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": bindErrorMessage(err)})
		return
	}
	validate := validateFriendURLs(req)
	if validate != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": validate})
		return
	}
	friend := store.Friend{
		ID:        id,
		Name:      req.Name,
		SiteURL:   req.SiteURL,
		AvatarURL: req.AvatarURL,
		FeedURL:   req.FeedURL,
		Enabled:   true,
	}
	if err := h.friends.Update(&friend); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建友链失败"})
		return
	}
	c.JSON(http.StatusOK, toFriendDTO(friend))

}

func (h *Handler) deleteFriend(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 id"})
		return
	}
	if err := h.friends.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "友链不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "友链删除失败"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) syncFriends(c *gin.Context) {
	if h.friendURL == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "未配置 FRIENDS_URL，同步功能未启用"})
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(h.friendURL)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "拉取友链列表失败" + err.Error()})
		return
	}
	//延迟关闭body，释放链接
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Warn("关闭响应体失败", "err", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("拉取友链列表失败，上游返回 %d", resp.StatusCode)})
		return
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "读取友链列表失败: " + err.Error()})
		return
	}
	var entries []friendFileEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "友链列表格式错误: " + err.Error()})
		return
	}
	added, updated := 0, 0
	siteURLs := make([]string, 0, len(entries))
	for _, entry := range entries {
		f := store.Friend{
			Name:      entry.Name,
			SiteURL:   entry.URL,
			FeedURL:   entry.Feed,
			AvatarURL: entry.Avatar,
			Enabled:   true,
		}
		created, err := h.friends.UpsertBySiteURL(&f)
		if err != nil {
			slog.Warn("同步单条友链失败，已失败", "url", entry.URL, "err", err)
			continue
		}
		if created {
			added++
		} else {
			updated++
		}
		siteURLs = append(siteURLs, entry.URL)

	}
	// 数据库里 enabled 但不在本次名单里的 → 标记停用
	disabled, err := h.friends.DisableMissing(siteURLs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "停用失踪友链失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"added":    added,
		"updated":  updated,
		"disabled": disabled,
	})
}
