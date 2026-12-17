package explanations

import (
	"context"
	"errors"
	"testing"

	"remath/internal/models"
)

// тестовая реализация хранилища и кэша для одного задания
type fake struct {
	db      models.Explanation
	cached  models.Explanation
	offline bool
}

// имитируем чтение из PostgreSQL
func (f *fake) Latest(context.Context, int64) (models.Explanation, error) {
	if f.db.Version == 0 {
		return f.db, models.ErrNotFound
	}

	return f.db, nil
}

// имитируем сохранение новой версии
func (f *fake) Insert(_ context.Context, e models.Explanation) error {
	if f.db.Version >= e.Version {
		return models.ErrConflict
	}

	f.db = e
	return nil
}

// имитируем чтение Redis
func (f *fake) Get(context.Context, int64) (models.Explanation, error) {
	if f.offline || f.cached.Version == 0 {
		return models.Explanation{}, errors.New("cache miss")
	}

	return f.cached, nil
}

// имитируем запись в Redis
func (f *fake) Set(_ context.Context, e models.Explanation) error {
	if f.offline {
		return errors.New("redis down")
	}

	f.cached = e
	return nil
}

// имитируем удаление кэша
func (f *fake) Delete(context.Context, int64) error {
	if f.offline {
		return errors.New("redis down")
	}

	f.cached = models.Explanation{}
	return nil
}

// проверяем публикацию, чтение из кэша и обновление
func TestVersions(t *testing.T) {
	ctx := context.Background()

	f := &fake{}
	s := Service{DB: f, Cache: f}

	// первое объяснение получает версию 1
	first, err := s.Publish(ctx, 15, "Первый текст", false)
	if err != nil || first.Version != 1 {
		t.Fatal(first, err)
	}

	// повторное создание должно вернуть конфликт
	_, err = s.Publish(ctx, 15, "Повтор", false)
	if err != models.ErrConflict {
		t.Fatal("Ожидался конфликт", err)
	}

	// первое чтение заполняет кэш
	e, err := s.Get(ctx, 15)
	if err != nil || e != first || f.cached != first {
		t.Fatal("Ошибка заполнения кэша", e, err)
	}

	// проверяем, что при наличии кэша база не нужна
	s.DB = nil

	e, err = s.Get(ctx, 15)
	if err != nil || e != first {
		t.Fatal("Ошибка чтения кэша", e, err)
	}

	s.DB = f

	// обновление увеличивает версию и очищает кэш
	second, err := s.Publish(ctx, 15, "Новый текст", true)
	if err != nil || second.Version != 2 || f.cached.Version != 0 {
		t.Fatal("Ошибка обновления", second, err)
	}
}

// проверяем ошибки и работу при недоступном Redis
func TestErrors(t *testing.T) {
	ctx := context.Background()

	f := &fake{offline: true}
	s := Service{DB: f, Cache: f}

	_, err := s.Get(ctx, 0)
	if err != models.ErrInvalid {
		t.Fatal("Ожидалась ошибка идентификатора")
	}

	_, err = s.Get(ctx, 15)
	if err != models.ErrNotFound {
		t.Fatal("Ожидалось отсутствие разбора")
	}

	_, err = s.Publish(ctx, 15, "   ", false)
	if err != models.ErrInvalid {
		t.Fatal("Пустой текст должен быть отклонён")
	}

	_, err = s.Publish(ctx, 15, "Текст", true)
	if err != models.ErrNotFound {
		t.Fatal("Нельзя обновить отсутствующий разбор")
	}

	// проверяем работу без Redis
	first, err := s.Publish(ctx, 15, "Текст", false)
	if err != nil {
		t.Fatal(err)
	}

	e, err := s.Get(ctx, 15)
	if err != nil || e != first {
		t.Fatal("Сервис должен работать без Redis")
	}
}
