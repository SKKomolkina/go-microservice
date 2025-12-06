package main

import (
	"errors"
	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/time/rate"
)

const (
	RATE_LIMIT   = 1000
	RATE_BURST   = 1000000
	SERVICE_PORT = "8080"
)

var limiter = rate.NewLimiter(rate.Limit(RATE_LIMIT), RATE_BURST)

func rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	// 1. Инициализация Метрик и Сервисов
	metrics.Init()

	userService := services.NewUserService()

	integrationService := services.NewIntegrationService()

	userHandler := &handlers.UserHandler{Service: userService}
	integrationHandler := &handlers.IntegrationHandler{IntegrationService: integrationService}

	r := mux.NewRouter()

	// 2. Применение Middleware
	r.Use(rateLimitMiddleware)
	r.Use(metrics.Middleware)

	// 3. Настройка HTTP API Роутов
	api := r.PathPrefix("/api").Subrouter()

	// CRUD Роуты для Пользователей
	api.HandleFunc("/users", userHandler.GetUsers).Methods("GET")           // Получить всех
	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST")        // Создать
	api.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")       // Получить по ID
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")    // Обновить
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE") // Удалить

	// Роут для Интеграции (MinIO)
	api.HandleFunc("/users/{id}/profile_upload", integrationHandler.UploadProfileData).Methods("POST")

	// 4. Endpoint для Prometheus
	r.Handle("/metrics", promhttp.Handler())

	// 5. Запуск HTTP Сервера
	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + SERVICE_PORT,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("INFO: Server starting on port %s. Rate Limit: %d RPS (Burst %d)", SERVICE_PORT, RATE_LIMIT, RATE_BURST)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("FATAL: Could not start server: %v", err)
	}
}
