package main

import (
	"context"
	"database/sql"
	"em/internal/handlers"
	"em/internal/storage"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	ctx := context.Background()
	s, err := storage.New(ctx)
	if err != nil {
		log.Fatalf("Ошибка подключения к базе: %v", err)
	}
	defer s.Close()
	db, err := sql.Open("pgx", os.Getenv("DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("Миграции не применились: %v", err)
	}
	log.Println("Миграции успешно применились")
	r := chi.NewRouter()

	r.Handle("/docs/*", http.StripPrefix("/docs/", http.FileServer(http.Dir("./docs"))))
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/docs/swagger.yaml"),
	))

	r.Post("/subscriptions", handlers.PostSubscription(s))
	r.Get("/subscriptions/{id}", handlers.GetSubscription(s))
	r.Get("/subscriptions", handlers.GetList(s))
	r.Get("/subscriptions/total", handlers.GetTotal(s))
	r.Delete("/subscriptions/{id}", handlers.DeleteSubscription(s))
	log.Println("Сервер запущен на :8080")
	http.ListenAndServe(":8080", r)
}
