package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"remath/internal/models"

	"github.com/redis/go-redis/v9"
)

// Cache хранит клиент Redis
type Cache struct {
	Client *redis.Client
}

// для каждого задания формируем отдельный ключ
func key(id int64) string {
	return fmt.Sprintf("explanation:%d", id)
}

// получаем объяснение из кэша
func (c Cache) Get(ctx context.Context, id int64) (models.Explanation, error) {
	var e models.Explanation

	data, err := c.Client.Get(ctx, key(id)).Bytes()
	if err != nil {
		return e, err
	}

	err = json.Unmarshal(data, &e)

	return e, err
}

// сохраняем объяснение в Redis на 10 минут
func (c Cache) Set(ctx context.Context, e models.Explanation) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}

	return c.Client.Set(ctx, key(e.TaskID), data, 10*time.Minute).Err()
}

// удаляем устаревшую версию объяснения
func (c Cache) Delete(ctx context.Context, id int64) error {
	return c.Client.Del(ctx, key(id)).Err()
}
