package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-crud-test/config"
	"go-crud-test/database"
	"go-crud-test/internal/middleware"
	"go-crud-test/internal/user"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg, err := config.Load()

	if cfg.Database.Port == 0 {
    cfg.Database.Port = 3306
}
if cfg.Server.Port == 0 {
    cfg.Server.Port = 8080
}
if cfg.Database.Host == "" {
    cfg.Database.Host = "127.0.0.1"
}
if cfg.Server.Address == "" {
    cfg.Server.Address = "127.0.0.1"
}

	if err != nil {
		log.Fatal(err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := database.NewUserRepo(db)
	svc := user.NewService(repo)
	h := user.NewHandler(svc)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	// CRUD + List (pagination)
	r.POST("/users", h.Create)
	r.GET("/users", h.GetUsers)          // pagination here
	r.GET("/users/:id", h.GetUser)
	r.PUT("/users/:id", h.Update)
	r.DELETE("/users/:id", h.Delete)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Address, cfg.Server.Port)
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("Server running on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = srv.Shutdown(ctx)
	log.Println("Server stopped")
}
