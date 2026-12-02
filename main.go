package main

import (
	"exmaple.com/rest-api/db"
	"exmaple.com/rest-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	//fmt.Println("Test")
	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8081")
}
