package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) *gin.Engine {
	h := NewHandler(db)

	r := gin.Default()

	r.GET("/healthz", h.healthz)
	r.GET("/v1/articles", h.listArticles)
	r.GET("/v1/friends", h.listFriends)
	r.GET("/v1/friends/:id", h.getFriend)
	r.POST("/v1/friends", h.createFriend)
	r.PUT("/v1/friends/:id", h.updateFriend)
	r.DELETE("/v1/friends/:id", h.deleteFriend)
	return r
}
