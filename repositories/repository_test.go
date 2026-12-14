package repositories

// import (
// 	"context"
// 	"go-code/exceptions"
// 	"net/http"
// 	"testing"
// )

// func TestRepository_NilDBReturnsStructuredError(t *testing.T) {
// 	repo := NewRepository(nil)

// 	err := repo.Ping(context.Background())
// 	if err == nil {
// 		t.Fatal("expected error for nil DB, got nil")
// 	}
// 	serverErr, ok := err.(exceptions.ServerError)
// 	if !ok {
// 		t.Fatalf("expected exceptions.ServerError, got %T", err)
// 	}
// 	if serverErr.Code != exceptions.DBConnectionError || serverErr.HttpCode != http.StatusServiceUnavailable {
// 		t.Fatalf("unexpected ServerError: %+v", serverErr)
// 	}
// }
