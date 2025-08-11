package middleware

import (
	"fmt"
	"inventory-book-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

func AuthValid(ctx *gin.Context) {
	var tokenString string;
	tokenString = ctx.Query("auth")
	if tokenString == "" {
		tokenString = ctx.PostForm("auth")
		if tokenString == "" {
			ctx.HTML(http.StatusUnauthorized, "login.html", gin.H{
				"content": "token nil",
			})
			ctx.Abort()
		}
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, invalid := t.Method.(*jwt.SigningMethodHMAC);!invalid {
			return nil, fmt.Errorf("Invalid Token", t.Header["alg"])
		}
		return []byte(models.SECRET), nil
	})

	if token != nil && err == nil {
		fmt.Println("Token Verified")
		ctx.Next()
	} else {
		ctx.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"content": "Token is empty",
		})
		ctx.Abort()
	}
}
