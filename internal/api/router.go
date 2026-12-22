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

	return r
}
