package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"remath/internal/models"

	"github.com/segmentio/kafka-go"
)

// от хранилища потребителю нужен только метод сохранения версии разбора
type Storage interface {
	Apply(context.Context, models.ExplanationChanged) error
}

// читаем события из Kafka, пока контекст не отменен
func Run(ctx context.Context, r *kafka.Reader, db Storage) {
	for ctx.Err() == nil {

		// получаем следующее сообщение без автоматического подтверждения его обработки
		message, err := r.FetchMessage(ctx)
		if err != nil {
			log.Print(err)

			// при ошибке чтения ждем секунду перед новой попыткой
			time.Sleep(time.Second)
			continue
		}

		// если обработка прервана из-за отмены контекста,
		// завершаем работу без подтверждения сообщения
		if err := process(ctx, db, message); err != nil {
			return
		}

		// сохраняем позицию чтения группы после обработки сообщения
		if err := r.CommitMessages(ctx, message); err != nil {
			log.Print(err)
		}
	}
}

// обрабатываем событие публикации или обновления разбора
func process(ctx context.Context, db Storage, message kafka.Message) error {
	var event models.ExplanationChanged

	// преобразуем полученный JSON в структуру события
	err := json.Unmarshal(message.Value, &event)
	if err != nil {
		log.Print(err)

		// повторное чтение некорректного JSON не исправит сообщение
		return nil
	}

	// пропускаем события без обязательных данных,
	// чтобы они не блокировали обработку следующих сообщений
	if event.EventID == "" || event.TaskID <= 0 || event.Version <= 0 {
		log.Printf("Некорректное событие offset=%d", message.Offset)
		return nil
	}

	// сохраняем версию разбора в базе сервиса подборок
	// при ошибке БД повторяем обработку этого же события
	for ctx.Err() == nil {
		err := db.Apply(ctx, event)

		if err == nil {
			log.Printf("Получено событие %s", event.EventID)
			return nil
		}

		log.Print(err)
		time.Sleep(time.Second)
	}

	// контекст отменен до успешного сохранения события
	return ctx.Err()
}
