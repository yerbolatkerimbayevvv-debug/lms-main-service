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

const lessonBody = `{"name":"If-else Statement in Golang","description":"Branching with if and else","content":"<p>The if statement runs code only when a condition is true.</p>","order":1,"chapter_id":3}`

func TestLessonHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		req := dto.LessonRequest{
			Name:        "If-else Statement in Golang",
			Description: "Branching with if and else",
			Content:     "<p>The if statement runs code only when a condition is true.</p>",
			Order:       1,
			ChapterID:   3,
		}
		svc.On("Create", mock.Anything, req).
			Return(&dto.LessonResponse{ID: 1, Name: req.Name, Description: req.Description, Order: req.Order, ChapterID: req.ChapterID}, nil)

		w := doRequest(r, http.MethodPost, "/api/v1/lessons", lessonBody)

		require.Equal(t, http.StatusCreated, w.Code)
		var resp dto.LessonResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "If-else Statement in Golang", resp.Name)
	})

	t.Run("invalid json", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/lessons", `{"name":`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("name is required", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodPost, "/api/v1/lessons", `{"description":"no name"}`)

		assertError(t, w, http.StatusBadRequest, "")
		svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("service error", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("Create", mock.Anything, mock.Anything).
			Return(nil, apperror.Internal("failed to create lesson", errors.New("db is down")))

		w := doRequest(r, http.MethodPost, "/api/v1/lessons", lessonBody)

		assertError(t, w, http.StatusInternalServerError, "failed to create lesson")
	})
}

func TestLessonHandler_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetAll", mock.Anything).Return([]dto.LessonResponse{
			{ID: 1, Name: "If-else Statement in Golang"},
			{ID: 2, Name: "Switch Statement"},
		}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/lessons", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp []dto.LessonResponse
		decode(t, w, &resp)
		require.Len(t, resp, 2)
		assert.Equal(t, "Switch Statement", resp[1].Name)
	})

	t.Run("unknown error returns 500", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetAll", mock.Anything).Return(nil, errors.New("something went wrong"))

		w := doRequest(r, http.MethodGet, "/api/v1/lessons", "")

		assertError(t, w, http.StatusInternalServerError, "internal server error")
	})
}

func TestLessonHandler_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetByID", mock.Anything, uint(1)).Return(&dto.LessonResponse{ID: 1, Name: "If-else Statement in Golang"}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/lessons/1", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.LessonResponse
		decode(t, w, &resp)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "If-else Statement in Golang", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetByID", mock.Anything, uint(99)).Return(nil, apperror.NotFound("lesson with id 99 not found"))

		w := doRequest(r, http.MethodGet, "/api/v1/lessons/99", "")

		assertError(t, w, http.StatusNotFound, "lesson with id 99 not found")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodGet, "/api/v1/lessons/abc", "")

		assertError(t, w, http.StatusBadRequest, "invalid id: abc")
		svc.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	})
}

func TestLessonHandler_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		req := dto.LessonRequest{
			Name:        "If-else Statement in Golang",
			Description: "Branching with if and else",
			Content:     "<p>The if statement runs code only when a condition is true.</p>",
			Order:       1,
			ChapterID:   3,
		}
		svc.On("Update", mock.Anything, uint(1), req).
			Return(&dto.LessonResponse{ID: 1, Name: req.Name, Description: req.Description, Order: req.Order, ChapterID: req.ChapterID}, nil)

		w := doRequest(r, http.MethodPut, "/api/v1/lessons/1", lessonBody)

		require.Equal(t, http.StatusOK, w.Code)
		var resp dto.LessonResponse
		decode(t, w, &resp)
		assert.Equal(t, "If-else Statement in Golang", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("Update", mock.Anything, uint(99), mock.Anything).
			Return(nil, apperror.NotFound("lesson with id 99 not found"))

		w := doRequest(r, http.MethodPut, "/api/v1/lessons/99", lessonBody)

		assertError(t, w, http.StatusNotFound, "lesson with id 99 not found")
	})

	t.Run("invalid body", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/lessons/1", `{}`)

		assertError(t, w, http.StatusBadRequest, "")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodPut, "/api/v1/lessons/0", lessonBody)

		assertError(t, w, http.StatusBadRequest, "invalid id: 0")
	})
}

func TestLessonHandler_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).Return(nil)

		w := doRequest(r, http.MethodDelete, "/api/v1/lessons/1", "")

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Empty(t, w.Body.String())
	})

	t.Run("not found", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("Delete", mock.Anything, uint(99)).Return(apperror.NotFound("lesson with id 99 not found"))

		w := doRequest(r, http.MethodDelete, "/api/v1/lessons/99", "")

		assertError(t, w, http.StatusNotFound, "lesson with id 99 not found")
	})

	t.Run("internal error", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("Delete", mock.Anything, uint(1)).
			Return(apperror.Internal("failed to process lesson", errors.New("db is down")))

		w := doRequest(r, http.MethodDelete, "/api/v1/lessons/1", "")

		assertError(t, w, http.StatusInternalServerError, "failed to process lesson")
	})
}

func TestLessonHandler_Create_ChapterNotFound(t *testing.T) {
	svc := mocks.NewLessonService(t)
	r := newTestRouter(NewLessonHandler(svc))

	svc.On("Create", mock.Anything, mock.Anything).
		Return(nil, apperror.NotFound("chapter with id 1 not found"))

	w := doRequest(r, http.MethodPost, "/api/v1/lessons", lessonBody)

	assertError(t, w, http.StatusNotFound, "chapter with id 1 not found")
}

func TestLessonHandler_GetByChapterID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetByChapterID", mock.Anything, uint(1)).Return([]dto.LessonResponse{
			{ID: 1, Name: "If-else Statement in Golang", Order: 1, ChapterID: 1},
			{ID: 2, Name: "Switch Statement", Order: 2, ChapterID: 1},
		}, nil)

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/1/lessons", "")

		require.Equal(t, http.StatusOK, w.Code)
		var resp []dto.LessonResponse
		decode(t, w, &resp)
		require.Len(t, resp, 2)
		assert.Equal(t, "If-else Statement in Golang", resp[0].Name)
		assert.Equal(t, 2, resp[1].Order)
	})

	t.Run("chapter not found", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		svc.On("GetByChapterID", mock.Anything, uint(99)).
			Return(nil, apperror.NotFound("chapter with id 99 not found"))

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/99/lessons", "")

		assertError(t, w, http.StatusNotFound, "chapter with id 99 not found")
	})

	t.Run("invalid id", func(t *testing.T) {
		svc := mocks.NewLessonService(t)
		r := newTestRouter(NewLessonHandler(svc))

		w := doRequest(r, http.MethodGet, "/api/v1/chapters/abc/lessons", "")

		assertError(t, w, http.StatusBadRequest, "invalid id: abc")
	})
}
