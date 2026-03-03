package router

import (
	"github.com/gin-gonic/gin"
	"github.com/onboard-project1/internal/handler"
	"github.com/onboard-project1/internal/repo"
	"github.com/onboard-project1/internal/service"
	"gorm.io/gorm"
)

func RegisterMemberRoutes(r *gin.RouterGroup, db *gorm.DB) {
	repo := repo.NewMemberRepository(db)
	service := service.NewMemberService(repo)
	handler := handler.NewMemberHandler(service)

	members := r.Group("/members")
	{
		members.GET("", handler.GetAll)
	}
}
