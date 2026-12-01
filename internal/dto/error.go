package dto

import (
	"net/http"
	"time"
)

// ErrorResponse is the common format for all API errors.
type ErrorResponse struct {
	Status    int       `json:"status" example:"404"`
	Error     string    `json:"error" example:"Not Found"`
	Message   string    `json:"message" example:"course with id 15 not found"`
	Path      string    `json:"path" example:"/api/v1/courses/15"`
	Timestamp time.Time `json:"timestamp"`
}

func NewErrorResponse(status int, message, path string) ErrorResponse {
	return ErrorResponse{
		Status:    status,
		Error:     http.StatusText(status),
		Message:   message,
		Path:      path,
		Timestamp: time.Now().UTC(),
	}
}
