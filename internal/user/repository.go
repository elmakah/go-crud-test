package user

import (
	"context"

	"go-crud-test/proto"
)

type Repository interface {
	Create(ctx context.Context, u *proto.User) error
	GetUserByID(ctx context.Context, id int32) (*proto.User, error)
	Update(ctx context.Context, u *proto.User) error
	Delete(ctx context.Context, id int32) error

	// Pagination
	List(ctx context.Context, limit, offset int) ([]*proto.User, error)
	Count(ctx context.Context) (int64, error)
}
