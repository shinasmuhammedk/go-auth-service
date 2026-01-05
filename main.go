package main

import (
	"golang-auth-crud/config"
	"golang-auth-crud/handlers"
	"golang-auth-crud/middleware"
	"golang-auth-crud/models"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
    config.DB.AutoMigrate(&models.User{})
    
    r := gin.Default()
    r.LoadHTMLGlob("templates/*")
    
    r.POST("/signup", handlers.Signup)
    r.POST("/login", handlers.Login)
    
    admin := r.Group("/admin")
    admin.Use(middleware.AuthMiddleware("admin"))
    {
        admin.GET("/users", handlers.GetUsers)
    }
    
    r.Run(":8080")
}