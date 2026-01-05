package middleware

import (
	"golang-auth-crud/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(role string) gin.HandlerFunc{
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == ""{
            c.JSON(http.StatusBadRequest, gin.H{
                "Error":"Missing token",
            })
            c.Abort()
            return 
        }
        
        tokenString := strings.Split(authHeader, " ")[1]
        token,err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
            return utils.AccessSecret,nil
        })
        
        if err != nil{
            c.JSON(http.StatusBadRequest, gin.H{
                "Error":"Invalid Request",
            })
            c.Abort()
            return
        }
        
        claims := token.Claims.(jwt.MapClaims)
        if role != "" && claims["role"] != role {
            c.JSON(http.StatusBadRequest, gin.H{
                "Error":"Forbidden",
            })
            return 
        }
        c.Next()
    }
}