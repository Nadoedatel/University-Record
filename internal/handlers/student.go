package handlers

import (
	"backend/internal/models"
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type StudentHandler struct {
	service *service.StudentService
}

func NewStudentHandler(service *service.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

// GET /api/students/:id - получить студента с оценками
func (h *StudentHandler) GetStudent(c *gin.Context) {
	studentID := c.Param("id")

	id, err := strconv.Atoi(studentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	student, err := h.service.GetStudentWithGrades(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}

// POST /api/students - создать студента
func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var student models.Student

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON: " + err.Error()})
		return
	}

	err := h.service.CreateStudent(c.Request.Context(), &student)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Student created successfully",
		"student": student,
	})
}

// GET /api/students - получить всех студентов
func (h *StudentHandler) GetAllStudents(c *gin.Context) {
	students, err := h.service.GetAllStudents(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, students)
}

// GET /api/groups - получить все группы
func (h *StudentHandler) GetAllGroups(c *gin.Context) {
	groups, err := h.service.GetAllGroups(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, groups)
}

// GET /api/groups/:group/students - получить студентов по группе
func (h *StudentHandler) GetStudentsByGroup(c *gin.Context) {
	group := c.Param("group")

	students, err := h.service.GetStudentsByGroup(c.Request.Context(), group)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, students)
}

// GET /api/students/search - получить студента по ФИО
/*
func (h *StudentHandler) GetStudentByFIO(c *gin.Context) {
	name := c.Query("name")
	lastName := c.Query("last_name")
	middleName := c.Query("middle_name")

	if name == "" || lastName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Name and last name are required",
		})
		return
	}

	student, err := h.service.GetStudentByFIO(c.Request.Context(), name, lastName, middleName)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}
*/
