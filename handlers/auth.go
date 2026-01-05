package handlers

import (
	"golang-auth-crud/config"
	"golang-auth-crud/models"
	"golang-auth-crud/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context){
    var input models.User
    
    if err := c.ShouldBindJSON(&input); err != nil{
        c.JSON(http.StatusBadRequest, gin.H{
            "Error":"Invalid input",
        })
        return
    }
    
    hash , err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"Failed to hash password",
        })
        return
    }
    input.Password = string(hash)
    
    config.DB.Create(&input)
    c.JSON(http.StatusOK, gin.H{
        "Message":"Signup successfull",
    })
}



func Login(c *gin.Context){
    var input models.User
    var user models.User
    
    if err := c.ShouldBindJSON(&input); err != nil{
        c.JSON(http.StatusBadRequest, gin.H{
            "Error":"Invalid",
        })
    }
    
    if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"invalid credentials",
        })
        return
    }
    
    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) !=  nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"Invalid credentials",
        })
        return
    }
    
    
    access, err := utils.GenerateAccessToken(user.ID, user.Role)
    if err != nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"Failed to create access token",
        })
        return
    }
    
    refresh, err := utils.GeneraterefreshToken(user.ID)
    if err != nil{
        c.JSON(http.StatusUnauthorized, gin.H{
            "Error":"fFailed to create refersh token",
        })
        return
    }
    
    c.SetCookie("refresh_token", refresh, 604800, "/", "", true, true)
    
    c.JSON(http.StatusOK, gin.H{
        "Access Token":access,
    })
}