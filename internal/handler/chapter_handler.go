package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/service"
)

type ChapterHandler struct {
	service service.ChapterService
}

func NewChapterHandler(s service.ChapterService) *ChapterHandler {
	return &ChapterHandler{service: s}
}

func (h *ChapterHandler) Register(rg *gin.RouterGroup) {
	chapters := rg.Group("/chapters")
	chapters.POST("", h.Create)
	chapters.GET("", h.GetAll)
	chapters.GET("/:id", h.GetByID)
	chapters.PUT("/:id", h.Update)
	chapters.DELETE("/:id", h.Delete)

	rg.GET("/courses/:id/chapters", h.GetByCourseID)
}

// Create godoc
// @Summary      Create chapter
// @Description  Creates a new chapter inside of a course
// @Tags         chapters
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ChapterRequest  true  "Chapter data"
// @Success      201      {object}  dto.ChapterResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid request body"
// @Failure      404      {object}  dto.ErrorResponse  "Course not found"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters [post]
func (h *ChapterHandler) Create(c *gin.Context) {
	var req dto.ChapterRequest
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
// @Summary      List chapters
// @Description  Returns all chapters
// @Tags         chapters
// @Produce      json
// @Success      200  {array}   dto.ChapterResponse
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters [get]
func (h *ChapterHandler) GetAll(c *gin.Context) {
	resp, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetByID godoc
// @Summary      Get chapter by id
// @Description  Returns one chapter
// @Tags         chapters
// @Produce      json
// @Param        id   path      int  true  "Chapter ID"
// @Success      200  {object}  dto.ChapterResponse
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Chapter not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters/{id} [get]
func (h *ChapterHandler) GetByID(c *gin.Context) {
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
// @Summary      Update chapter
// @Description  Updates the chapter, it can also be moved to another course
// @Tags         chapters
// @Accept       json
// @Produce      json
// @Param        id       path      int                true  "Chapter ID"
// @Param        request  body      dto.ChapterRequest  true  "Chapter data"
// @Success      200      {object}  dto.ChapterResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid id or request body"
// @Failure      404      {object}  dto.ErrorResponse  "Chapter or course not found"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters/{id} [put]
func (h *ChapterHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	var req dto.ChapterRequest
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
// @Summary      Delete chapter
// @Description  Deletes the chapter together with its lessons
// @Tags         chapters
// @Produce      json
// @Param        id   path  int  true  "Chapter ID"
// @Success      204  "No Content"
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Chapter not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /chapters/{id} [delete]
func (h *ChapterHandler) Delete(c *gin.Context) {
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

// GetByCourseID godoc
// @Summary      List chapters of a course
// @Description  Returns chapters of the course sorted by order
// @Tags         chapters
// @Produce      json
// @Param        id   path      int  true  "Course ID"
// @Success      200  {array}   dto.ChapterResponse
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Course not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses/{id}/chapters [get]
func (h *ChapterHandler) GetByCourseID(c *gin.Context) {
	courseID, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	resp, err := h.service.GetByCourseID(c.Request.Context(), courseID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
