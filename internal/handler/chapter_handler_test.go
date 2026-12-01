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

const chapterBody = `{"name":"Control Structures","description":"Conditions and loops in Go","order":3,"course_id":1}`

func TestChapterHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		req := dto.ChapterRequest{Name: "Control Structures", Description: "Conditions and loops in Go", Order: 3, CourseID: 1}
		svc.On("Create", mock.Anything, req).
			Return(&dto.ChapterResponse{ID: 1, Name: req.Name, Description: req.Description, Order: req.Order, CourseID: req.CourseID}, nil)

		w := doRequest(r, http.MethodPost, "/api/v1/chapters", chapterBody)

		require.Equal(t, http.StatusCreated, w.Code)
		var resp dto.ChapterResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Control Structures", resp.Name)
	})

	t.Run("invalid json", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/chapters", `{"name":`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("name is required", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/chapters", `{"description":"no name"}`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("service error", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("Create", mock.Anything, mock.Anything).
			Return(nil, apperror.Internal("failed to create chapter", errors.New("db is down")))

		w := doRequest(r, http.MethodPost, "/api/v1/chapters", chapterBody)

		assertError(t, w, http.StatusInternalServerError, "failed to create chapter")
	})
}

func TestChapterHandler_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetAll", mock.Anything).Return([]dto.ChapterResponse{
			{ID: 1, Name: "Control Structures"},
			{ID: 2, Name: "Functions"},
		}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/chapters", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp []dto.ChapterResponse
		decode(t, w, &resp)
		require.Len(t, resp, 2)
		assert.Equal(t, "Functions", resp[1].Name)
	})

	t.Run("unknown error returns 500", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetAll", mock.Anything).Return(nil, errors.New("something went wrong"))

		w := doRequest(r, http.MethodGet, "/api/v1/chapters", "")

		assertError(t, w, http.StatusInternalServerError, "internal server error")
	})
}

func TestChapterHandler_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetByID", mock.Anything, uint(1)).Return(&dto.ChapterResponse{ID: 1, Name: "Control Structures"}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/1", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.ChapterResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Control Structures", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetByID", mock.Anything, uint(99)).Return(nil, apperror.NotFound("chapter with id 99 not found"))

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/99", "")

		assertError(t, w, http.StatusNotFound, "chapter with id 99 not found")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/abc", "")

		assertError(t, w, http.StatusBadRequest, "invalid id: abc")
		svc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})
}

func TestChapterHandler_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		req := dto.ChapterRequest{Name: "Control Structures", Description: "Conditions and loops in Go", Order: 3, CourseID: 1}
		svc.On("Update", mock.Anything, uint(1), req).
			Return(&dto.ChapterResponse{ID: 1, Name: req.Name, Description: req.Description, Order: req.Order, CourseID: req.CourseID}, nil)

		w := doRequest(r, http.MethodPut, "/api/v1/chapters/1", chapterBody)

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.ChapterResponse
		decode(t, w, &resp)
		assert.Equal(t, "Control Structures", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("Update", mock.Anything, uint(99), mock.Anything).
			Return(nil, apperror.NotFound("chapter with id 99 not found"))

		w := doRequest(r, http.MethodPut, "/api/v1/chapters/99", chapterBody)

		assertError(t, w, http.StatusNotFound, "chapter with id 99 not found")
	})

	t.Run("invalid body", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/chapters/1", `{}`)

		assertError(t, w, http.StatusBadRequest, "")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/chapters/0", chapterBody)

		assertError(t, w, http.StatusBadRequest, "invalid id: 0")
	})
}

func TestChapterHandler_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).Return(nil)

		w := doRequest(r, http.MethodDelete, "/api/v1/chapters/1", "")

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Empty(t, w.Body.String())
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("Delete", mock.Anything, uint(99)).Return(apperror.NotFound("chapter with id 99 not found"))

		w := doRequest(r, http.MethodDelete, "/api/v1/chapters/99", "")

		assertError(t, w, http.StatusNotFound, "chapter with id 99 not found")
	})

	t.Run("internal error", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).
			Return(apperror.Internal("failed to process chapter", errors.New("db is down")))

		w := doRequest(r, http.MethodDelete, "/api/v1/chapters/1", "")

		assertError(t, w, http.StatusInternalServerError, "failed to process chapter")
	})
}

func TestChapterHandler_Create_CourseNotFound(t *testing.T) {
	svc := mocks.NewChapterService(t)
	r := newTestRouter(NewChapterHandler(svc))

	svc.On("Create", mock.Anything, mock.Anything).
		Return(nil, apperror.NotFound("course with id 1 not found"))

	w := doRequest(r, http.MethodPost, "/api/v1/chapters", chapterBody)

	assertError(t, w, http.StatusNotFound, "course with id 1 not found")
}

func TestChapterHandler_GetByCourseID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetByCourseID", mock.Anything, uint(1)).Return([]dto.ChapterResponse{
			{ID: 1, Name: "Control Structures", Order: 1, CourseID: 1},
			{ID: 2, Name: "Functions", Order: 2, CourseID: 1},
		}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/courses/1/chapters", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp []dto.ChapterResponse
		decode(t, w, &resp)
		require.Len(t, resp, 2)
		assert.Equal(t, "Control Structures", resp[0].Name)
		assert.Equal(t, 2, resp[1].Order)
	})

	t.Run("course not found", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		svc.On("GetByCourseID", mock.Anything, uint(99)).
			Return(nil, apperror.NotFound("course with id 99 not found"))

		w := doRequest(r, http.MethodGet, "/api/v1/courses/99/chapters", "")

		assertError(t, w, http.StatusNotFound, "course with id 99 not found")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewChapterService(t)
		r := newTestRouter(NewChapterHandler(svc))

		w := doRequest(r, http.MethodGet, "/api/v1/courses/abc/chapters", "")

		assertError(t, w, http.StatusBadRequest, "invalid id: abc")
	})
}
