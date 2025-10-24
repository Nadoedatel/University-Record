package handlers

import (
	"backend/internal/models"
	"backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GradeHandler struct {
	service *service.GradeService
}

func NewGradeHandler(service *service.GradeService) *GradeHandler {
	return &GradeHandler{service: service}
}

// POST /api/grades - добавить оценку
func (h *GradeHandler) AddGrade(c *gin.Context) {
	var grade models.Grade

	if err := c.ShouldBindJSON(&grade); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON: " + err.Error()})
		return
	}

	err := h.service.AddGrade(c.Request.Context(), &grade)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Grade added successfully",
	})
}
