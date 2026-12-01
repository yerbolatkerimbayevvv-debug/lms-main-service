package handler

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/apperror"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/service/mocks"
)

const courseBody = `{"name":"Golang Developer","description":"Backend development with Go"}`

func TestCourseHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		req := dto.CourseRequest{Name: "Golang Developer", Description: "Backend development with Go"}
		svc.On("Create", mock.Anything, req).
			Return(&dto.CourseResponse{ID: 1, Name: req.Name, Description: req.Description}, nil)

		w := doRequest(r, http.MethodPost, "/api/v1/courses", courseBody)

		require.Equal(t, http.StatusCreated, w.Code)
		var resp dto.CourseResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Golang Developer", resp.Name)
	})

	t.Run("invalid json", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/courses", `{"name":`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("name is required", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/courses", `{"description":"no name"}`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("service error", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("Create", mock.Anything, mock.Anything).
			Return(nil, apperror.Internal("failed to create course", errors.New("db is down")))

		w := doRequest(r, http.MethodPost, "/api/v1/courses", courseBody)

		assertError(t, w, http.StatusInternalServerError, "failed to create course")
	})
}

func TestCourseHandler_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("GetAll", mock.Anything).Return([]dto.CourseResponse{
			{ID: 1, Name: "Golang Developer"},
			{ID: 2, Name: "Python Developer"},
		}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/courses", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp []dto.CourseResponse
		decode(t, w, &resp)
		require.Len(t, resp, 2)
		assert.Equal(t, "Python Developer", resp[1].Name)
	})

	t.Run("unknown error returns 500", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("GetAll", mock.Anything).Return(nil, errors.New("something went wrong"))

		w := doRequest(r, http.MethodGet, "/api/v1/courses", "")

		assertError(t, w, http.StatusInternalServerError, "internal server error")
	})
}

func TestCourseHandler_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("GetByID", mock.Anything, uint(1)).Return(&dto.CourseResponse{ID: 1, Name: "Golang Developer"}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/courses/1", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.CourseResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Golang Developer", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("GetByID", mock.Anything, uint(99)).Return(nil, apperror.NotFound("course with id 99 not found"))

		w := doRequest(r, http.MethodGet, "/api/v1/courses/99", "")

		assertError(t, w, http.StatusNotFound, "course with id 99 not found")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		w := doRequest(r, http.MethodGet, "/api/v1/courses/abc", "")

		assertError(t, w, http.StatusBadRequest, "invalid id: abc")
		svc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})
}

func TestCourseHandler_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		req := dto.CourseRequest{Name: "Golang Developer", Description: "Backend development with Go"}
		svc.On("Update", mock.Anything, uint(1), req).
			Return(&dto.CourseResponse{ID: 1, Name: req.Name, Description: req.Description}, nil)

		w := doRequest(r, http.MethodPut, "/api/v1/courses/1", courseBody)

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.CourseResponse
		decode(t, w, &resp)
		assert.Equal(t, "Golang Developer", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("Update", mock.Anything, uint(99), mock.Anything).
			Return(nil, apperror.NotFound("course with id 99 not found"))

		w := doRequest(r, http.MethodPut, "/api/v1/courses/99", courseBody)

		assertError(t, w, http.StatusNotFound, "course with id 99 not found")
	})

	t.Run("invalid body", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/courses/1", `{}`)

		assertError(t, w, http.StatusBadRequest, "")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/courses/0", courseBody)

		assertError(t, w, http.StatusBadRequest, "invalid id: 0")
	})
}

func TestCourseHandler_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).Return(nil)

		w := doRequest(r, http.MethodDelete, "/api/v1/courses/1", "")

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Empty(t, w.Body.String())
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("Delete", mock.Anything, uint(99)).Return(apperror.NotFound("course with id 99 not found"))

		w := doRequest(r, http.MethodDelete, "/api/v1/courses/99", "")

		assertError(t, w, http.StatusNotFound, "course with id 99 not found")
	})

	t.Run("internal error", func(t *testing.T) {
		svc := mocks.NewCourseService(t)
		r := newTestRouter(NewCourseHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).
			Return(apperror.Internal("failed to process course", errors.New("db is down")))

		w := doRequest(r, http.MethodDelete, "/api/v1/courses/1", "")

		assertError(t, w, http.StatusInternalServerError, "failed to process course")
	})
}
