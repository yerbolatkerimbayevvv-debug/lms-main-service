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

func newChapterServiceWithMocks(t *testing.T) (ChapterService, *mocks.ChapterRepository, *mocks.CourseRepository) {
	repo := mocks.NewChapterRepository(t)
	courseRepo := mocks.NewCourseRepository(t)
	return NewChapterService(repo, courseRepo, testLogger()), repo, courseRepo
}

func TestChapterService_Create(t *testing.T) {
	req := dto.ChapterRequest{Name: "Control Structures", Description: "Conditions and loops", Order: 3, CourseID: 1}

	t.Run("success", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1}, nil)
		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Chapter")).
			Run(func(args mock.Arguments) {
				args.Get(1).(*model.Chapter).ID = 5
			}).
			Return(nil)

		resp, err := svc.Create(context.Background(), req)

		require.NoError(t, err)
		assert.Equal(t, uint(5), resp.ID)
		assert.Equal(t, "Control Structures", resp.Name)
		assert.Equal(t, 3, resp.Order)
		assert.Equal(t, uint(1), resp.CourseID)
	})

	t.Run("course not found", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "course with id 1 not found")
		repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("course repository error", func(t *testing.T) {
		svc, _, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(nil, errDB)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1}, nil)
		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Chapter")).Return(errDB)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestChapterService_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetAll", mock.Anything).Return([]model.Chapter{
			{ID: 1, Name: "Introduction to Go", Order: 1, CourseID: 1},
			{ID: 2, Name: "Variables and Data Types", Order: 2, CourseID: 1},
		}, nil)

		resp, err := svc.GetAll(context.Background())

		require.NoError(t, err)
		require.Len(t, resp, 2)
		assert.Equal(t, "Introduction to Go", resp[0].Name)
		assert.Equal(t, "Variables and Data Types", resp[1].Name)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetAll", mock.Anything).Return(nil, errDB)

		resp, err := svc.GetAll(context.Background())

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestChapterService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).
			Return(&model.Chapter{ID: 3, Name: "Control Structures", Order: 3, CourseID: 1}, nil)

		resp, err := svc.GetByID(context.Background(), 3)

		require.NoError(t, err)
		assert.Equal(t, uint(3), resp.ID)
		assert.Equal(t, "Control Structures", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.GetByID(context.Background(), 99)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "chapter with id 99 not found")
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(nil, errDB)

		resp, err := svc.GetByID(context.Background(), 3)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestChapterService_GetByCourseID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1}, nil)
		repo.On("GetByCourseID", mock.Anything, uint(1)).Return([]model.Chapter{
			{ID: 1, Name: "Introduction to Go", Order: 1, CourseID: 1},
			{ID: 2, Name: "Variables and Data Types", Order: 2, CourseID: 1},
		}, nil)

		resp, err := svc.GetByCourseID(context.Background(), 1)

		require.NoError(t, err)
		require.Len(t, resp, 2)
		assert.Equal(t, 1, resp[0].Order)
		assert.Equal(t, 2, resp[1].Order)
	})

	t.Run("course not found", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.GetByCourseID(context.Background(), 99)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		repo.AssertNotCalled(t, "GetByCourseID", mock.Anything, mock.Anything)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		courseRepo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1}, nil)
		repo.On("GetByCourseID", mock.Anything, uint(1)).Return(nil, errDB)

		resp, err := svc.GetByCourseID(context.Background(), 1)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestChapterService_Update(t *testing.T) {
	req := dto.ChapterRequest{Name: "Loops", Description: "For loops in Go", Order: 4, CourseID: 2}

	t.Run("success", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).
			Return(&model.Chapter{ID: 3, Name: "Control Structures", Order: 3, CourseID: 1}, nil)
		courseRepo.On("GetByID", mock.Anything, uint(2)).Return(&model.Course{ID: 2}, nil)
		repo.On("Update", mock.Anything, mock.MatchedBy(func(ch *model.Chapter) bool {
			return ch.ID == 3 && ch.Name == "Loops" && ch.Order == 4 && ch.CourseID == 2
		})).Return(nil)

		resp, err := svc.Update(context.Background(), 3, req)

		require.NoError(t, err)
		assert.Equal(t, uint(3), resp.ID)
		assert.Equal(t, "Loops", resp.Name)
		assert.Equal(t, 4, resp.Order)
		assert.Equal(t, uint(2), resp.CourseID)
	})

	t.Run("chapter not found", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Update(context.Background(), 99, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("course not found", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(&model.Chapter{ID: 3, CourseID: 1}, nil)
		courseRepo.On("GetByID", mock.Anything, uint(2)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Update(context.Background(), 3, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "course with id 2 not found")
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("repository error on update", func(t *testing.T) {
		svc, repo, courseRepo := newChapterServiceWithMocks(t)

		repo.On("GetByID", mock.Anything, uint(3)).Return(&model.Chapter{ID: 3, CourseID: 1}, nil)
		courseRepo.On("GetByID", mock.Anything, uint(2)).Return(&model.Course{ID: 2}, nil)
		repo.On("Update", mock.Anything, mock.AnythingOfType("*model.Chapter")).Return(errDB)

		resp, err := svc.Update(context.Background(), 3, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestChapterService_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(3)).Return(nil)

		err := svc.Delete(context.Background(), 3)

		assert.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(99)).Return(repository.ErrNotFound)

		err := svc.Delete(context.Background(), 99)

		assertAppError(t, err, http.StatusNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		svc, repo, _ := newChapterServiceWithMocks(t)

		repo.On("Delete", mock.Anything, uint(3)).Return(errDB)

		err := svc.Delete(context.Background(), 3)

		assertAppError(t, err, http.StatusInternalServerError)
	})
}
