package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"cardatabase/internal/domain"
	"cardatabase/internal/handler"
	"cardatabase/internal/middleware"
	"cardatabase/internal/repository"
	"cardatabase/internal/service"

	_ "cardatabase/docs"

	"github.com/google/uuid"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openDB() (*gorm.DB, error) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is empty")
	}

	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}
	return gorm.Open(postgres.Open(dsn), cfg)
}

func seedUsers(repo *repository.UserRepository) error {
	users := []struct{ username, password, role string }{
		{"user", "user", "USER"},
		{"admin", "admin", "ADMIN"},
	}
	for _, u := range users {
		_, err := repo.FindByUsername(context.Background(), u.username)
		if err == nil {
			continue
		}
		if !errors.Is(err, repository.ErrUserNotFound) {
			return err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if err := repo.Create(context.Background(), &domain.User{
			ID: uuid.New(), Username: u.username, Password: string(hash), Role: u.role,
		}); err != nil {
			return err
		}
	}
	return nil
}

func getJWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is empty")
	}
	return []byte(secret), nil
}

func newRouter(db *gorm.DB) http.Handler {
	carRepo := repository.NewCarRepository(db)
	ownerRepo := repository.NewOwnerRepository(db)
	userRepo := repository.NewUserRepository(db)

	jwtSecret, err := getJWTSecret()
	if err != nil {
		log.Fatalf("failed to get JWT secret: %v", err)
	}
	userService := service.NewauthService(userRepo, jwtSecret)

	authHandler := handler.NewAuthHandler(userService)
	carHandler := handler.NewCarHandler(carRepo)
	ownerHandler := handler.NewOwnerHandler(ownerRepo)

	mux := http.NewServeMux()
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("POST /register", authHandler.SignUp)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("GET /api/owners", ownerHandler.GetOwners)
	mux.HandleFunc("GET /api/cars", carHandler.GetCars)
	mux.HandleFunc("POST /api/cars", carHandler.CreateCar)
	mux.HandleFunc("GET /api/cars/{id}", carHandler.GetCar)
	mux.HandleFunc("PATCH /api/cars/{id}", carHandler.UpdateCar)
	mux.HandleFunc("DELETE /api/cars/{id}", carHandler.DeleteCar)
	mux.HandleFunc("GET /api/cars/search/findByBrand", carHandler.FindByBrand)
	mux.HandleFunc("GET /api/cars/search/findByColor", carHandler.FindByColor)

	origins := []string{"http://localhost:5173", "http://localhost:4173"}
	if env := os.Getenv("CORS_ORIGINS"); env != "" {
		origins = strings.Split(env, ",")
	}

	return middleware.CORS(origins...)(
		middleware.AuthenticationFilter([]byte(jwtSecret))(mux),
	)
	// return middleware.CORS("http://localhost:5173")(mux)
}

// @title Car REST API LABKA 3
// @version 1.0
// @description My car stock
// @host localhost:8080
// @BasePath /
func main() {
	db, err := openDB()
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	if err := db.AutoMigrate(&domain.Owner{}, &domain.Car{}, &domain.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := seedUsers(repository.NewUserRepository(db)); err != nil {
		log.Fatalf("seed users: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, newRouter(db)))
}
