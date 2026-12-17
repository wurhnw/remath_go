package api

import (
	"context"

	"remath/internal/models"
	pb "remath/internal/pb/collections_api"
	exp "remath/internal/pb/explanations_api"
	"remath/internal/services/collections"

	"google.golang.org/grpc/status"
)

type Collections struct {
	pb.UnimplementedCollectionsServiceServer
	Service collections.Service
}

// преобразуем внутреннюю модель в ответ API
func cardResponse(card models.SavedTask) *pb.Card {
	return &pb.Card{
		Id:                card.ID,
		StudentId:         card.StudentID,
		TaskId:            card.TaskID,
		Note:              card.Note,
		Status:            card.Status,
		ViewedVersion:     card.ViewedVersion,
		LatestVersion:     card.LatestVersion,
		HasNewExplanation: card.HasNewExplanation(),
	}
}

// Ручка 1. Сохранение
func (a *Collections) Save(
	ctx context.Context,
	r *pb.CardKey,
) (*pb.Card, error) {

	card, err := a.Service.Save(ctx, r.StudentId, r.TaskId)
	if err != nil {
		return nil, apiError(err)
	}

	return cardResponse(card), nil
}

// Ручка 2. Результат проверки
func (a *Collections) CheckResult(
	ctx context.Context,
	r *pb.ResultRequest,
) (*pb.ResultResponse, error) {

	added, err := a.Service.CheckResult(
		ctx, r.StudentId, r.TaskId, r.IsCorrect,
	)

	if err != nil {
		return nil, apiError(err)
	}

	return &pb.ResultResponse{
		Added: added,
	}, nil
}

// Ручка 3. Получение подборки
func (a *Collections) List(
	ctx context.Context,
	r *pb.StudentRequest,
) (*pb.CardList, error) {

	cards, err := a.Service.List(ctx, r.StudentId)
	if err != nil {
		return nil, apiError(err)
	}

	result := &pb.CardList{}

	for _, card := range cards {
		result.Cards = append(result.Cards, cardResponse(card))
	}

	return result, nil
}

// Ручка 4. Редактирование
func (a *Collections) Edit(
	ctx context.Context,
	r *pb.EditRequest,
) (*pb.Card, error) {

	card, err := a.Service.Edit(
		ctx, r.StudentId, r.TaskId, r.Note, r.Status,
	)

	if err != nil {
		return nil, apiError(err)
	}

	return cardResponse(card), nil
}

// Ручка 5. Удаление
func (a *Collections) Delete(
	ctx context.Context,
	r *pb.CardKey,
) (*pb.Empty, error) {

	err := a.Service.Delete(ctx, r.StudentId, r.TaskId)
	if err != nil {
		return nil, apiError(err)
	}

	return &pb.Empty{}, nil
}

// Ручка 6. Открытие разбора
func (a *Collections) OpenExplanation(
	ctx context.Context,
	r *pb.CardKey,
) (*exp.Explanation, error) {

	explanation, err := a.Service.OpenExplanation(
		ctx, r.StudentId, r.TaskId,
	)

	if err != nil {
		// Сохраняем код ошибки, полученной от gRPC-сервиса.
		if _, ok := status.FromError(err); ok {
			return nil, err
		}

		return nil, apiError(err)
	}

	return &exp.Explanation{
		TaskId:  explanation.TaskID,
		Text:    explanation.Text,
		Version: explanation.Version,
	}, nil
}
