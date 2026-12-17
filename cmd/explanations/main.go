package main

import (
	"context"
	"log"

	"remath/config"
	"remath/internal/api"
	"remath/internal/bootstrap"
	pb "remath/internal/pb/explanations_api"
	"remath/internal/producer"
	"remath/internal/services/explanations"
	store "remath/internal/storage/explanations"
	cache "remath/internal/storage/redis"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()

	// загружаем настройки сервиса
	cfg, err := config.Load("explanations")
	if err != nil {
		log.Fatal(err)
	}

	// подключаем PostgreSQL
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	db := store.Storage{DB: pool}

	if err := db.Init(ctx); err != nil {
		log.Fatal(err)
	}

	// создаем клиент Redis
	r := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	// настраиваем Kafka Producer
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.KafkaAddr),
		Topic:        cfg.KafkaTopic,
		RequiredAcks: kafka.RequireAll,
	}

	// запускаем отправку событий в фоновой горутине
	go producer.Run(ctx, pool, writer)

	// передаем зависимости сервису бизнес-логики
	service := explanations.Service{
		DB:    db,
		Cache: cache.Cache{Client: r},
	}

	handler := &api.Explanations{
		Service: service,
	}

	// регистрируем реализацию gRPC-сервера
	server := grpc.NewServer()

	pb.RegisterExplanationsServiceServer(server, handler)

	// подключаем HTTP-обработчики
	gateway := bootstrap.Gateway()

	err = pb.RegisterExplanationsServiceHandlerServer(
		ctx,
		gateway,
		handler,
	)

	if err != nil {
		log.Fatal(err)
	}

	// запускаем приложение
	log.Fatal(bootstrap.Run("explanations", cfg, server, gateway))
}
