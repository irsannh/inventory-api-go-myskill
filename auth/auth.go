package auth

import (
	"inventory-book-api/models"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

func HomeHandler(ctx *gin.Context) {
	ctx.Redirect(http.StatusMovedPermanently, "/login")
}

func LoginGetHandler(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "login.html", gin.H{
		"content": "",
	})
}

func LoginPostHandler(ctx *gin.Context) {
	var credential models.Login
	err := ctx.Bind(&credential)
	if err != nil {
		ctx.HTML(http.StatusBadRequest, "login.html", gin.H{
			"content": "Username/Password is Invalid Request",
		})
	}

	if credential.Username != models.USER || credential.Password != models.PASSWORD {
		ctx.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"content": "Username/Password is Invalid",
		})
	} else {
		claim := jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Minute * 5).Unix(),
			Issuer: "book inventory",
			IssuedAt: time.Now().Unix(),
		}
		
		sign := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
		token, err := sign.SignedString([]byte(models.SECRET))
		if err != nil {
			ctx.HTML(http.StatusInternalServerError, "login.html", gin.H{
				"content": "Invalid Login",
			})
			ctx.Abort()
		}
		
		q := url.Values{}
		q.Set("auth", token)
		location := url.URL{Path: "/books", RawQuery: q.Encode()}
		ctx.Redirect(http.StatusMovedPermanently, location.RequestURI())
	}
}