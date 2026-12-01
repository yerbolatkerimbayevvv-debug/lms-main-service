package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/apperror"
)

// parseID reads :id from the path. Wrong id gives 400.
func parseID(c *gin.Context) (uint, error) {
	raw := c.Param("id")
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || id == 0 {
		return 0, apperror.BadRequest("invalid id: " + raw)
	}
	return uint(id), nil
}

func bindJSON(c *gin.Context, dst any) error {
	if err := c.ShouldBindJSON(dst); err != nil {
		return apperror.BadRequest("invalid request body: " + err.Error())
	}
	return nil
}
