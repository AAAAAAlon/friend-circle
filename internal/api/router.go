package api

import (
	"github.com/gin-gonic/gin"
)

func NewRouter(h *Handler) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", h.healthz)

	v1 := r.Group("/v1")
	{
		v1.GET("/articles", h.listArticles)
		v1.GET("/friends", h.listFriends)
		v1.GET("/friends/:id", h.getFriend)
		v1.POST("/friends", h.createFriend)
		v1.POST("/friends/sync", h.syncFriends)
		v1.PUT("/friends/:id", h.updateFriend)
		v1.DELETE("/friends/:id", h.deleteFriend)
	}
	return r
}
