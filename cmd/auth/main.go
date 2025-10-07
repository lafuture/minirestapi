package main

import (
	"context"
	"log"
	"myapp/config"
	"myapp/internal/database"
	"myapp/internal/handler"
	"myapp/internal/service"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

func main() {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{config.Kafka},
		Topic:   config.KafkaTopic,
	})
	defer writer.Close()

	rd := redis.NewClient(&redis.Options{
		Addr: config.Redis,
	})
	if err := rd.Ping(context.Background()).Err(); err != nil {
		log.Fatal("Failed to connect to redis", err)
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	db, err := database.New(config.DbUrl)
	if err != nil {
		log.Fatal("Failed to init storage", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	h := service.NewHandler(db, writer, rd)
	wrapper := handler.HandlerWrapper{h}

	r.Post("/signup", wrapper.Register)
	r.Post("/login", wrapper.Login)
	r.Get("/page/{id}", wrapper.GetPage)
	r.Get("/pages", wrapper.GetPages)
	r.Post("/page", wrapper.MakePage)
	r.Put("/page/{id}", wrapper.EditPage)
	r.Get("/pages/last", wrapper.GetLastPages)

	http.ListenAndServe(":3333", r)
}
