package middleware

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/apperror"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
)

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	log := logrus.New()
	log.SetOutput(io.Discard)

	r := gin.New()
	r.Use(RequestLogger(log), Recovery(log), ErrorHandler(log))
	r.NoRoute(NotFound)
	return r
}

func get(r *gin.Engine, path string) (*httptest.ResponseRecorder, dto.ErrorResponse) {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	var resp dto.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, resp
}

func TestErrorHandler_NotFound(t *testing.T) {
	r := newRouter()
	r.GET("/courses/15", func(c *gin.Context) {
		_ = c.Error(apperror.NotFound("course with id 15 not found"))
	})

	w, resp := get(r, "/courses/15")

	require.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, http.StatusNotFound, resp.Status)
	assert.Equal(t, "Not Found", resp.Error)
	assert.Equal(t, "course with id 15 not found", resp.Message)
	assert.Equal(t, "/courses/15", resp.Path)
	assert.False(t, resp.Timestamp.IsZero())
}

func TestErrorHandler_BadRequest(t *testing.T) {
	r := newRouter()
	r.GET("/courses/abc", func(c *gin.Context) {
		_ = c.Error(apperror.BadRequest("invalid id: abc"))
	})

	w, resp := get(r, "/courses/abc")

	require.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid id: abc", resp.Message)
}

func TestErrorHandler_UnknownErrorIs500(t *testing.T) {
	r := newRouter()
	r.GET("/fail", func(c *gin.Context) {
		_ = c.Error(errors.New("connection refused"))
	})

	w, resp := get(r, "/fail")

	require.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "Internal Server Error", resp.Error)
	// details of unknown errors must not go to the client
	assert.Equal(t, "internal server error", resp.Message)
}

func TestErrorHandler_NoError(t *testing.T) {
	r := newRouter()
	r.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w, _ := get(r, "/ok")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"ok"}`, w.Body.String())
}

func TestRecovery_PanicIs500(t *testing.T) {
	r := newRouter()
	r.GET("/panic", func(c *gin.Context) {
		panic("something broke")
	})

	w, resp := get(r, "/panic")

	require.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "internal server error", resp.Message)
}

func TestNotFound_UnknownRoute(t *testing.T) {
	r := newRouter()

	w, resp := get(r, "/no/such/route")

	require.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "route not found", resp.Message)
}
