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

func TestCourseService_Create(t *testing.T) {
	req := dto.CourseRequest{Name: "Golang Developer", Description: "Backend development with Go"}

	t.Run("success", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Course")).
			Run(func(args mock.Arguments) {
				args.Get(1).(*model.Course).ID = 1
			}).
			Return(nil)

		resp, err := svc.Create(context.Background(), req)

		require.NoError(t, err)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Golang Developer", resp.Name)
		assert.Equal(t, "Backend development with Go", resp.Description)
	})

	t.Run("repository error", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("Create", mock.Anything, mock.AnythingOfType("*model.Course")).Return(errDB)

		resp, err := svc.Create(context.Background(), req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestCourseService_GetAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetAll", mock.Anything).Return([]model.Course{
			{ID: 1, Name: "Golang Developer"},
			{ID: 2, Name: "Python Developer"},
		}, nil)

		resp, err := svc.GetAll(context.Background())

		require.NoError(t, err)
		require.Len(t, resp, 2)
		assert.Equal(t, "Golang Developer", resp[0].Name)
		assert.Equal(t, "Python Developer", resp[1].Name)
	})

	t.Run("empty list", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetAll", mock.Anything).Return([]model.Course{}, nil)

		resp, err := svc.GetAll(context.Background())

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Empty(t, resp)
	})

	t.Run("repository error", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetAll", mock.Anything).Return(nil, errDB)

		resp, err := svc.GetAll(context.Background())

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestCourseService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1, Name: "Golang Developer"}, nil)

		resp, err := svc.GetByID(context.Background(), 1)

		require.NoError(t, err)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Golang Developer", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.GetByID(context.Background(), 99)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		assert.EqualError(t, err, "course with id 99 not found")
	})

	t.Run("repository error", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(1)).Return(nil, errDB)

		resp, err := svc.GetByID(context.Background(), 1)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestCourseService_Update(t *testing.T) {
	req := dto.CourseRequest{Name: "Go Developer", Description: "Updated description"}

	t.Run("success", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1, Name: "Golang Developer"}, nil)
		repo.On("Update", mock.Anything, mock.MatchedBy(func(c *model.Course) bool {
			return c.ID == 1 && c.Name == "Go Developer" && c.Description == "Updated description"
		})).Return(nil)

		resp, err := svc.Update(context.Background(), 1, req)

		require.NoError(t, err)
		assert.Equal(t, uint(1), resp.ID)
		assert.Equal(t, "Go Developer", resp.Name)
		assert.Equal(t, "Updated description", resp.Description)
	})

	t.Run("not found", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(99)).Return(nil, repository.ErrNotFound)

		resp, err := svc.Update(context.Background(), 99, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusNotFound)
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	})

	t.Run("repository error on update", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("GetByID", mock.Anything, uint(1)).Return(&model.Course{ID: 1, Name: "Golang Developer"}, nil)
		repo.On("Update", mock.Anything, mock.AnythingOfType("*model.Course")).Return(errDB)

		resp, err := svc.Update(context.Background(), 1, req)

		assert.Nil(t, resp)
		assertAppError(t, err, http.StatusInternalServerError)
	})
}

func TestCourseService_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("Delete", mock.Anything, uint(1)).Return(nil)

		err := svc.Delete(context.Background(), 1)

		assert.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("Delete", mock.Anything, uint(99)).Return(repository.ErrNotFound)

		err := svc.Delete(context.Background(), 99)

		assertAppError(t, err, http.StatusNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		repo := mocks.NewCourseRepository(t)
		svc := NewCourseService(repo, testLogger())

		repo.On("Delete", mock.Anything, uint(1)).Return(errDB)

		err := svc.Delete(context.Background(), 1)

		assertAppError(t, err, http.StatusInternalServerError)
	})
}
