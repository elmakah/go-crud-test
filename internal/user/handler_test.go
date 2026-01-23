package user

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go-crud-test/proto"
)

type mockUserRepo struct{}

func (m *mockUserRepo) Create(ctx context.Context, u *proto.User) error { return nil }
func (m *mockUserRepo) GetUserByID(ctx context.Context, id int32) (*proto.User, error) {
	return &proto.User{Id: id, Name: "Test", Email: "test@test.com", Age: 30}, nil
}
func (m *mockUserRepo) Update(ctx context.Context, u *proto.User) error { return nil }
func (m *mockUserRepo) Delete(ctx context.Context, id int32) error       { return nil }

func (m *mockUserRepo) List(ctx context.Context, limit, offset int) ([]*proto.User, error) {
	return []*proto.User{
		{Id: 1, Name: "A", Email: "a@test.com", Age: 20},
	}, nil
}
func (m *mockUserRepo) Count(ctx context.Context) (int64, error) { return 1, nil }

func setupRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/users", h.Create)
	r.GET("/users", h.GetUsers)
	r.GET("/users/:id", h.GetUser)
	r.PUT("/users/:id", h.Update)
	r.DELETE("/users/:id", h.Delete)
	return r
}

func TestCreateUser_OK(t *testing.T) {
	repo := &mockUserRepo{}
	svc := NewService(repo)
	h := NewHandler(svc)
	r := setupRouter(h)

	body := `{"name":"John","email":"john@test.com","age":25}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestCreateUser_InvalidJSON_Returns400(t *testing.T) {
	repo := &mockUserRepo{}
	svc := NewService(repo)
	h := NewHandler(svc)
	r := setupRouter(h)

	body := `invalid json`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGetUsers_OK(t *testing.T) {
	repo := &mockUserRepo{}
	svc := NewService(repo)
	h := NewHandler(svc)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/users?page=1&limit=10", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetUser_InvalidID_Returns400(t *testing.T) {
	repo := &mockUserRepo{}
	svc := NewService(repo)
	h := NewHandler(svc)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/users/0", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
