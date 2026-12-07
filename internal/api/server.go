package api

import (
	"fmt"
	"helix-api/internal/adapters/cache"
	"helix-api/internal/adapters/http/handlers"
	"helix-api/internal/adapters/repositories"
	"helix-api/internal/adapters/smtp"
	"helix-api/internal/config"
	"helix-api/internal/services"
	"net/http"

	"github.com/sirupsen/logrus"
	// httpSwagger "github.com/swaggo/http-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func StartServer(cfg *config.Config) {
	mux := http.NewServeMux()
	db, err := gorm.Open(postgres.Open(cfg.DB.GetDSN()), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		panic(err)
	}

	// repositories

	baseRepo := repositories.NewBaseRepo(db)
	userRepo := repositories.NewUserRepo(baseRepo)

	cacheClient := cache.NewCacheClient(cfg.Cache)
	smtpClient := smtp.NewSMTPClient(cfg.SMTP)

	userService := services.NewUserService(userRepo, cacheClient, cfg.JWT, logrus.WithFields(logrus.Fields{"component": "user-service"}))

	// handlers
	userHandler := handlers.NewUserHandler(userService, smtpClient, logrus.WithField("component", "user-handler"))

	// mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.Handle("POST /api/v1/register", http.HandlerFunc(userHandler.CreateUser))
	addr := fmt.Sprintf(":%v", cfg.App.Port)
	server := http.Server{
		Handler: mux,
		Addr:    addr,
	}
	fmt.Printf("starting server on %s\n", addr)
	server.ListenAndServe()

}
