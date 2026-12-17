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

// каждую секунду проверяем наличие неотправленных публикаций
func Run(ctx context.Context, db *pgxpool.Pool, w *kafka.Writer) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {

		// завершаем работу при отмене контекста
		case <-ctx.Done():
			return

		case <-ticker.C:
			err := send(ctx, db, w)

			// отсутствие новых публикаций является нормальной ситуацией
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Print(err)
			}
		}
	}
}

// отправляем событие о публикации одной версии разбора
func send(ctx context.Context, db *pgxpool.Pool, w *kafka.Writer) error {
	var event models.ExplanationChanged

	// выбираем самую раннюю публикацию,
	// отправка которой ещё не была подтверждена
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

	// пара идентификатора задания и версии однозначно определяет событие
	event.EventID = fmt.Sprintf("%d:%d", event.TaskID, event.Version)

	// преобразуем структуру события в JSON для передачи через Kafka
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// отправляем сообщение в топик, указанный при создании Writer
	err = w.WriteMessages(ctx, kafka.Message{
		Value: data,
	})

	// при ошибке sent останется false,
	// поэтому отправка повторится при следующей проверке
	if err != nil {
		return err
	}

	// отмечаем успешную отправку только после подтверждения Kafka
	_, err = db.Exec(ctx, `
        UPDATE explanations
        SET sent = true
        WHERE task_id = $1 AND version = $2
    `, event.TaskID, event.Version)

	return err
}
