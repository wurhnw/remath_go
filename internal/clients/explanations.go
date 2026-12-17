package clients

import (
	"context"
	"time"

	"remath/internal/models"
	pb "remath/internal/pb/explanations_api"
)

type Explanations struct {
	Client pb.ExplanationsServiceClient
}

// запрашиваем опубликованный разбор у другого микросервиса
func (c Explanations) Get(
	ctx context.Context,
	taskID int64,
) (models.Explanation, error) {

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	result, err := c.Client.GetExplanation(ctx, &pb.TaskRequest{
		TaskId: taskID,
	})

	if err != nil {
		return models.Explanation{}, err
	}

	return models.Explanation{
		TaskID:  result.TaskId,
		Text:    result.Text,
		Version: result.Version,
	}, nil
}
