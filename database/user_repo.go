package database

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"go-crud-test/proto"
)

// InitDB initializes MySQL connection
func InitDB(user, password, host string, port int, dbname string) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", user, password, host, port, dbname)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// UserRepo handles database operations
type UserRepo struct {
	DB *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{DB: db}
}

func (r *UserRepo) InsertUser(u *proto.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
		u.GetName(),
		u.GetEmail(),
		u.GetAge(),
	)
	return err
}

func (r *UserRepo) UpdateUser(u *proto.User) error {
	_, err := r.DB.Exec(
		"UPDATE users SET name=?, email=?, age=? WHERE id=?",
		u.GetName(),
		u.GetEmail(),
		u.GetAge(),
		u.GetId(),
	)
	return err
}

func (r *UserRepo) DeleteUser(id int32) error {
	_, err := r.DB.Exec("DELETE FROM users WHERE id=?", id)
	return err
}

func (r *UserRepo) GetUsersWithPagination(limit, offset int) ([]*proto.User, error) {
	rows, err := r.DB.Query(
		"SELECT id, name, email, age FROM users LIMIT ? OFFSET ?",
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*proto.User{}
	for rows.Next() {
		u := &proto.User{}
		if err := rows.Scan(&u.Id, &u.Name, &u.Email, &u.Age); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
