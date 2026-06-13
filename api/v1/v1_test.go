package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHandleError_ResolvesJoinedBusinessErrorCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)

	HandleError(ctx, http.StatusNotFound, errors.Join(errors.New("user id"), ErrNotFound), nil)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusNotFound)
	}

	var resp Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Code != errorCodeMap[ErrNotFound] {
		t.Fatalf("code = %d, want %d", resp.Code, errorCodeMap[ErrNotFound])
	}
}

func TestResolveErrorCode_FallsBackToInternalServerError(t *testing.T) {
	if code := resolveErrorCode(errors.New("plain error")); code != http.StatusInternalServerError {
		t.Fatalf("code = %d, want %d", code, http.StatusInternalServerError)
	}
	if code := resolveErrorCode(errors.Join(errors.New("user id"), ErrNotFound)); code != errorCodeMap[ErrNotFound] {
		t.Fatalf("code = %d, want %d", code, errorCodeMap[ErrNotFound])
	}
}
