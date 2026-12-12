package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"aurvis.cn/crane-starter/gin-template/internal/api/middleware"
	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/service"
	"aurvis.cn/crane-starter/gin-template/pkg/validator"
)

func TestMain(m *testing.M) {
	// 初始化自定义验证器
	validator.Init()

	// 运行测试
	code := m.Run()
	os.Exit(code)
}

// MockUserService 模拟用户服务
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	if v, ok := args.Get(0).(*dto.UserResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) GetByID(ctx context.Context, id string) (*dto.UserResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	if v, ok := args.Get(0).(*dto.UserResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) Update(ctx context.Context, id string, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	if v, ok := args.Get(0).(*dto.UserResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserService) Login(ctx context.Context, req *dto.LoginRequest, ip string) (*dto.LoginResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	if v, ok := args.Get(0).(*dto.LoginResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) List(ctx context.Context, req *dto.ListUsersRequest) (*dto.UserListResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	if v, ok := args.Get(0).(*dto.UserListResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockUserService) ValidateSession(ctx context.Context, userID string, tokenVersion int) error {
	args := m.Called(ctx, userID, tokenVersion)
	return args.Error(0)
}

func (m *MockUserService) ResetPasswordByAdmin(ctx context.Context, id, password string) error {
	args := m.Called(ctx, id, password)
	return args.Error(0)
}

func (m *MockUserService) SetDisabled(ctx context.Context, id string, disabled bool) error {
	args := m.Called(ctx, id, disabled)
	return args.Error(0)
}

func (m *MockUserService) RevokeSessions(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestGetUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(MockUserService)
	handler := NewHandler(mockService, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	expectedUser := &dto.UserResponse{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
	}

	mockService.On("GetByID", mock.Anything, "1").Return(expectedUser, nil)

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.GET("/users/:id", middleware.Validation(&dto.GetUserRequest{}), handler.GetUser)

	req, err := http.NewRequestWithContext(context.Background(), "GET", "/users/1", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestCreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(MockUserService)
	handler := NewHandler(mockService, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	// 口令按用例名现拼一个，测试里不放写死的口令
	password := "pw-" + t.Name()
	createReq := &dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: password,
	}

	expectedUser := &dto.UserResponse{
		ID:       "1",
		Username: "testuser",
		Email:    "test@example.com",
	}

	mockService.On("Create", mock.Anything, mock.MatchedBy(func(req *dto.CreateUserRequest) bool {
		return req.Username == createReq.Username &&
			req.Email == createReq.Email &&
			req.Password == createReq.Password //nolint:gosec // pragma: allowlist secret
	})).Return(expectedUser, nil)

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.POST("/users", middleware.Validation(&dto.CreateUserRequest{}), handler.CreateUser)

	jsonData, err := json.Marshal(createReq)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}
	req, err := http.NewRequestWithContext(context.Background(), "POST", "/users", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestGetUserNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(MockUserService)
	handler := NewHandler(mockService, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)

	mockService.On("GetByID", mock.Anything, "999").Return(nil, service.ErrUserNotFound)

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.GET("/users/:id", middleware.Validation(&dto.GetUserRequest{}), handler.GetUser)

	req, err := http.NewRequestWithContext(context.Background(), "GET", "/users/999", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, float64(http.StatusNotFound), resp["code"])

	mockService.AssertExpectations(t)
}
