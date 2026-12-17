package main

import (
	"context"
	"log"

	"remath/config"
	"remath/internal/api"
	"remath/internal/bootstrap"
	"remath/internal/clients"
	"remath/internal/consumer"
	pb "remath/internal/pb/collections_api"
	exp "remath/internal/pb/explanations_api"
	"remath/internal/services/collections"
	store "remath/internal/storage/collections"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()

	// загружаем настройки сервиса подборок
	cfg, err := config.Load("collections")
	if err != nil {
		log.Fatal(err)
	}

	// подключаемся к собственной базе данных
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	db := store.Storage{DB: pool}

	if err := db.Init(ctx); err != nil {
		log.Fatal(err)
	}

	// настраиваем чтение событий Kafka
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{cfg.KafkaAddr},
		Topic:       cfg.KafkaTopic,
		GroupID:     "collections",
		StartOffset: kafka.FirstOffset,
	})

	defer reader.Close()

	log.Println("Читаем", cfg.KafkaTopic)

	// запускаем обработку событий в отдельной горутине
	go consumer.Run(ctx, reader, db)

	// создаем gRPC-клиент сервиса разборов
	conn, err := grpc.NewClient(
		cfg.ExplanationsAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	client := clients.Explanations{
		Client: exp.NewExplanationsServiceClient(conn),
	}

	// передаем зависимости бизнес-логике
	service := collections.Service{
		DB:     db,
		Client: client,
	}

	handler := &api.Collections{
		Service: service,
	}

	// регистрируем gRPC-сервер
	server := grpc.NewServer()
	pb.RegisterCollectionsServiceServer(server, handler)

	// регистрируем HTTP-обработчики
	gateway := bootstrap.Gateway()

	err = pb.RegisterCollectionsServiceHandlerServer(
		ctx, gateway, handler,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(bootstrap.Run("collections", cfg, server, gateway))
}
