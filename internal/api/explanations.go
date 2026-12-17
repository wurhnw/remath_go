package api

import (
	"context"
	"log"

	"remath/internal/models"
	pb "remath/internal/pb/explanations_api"
	"remath/internal/services/explanations"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// реализация gRPC-сервера учебных разборов
type Explanations struct {
	pb.UnimplementedExplanationsServiceServer
	Service explanations.Service
}

// преобразуем ошибки бизнес-логики в ошибки gRPC
func apiError(err error) error {
	switch err {
	case models.ErrInvalid:
		return status.Error(codes.InvalidArgument, err.Error())

	case models.ErrConflict:
		return status.Error(codes.AlreadyExists, err.Error())

	case models.ErrNotFound:
		return status.Error(codes.NotFound, err.Error())

	default:
		log.Print(err)
		return status.Error(codes.Internal, "ошибка сервиса")
	}
}

// преобразуем внутреннюю модель в ответ Protobuf
func response(e models.Explanation, err error) (*pb.Explanation, error) {
	if err != nil {
		return nil, apiError(err)
	}

	return &pb.Explanation{
		TaskId:  e.TaskID,
		Text:    e.Text,
		Version: e.Version,
	}, nil
}

// создание первого объяснения
func (a *Explanations) Create(
	ctx context.Context,
	req *pb.PublishRequest,
) (*pb.Explanation, error) {

	return response(a.Service.Publish(ctx, req.TaskId, req.Text, false))
}

// публикация новой версии
func (a *Explanations) Update(
	ctx context.Context,
	req *pb.PublishRequest,
) (*pb.Explanation, error) {

	return response(a.Service.Publish(ctx, req.TaskId, req.Text, true))
}

// получение разбора по gRPC из сервиса подборок
func (a *Explanations) GetExplanation(
	ctx context.Context,
	req *pb.TaskRequest,
) (*pb.Explanation, error) {

	return response(a.Service.Get(ctx, req.TaskId))
}
