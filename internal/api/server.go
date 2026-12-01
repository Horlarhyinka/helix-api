package api

import (
	"fmt"
	"helix-api/internal/adapters/http/handlers"
	"helix-api/internal/adapters/repositories"
	"helix-api/internal/config"
	"helix-api/internal/services"
	"net/http"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func StartServer() {
	cfg := config.LoadConfig()
	mux := http.NewServeMux()
	dbDSN := fmt.Sprintf("host=%s port=%v user=%s password=%s dbname=%s", cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name)
	db, err := gorm.Open(postgres.Open(dbDSN), &gorm.Config{}); if err != nil {
		panic(err)
	}

	// repositories

	baseRepo := repositories.NewBaseRepo(db)
	userRepo := repositories.NewUserRepo(baseRepo)


	userService := services.NewUserService(userRepo, nil, cfg.JWT, logrus.WithFields(logrus.Fields{"component": "user-service"}))

	// handlers
	userHandler := handlers.NewUserHandler(userService, logrus.WithField("component", "user-handler"))


	mux.Handle("POST /api/register", http.HandlerFunc(userHandler.CreateUser))
	addr := fmt.Sprintf(":%v", cfg.App.Port)
	server := http.Server{
		Handler: mux,
		Addr: addr,
	}
	server.ListenAndServe()

}