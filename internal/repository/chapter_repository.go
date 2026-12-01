package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/model"
)

type ChapterRepository interface {
	Create(ctx context.Context, chapter *model.Chapter) error
	GetAll(ctx context.Context) ([]model.Chapter, error)
	GetByID(ctx context.Context, id uint) (*model.Chapter, error)
	GetByCourseID(ctx context.Context, courseID uint) ([]model.Chapter, error)
	Update(ctx context.Context, chapter *model.Chapter) error
	Delete(ctx context.Context, id uint) error
}

type chapterRepository struct {
	db *gorm.DB
}

func NewChapterRepository(db *gorm.DB) ChapterRepository {
	return &chapterRepository{db: db}
}

func (r *chapterRepository) Create(ctx context.Context, chapter *model.Chapter) error {
	return r.db.WithContext(ctx).Create(chapter).Error
}

func (r *chapterRepository) GetAll(ctx context.Context) ([]model.Chapter, error) {
	var chapters []model.Chapter
	err := r.db.WithContext(ctx).Order("course_id").Order(`"order"`).Find(&chapters).Error
	if err != nil {
		return nil, err
	}
	return chapters, nil
}

func (r *chapterRepository) GetByID(ctx context.Context, id uint) (*model.Chapter, error) {
	var chapter model.Chapter
	err := r.db.WithContext(ctx).First(&chapter, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &chapter, nil
}

func (r *chapterRepository) GetByCourseID(ctx context.Context, courseID uint) ([]model.Chapter, error) {
	var chapters []model.Chapter
	// "order" is a reserved word in postgres so it has to be quoted
	err := r.db.WithContext(ctx).
		Where("course_id = ?", courseID).
		Order(`"order"`).
		Find(&chapters).Error
	if err != nil {
		return nil, err
	}
	return chapters, nil
}

func (r *chapterRepository) Update(ctx context.Context, chapter *model.Chapter) error {
	return r.db.WithContext(ctx).Save(chapter).Error
}

func (r *chapterRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Chapter{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
