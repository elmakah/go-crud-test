package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	apperrors "go-crud-test/errors"
	"go-crud-test/proto"
)

type Service struct {
	Repo Repository
}

func NewService(r Repository) *Service {
	return &Service{Repo: r}
}

const (
	maxNameLength  = 255
	maxEmailLength = 255
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func validateAndNormalizeUser(u *proto.User) error {
	name := strings.TrimSpace(u.GetName())
	email := strings.TrimSpace(u.GetEmail())

	if name == "" || len(name) > maxNameLength {
		return fmt.Errorf("%w: name must be between 1 and %d characters", apperrors.ErrInvalidInput, maxNameLength)
	}
	if email == "" || len(email) > maxEmailLength {
		return fmt.Errorf("%w: email must be between 1 and %d characters", apperrors.ErrInvalidInput, maxEmailLength)
	}
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("%w: invalid email format", apperrors.ErrInvalidInput)
	}
	if u.GetAge() <= 0 || u.GetAge() > 150 {
		return fmt.Errorf("%w: age must be between 1 and 150", apperrors.ErrInvalidInput)
	}

	// normalize before storing
	u.Name = name
	u.Email = email
	return nil
}

func (s *Service) Create(ctx context.Context, u *proto.User) error {
	if u == nil {
		return fmt.Errorf("%w: missing user payload", apperrors.ErrInvalidInput)
	}
	if err := validateAndNormalizeUser(u); err != nil {
		return err
	}
	return s.Repo.Create(ctx, u)
}

func (s *Service) GetByID(ctx context.Context, id int32) (*proto.User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invalid id", apperrors.ErrInvalidInput)
	}
	return s.Repo.GetUserByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, u *proto.User) error {
	if u == nil {
		return fmt.Errorf("%w: missing user payload", apperrors.ErrInvalidInput)
	}
	if u.GetId() <= 0 {
		return fmt.Errorf("%w: invalid id", apperrors.ErrInvalidInput)
	}
	if err := validateAndNormalizeUser(u); err != nil {
		return err
	}

	err := s.Repo.Update(ctx, u)
	if err != nil {
		// pass through NotFound cleanly
		if errors.Is(err, apperrors.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int32) error {
	if id <= 0 {
		return fmt.Errorf("%w: invalid id", apperrors.ErrInvalidInput)
	}
	err := s.Repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

type PaginatedUsers struct {
	Data       []*proto.User `json:"data"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	Total      int64         `json:"total"`
	TotalPages int64         `json:"total_pages"`
}

func (s *Service) ListUsers(ctx context.Context, page, limit int) (*PaginatedUsers, error) {
	// defaults + limits
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	total, err := s.Repo.Count(ctx)
	if err != nil {
		return nil, err
	}

	users, err := s.Repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	var totalPages int64
	if total == 0 {
		totalPages = 0
	} else {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	return &PaginatedUsers{
		Data:       users,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
