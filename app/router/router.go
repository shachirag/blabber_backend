package router

import (
	teacherAuth "blabber/controller/handler/teacher/teacherAuth/login"
	"blabber/controller/handler/teacher/teacherAuth/verifyOtp"

	"github.com/gofiber/fiber/v2"
)

func AuthRouter(app *fiber.App) {

	// =================================Teacher App==============================
	api := app.Group("/api/teacher")
	api.Post("login", teacherAuth.TeacherLogin)
	api.Post("resendOtp", teacherAuth.TeacherLogin)
	api.Post("verifyOtp", verifyOtp.VerifyTeacherOtp)

}
