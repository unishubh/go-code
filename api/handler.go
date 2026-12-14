package api

import (
	"encoding/json"
	"fmt"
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
	fmt.Println(result)
	if err != nil {
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
	} else {
		utils.RespondJSON(c, http.StatusAccepted, utils.ConstructAPIResp("success", result))
	}
}

func (h *Handler) GetBooking(c *gin.Context) {
	r := c.Param("id")
	fmt.Println("---", r)

	req := &dto.GetBookingReq{
		BookingID: r,
	}

	if r == "" {
		err := exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "invalid request", http.StatusBadRequest)
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
		return
	}
	result, err := h.myService.GetBooking(c, req)
	fmt.Println(result)
	if err != nil {
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
	} else {
		utils.RespondJSON(c, http.StatusAccepted, utils.ConstructAPIResp("success", result))
	}
}

func (h *Handler) AssignChauffer(c *gin.Context) {
	r := c.Request.Body
	req := &dto.AssignChaufferReq{}
	fmt.Println(req)
	err := json.NewDecoder(r).Decode(req)
	if err != nil {
		err = exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, err, "invalid request", http.StatusBadRequest)
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
		fmt.Println("err", err)
		return
	}
	err = h.myService.AssignChauffer(c, req)
	fmt.Println("zERR", err)
	if err != nil {
		utils.RespondError(c, err, utils.ConstructErrorAPIResp(err))
	} else {
		utils.RespondJSON(c, http.StatusAccepted, utils.ConstructAPIResp("success", nil))
	}
}
