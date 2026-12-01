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

type LessonService interface {
	Create(ctx context.Context, req dto.LessonRequest) (*dto.LessonResponse, error)
	GetAll(ctx context.Context) ([]dto.LessonResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.LessonResponse, error)
	GetByChapterID(ctx context.Context, chapterID uint) ([]dto.LessonResponse, error)
	Update(ctx context.Context, id uint, req dto.LessonRequest) (*dto.LessonResponse, error)
	Delete(ctx context.Context, id uint) error
}

type lessonService struct {
	repo        repository.LessonRepository
	chapterRepo repository.ChapterRepository
	log         *logrus.Logger
}

func NewLessonService(repo repository.LessonRepository, chapterRepo repository.ChapterRepository, log *logrus.Logger) LessonService {
	return &lessonService{repo: repo, chapterRepo: chapterRepo, log: log}
}

func (s *lessonService) Create(ctx context.Context, req dto.LessonRequest) (*dto.LessonResponse, error) {
	s.log.Info("Creating new lesson")

	if err := s.checkChapter(ctx, req.ChapterID); err != nil {
		return nil, err
	}

	lesson := req.ToModel()
	if err := s.repo.Create(ctx, lesson); err != nil {
		s.log.WithError(err).Error("Failed to create lesson")
		return nil, apperror.Internal("failed to create lesson", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":          lesson.ID,
		"name":        lesson.Name,
		"description": lesson.Description,
		"order":       lesson.Order,
		"chapter_id":  lesson.ChapterID,
	}).Debug("Lesson created")

	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) GetAll(ctx context.Context) ([]dto.LessonResponse, error) {
	s.log.Info("Getting all lessons")

	lessons, err := s.repo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to get lessons")
		return nil, apperror.Internal("failed to get lessons", err)
	}

	return dto.ToLessonResponseList(lessons), nil
}

func (s *lessonService) GetByID(ctx context.Context, id uint) (*dto.LessonResponse, error) {
	s.log.WithField("id", id).Info("Getting lesson by id")

	lesson, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) GetByChapterID(ctx context.Context, chapterID uint) ([]dto.LessonResponse, error) {
	s.log.WithField("chapter_id", chapterID).Info("Getting lessons of chapter")

	if err := s.checkChapter(ctx, chapterID); err != nil {
		return nil, err
	}

	lessons, err := s.repo.GetByChapterID(ctx, chapterID)
	if err != nil {
		s.log.WithError(err).WithField("chapter_id", chapterID).Error("Failed to get lessons of chapter")
		return nil, apperror.Internal("failed to get lessons", err)
	}

	return dto.ToLessonResponseList(lessons), nil
}

func (s *lessonService) Update(ctx context.Context, id uint, req dto.LessonRequest) (*dto.LessonResponse, error) {
	s.log.WithField("id", id).Info("Updating lesson")

	lesson, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	if err := s.checkChapter(ctx, req.ChapterID); err != nil {
		return nil, err
	}

	lesson.Name = req.Name
	lesson.Description = req.Description
	lesson.Content = req.Content
	lesson.Order = req.Order
	lesson.ChapterID = req.ChapterID

	if err := s.repo.Update(ctx, lesson); err != nil {
		s.log.WithError(err).WithField("id", id).Error("Failed to update lesson")
		return nil, apperror.Internal("failed to update lesson", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":          lesson.ID,
		"name":        lesson.Name,
		"description": lesson.Description,
		"order":       lesson.Order,
		"chapter_id":  lesson.ChapterID,
	}).Debug("Lesson updated")

	resp := dto.ToLessonResponse(lesson)
	return &resp, nil
}

func (s *lessonService) Delete(ctx context.Context, id uint) error {
	s.log.WithField("id", id).Info("Deleting lesson")

	if err := s.repo.Delete(ctx, id); err != nil {
		return s.repoError(err, id)
	}

	s.log.WithField("id", id).Debug("Lesson deleted")
	return nil
}

// checkChapter makes sure that the chapter for the lesson exists.
func (s *lessonService) checkChapter(ctx context.Context, chapterID uint) error {
	_, err := s.chapterRepo.GetByID(ctx, chapterID)
	if err == nil {
		return nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		s.log.WithField("chapter_id", chapterID).Error("Chapter not found")
		return apperror.NotFound(fmt.Sprintf("chapter with id %d not found", chapterID))
	}
	s.log.WithError(err).WithField("chapter_id", chapterID).Error("Failed to get chapter")
	return apperror.Internal("failed to get chapter", err)
}

func (s *lessonService) repoError(err error, id uint) error {
	if errors.Is(err, repository.ErrNotFound) {
		s.log.WithField("id", id).Error("Lesson not found")
		return apperror.NotFound(fmt.Sprintf("lesson with id %d not found", id))
	}
	s.log.WithError(err).WithField("id", id).Error("Lesson repository error")
	return apperror.Internal("failed to process lesson", err)
}
