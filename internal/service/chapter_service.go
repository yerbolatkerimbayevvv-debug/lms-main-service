package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/apperror"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/repository"
)

type ChapterService interface {
	Create(ctx context.Context, req dto.ChapterRequest) (*dto.ChapterResponse, error)
	GetAll(ctx context.Context) ([]dto.ChapterResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.ChapterResponse, error)
	GetByCourseID(ctx context.Context, courseID uint) ([]dto.ChapterResponse, error)
	Update(ctx context.Context, id uint, req dto.ChapterRequest) (*dto.ChapterResponse, error)
	Delete(ctx context.Context, id uint) error
}

type chapterService struct {
	repo       repository.ChapterRepository
	courseRepo repository.CourseRepository
	log        *logrus.Logger
}

func NewChapterService(repo repository.ChapterRepository, courseRepo repository.CourseRepository, log *logrus.Logger) ChapterService {
	return &chapterService{repo: repo, courseRepo: courseRepo, log: log}
}

func (s *chapterService) Create(ctx context.Context, req dto.ChapterRequest) (*dto.ChapterResponse, error) {
	s.log.Info("Creating new chapter")

	if err := s.checkCourse(ctx, req.CourseID); err != nil {
		return nil, err
	}

	chapter := req.ToModel()
	if err := s.repo.Create(ctx, chapter); err != nil {
		s.log.WithError(err).Error("Failed to create chapter")
		return nil, apperror.Internal("failed to create chapter", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":        chapter.ID,
		"name":      chapter.Name,
		"order":     chapter.Order,
		"course_id": chapter.CourseID,
	}).Debug("Chapter created")

	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) GetAll(ctx context.Context) ([]dto.ChapterResponse, error) {
	s.log.Info("Getting all chapters")

	chapters, err := s.repo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to get chapters")
		return nil, apperror.Internal("failed to get chapters", err)
	}

	return dto.ToChapterResponseList(chapters), nil
}

func (s *chapterService) GetByID(ctx context.Context, id uint) (*dto.ChapterResponse, error) {
	s.log.WithField("id", id).Info("Getting chapter by id")

	chapter, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) GetByCourseID(ctx context.Context, courseID uint) ([]dto.ChapterResponse, error) {
	s.log.WithField("course_id", courseID).Info("Getting chapters of course")

	if err := s.checkCourse(ctx, courseID); err != nil {
		return nil, err
	}

	chapters, err := s.repo.GetByCourseID(ctx, courseID)
	if err != nil {
		s.log.WithError(err).WithField("course_id", courseID).Error("Failed to get chapters of course")
		return nil, apperror.Internal("failed to get chapters", err)
	}

	return dto.ToChapterResponseList(chapters), nil
}

func (s *chapterService) Update(ctx context.Context, id uint, req dto.ChapterRequest) (*dto.ChapterResponse, error) {
	s.log.WithField("id", id).Info("Updating chapter")

	chapter, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	if err := s.checkCourse(ctx, req.CourseID); err != nil {
		return nil, err
	}

	chapter.Name = req.Name
	chapter.Description = req.Description
	chapter.Order = req.Order
	chapter.CourseID = req.CourseID

	if err := s.repo.Update(ctx, chapter); err != nil {
		s.log.WithError(err).WithField("id", id).Error("Failed to update chapter")
		return nil, apperror.Internal("failed to update chapter", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":        chapter.ID,
		"name":      chapter.Name,
		"order":     chapter.Order,
		"course_id": chapter.CourseID,
	}).Debug("Chapter updated")

	resp := dto.ToChapterResponse(chapter)
	return &resp, nil
}

func (s *chapterService) Delete(ctx context.Context, id uint) error {
	s.log.WithField("id", id).Info("Deleting chapter")

	if err := s.repo.Delete(ctx, id); err != nil {
		return s.repoError(err, id)
	}

	s.log.WithField("id", id).Debug("Chapter deleted")
	return nil
}

// checkCourse makes sure that the course for the chapter exists.
func (s *chapterService) checkCourse(ctx context.Context, courseID uint) error {
	_, err := s.courseRepo.GetByID(ctx, courseID)
	if err == nil {
		return nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		s.log.WithField("course_id", courseID).Error("Course not found")
		return apperror.NotFound(fmt.Sprintf("course with id %d not found", courseID))
	}
	s.log.WithError(err).WithField("course_id", courseID).Error("Failed to get course")
	return apperror.Internal("failed to get course", err)
}

func (s *chapterService) repoError(err error, id uint) error {
	if errors.Is(err, repository.ErrNotFound) {
		s.log.WithField("id", id).Error("Chapter not found")
		return apperror.NotFound(fmt.Sprintf("chapter with id %d not found", id))
	}
	s.log.WithError(err).WithField("id", id).Error("Chapter repository error")
	return apperror.Internal("failed to process chapter", err)
}
