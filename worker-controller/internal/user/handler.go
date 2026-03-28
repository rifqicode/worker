package user

import (
	"log"
	"net/http"
	"worker-controller/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	userService Service
}

type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=128"`
	IsActive *bool  `json:"is_active,omitempty"`
}

type UpdateUserRequest struct {
	Name     string `json:"name" validate:"omitempty,min=2,max=100"`
	Email    string `json:"email" validate:"omitempty,email"`
	Password string `json:"password" validate:"omitempty,min=6,max=128"`
	IsActive *bool  `json:"is_active,omitempty"`
}

func NewHandler(userService Service) *Handler {
	return &Handler{userService: userService}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user with name, email, and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body User true "User object"
// @Success 201 {object} User
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /users [post]
func (h *Handler) CreateUser(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in CreateUser: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	var req CreateUserRequest

	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		IsActive: true,
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := h.userService.CreateUser(&user); err != nil {
		log.Printf("Error creating user: %v", err)
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User created successfully", user.ToUserResponse())
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get a single user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} User
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in GetUser: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	idStr := c.Param("id")
	if idStr == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	user, err := h.userService.GetUserByID(idStr)
	if err != nil {
		log.Printf("Error getting user by ID %s: %v", idStr, err)
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Get all users from the database
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} User
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /users [get]
func (h *Handler) GetAllUsers(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in GetAllUsers: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	users, err := h.userService.GetAllUsers()
	if err != nil {
		log.Printf("Error getting all users: %v", err)
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// UpdateUser godoc
// @Summary Update user
// @Description Update an existing user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param user body User true "User object"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in UpdateUser: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	idStr := c.Param("id")
	if idStr == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	var req UpdateUserRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := h.userService.UpdateUser(idStr, &user); err != nil {
		log.Printf("Error updating user ID %s: %v", idStr, err)
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", nil)
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete a user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in DeleteUser: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	idStr := c.Param("id")
	if idStr == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID format")
		return
	}

	if err := h.userService.DeleteUser(idStr); err != nil {
		log.Printf("Error deleting user ID %s: %v", idStr, err)
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}
