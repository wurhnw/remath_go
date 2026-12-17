package api

import (
	"context"
	"errors"
	"testing"

	"remath/internal/models"
	pb "remath/internal/pb/collections_api"
	exp "remath/internal/pb/explanations_api"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// проверяем преобразование ошибок в gRPC-коды.
func TestApiError(t *testing.T) {
	tests := []struct {
		err  error
		code codes.Code
	}{
		{models.ErrInvalid, codes.InvalidArgument},
		{models.ErrNotFound, codes.NotFound},
		{models.ErrConflict, codes.AlreadyExists},
		{errors.New("database error"), codes.Internal},
	}

	for _, test := range tests {
		result := apiError(test.err)

		if status.Code(result) != test.code {
			t.Errorf("ожидался код %v, получен %v",
				test.code, status.Code(result))
		}
	}
}

// проверяем формирование ответа с карточкой
func TestCardResponse(t *testing.T) {
	card := models.SavedTask{
		ID:            1,
		StudentID:     2,
		TaskID:        15,
		Note:          "Повторить формулу",
		Status:        models.StatusRepeat,
		ViewedVersion: 1,
		LatestVersion: 2,
	}

	result := cardResponse(card)

	if result.Id != 1 || result.StudentId != 2 || result.TaskId != 15 {
		t.Error("неверные идентификаторы")
	}

	if result.Note != card.Note || result.Status != card.Status {
		t.Error("неверная заметка или статус")
	}

	if !result.HasNewExplanation {
		t.Error("должна быть отметка о новом разборе")
	}

	if result.ViewedVersion != 1 || result.LatestVersion != 2 {
		t.Error("неверные версии")
	}
}

// проверяем формирование ответа с разбором
func TestExplanationResponse(t *testing.T) {
	explanation := models.Explanation{
		TaskID:  15,
		Text:    "Остаток регрессии",
		Version: 2,
	}

	result, err := response(explanation, nil)

	if err != nil {
		t.Fatal(err)
	}

	if result.TaskId != 15 || result.Version != 2 ||
		result.Text != explanation.Text {
		t.Error("неверные данные разбора")
	}

	_, err = response(models.Explanation{}, models.ErrNotFound)

	if status.Code(err) != codes.NotFound {
		t.Error("ожидалась ошибка отсутствия разбора")
	}
}

// проверяем обработку некорректных запросов подборок
func TestCollectionsInvalidRequests(t *testing.T) {
	ctx := context.Background()
	api := &Collections{}

	_, err := api.Save(ctx, &pb.CardKey{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Save: ожидалась ошибка")
	}

	_, err = api.CheckResult(ctx, &pb.ResultRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("CheckResult: ожидалась ошибка")
	}

	_, err = api.List(ctx, &pb.StudentRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("List: ожидалась ошибка")
	}

	_, err = api.Edit(ctx, &pb.EditRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Edit: ожидалась ошибка")
	}

	_, err = api.Delete(ctx, &pb.CardKey{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Delete: ожидалась ошибка")
	}

	_, err = api.OpenExplanation(ctx, &pb.CardKey{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("OpenExplanation: ожидалась ошибка")
	}
}

// проверяем обработку некорректных запросов разборов
func TestExplanationsInvalidRequests(t *testing.T) {
	ctx := context.Background()
	api := &Explanations{}

	_, err := api.Create(ctx, &exp.PublishRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Create: ожидалась ошибка")
	}

	_, err = api.Update(ctx, &exp.PublishRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Update: ожидалась ошибка")
	}

	_, err = api.GetExplanation(ctx, &exp.TaskRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Error("GetExplanation: ожидалась ошибка")
	}
}
