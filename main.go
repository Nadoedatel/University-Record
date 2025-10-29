package main

import (
	"backend/configs"
	"backend/internal/handlers"
	"backend/internal/repository"
	"backend/internal/service"
	"log"
	"time"

	"github.com/gin-contrib/cors"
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

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Student routes
	//router.GET("/api/students/search", studentHandler.GetStudentByFIO)
	router.GET("/api/students/:id", studentHandler.GetStudent)
	router.GET("/api/students", studentHandler.GetAllStudents)
	router.POST("/api/students", studentHandler.CreateStudent)
	router.GET("/api/groups", studentHandler.GetAllGroups)
	router.GET("/api/groups/:group/students", studentHandler.GetStudentsByGroup)
	
	// Grade routes
	router.POST("/api/grades", gradeHandler.AddGrade)

	// Subject routes
	router.GET("/api/subjects", subjectHandler.GetAllSubjects)
	router.POST("/api/subjects", subjectHandler.CreateSubject)

	// Teacher routes
	router.GET("/api/teachers", teacherHandler.GetAllTeachers)
	router.GET("/api/teachers/:id", teacherHandler.GetTeacherByID)
	router.POST("/api/teachers", teacherHandler.CreateTeacher)

	router.Run(":8080")
}
