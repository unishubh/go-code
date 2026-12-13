package api

import (
	"encoding/json"
	"net/http"

	"go-code/exceptions"
	"go-code/models/dto"
	"go-code/service"
	"go-code/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	myService service.BookingService
}

func NewHandler(myService service.BookingService) *Handler {
	return &Handler{
		myService: myService,
	}
}

func (h *Handler) HealthCheck(c *gin.Context) {
	result, err := h.myService.HealthCheck(c.Request.Context())
	if err != nil {
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
		return
	}
	utils.RespondJSON(c, http.StatusOK, utils.ConstructAPIResp("OK", result))
}

func (h *Handler) PerformBusinessLogic(c *gin.Context) {
	result, err := h.myService.PerformBusinessLogic(c.Request.Context())
	if err != nil {
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
		return
	}
	utils.RespondJSON(c, http.StatusOK, utils.ConstructAPIResp("OK", result))
}

func (h *Handler) CreateBooking(c *gin.Context) {
	r := c.Request.Body
	req := &dto.CreateBookingReq{}
	err := json.NewDecoder(r).Decode(req)
	if err != nil {
		err = exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, err, "invalid request", http.StatusBadRequest)
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
		return
	}
	result, err := h.myService.CreateBooking(c, req)

	if err != nil {
		utils.RespondError(c, err, nil)
	} else {
		utils.ConstructAPIResp("success", result)
	}
}
