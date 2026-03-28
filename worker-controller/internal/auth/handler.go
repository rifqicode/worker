package auth

import (
	"log"
	"net/http"
	"worker-controller/internal/user"
	"worker-controller/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	authService Service
	userService user.Service
}

func NewHandler(authService Service, userService user.Service) *Handler {
	return &Handler{
		authService: authService,
		userService: userService,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param register body RegisterRequest true "Registration data"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in Register: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	var req RegisterRequest

	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	authResponse, err := h.authService.Register(&req, userAgent, ipAddress)
	if err != nil {
		log.Printf("Error registering user: %v", err)

		if err.Error() == "user with this email already exists" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}

		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", authResponse)
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return access token
// @Tags auth
// @Accept json
// @Produce json
// @Param login body AuthRequest true "Login credentials"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in Login: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	var req AuthRequest

	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	authResponse, err := h.authService.Login(&req, userAgent, ipAddress)
	if err != nil {
		log.Printf("Error logging in user: %v", err)
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", authResponse)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Generate a new access token from existing valid token
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} AuthResponse
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/refresh [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in RefreshToken: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
		return
	}

	if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format")
		return
	}
	token := authHeader[7:]

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	authResponse, err := h.authService.RefreshToken(token, userAgent, ipAddress)
	if err != nil {
		log.Printf("Error refreshing token: %v", err)
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Token refreshed successfully", authResponse)
}

// Me godoc
// @Summary Get current user profile
// @Description Get the profile of the currently authenticated user
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} user.UserResponse
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in Me: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	userID, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUserByID(userIDStr)
	if err != nil {
		log.Printf("Error getting user profile: %v", err)
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User profile retrieved successfully", user.ToUserResponse())
}

// Logout godoc
// @Summary Logout user
// @Description Logout user and invalidate the access token
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in Logout: %v", r)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Internal server error")
		}
	}()

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
		return
	}

	if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format")
		return
	}
	token := authHeader[7:]

	err := h.authService.Logout(token)
	if err != nil {
		log.Printf("Error during logout: %v", err)
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logout successful", map[string]string{
		"message": "Token has been successfully revoked",
	})
}
