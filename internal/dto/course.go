package dto

import (
	"time"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/model"
)

type CourseRequest struct {
	Name        string `json:"name" binding:"required,max=255" example:"Golang Developer"`
	Description string `json:"description" example:"Backend development with Go from scratch"`
}

type CourseResponse struct {
	ID          uint      `json:"id" example:"1"`
	Name        string    `json:"name" example:"Golang Developer"`
	Description string    `json:"description" example:"Backend development with Go from scratch"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r CourseRequest) ToModel() *model.Course {
	return &model.Course{
		Name:        r.Name,
		Description: r.Description,
	}
}

func ToCourseResponse(c *model.Course) CourseResponse {
	return CourseResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func ToCourseResponseList(courses []model.Course) []CourseResponse {
	result := make([]CourseResponse, 0, len(courses))
	for i := range courses {
		result = append(result, ToCourseResponse(&courses[i]))
	}
	return result
}
