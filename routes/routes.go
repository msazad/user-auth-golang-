// route/route.go

package routes

import (
	"userauth/src/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	api := router.Group("/api")

	api.POST("/signup", controllers.NewUserController().Signup)
	api.POST("/login", controllers.NewUserController().Login)

}
