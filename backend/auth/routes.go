package auth

import (
	"github.com/gin-gonic/gin"
)

func Init(api *gin.RouterGroup, service *AuthService, cookieSecure bool) {
	group := api.Group("")
	handler := NewAuthHandler(service, cookieSecure)

	group.POST("/register", handler.Register)
	group.POST("/login", handler.Login)
	group.POST("/refresh", handler.Refresh)
	group.POST("/logout", handler.Logout)
}
