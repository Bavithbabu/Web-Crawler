package main

import (
	"feedcrawler/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	routes.Authroutes(r)

	routes.UserR

	r.Run()
}
