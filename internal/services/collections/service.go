package collections

import (
	"context"

	"remath/internal/models"
)

// операции с базой данных подборок
type Storage interface {
	Save(context.Context, int64, int64) (bool, error)
	Get(context.Context, int64, int64) (models.SavedTask, error)
	List(context.Context, int64) ([]models.SavedTask, error)
	Edit(context.Context, int64, int64, *string, *string) error
	Delete(context.Context, int64, int64) error
	MarkViewed(context.Context, int64, int32) error
}

// получение разбора из другого микросервиса
type Explanations interface {
	Get(context.Context, int64) (models.Explanation, error)
}

type Service struct {
	DB     Storage
	Client Explanations
}

// ручное сохранение задания
func (s Service) Save(
	ctx context.Context,
	student, task int64,
) (models.SavedTask, error) {

	if student <= 0 || task <= 0 {
		return models.SavedTask{}, models.ErrInvalid
	}

	_, err := s.DB.Save(ctx, student, task)
	if err != nil {
		return models.SavedTask{}, err
	}

	return s.DB.Get(ctx, student, task)
}

// при неправильном ответе автоматически добавляем задание
func (s Service) CheckResult(
	ctx context.Context,
	student, task int64,
	correct *bool,
) (bool, error) {

	if student <= 0 || task <= 0 || correct == nil {
		return false, models.ErrInvalid
	}

	if *correct {
		return false, nil
	}

	return s.DB.Save(ctx, student, task)
}

// получение подборки
func (s Service) List(
	ctx context.Context,
	student int64,
) ([]models.SavedTask, error) {

	if student <= 0 {
		return nil, models.ErrInvalid
	}

	return s.DB.List(ctx, student)
}

// редактирование карточки
// проверяем допустимые статусы и изменяем карточку
func (s Service) Edit(
	ctx context.Context,
	student, task int64,
	note, status *string,
) (models.SavedTask, error) {

	if student <= 0 || task <= 0 {
		return models.SavedTask{}, models.ErrInvalid
	}

	if note == nil && status == nil {
		return models.SavedTask{}, models.ErrInvalid
	}

	if status != nil {
		switch *status {
		case models.StatusResolved,
			models.StatusUnresolved,
			models.StatusRepeat:
		default:
			return models.SavedTask{}, models.ErrInvalid
		}
	}

	err := s.DB.Edit(ctx, student, task, note, status)
	if err != nil {
		return models.SavedTask{}, err
	}

	return s.DB.Get(ctx, student, task)
}

// удаляем карточку
func (s Service) Delete(
	ctx context.Context,
	student, task int64,
) error {

	if student <= 0 || task <= 0 {
		return models.ErrInvalid
	}

	return s.DB.Delete(ctx, student, task)
}

// открываем разбор - получаем разбор через грпс и сохраняем просмотренную версию
func (s Service) OpenExplanation(
	ctx context.Context,
	student, task int64,
) (models.Explanation, error) {

	if student <= 0 || task <= 0 {
		return models.Explanation{}, models.ErrInvalid
	}

	// проверяем наличие задания в подборке
	card, err := s.DB.Get(ctx, student, task)
	if err != nil {
		return models.Explanation{}, err
	}

	// запрашиваем текст разбора у сервиса объяснений
	explanation, err := s.Client.Get(ctx, task)
	if err != nil {
		return models.Explanation{}, err
	}

	// отмечаем успешно полученную версию как просмотренную
	err = s.DB.MarkViewed(ctx, card.ID, explanation.Version)
	if err != nil {
		return models.Explanation{}, err
	}

	return explanation, nil
}
