package async

import (
	"context"

	"go-code/infrastructure/logging"
	"go-code/models/dto"
	"go-code/models/job"
	"go-code/service"
)

var logger = logging.New("async-handler")

type Handler struct {
	service service.BookingService
}

func NewHandler(myService service.BookingService) *Handler {
	return &Handler{
		service: myService,
	}
}

func (h *Handler) Handle(ctx context.Context, j job.Job) {
	switch j.JobType {
	case job.AssignChauffer:
		request := &dto.AssignChaufferReq{
			BookingID:  j.JobData,
			ChaufferID: j.JobID,
		}
		h.service.AssignChauffer(context.Background(), request)
	default:
		logger.Error(context.Background(), "invalid job type %d", j.JobType)
	}
}
