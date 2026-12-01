package dto

import (
	"time"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/model"
)

type LessonRequest struct {
	Name        string `json:"name" binding:"required,max=255" example:"If-else Statement in Golang"`
	Description string `json:"description" example:"How to branch a program with if, else if and else"`
	Content     string `json:"content" example:"<p>The if statement runs a block of code only when a condition is true.</p>"`
	Order       int    `json:"order" binding:"min=0" example:"1"`
	ChapterID   uint   `json:"chapter_id" binding:"required" example:"3"`
}

type LessonResponse struct {
	ID          uint      `json:"id" example:"7"`
	Name        string    `json:"name" example:"If-else Statement in Golang"`
	Description string    `json:"description" example:"How to branch a program with if, else if and else"`
	Content     string    `json:"content" example:"<p>The if statement runs a block of code only when a condition is true.</p>"`
	Order       int       `json:"order" example:"1"`
	ChapterID   uint      `json:"chapter_id" example:"3"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r LessonRequest) ToModel() *model.Lesson {
	return &model.Lesson{
		Name:        r.Name,
		Description: r.Description,
		Content:     r.Content,
		Order:       r.Order,
		ChapterID:   r.ChapterID,
	}
}

func ToLessonResponse(l *model.Lesson) LessonResponse {
	return LessonResponse{
		ID:          l.ID,
		Name:        l.Name,
		Description: l.Description,
		Content:     l.Content,
		Order:       l.Order,
		ChapterID:   l.ChapterID,
		CreatedAt:   l.CreatedAt,
		UpdatedAt:   l.UpdatedAt,
	}
}

func ToLessonResponseList(lessons []model.Lesson) []LessonResponse {
	result := make([]LessonResponse, 0, len(lessons))
	for i := range lessons {
		result = append(result, ToLessonResponse(&lessons[i]))
	}
	return result
}
