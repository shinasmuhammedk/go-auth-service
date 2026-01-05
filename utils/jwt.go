package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var AccessSecret = []byte("access_secret")
var RefreshSecret = []byte("refresh_secret")

func GenerateAccessToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{
        "user_id":userID,
        "role":role,
        "exp":time.Now().Add(15 * time.Minute).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(AccessSecret)
}


func GeneraterefreshToken(userId uint) (string,error){
    claims := jwt.MapClaims{
        "user_id":userId,
        "exp":time.Now().Add(7 * 24 * time.Hour).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(RefreshSecret)
}