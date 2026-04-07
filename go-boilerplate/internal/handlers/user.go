package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourorg/go-boilerplate/internal/models"
	"github.com/yourorg/go-boilerplate/internal/repository"
	"github.com/yourorg/go-boilerplate/pkg/response"
	"github.com/yourorg/go-boilerplate/pkg/validator"
)

// UserHandler handles user CRUD routes (admin-facing).
type UserHandler struct {
	userRepo repository.UserRepository
	validate *validator.Validator
}

func NewUserHandler(repo repository.UserRepository, v *validator.Validator) *UserHandler {
	return &UserHandler{userRepo: repo, validate: v}
}

// ListUsers godoc
// @Summary      List all users (admin)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        page   query     int  false  "Page number"   default(1)
// @Param        limit  query     int  false  "Page size"     default(20)
// @Success      200    {object}  response.Body{data=response.PaginatedData}
// @Failure      401    {object}  response.Body
// @Failure      403    {object}  response.Body
// @Router       /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	page := queryInt(c, "page", 1)
	limit := queryInt(c, "limit", 20)

	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	users, total, err := h.userRepo.List(c.Request.Context(), offset, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to list users", nil)
		return
	}

	resp := make([]models.UserResponse, len(users))
	for i, u := range users {
		resp[i] = u.ToResponse()
	}

	response.Success(c, http.StatusOK, "users retrieved", response.Paginated(resp, total, page, limit))
}

// GetUser godoc
// @Summary      Get user by ID
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "User UUID"
// @Success      200  {object}  response.Body{data=models.UserResponse}
// @Failure      400  {object}  response.Body
// @Failure      404  {object}  response.Body
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user ID", nil)
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "user not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to get user", nil)
		return
	}

	response.Success(c, http.StatusOK, "user retrieved", user.ToResponse())
}

// UpdateProfile godoc
// @Summary      Update own profile
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      models.UpdateProfileRequest  true  "Update payload"
// @Success      200   {object}  response.Body{data=models.UserResponse}
// @Failure      400   {object}  response.Body
// @Router       /users/me [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := MustGetUserID(c)

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if errs := h.validate.Struct(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found", nil)
		return
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}

	if err := h.userRepo.Update(c.Request.Context(), user); err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to update profile", nil)
		return
	}

	response.Success(c, http.StatusOK, "profile updated", user.ToResponse())
}

// DeleteUser godoc
// @Summary      Delete a user (admin)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "User UUID"
// @Success      200  {object}  response.Body
// @Failure      400  {object}  response.Body
// @Failure      404  {object}  response.Body
// @Router       /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user ID", nil)
		return
	}

	if err := h.userRepo.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "user not found", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to delete user", nil)
		return
	}

	response.Success(c, http.StatusOK, "user deleted", nil)
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// MustGetUserID extracts the authenticated user's UUID from Gin context.
// Panics if the claim is missing (middleware must run first).
func MustGetUserID(c *gin.Context) uuid.UUID {
	raw, exists := c.Get("user_id")
	if !exists {
		panic("MustGetUserID: user_id not set in context — is Authenticate middleware applied?")
	}
	id, _ := uuid.Parse(raw.(string))
	return id
}

func queryInt(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return def
	}
	return n
}
