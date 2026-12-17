package collections

import (
	"context"
	"errors"
	"testing"

	"remath/internal/models"
)

// подменяем настоящее хранилище для тестирования
type fakeStorage struct {
	card    models.SavedTask
	err     error
	saved   bool
	viewed  int32
	markErr error
	deleted bool
}

func (f *fakeStorage) Save(
	ctx context.Context,
	student, task int64,
) (bool, error) {

	if f.err != nil {
		return false, f.err
	}

	if f.saved {
		return false, nil
	}

	f.saved = true
	f.card.StudentID = student
	f.card.TaskID = task

	return true, nil
}

func (f *fakeStorage) Get(
	ctx context.Context,
	student, task int64,
) (models.SavedTask, error) {

	return f.card, f.err
}

func (f *fakeStorage) List(
	ctx context.Context,
	student int64,
) ([]models.SavedTask, error) {

	return []models.SavedTask{f.card}, f.err
}

func (f *fakeStorage) Edit(
	ctx context.Context,
	student, task int64,
	note, status *string,
) error {

	if f.err != nil {
		return f.err
	}

	if note != nil {
		f.card.Note = *note
	}

	if status != nil {
		f.card.Status = *status
	}

	return nil
}

func (f *fakeStorage) Delete(
	ctx context.Context,
	student, task int64,
) error {

	if f.err != nil {
		return f.err
	}

	f.deleted = true
	return nil
}

func (f *fakeStorage) MarkViewed(
	ctx context.Context,
	id int64,
	version int32,
) error {

	if f.markErr != nil {
		return f.markErr
	}

	f.viewed = version
	return nil
}

// подменяем обращение к сервису разборов.
type fakeClient struct {
	explanation models.Explanation
	err         error
}

func (f fakeClient) Get(
	ctx context.Context,
	taskID int64,
) (models.Explanation, error) {

	return f.explanation, f.err
}

// тестируем сохранение и получение карточек
func TestSaveAndList(t *testing.T) {
	ctx := context.Background()

	db := &fakeStorage{}
	service := Service{DB: db}

	card, err := service.Save(ctx, 1, 15)

	if err != nil {
		t.Fatal(err)
	}

	if card.StudentID != 1 || card.TaskID != 15 {
		t.Fatal("неверные данные карточки")
	}

	cards, err := service.List(ctx, 1)

	if err != nil || len(cards) != 1 || cards[0].TaskID != 15 {
		t.Fatal("ошибка получения подборки")
	}
}

// тестируем автоматическое сохранение
func TestCheckResult(t *testing.T) {
	ctx := context.Background()

	db := &fakeStorage{}
	service := Service{DB: db}

	correct := true
	incorrect := false

	// правильный ответ не добавляет задание
	added, err := service.CheckResult(ctx, 1, 15, &correct)

	if err != nil || added || db.saved {
		t.Fatal("правильный ответ не должен сохраняться")
	}

	// неправильный ответ добавляет задание
	added, err = service.CheckResult(ctx, 1, 15, &incorrect)

	if err != nil || !added || !db.saved {
		t.Fatal("задание должно сохраниться")
	}

	// повторная ошибка не создает дубликат
	added, err = service.CheckResult(ctx, 1, 15, &incorrect)

	if err != nil || added {
		t.Fatal("повторное сохранение карточки")
	}
}

// тестируем редактирование и удаление
func TestEditAndDelete(t *testing.T) {
	ctx := context.Background()

	db := &fakeStorage{}
	service := Service{DB: db}

	note := "Повторить формулу"
	status := models.StatusRepeat

	card, err := service.Edit(ctx, 1, 15, &note, &status)

	if err != nil || card.Note != note || card.Status != status {
		t.Fatal("карточка не обновилась")
	}

	// изменяем только заметку
	newNote := "Формула изучена"

	card, err = service.Edit(ctx, 1, 15, &newNote, nil)

	if err != nil || card.Note != newNote || card.Status != status {
		t.Fatal("статус должен сохраниться")
	}

	// проверяем удаление
	err = service.Delete(ctx, 1, 15)

	if err != nil || !db.deleted {
		t.Fatal("карточка не удалена")
	}
}

// тестируем открытие объяснения
func TestOpenExplanation(t *testing.T) {
	ctx := context.Background()

	db := &fakeStorage{
		card: models.SavedTask{
			ID:        1,
			StudentID: 1,
			TaskID:    15,
		},
	}

	client := fakeClient{
		explanation: models.Explanation{
			TaskID:  15,
			Text:    "Остаток регрессии",
			Version: 3,
		},
	}

	service := Service{
		DB:     db,
		Client: client,
	}

	result, err := service.OpenExplanation(ctx, 1, 15)

	if err != nil {
		t.Fatal(err)
	}

	if result.Version != 3 || result.Text != "Остаток регрессии" {
		t.Fatal("получен неверный разбор")
	}

	if db.viewed != 3 {
		t.Fatal("просмотренная версия не сохранена")
	}
}

// тестируем некорректные входные данные
func TestInvalidData(t *testing.T) {
	ctx := context.Background()

	service := Service{DB: &fakeStorage{}}

	if _, err := service.Save(ctx, 0, 15); err != models.ErrInvalid {
		t.Error("некорректный студент")
	}

	if _, err := service.List(ctx, -1); err != models.ErrInvalid {
		t.Error("некорректный ID")
	}

	if _, err := service.CheckResult(ctx, 1, 15, nil); err != models.ErrInvalid {
		t.Error("отсутствует результат проверки")
	}

	if _, err := service.Edit(ctx, 0, 15, nil, nil); err != models.ErrInvalid {
		t.Error("некорректный ID студента")
	}

	if _, err := service.Edit(ctx, 1, 15, nil, nil); err != models.ErrInvalid {
		t.Error("нет данных для редактирования")
	}

	status := "unknown"

	if _, err := service.Edit(ctx, 1, 15, nil, &status); err != models.ErrInvalid {
		t.Error("недопустимый статус")
	}

	if err := service.Delete(ctx, 1, 0); err != models.ErrInvalid {
		t.Error("некорректное задание")
	}

	if _, err := service.OpenExplanation(ctx, 0, 15); err != models.ErrInvalid {
		t.Error("некорректный студент")
	}
}

// тестируем ошибки зависимостей
func TestStorageErrors(t *testing.T) {
	ctx := context.Background()

	dbErr := errors.New("database unavailable")

	db := &fakeStorage{err: dbErr}
	service := Service{DB: db}

	if _, err := service.Save(ctx, 1, 15); err != dbErr {
		t.Error("ожидалась ошибка сохранения")
	}

	note := "Заметка"

	if _, err := service.Edit(ctx, 1, 15, &note, nil); err != dbErr {
		t.Error("ожидалась ошибка редактирования")
	}

	if _, err := service.OpenExplanation(ctx, 1, 15); err != dbErr {
		t.Error("ожидалась ошибка получения карточки")
	}
}

// ошибки получения объяснения
func TestExplanationErrors(t *testing.T) {
	ctx := context.Background()

	db := &fakeStorage{}

	grpcErr := errors.New("grpc unavailable")

	service := Service{
		DB:     db,
		Client: fakeClient{err: grpcErr},
	}

	// если сервис недоступен, версия не меняется
	_, err := service.OpenExplanation(ctx, 1, 15)

	if err != grpcErr || db.viewed != 0 {
		t.Fatal("ошибка обработки недоступного сервиса")
	}

	// разбор получен, но БД не смогла сохранить просмотр
	db.markErr = errors.New("update failed")

	service.Client = fakeClient{
		explanation: models.Explanation{
			TaskID:  15,
			Version: 2,
		},
	}

	_, err = service.OpenExplanation(ctx, 1, 15)

	if err != db.markErr {
		t.Fatal("ожидалась ошибка сохранения версии")
	}
}
