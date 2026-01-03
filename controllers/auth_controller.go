package controllers

import (
	"base-api-golang/models"
	"base-api-golang/services"
	"net/http"

	"base-api-golang/utils"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	service services.AuthService
}

func NewAuthController(service services.AuthService) *AuthController {
	return &AuthController{service}
}

func (c *AuthController) Register(ctx *gin.Context) {
	var input models.User
	if err := ctx.ShouldBindJSON(&input); err != nil {
		response := utils.APIResponse("Register failed", http.StatusBadRequest, "error", err.Error())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	user, err := c.service.Register(input)
	if err != nil {
		response := utils.APIResponse("Register failed", http.StatusInternalServerError, "error", nil)
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	response := utils.APIResponse("Account has been registered", http.StatusOK, "success", user)
	ctx.JSON(http.StatusOK, response)
}

func (c *AuthController) Login(ctx *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		response := utils.APIResponse("Login failed", http.StatusBadRequest, "error", err.Error())
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	token, err := c.service.Login(input.Email, input.Password)
	if err != nil {
		response := utils.APIResponse("Login failed", http.StatusUnauthorized, "error", "Invalid credentials")
		ctx.JSON(http.StatusUnauthorized, response)
		return
	}

	response := utils.APIResponse("Login successful", http.StatusOK, "success", token)
	ctx.JSON(http.StatusOK, response)
}
