package router

import (
	middleware "blabber/app/router/middleware"
	controller "blabber/controller"
	handlers "blabber/controller/handler"
	"blabber/controller/handler/student/ai"
	aiData "blabber/controller/handler/student/home"
	completeTask "blabber/controller/handler/student/home/completeTask"
	getCalenderData "blabber/controller/handler/student/home/getCalenderData"
	homeData "blabber/controller/handler/student/home/homeData"
	upcommingTasks "blabber/controller/handler/student/home/upcommingTasks"
	"blabber/controller/handler/student/tasks"
	addClass "blabber/controller/handler/teacher/classes/add"
	classDetail "blabber/controller/handler/teacher/classes/classDetail"
	deleteClass "blabber/controller/handler/teacher/classes/delete"
	getallvocabs "blabber/controller/handler/teacher/classes/getAllVocabs"
	getClassIcons "blabber/controller/handler/teacher/classes/getClassIcons"
	studentsListing "blabber/controller/handler/teacher/classes/studentsListing"
	editClass "blabber/controller/handler/teacher/classes/update"
	getTeacherDetailsByIdHandler "blabber/controller/handler/teacher/getTeacherDetailsById"
	addTask "blabber/controller/handler/teacher/task/add"
	deleteTask "blabber/controller/handler/teacher/task/delete"
	taskListing "blabber/controller/handler/teacher/task/listing"
	taskDetail "blabber/controller/handler/teacher/task/taskDetail"
	taskTopicListing "blabber/controller/handler/teacher/task/taskTopicsListing"
	editTask "blabber/controller/handler/teacher/task/update"
	vocabularies "blabber/controller/handler/teacher/task/vocabularies"
	addimagepassword "blabber/controller/handler/teacher/teacherAuth/addImagePassword"
	changepassword "blabber/controller/handler/teacher/teacherAuth/changePassword"
	editProfile "blabber/controller/handler/teacher/teacherAuth/editProfile"
	profileData "blabber/controller/handler/teacher/teacherAuth/getProfile"
	teacherAuth "blabber/controller/handler/teacher/teacherAuth/login"
	loginwithpassword "blabber/controller/handler/teacher/teacherAuth/loginWithPassword"
	"blabber/controller/handler/teacher/teacherAuth/resendOtp"
	"blabber/controller/handler/teacher/teacherAuth/verifyOtp"
	"os"

	"github.com/gofiber/fiber/v2"
)

func AuthRouter(app *fiber.App) {
	app.Static("/", "./public")

	app.Get("health", controller.HealthCheck)

	app.Post("add-students-teacher", handlers.AddTeacherStudentsFromExcelData)
	rateLimitMiddleware := middleware.RateLimitMiddleware()

	// common api
	api := app.Group("/api")
	api.Use(middleware.IsBlocked)
	// api.Use(middleware.RateLimitMiddleware())
	api.Post("login", rateLimitMiddleware, teacherAuth.Login)
	api.Post("verifyOtp", rateLimitMiddleware, verifyOtp.VerifyOtp)
	api.Post("student-teacher-login", rateLimitMiddleware, loginwithpassword.LoginWithPassword)
	api.Post("resend-otp", rateLimitMiddleware, resendOtp.ResendOTP)
	api.Post("add-image-password", rateLimitMiddleware, addimagepassword.AddImagePassword)
	api.Get("task-topics", rateLimitMiddleware, taskTopicListing.GetTaskTopicsHandler)
	api.Get("get-vocabularies", rateLimitMiddleware, vocabularies.GetTaskTopicsHandler)
	api.Get("get-classIcons", rateLimitMiddleware, getClassIcons.GetClassIconsHandler)
	api.Post("generate-text-speech", rateLimitMiddleware, aiData.GenerateTextAndSpeech)
	api.Post("new-generate-text-speech", rateLimitMiddleware, completeTask.GenerateTextAndSpeech)
	// api.Post("text-to-speech", ai.GetTextToSpeech)
	// api.Post("generate-text", ai.GenerateText)
	// api.Post("generate-single-text", tasks.GenerateTextAndSpeech)

	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middleware.NewAuthMiddleware(secret)

	// profile
	profile := api.Group("/profile")
	profile.Use(jwt, middleware.CustomerData)
	profile.Get("get-profile-data", rateLimitMiddleware, profileData.FetchProfileData)
	profile.Put("edit-profile", rateLimitMiddleware, editProfile.EditProfile)
	profile.Put("change-password", rateLimitMiddleware, changepassword.ChangePassword)
	profile.Post("change-password-valid", rateLimitMiddleware, changepassword.ChangePasswordValidOrNot)

	//teacher
	teacher := api.Group("/teacher")
	teacher.Use(jwt, middleware.CustomerData)
	teacher.Get("get-teacher-data", rateLimitMiddleware, getTeacherDetailsByIdHandler.GetTeacherDetailById)
	teacher.Post("add-class", rateLimitMiddleware, addClass.AddClass)
	teacher.Put("update-class/:id", rateLimitMiddleware, editClass.UpdateClass)
	teacher.Delete("delete-class/:id", rateLimitMiddleware, deleteClass.DeleteClass)
	teacher.Get("get-vocabs", rateLimitMiddleware, getallvocabs.FetchVocabs)
	teacher.Get("class-detail", rateLimitMiddleware, classDetail.FetchClassDetail)
	teacher.Get("get-students", rateLimitMiddleware, studentsListing.FetchStudentsListing)

	// task
	teacher.Post("add-task", rateLimitMiddleware, addTask.AddTask)
	teacher.Put("update-task/:id", rateLimitMiddleware, editTask.UpdateTask)
	teacher.Delete("delete-task/:id", rateLimitMiddleware, deleteTask.DeleteTask)
	teacher.Get("get-tasks", rateLimitMiddleware, taskListing.FetchTasksListing)
	teacher.Get("task-detail", rateLimitMiddleware, taskDetail.FetchTaskDetail)

	// students
	student := api.Group("/student")
	student.Use(jwt, middleware.CustomerData)
	// student.Get("get-tasks", tasks.FetchTasksListing)
	student.Get("get-upcomming-tasks", rateLimitMiddleware, upcommingTasks.GetUpcommingTasks)
	student.Get("get-upcomming-tasks-dates", rateLimitMiddleware, getCalenderData.GetUpcommingTasksDates)
	student.Get("get-home-data", rateLimitMiddleware, homeData.FetchHomeData)
	student.Put("complete-task", rateLimitMiddleware, completeTask.UpdateStudentTaskStatus)
	student.Post("init-message", rateLimitMiddleware, ai.InitOrMessage)
	student.Post("add-complaint", rateLimitMiddleware, tasks.AddComplaint)

}
