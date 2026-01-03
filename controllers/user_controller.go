package controllers

import (
	"base-api-golang/services"
	"base-api-golang/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(userService services.UserService) *UserController {
	return &UserController{userService}
}

// GetUsers untuk Datatable (With Pagination)
func (c *UserController) GetUsers(ctx *gin.Context) {
	// Ambil query params dengan default value
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	users, pagination, err := c.userService.GetAllUsers(page, pageSize)
	if err != nil {
		response := utils.APIResponse("Failed to fetch users", http.StatusInternalServerError, "error", err.Error())
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response := utils.PaginatedResponse("List of users", http.StatusOK, "success", users, pagination)
	ctx.JSON(http.StatusOK, response)
}

// GetProfile untuk mengambil data user yang sedang login (dari JWT)
func (c *UserController) GetProfile(ctx *gin.Context) {
	// Ambil user_id dari context (set oleh AuthMiddleware)
	userID, exists := ctx.Get("user_id")
	if !exists {
		response := utils.APIResponse("Unauthorized", http.StatusUnauthorized, "error", nil)
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	// Konversi userID dari interface ke uint (JWT menyimpan sebagai float64)
	uid := uint(userID.(float64))

	user, err := c.userService.GetUserByID(uid)
	if err != nil {
		response := utils.APIResponse("User not found", http.StatusNotFound, "error", nil)
		ctx.JSON(http.StatusNotFound, response)
		return
	}

	response := utils.APIResponse("User profile fetched", http.StatusOK, "success", user)
	ctx.JSON(http.StatusOK, response)
}
