package utils

import (
	"errors"
	"go-code/exceptions"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestConstructErrorAPIResp_NilActualErr(t *testing.T) {
	err := exceptions.GenerateNewServerError(exceptions.InvalidRequestStruct, nil, "bad request", http.StatusBadRequest)
	resp := ConstructErrorAPIResp(err)
	if resp.Status != "error" {
		t.Fatalf("expected status 'error', got %q", resp.Status)
	}
	errResp, ok := resp.Data.(ErrorResp)
	if !ok {
		t.Fatalf("expected ErrorResp data, got %T", resp.Data)
	}
	if errResp.Msg != "bad request" || errResp.Reason != "" || errResp.ErrorCode != exceptions.InvalidRequestStruct {
		t.Fatalf("unexpected ErrorResp: %+v", errResp)
	}
}

func TestRespondError_StatusCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	err := exceptions.GenerateNewServerError(exceptions.UserNotFound, errors.New("missing"), "user not found", http.StatusNotFound)
	RespondError(c, err, ConstructErrorAPIResp(err))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
