package main

import (
	"fmt"

	"go-crud-test/config"
	"go-crud-test/database"
	"go-crud-test/handler"
	"go-crud-test/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		panic(fmt.Errorf("failed to load config: %v", err))
	}

	db, err := database.InitDB(
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)
	if err != nil {
		panic(fmt.Errorf("failed to initialize database: %v", err))
	}

	userRepo := database.NewUserRepo(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	r := gin.Default()
	r.GET("/users", userHandler.GetUsers)
	r.POST("/users", userHandler.CreateUser)
	r.PUT("/users/:id", userHandler.UpdateUser)
	r.DELETE("/users/:id", userHandler.DeleteUser)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("Server running at http://%s\n", addr)

	if err := r.Run(addr); err != nil {
		panic(fmt.Errorf("failed to start server: %v", err))
	}
}
