package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/service"
)

type LessonHandler struct {
	service service.LessonService
}

func NewLessonHandler(s service.LessonService) *LessonHandler {
	return &LessonHandler{service: s}
}

func (h *LessonHandler) Register(rg *gin.RouterGroup) {
	lessons := rg.Group("/lessons")
	lessons.POST("", h.Create)
	lessons.GET("", h.GetAll)
	lessons.GET("/:id", h.GetByID)
	lessons.PUT("/:id", h.Update)
	lessons.DELETE("/:id", h.Delete)

	rg.GET("/chapters/:id/lessons", h.GetByChapterID)
}

// Create godoc
// @Summary      Create lesson
// @Description  Creates a new lesson inside of a chapter
// @Tags         lessons
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LessonRequest  true  "Lesson data"
// @Success      201      {object}  dto.LessonResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid request body"
// @Failure      404      {object}  dto.ErrorResponse  "Chapter not found"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /lessons [post]
func (h *LessonHandler) Create(c *gin.Context) {
	var req dto.LessonRequest
	if err := bindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}

	resp, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetAll godoc
// @Summary      List lessons
// @Description  Returns all lessons
// @Tags         lessons
// @Produce      json
// @Success      200  {array}   dto.LessonResponse
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /lessons [get]
func (h *LessonHandler) GetAll(c *gin.Context) {
	resp, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetByID godoc
// @Summary      Get lesson by id
// @Description  Returns one lesson
// @Tags         lessons
// @Produce      json
// @Param        id   path      int  true  "Lesson ID"
// @Success      200  {object}  dto.LessonResponse
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Lesson not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /lessons/{id} [get]
func (h *LessonHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	resp, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Update godoc
// @Summary      Update lesson
// @Description  Updates the lesson, it can also be moved to another chapter
// @Tags         lessons
// @Accept       json
// @Produce      json
// @Param        id       path      int                true  "Lesson ID"
// @Param        request  body      dto.LessonRequest  true  "Lesson data"
// @Success      200      {object}  dto.LessonResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid id or request body"
// @Failure      404      {object}  dto.ErrorResponse  "Lesson or chapter not found"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /lessons/{id} [put]
func (h *LessonHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	var req dto.LessonRequest
	if err := bindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}

	resp, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Delete godoc
// @Summary      Delete lesson
// @Description  Deletes the lesson
// @Tags         lessons
// @Produce      json
// @Param        id   path  int  true  "Lesson ID"
// @Success      204  "No Content"
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Lesson not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /lessons/{id} [delete]
func (h *LessonHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// GetByChapterID godoc
// @Summary      List lessons of a chapter
// @Description  Returns lessons of the chapter sorted by order
// @Tags         lessons
// @Produce      json
// @Param        id   path      int  true  "Chapter ID"
// @Success      200  {array}   dto.LessonResponse
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Chapter not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters/{id}/lessons [get]
func (h *LessonHandler) GetByChapterID(c *gin.Context) {
	chapterID, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	resp, err := h.service.GetByChapterID(c.Request.Context(), chapterID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
