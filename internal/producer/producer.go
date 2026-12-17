package producer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

// Run проверяет наличие неотправленных событий каждую секунду
func Run(ctx context.Context, db *pgxpool.Pool, w *kafka.Writer) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			err := send(ctx, db, w)

			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Print(err)
			}
		}
	}
}

// отправляем событие о публикации одной версии разбора
func send(ctx context.Context, db *pgxpool.Pool, w *kafka.Writer) error {
	var event models.ExplanationChanged

	err := db.QueryRow(ctx, `
        SELECT task_id, version
        FROM explanations
        WHERE NOT sent
        ORDER BY created_at, version
        LIMIT 1
    `).Scan(&event.TaskID, &event.Version)

	if err != nil {
		return err
	}

	// пара задания и версии однозначно определяет событие
	event.EventID = fmt.Sprintf("%d:%d", event.TaskID, event.Version)

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = w.WriteMessages(ctx, kafka.Message{
		Value: data,
	})

	if err != nil {
		return err
	}

	// отмечаем отправку только после подтверждения Kafka
	_, err = db.Exec(ctx, `
        UPDATE explanations
        SET sent = true
        WHERE task_id = $1 AND version = $2
    `, event.TaskID, event.Version)

	return err
}
