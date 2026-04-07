package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/go-boilerplate/internal/models"
	"github.com/yourorg/go-boilerplate/pkg/response"
	"github.com/yourorg/go-boilerplate/pkg/validator"
)

// ─── Mock UserRepository ──────────────────────────────────────────────────────

type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	args := m.Called(ctx, id)
	if u, ok := args.Get(0).(*models.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if u, ok := args.Get(0).(*models.User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockUserRepo) Update(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockUserRepo) List(ctx context.Context, offset, limit int) ([]models.User, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]models.User), args.Get(1).(int64), args.Error(2)
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestRegister_Success(t *testing.T) {
	repo := new(mockUserRepo)
	v := validator.New()

	repo.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	router := setupRouter()
	// Wire handler directly for unit test
	router.POST("/register", func(c *gin.Context) {
		var req models.RegisterRequest
		_ = c.ShouldBindJSON(&req)
		if errs := v.Struct(req); errs != nil {
			response.ValidationError(c, errs)
			return
		}
		user := &models.User{
			ID:        uuid.New(),
			Email:     req.Email,
			FirstName: req.FirstName,
			LastName:  req.LastName,
		}
		_ = user.SetPassword(req.Password)
		if err := repo.Create(c.Request.Context(), user); err != nil {
			response.Error(c, http.StatusInternalServerError, "error", nil)
			return
		}
		response.Success(c, http.StatusCreated, "registered", user.ToResponse())
	})

	body, _ := json.Marshal(models.RegisterRequest{
		Email:     "alice@example.com",
		Password:  "secret123",
		FirstName: "Alice",
		LastName:  "Smith",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp response.Body
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.True(t, resp.Success)
	assert.Equal(t, "registered", resp.Message)

	repo.AssertExpectations(t)
}

func TestRegister_ValidationFail(t *testing.T) {
	v := validator.New()
	router := setupRouter()
	router.POST("/register", func(c *gin.Context) {
		var req models.RegisterRequest
		_ = c.ShouldBindJSON(&req)
		if errs := v.Struct(req); errs != nil {
			response.ValidationError(c, errs)
			return
		}
		response.Success(c, http.StatusCreated, "ok", nil)
	})

	// Missing email
	body, _ := json.Marshal(map[string]string{
		"password":   "secret123",
		"first_name": "Bob",
		"last_name":  "Jones",
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var resp response.Body
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.False(t, resp.Success)
}
