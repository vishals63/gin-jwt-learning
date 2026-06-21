package routes

import (
	"jwt-learning/controller"

	"github.com/gin-gonic/gin"
)

func Learningjwt(r *gin.Engine) {

	r.POST("/register", controller.Register)
	r.POST("/login", controller.Login)
}
