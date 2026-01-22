package service

import (
	"fmt"
	"go-crud-test/database"
	"go-crud-test/proto"
)

type UserService struct {
	Repo *database.UserRepo
}

func NewUserService(repo *database.UserRepo) *UserService {
	return &UserService{Repo: repo}
}

func (s *UserService) AddUser(u *proto.User) error {
	if u.GetName() == "" || u.GetEmail() == "" || u.GetAge() <= 0 {
		return fmt.Errorf("invalid input data")
	}
	return s.Repo.InsertUser(u)
}

func (s *UserService) EditUser(u *proto.User) error {
	if u.GetId() <= 0 {
		return fmt.Errorf("invalid ID")
	}
	return s.Repo.UpdateUser(u)
}

func (s *UserService) RemoveUser(id int32) error {
	return s.Repo.DeleteUser(id)
}

func (s *UserService) ListUsers(limit, page int) ([]*proto.User, error) {
	offset := (page - 1) * limit
	return s.Repo.GetUsersWithPagination(limit, offset)
}
