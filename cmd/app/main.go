package main

import (
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/config"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/database"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/handler"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/logger"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/repository"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/router"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/service"
)

// @title           LMS Main Service API
// @version         1.0
// @description     Main service of BITLAB ACADEMY LMS. Manages courses, chapters and lessons.

// @host      localhost:8080
// @BasePath  /api/v1
// @schemes   http
func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	db, err := database.Connect(cfg, log)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}

	if err := database.Migrate(db); err != nil {
		log.WithError(err).Fatal("Failed to run migrations")
	}
	log.Info("Migrations applied")

	courseRepo := repository.NewCourseRepository(db)
	chapterRepo := repository.NewChapterRepository(db)
	lessonRepo := repository.NewLessonRepository(db)

	courseService := service.NewCourseService(courseRepo, log)
	chapterService := service.NewChapterService(chapterRepo, courseRepo, log)
	lessonService := service.NewLessonService(lessonRepo, chapterRepo, log)

	r := router.New(
		log,
		handler.NewCourseHandler(courseService),
		handler.NewChapterHandler(chapterService),
		handler.NewLessonHandler(lessonService),
	)

	log.Infof("Starting server on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.WithError(err).Fatal("Server stopped")
	}
}
