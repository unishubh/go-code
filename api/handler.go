package api

import (
	"go-code/service"
	"go-code/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	myService service.PingService
}

func NewHandler(myService service.PingService) *Handler {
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
