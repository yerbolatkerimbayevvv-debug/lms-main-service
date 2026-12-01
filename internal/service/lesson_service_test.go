package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/model"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/repository"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/repository/mocks"
)

func newLessonServiceWithMocks(t *testing.T) (LessonService, *mocks.LessonRepository, *mocks.ChapterRepository) {
	repo := mocks.NewLessonRepository(t)
	chapterRepo := mocks.NewChapterRepository(t)
	return NewLessonService(repo, chapterRepo, testLogger()), repo, chapterRepo
}

func TestLessonService_Create(t *testing.T) {
	req := dto.LessonRequest{
		Name:        "If-else Statement in Golang",
		Description: "Branching with if and else",
		Content:     "<p>The if statement runs code only when a condition is true.</p>",
		Order:       1,
		ChapterID:   1,
	}

	t.Run("success", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Chapter{ID: 1}, nil)
		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Lesson")).
			Run(func(args mock.Arguments) {
				args.Get(1).(*model.Lesson).ID = 5
			}).
			Return(nil)

		resp, err := svc.Create(context.Background(), req)

		require.NoError(t, err)
		assert.Equal(t, uint(5), resp.ID)
		assert.Equal(t, "If-else Statement in Golang", resp.Name)
		assert.Equal(t, 1, resp.Order)
		assert.Equal(t, uint(1), resp.ChapterID)
		assert.Equal(t, req.Content, resp.Content)
	})

	t.Run("chapter not found", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "chapter with id 1 not found")
		repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("chapter repository error", func(t *testing.T) {
		svc, _, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(nil, errDB)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Chapter{ID: 1}, nil)
		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Lesson")).Return(errDB)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestLessonService_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetAll", mock.Anything).Return([]model.Lesson{
			{ID: 1, Name: "If-else Statement in Golang", Order: 1, ChapterID: 1},
			{ID: 2, Name: "Switch Statement", Order: 2, ChapterID: 1},
		}, nil)

		resp, err := svc.GetAll(context.Background())

		require.NoError(t, err)
		require.Len(t, resp, 2)
		assert.Equal(t, "If-else Statement in Golang", resp[0].Name)
		assert.Equal(t, "Switch Statement", resp[1].Name)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetAll", mock.Anything).Return(nil, errDB)

		resp, err := svc.GetAll(context.Background())

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestLessonService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).
			Return(&model.Lesson{ID: 3, Name: "If-else Statement in Golang", Order: 1, ChapterID: 1}, nil)

		resp, err := svc.GetByID(context.Background(), 3)

		require.NoError(t, err)
		assert.Equal(t, uint(3), resp.ID)
		assert.Equal(t, "If-else Statement in Golang", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.GetByID(context.Background(), 99)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "lesson with id 99 not found")
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(nil, errDB)

		resp, err := svc.GetByID(context.Background(), 3)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestLessonService_GetByChapterID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Chapter{ID: 1}, nil)
		repo.On("GetByChapterID", mock.Anything, uint(1)).Return([]model.Lesson{
			{ID: 1, Name: "If-else Statement in Golang", Order: 1, ChapterID: 1},
			{ID: 2, Name: "Switch Statement", Order: 2, ChapterID: 1},
		}, nil)

		resp, err := svc.GetByChapterID(context.Background(), 1)

		require.NoError(t, err)
		require.Len(t, resp, 2)
		assert.Equal(t, 1, resp[0].Order)
		assert.Equal(t, 2, resp[1].Order)
	})

	t.Run("chapter not found", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.GetByChapterID(context.Background(), 99)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		repo.AssertNotCalled(t, "GetByChapterID", mock.Anything, mock.Anything)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		chapterRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Chapter{ID: 1}, nil)
		repo.On("GetByChapterID", mock.Anything, uint(1)).Return(nil, errDB)

		resp, err := svc.GetByChapterID(context.Background(), 1)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestLessonService_Update(t *testing.T) {
	req := dto.LessonRequest{Name: "Switch Statement", Description: "Switch in Go", Content: "<p>Switch replaces long if-else chains.</p>", Order: 4, ChapterID: 2}

	t.Run("success", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).
			Return(&model.Lesson{ID: 3, Name: "If-else Statement in Golang", Order: 1, ChapterID: 1}, nil)
		chapterRepo.On("GetByID", mock.Anything, uint(2)).Return(&model.Chapter{ID: 2}, nil)
		repo.On("Update", mock.Anything, mock.MatchedBy(func(l *model.Lesson) bool {
			return l.ID == 3 && l.Name == "Switch Statement" && l.Order == 4 && l.ChapterID == 2
		})).Return(nil)

		resp, err := svc.Update(context.Background(), 3, req)

		require.NoError(t, err)
		assert.Equal(t, uint(3), resp.ID)
		assert.Equal(t, "Switch Statement", resp.Name)
		assert.Equal(t, 4, resp.Order)
		assert.Equal(t, uint(2), resp.ChapterID)
	})

	t.Run("lesson not found", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Update(context.Background(), 99, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("chapter not found", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(&model.Lesson{ID: 3, ChapterID: 1}, nil)
		chapterRepo.On("GetByID", mock.Anything, uint(2)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Update(context.Background(), 3, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "chapter with id 2 not found")
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("repository error on update", func(t *testing.T) {
		svc, repo, chapterRepo := newLessonServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(&model.Lesson{ID: 3, ChapterID: 1}, nil)
		chapterRepo.On("GetByID", mock.Anything, uint(2)).Return(&model.Chapter{ID: 2}, nil)
		repo.On("Update", mock.Anything, mock.AnythingOfType("*model.Lesson")).Return(errDB)

		resp, err := svc.Update(context.Background(), 3, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestLessonService_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(3)).Return(nil)

		err := svc.Delete(context.Background(), 3)

		assert.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(99)).Return(repository.ErrNotFound)

		err := svc.Delete(context.Background(), 99)

		assertAppError(t, err, http.StatusNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newLessonServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(3)).Return(errDB)

		err := svc.Delete(context.Background(), 3)

		assertAppError(t, err, http.StatusInternalServerError)
	})
}
