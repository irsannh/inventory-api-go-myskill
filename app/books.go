package app

import (
	"fmt"
	"inventory-book-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

type Handler struct {
	DB *gorm.DB
}

func New(db *gorm.DB) Handler {
	return Handler{DB: db}
}

func (h *Handler) GetBooks(ctx *gin.Context) {
	var books []models.Book
	h.DB.Find(&books)
	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Home page",
		"payload": books,
		"auth": ctx.Query("auth"),
	})
}

func (h *Handler) GetBookById(ctx *gin.Context) {
	bookId := ctx.Param("id")
	var books models.Book
	if h.DB.Find(&books, "id=?", bookId).RecordNotFound() {
		ctx.AbortWithStatus(http.StatusNotFound)
	}

	ctx.HTML(http.StatusOK, "book.html", gin.H{
		"title": books.Title,
		"payload": books,
		"auth": ctx.Query("auth"),
	})
}

func (h *Handler) AddBook(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "formBook.html", gin.H{
		"title": "add book",
		"auth": ctx.Query("auth"),
	})
}

func (h *Handler) PostBook(ctx *gin.Context) {
	var books models.Book
	ctx.Bind(&books)
	h.DB.Create(&books)
	ctx.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/books?auth=%s", ctx.PostForm("auth")))
}

func (h *Handler) UpdateBook(ctx *gin.Context) {
	var books models.Book
	bookId := ctx.Param("id")
	if h.DB.Find(&books, "id=?", bookId).RecordNotFound(){
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Not Found",
		})
	}
	ctx.HTML(http.StatusOK, "formBook.html", gin.H{
		"title": "add book",
		"payload": books,
		"auth": ctx.Query("auth"),
	})
}

func (h *Handler) PutBook(ctx *gin.Context) {
	var books models.Book
	bookId := ctx.Param("id")
	if h.DB.Find(&books, "id=?", bookId).RecordNotFound(){
		ctx.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Not Found",
		})
	}

	var reqBook = books
	ctx.Bind(&reqBook)
	h.DB.Model(&books).Where("id=?", bookId).Update(reqBook)
	ctx.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/book/%s?auth=%s", bookId, ctx.PostForm("auth")))
	
}

func (h *Handler) DeleteBook(ctx *gin.Context) {
	var books models.Book

	bookId := ctx.Param("id")
	h.DB.Delete(&books, "id=?", bookId)
	ctx.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/books?auth=%s", ctx.PostForm("auth")))
}