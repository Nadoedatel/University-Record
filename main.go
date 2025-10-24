package main

import (
	"backend/configs"
	"backend/internal/handlers"
	"backend/internal/repository"
	"backend/internal/service"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := configs.ConnectDB()
	if err != nil {
		log.Fatalf("DB connect error: %v", err)
	}
	defer db.Close()

	studentRepo := repository.NewStudentRepo(db)
	studentService := service.NewStudentService(studentRepo)
	studentHandler := handlers.NewStudentHandler(studentService)

	gradeRepo := repository.NewGradeRepo(db)
	gradeService := service.NewGradeService(gradeRepo)
	gradeHandler := handlers.NewGradeHandler(gradeService)

	subjectRepo := repository.NewSubjectRepo(db)
	subjectService := service.NewSubjectService(subjectRepo)
	subjectHandler := handlers.NewSubjectHandler(subjectService)

	teacherRepo := repository.NewTeacherRepo(db)
	teacherService := service.NewTeacherService(teacherRepo)
	teacherHandler := handlers.NewTeacherHandler(teacherService)

	// Роутинг
	router := gin.Default()

	// Student routes
	router.GET("/api/students/:id", studentHandler.GetStudent)
	router.GET("/api/students", studentHandler.GetAllStudents)
	router.POST("/api/students", studentHandler.CreateStudent)

	// Grade routes
	router.POST("/api/grades", gradeHandler.AddGrade)

	// Subject routes
	router.GET("/api/subjects", subjectHandler.GetAllSubjects)
	router.POST("/api/subjects", subjectHandler.CreateSubject)

	// Teacher routes
	router.GET("/api/teachers", teacherHandler.GetAllTeachers)
	router.POST("/api/teachers", teacherHandler.CreateTeacher)

	router.Run(":8080")
}
