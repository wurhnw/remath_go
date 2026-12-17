package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"remath/internal/models"

	"github.com/segmentio/kafka-go"
)

// потребителю необходим только метод сохранения версии
type Storage interface {
	Apply(context.Context, models.ExplanationChanged) error
}

func Run(ctx context.Context, r *kafka.Reader, db Storage) {

	for ctx.Err() == nil {

		// получаем сообщение из Kafka
		message, err := r.FetchMessage(ctx)

		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}

		var event models.ExplanationChanged

		err = json.Unmarshal(message.Value, &event)

		if err != nil || event.EventID == "" ||
			event.TaskID <= 0 || event.Version <= 0 {

			log.Printf(
				"Пропущено некорректное событие offset=%d",
				message.Offset,
			)

		} else {

			// при временной ошибке БД повторяем сохранение
			for {
				if ctx.Err() != nil {
					return
				}

				err = db.Apply(ctx, event)

				if err == nil {
					break
				}

				log.Print(err)
				time.Sleep(time.Second)
			}

			log.Printf("Получено событие %s", event.EventID)
		}

		// подтверждаем обработку сообщения
		if err := r.CommitMessages(ctx, message); err != nil {
			log.Print(err)
		}
	}
}
