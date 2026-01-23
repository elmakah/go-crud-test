package user

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	apperrors "go-crud-test/errors"
	"go-crud-test/proto"
)

type mockRepo struct {
	createFn func(ctx context.Context, u *proto.User) error
}

func (m *mockRepo) Create(ctx context.Context, u *proto.User) error {
	if m.createFn != nil {
		return m.createFn(ctx, u)
	}
	return nil
}

func (m *mockRepo) GetUserByID(ctx context.Context, id int32) (*proto.User, error) {
	return &proto.User{Id: id, Name: "X", Email: "x@test.com", Age: 20}, nil
}

func (m *mockRepo) Update(ctx context.Context, u *proto.User) error { return nil }
func (m *mockRepo) Delete(ctx context.Context, id int32) error       { return nil }

func (m *mockRepo) List(ctx context.Context, limit, offset int) ([]*proto.User, error) {
	return []*proto.User{}, nil
}

func (m *mockRepo) Count(ctx context.Context) (int64, error) {
	return 0, nil
}

func TestCreateUser_Success(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo)

	u := &proto.User{Name: "Elma", Email: "elma@test.com", Age: 24}
	err := svc.Create(context.Background(), u)

	assert.NoError(t, err)
}

func TestCreateUser_InvalidEmail_ReturnsInvalidInput(t *testing.T) {
	repo := &mockRepo{}
	svc := NewService(repo)

	u := &proto.User{Name: "Elma", Email: "not-an-email", Age: 24}
	err := svc.Create(context.Background(), u)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperrors.ErrInvalidInput))
}
