package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/go-boilerplate/internal/auth"
	"github.com/yourorg/go-boilerplate/internal/models"
	"github.com/yourorg/go-boilerplate/internal/repository"
	"github.com/yourorg/go-boilerplate/pkg/response"
	"github.com/yourorg/go-boilerplate/pkg/validator"
)

// AuthHandler handles authentication-related routes.
type AuthHandler struct {
	userRepo   repository.UserRepository
	authSvc    *auth.Service
	validate   *validator.Validator
}

func NewAuthHandler(
	userRepo repository.UserRepository,
	authSvc *auth.Service,
	validate *validator.Validator,
) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
		authSvc:  authSvc,
		validate: validate,
	}
}

// Register godoc
// @Summary      Register a new user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.RegisterRequest  true  "Register payload"
// @Success      201   {object}  response.Body{data=models.UserResponse}
// @Failure      400   {object}  response.Body
// @Failure      409   {object}  response.Body
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if errs := h.validate.Struct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	user := &models.User{
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      models.RoleUser,
	}

	if err := user.SetPassword(req.Password); err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to process request", nil)
		return
	}

	if err := h.userRepo.Create(c.Request.Context(), user); err != nil {
		if errors.Is(err, repository.ErrDuplicateKey) {
			response.Error(c, http.StatusConflict, "email already registered", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to create user", nil)
		return
	}

	response.Success(c, http.StatusCreated, "user registered successfully", user.ToResponse())
}

// Login godoc
// @Summary      Login with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.LoginRequest  true  "Login payload"
// @Success      200   {object}  response.Body{data=auth.TokenPair}
// @Failure      400   {object}  response.Body
// @Failure      401   {object}  response.Body
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if errs := h.validate.Struct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	user, err := h.userRepo.GetByEmail(c.Request.Context(), req.Email)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid credentials", nil)
		return
	}

	if !user.IsActive {
		response.Error(c, http.StatusForbidden, "account is deactivated", nil)
		return
	}

	if !user.CheckPassword(req.Password) {
		response.Error(c, http.StatusUnauthorized, "invalid credentials", nil)
		return
	}

	tokens, err := h.authSvc.GenerateTokenPair(c.Request.Context(), user)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to generate tokens", nil)
		return
	}

	response.Success(c, http.StatusOK, "login successful", tokens)
}

// Refresh godoc
// @Summary      Refresh access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      models.RefreshRequest  true  "Refresh token"
// @Success      200   {object}  response.Body{data=auth.TokenPair}
// @Failure      401   {object}  response.Body
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req models.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	claims, err := h.authSvc.ValidateRefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid or expired refresh token", nil)
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "invalid token claims", nil)
		return
	}
	user, err := h.userRepo.GetByID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "user not found", nil)
		return
	}

	tokens, err := h.authSvc.GenerateTokenPair(c.Request.Context(), user)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to generate tokens", nil)
		return
	}

	response.Success(c, http.StatusOK, "tokens refreshed", tokens)
}

// Logout godoc
// @Summary      Logout current user
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.Body
// @Failure      401  {object}  response.Body
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID := MustGetUserID(c)

	if err := h.authSvc.RevokeRefreshToken(c.Request.Context(), userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "logout failed", nil)
		return
	}

	response.Success(c, http.StatusOK, "logged out successfully", nil)
}

// Me godoc
// @Summary      Get current user profile
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.Body{data=models.UserResponse}
// @Failure      401  {object}  response.Body
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	userID := MustGetUserID(c)

	user, err := h.userRepo.GetByID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found", nil)
		return
	}

	response.Success(c, http.StatusOK, "profile retrieved", user.ToResponse())
}
