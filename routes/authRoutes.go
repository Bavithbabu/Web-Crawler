package routes

import (
	"feedcrawler/controllers"

	"github.com/gin-gonic/gin"
)

func Authroutes(incomingRoutes *gin.Engine){
	incomingRoutes.POST("signup",controllers.Signup())
	incomingRoutes.POST("signin",controllers.Signin())
}