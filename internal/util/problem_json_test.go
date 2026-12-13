package util

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/free5gc/openapi/models"
)

func TestGinProblemJsonContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	GinProblemJson(c, &models.ProblemDetails{
		Title:  "test",
		Status: http.StatusBadRequest,
	})

	if got := w.Result().Header.Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type should be %q, but got %q", "application/problem+json", got)
	}
}
