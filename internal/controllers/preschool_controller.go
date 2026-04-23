package controllers

import (
	"net/http"

	// THÊM CHỮ repo Ở ĐẦU DÒNG NÀY để làm bí danh
	repo "github.com/fdhhhdjd/Go_Secure_Auth_Pro/migrations/repo" 
	"github.com/gin-gonic/gin"
)

type PreschoolController struct {
	store *repo.Queries
}

func NewPreschoolController(store *repo.Queries) *PreschoolController {
	return &PreschoolController{store: store}
}

// CreateStudent godoc
// @Summary      Thêm học sinh mới
// @Tags         Preschool
// @Accept       json
// @Produce      json
// @Param        body  body  object  true  "Thông tin học sinh"
// @Success      200  {object}  map[string]interface{}
// @Router       /v1/preschool/students [post]
func (pc *PreschoolController) CreateStudent(c *gin.Context) {
	var params repo.CreateStudentParams // Bây giờ máy sẽ hiểu repo là gì
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	student, err := pc.store.CreateStudent(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo học sinh"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Thêm thành công", "data": student})
}