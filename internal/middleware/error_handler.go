package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/apperror"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
)

// ErrorHandler collects errors that handlers put into gin context (c.Error)
// and returns them to the client in one format.
// AppError is returned with its own code (400, 404...), everything else is 500.
func ErrorHandler(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err

		status := http.StatusInternalServerError
		message := "internal server error"

		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			status = appErr.Code
			message = appErr.Message
		}

		if status >= http.StatusInternalServerError {
			log.WithError(err).WithFields(logrus.Fields{
				"method": c.Request.Method,
				"path":   c.Request.URL.Path,
			}).Error("Request failed with internal error")
		}

		c.JSON(status, dto.NewErrorResponse(status, message, c.Request.URL.Path))
	}
}

// Recovery catches panics so the client still gets a normal 500 response.
func Recovery(log *logrus.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.WithFields(logrus.Fields{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
			"panic":  recovered,
		}).Error("Panic recovered")

		c.AbortWithStatusJSON(http.StatusInternalServerError,
			dto.NewErrorResponse(http.StatusInternalServerError, "internal server error", c.Request.URL.Path))
	})
}

// NotFound is used for routes that do not exist.
func NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound,
		dto.NewErrorResponse(http.StatusNotFound, "route not found", c.Request.URL.Path))
}
