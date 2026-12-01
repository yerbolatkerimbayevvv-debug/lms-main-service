package dto

import (
	"time"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/model"
)

type ChapterRequest struct {
	Name        string `json:"name" binding:"required,max=255" example:"Control Structures"`
	Description string `json:"description" example:"Conditions and loops in Go"`
	Order       int    `json:"order" binding:"min=0" example:"3"`
	CourseID    uint   `json:"course_id" binding:"required" example:"1"`
}

type ChapterResponse struct {
	ID          uint      `json:"id" example:"3"`
	Name        string    `json:"name" example:"Control Structures"`
	Description string    `json:"description" example:"Conditions and loops in Go"`
	Order       int       `json:"order" example:"3"`
	CourseID    uint      `json:"course_id" example:"1"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r ChapterRequest) ToModel() *model.Chapter {
	return &model.Chapter{
		Name:        r.Name,
		Description: r.Description,
		Order:       r.Order,
		CourseID:    r.CourseID,
	}
}

func ToChapterResponse(ch *model.Chapter) ChapterResponse {
	return ChapterResponse{
		ID:          ch.ID,
		Name:        ch.Name,
		Description: ch.Description,
		Order:       ch.Order,
		CourseID:    ch.CourseID,
		CreatedAt:   ch.CreatedAt,
		UpdatedAt:   ch.UpdatedAt,
	}
}

func ToChapterResponseList(chapters []model.Chapter) []ChapterResponse {
	result := make([]ChapterResponse, 0, len(chapters))
	for i := range chapters {
		result = append(result, ToChapterResponse(&chapters[i]))
	}
	return result
}
