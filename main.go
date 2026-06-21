package main

import (
	"jwt-learning/config"
	"jwt-learning/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDB()

	r := gin.Default()

	routes.Learningjwt(r)

	r.Run(":8080")

}
