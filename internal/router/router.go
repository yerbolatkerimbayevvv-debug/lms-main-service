package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yerbolatkerimbayevvv-debug/lms-main-service/docs"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/handler"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/middleware"
)

func New(
	log *logrus.Logger,
	courseHandler *handler.CourseHandler,
	chapterHandler *handler.ChapterHandler,
	lessonHandler *handler.LessonHandler,
) *gin.Engine {
	r := gin.New()

	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.Recovery(log))
	r.Use(middleware.ErrorHandler(log))
	r.NoRoute(middleware.NotFound)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	courseHandler.Register(api)
	chapterHandler.Register(api)
	lessonHandler.Register(api)

	return r
}
