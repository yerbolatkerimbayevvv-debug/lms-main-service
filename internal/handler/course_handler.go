package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/dto"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/service"
)

type CourseHandler struct {
	service service.CourseService
}

func NewCourseHandler(s service.CourseService) *CourseHandler {
	return &CourseHandler{service: s}
}

func (h *CourseHandler) Register(rg *gin.RouterGroup) {
	courses := rg.Group("/courses")
	courses.POST("", h.Create)
	courses.GET("", h.GetAll)
	courses.GET("/:id", h.GetByID)
	courses.PUT("/:id", h.Update)
	courses.DELETE("/:id", h.Delete)
}

// Create godoc
// @Summary      Create course
// @Description  Creates a new course
// @Tags         courses
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CourseRequest  true  "Course data"
// @Success      201      {object}  dto.CourseResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid request body"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses [post]
func (h *CourseHandler) Create(c *gin.Context) {
	var req dto.CourseRequest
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
// @Summary      List courses
// @Description  Returns all courses
// @Tags         courses
// @Produce      json
// @Success      200  {array}   dto.CourseResponse
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses [get]
func (h *CourseHandler) GetAll(c *gin.Context) {
	resp, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetByID godoc
// @Summary      Get course by id
// @Description  Returns one course
// @Tags         courses
// @Produce      json
// @Param        id   path      int  true  "Course ID"
// @Success      200  {object}  dto.CourseResponse
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Course not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses/{id} [get]
func (h *CourseHandler) GetByID(c *gin.Context) {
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
// @Summary      Update course
// @Description  Updates name and description of the course
// @Tags         courses
// @Accept       json
// @Produce      json
// @Param        id       path      int                true  "Course ID"
// @Param        request  body      dto.CourseRequest  true  "Course data"
// @Success      200      {object}  dto.CourseResponse
// @Failure      400      {object}  dto.ErrorResponse  "Invalid id or request body"
// @Failure      404      {object}  dto.ErrorResponse  "Course not found"
// @Failure      500      {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses/{id} [put]
func (h *CourseHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	var req dto.CourseRequest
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
// @Summary      Delete course
// @Description  Deletes the course together with its chapters and lessons
// @Tags         courses
// @Produce      json
// @Param        id   path  int  true  "Course ID"
// @Success      204  "No Content"
// @Failure      400  {object}  dto.ErrorResponse  "Invalid id"
// @Failure      404  {object}  dto.ErrorResponse  "Course not found"
// @Failure      500  {object}  dto.ErrorResponse  "Internal server error"
// @Router       /courses/{id} [delete]
func (h *CourseHandler) Delete(c *gin.Context) {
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
