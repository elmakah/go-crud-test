package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	apperrors "go-crud-test/errors"
	"go-crud-test/internal/user"
	"go-crud-test/proto"
)

type UserRepo struct {
	DB *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{DB: db}
}

// Compile-time check: ensure UserRepo implements user.Repository
var _ user.Repository = (*UserRepo)(nil)

// Create uses parameterized query to prevent SQL injection.
func (r *UserRepo) Create(ctx context.Context, u *proto.User) error {
	_, err := r.DB.ExecContext(ctx,
		"INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
		u.GetName(), u.GetEmail(), u.GetAge(),
	)
	if err != nil {
		
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, id int32) (*proto.User, error) {
	u := &proto.User{}
	err := r.DB.QueryRowContext(ctx,
		"SELECT id, name, email, age FROM users WHERE id = ?",
		id,
	).Scan(&u.Id, &u.Name, &u.Email, &u.Age)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return u, nil
}

func (r *UserRepo) Update(ctx context.Context, u *proto.User) error {
	res, err := r.DB.ExecContext(ctx,
		"UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?",
		u.GetName(), u.GetEmail(), u.GetAge(), u.GetId(),
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to read rows affected: %w", err)
	}
	if aff == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *UserRepo) Delete(ctx context.Context, id int32) error {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to read rows affected: %w", err)
	}
	if aff == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

// Pagination
func (r *UserRepo) Count(ctx context.Context) (int64, error) {
	var total int64
	err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return total, nil
}

func (r *UserRepo) List(ctx context.Context, limit, offset int) ([]*proto.User, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT id, name, email, age FROM users ORDER BY id LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*proto.User
	for rows.Next() {
		u := &proto.User{}
		if err := rows.Scan(&u.Id, &u.Name, &u.Email, &u.Age); err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, u)
	}

	// IMPORTANT: check row iteration error
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return users, nil
}
