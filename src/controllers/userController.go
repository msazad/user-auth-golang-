package controllers

import (
	"log"
	"net/http"
	"userauth/src/dto"
	"userauth/src/models"
	"userauth/src/service"
	"userauth/utils/constant"
	"userauth/utils/response"

	"github.com/gin-gonic/gin"
)

// UserController holds user service
type UserController struct {
	UserService *service.UserService
}

func NewUserController() *UserController {
	return &UserController{
		UserService: &service.UserService{},
	}
}

// Signup godoc
// @Summary      Register a new user
// @Description  Handles user registration
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.SignupInput true "Signup input"
// @Success      201 {object} models.User "User registered successfully"
// @Failure      400 {object} response.Error "Bad request"
// @Failure      409 {object} response.Error "User already exists"
// @Failure      500 {object} response.Error "Internal server error"
// @Router       /api/signup [post]
func (uc *UserController) Signup(c *gin.Context) {
	var input dto.SignupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorMessage(constant.BADREQUEST, err))
		return
	}

	user, err := uc.UserService.Signup(input.Email, input.Password, input.Name)
	if err != nil {
		if err.Error() == "user already exists" {
			c.JSON(http.StatusConflict, response.ErrorMessage(constant.CONFLICT, err))
			return
		}
		log.Println("Error registering user:", err)
		c.JSON(http.StatusInternalServerError, response.ErrorMessage(constant.INTERNALSERVERERROR, err))
		return
	}

	usr := models.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	c.JSON(http.StatusCreated, response.SuccessResponseMsg(usr, "User registered successfully"))
}

// Login godoc
// @Summary      Login user
// @Description  Authenticates user and returns JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginInput true "Login input"
// @Success      200 {object} response.Success "JWT Token"
// @Failure      400 {object} response.Error "Bad request"
// @Failure      401 {object} response.Error "Unauthorized"
// @Failure      403 {object} response.Error "Email not verified"
// @Failure      500 {object} response.Error "Internal server error"
// @Router       /api/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var input dto.LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorMessage(constant.BADREQUEST, err))
		return
	}

	token, _, err := uc.UserService.Login(input.Email, input.Password)
	if err != nil {
		switch err.Error() {
		case "user not found":
			c.JSON(http.StatusUnauthorized, response.ErrorMessage(constant.UNAUTHORIZED, err))
		case "email not verified":
			c.JSON(http.StatusForbidden, response.ErrorMessage(constant.FORBIDDEN, err))
		case "incorrect password":
			c.JSON(http.StatusUnauthorized, response.ErrorMessage(constant.UNAUTHORIZED, err))
		default:
			log.Println("Error logging in user")
			c.JSON(http.StatusInternalServerError, response.ErrorMessage(constant.INTERNALSERVERERROR, err))
		}
		return
	}

	c.JSON(http.StatusOK, response.SuccessResponse(token))
}
