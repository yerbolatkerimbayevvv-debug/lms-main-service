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

type CourseService interface {
	Create(ctx context.Context, req dto.CourseRequest) (*dto.CourseResponse, error)
	GetAll(ctx context.Context) ([]dto.CourseResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.CourseResponse, error)
	Update(ctx context.Context, id uint, req dto.CourseRequest) (*dto.CourseResponse, error)
	Delete(ctx context.Context, id uint) error
}

type courseService struct {
	repo repository.CourseRepository
	log  *logrus.Logger
}

func NewCourseService(repo repository.CourseRepository, log *logrus.Logger) CourseService {
	return &courseService{repo: repo, log: log}
}

func (s *courseService) Create(ctx context.Context, req dto.CourseRequest) (*dto.CourseResponse, error) {
	s.log.Info("Creating new course")

	course := req.ToModel()
	if err := s.repo.Create(ctx, course); err != nil {
		s.log.WithError(err).Error("Failed to create course")
		return nil, apperror.Internal("failed to create course", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":          course.ID,
		"name":        course.Name,
		"description": course.Description,
	}).Debug("Course created")

	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) GetAll(ctx context.Context) ([]dto.CourseResponse, error) {
	s.log.Info("Getting all courses")

	courses, err := s.repo.GetAll(ctx)
	if err != nil {
		s.log.WithError(err).Error("Failed to get courses")
		return nil, apperror.Internal("failed to get courses", err)
	}

	return dto.ToCourseResponseList(courses), nil
}

func (s *courseService) GetByID(ctx context.Context, id uint) (*dto.CourseResponse, error) {
	s.log.WithField("id", id).Info("Getting course by id")

	course, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) Update(ctx context.Context, id uint, req dto.CourseRequest) (*dto.CourseResponse, error) {
	s.log.WithField("id", id).Info("Updating course")

	course, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.repoError(err, id)
	}

	course.Name = req.Name
	course.Description = req.Description

	if err := s.repo.Update(ctx, course); err != nil {
		s.log.WithError(err).WithField("id", id).Error("Failed to update course")
		return nil, apperror.Internal("failed to update course", err)
	}

	s.log.WithFields(logrus.Fields{
		"id":          course.ID,
		"name":        course.Name,
		"description": course.Description,
	}).Debug("Course updated")

	resp := dto.ToCourseResponse(course)
	return &resp, nil
}

func (s *courseService) Delete(ctx context.Context, id uint) error {
	s.log.WithField("id", id).Info("Deleting course")

	if err := s.repo.Delete(ctx, id); err != nil {
		return s.repoError(err, id)
	}

	s.log.WithField("id", id).Debug("Course deleted")
	return nil
}

// repoError turns repository error into AppError (404 or 500) and logs it.
func (s *courseService) repoError(err error, id uint) error {
	if errors.Is(err, repository.ErrNotFound) {
		s.log.WithField("id", id).Error("Course not found")
		return apperror.NotFound(fmt.Sprintf("course with id %d not found", id))
	}
	s.log.WithError(err).WithField("id", id).Error("Course repository error")
	return apperror.Internal("failed to process course", err)
}
