package explanations

import (
	"context"
	"log"
	"strings"

	"remath/internal/models"
)

// операции с базой данных, необходимые сервису
type Storage interface {
	Latest(context.Context, int64) (models.Explanation, error)
	Insert(context.Context, models.Explanation) error
}

// операции с кэшем
type Cache interface {
	Get(context.Context, int64) (models.Explanation, error)
	Set(context.Context, models.Explanation) error
	Delete(context.Context, int64) error
}

// сервис получает зависимости через интерфейсы
type Service struct {
	DB    Storage
	Cache Cache
}

// Publish создает первое объяснение или новую версию
func (s Service) Publish(
	ctx context.Context,
	id int64,
	text string,
	update bool,
) (models.Explanation, error) {

	text = strings.TrimSpace(text)

	if id <= 0 || text == "" {
		return models.Explanation{}, models.ErrInvalid
	}

	e := models.Explanation{
		TaskID:  id,
		Text:    text,
		Version: 1,
	}

	// при обновлении увеличиваем номер последней версии
	if update {
		old, err := s.DB.Latest(ctx, id)
		if err != nil {
			return models.Explanation{}, err
		}

		e.Version = old.Version + 1
	}

	if err := s.DB.Insert(ctx, e); err != nil {
		return models.Explanation{}, err
	}

	// после публикации старый кэш больше не актуален
	if err := s.Cache.Delete(ctx, id); err != nil {
		log.Print(err)
	}

	return e, nil
}

// Get возвращает последнюю опубликованную версию разбора
func (s Service) Get(ctx context.Context, id int64) (models.Explanation, error) {
	if id <= 0 {
		return models.Explanation{}, models.ErrInvalid
	}

	// сначала проверяем Redis
	e, err := s.Cache.Get(ctx, id)
	if err == nil {
		return e, nil
	}

	// если кэш пуст или недоступен, обращаемся к PostgreSQL
	e, err = s.DB.Latest(ctx, id)
	if err != nil {
		return models.Explanation{}, err
	}

	// ошибка Redis не должна мешать получению разбора
	if err := s.Cache.Set(ctx, e); err != nil {
		log.Print(err)
	}

	return e, nil
}
