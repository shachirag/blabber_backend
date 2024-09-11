package getTeacherDetailsByIdHandler

import "go.mongodb.org/mongo-driver/bson/primitive"

type TeacherResModel struct {
	AcademyName   string         `json:"academyName"`
	TotalClasses  int            `json:"totalClasses"`
	TotalStudents int64          `json:"totalStudents"`
	ClassDetails  []ClassDetails `json:"classDetails"`
}
type ClassDetails struct {
	Id             primitive.ObjectID `json:"id"`
	ClassName      string             `json:"className"`
	StudentDetails []StudentDetails   `json:"studentDetails"`
	ClassImage     string             `json:"classImage"`
	ActiveTask     int                `json:"activeTask"`
	Grade          string             `json:"grade"`
}
type StudentDetails struct {
	Id        primitive.ObjectID `json:"id"`
	FisrtName string             `json:"fisrtName"`
	LastName  string             `json:"lastName"`
	Image     string             `json:"image"`
}
type GetTeacherDetailsByIdRes struct {
	Status         bool             `json:"status"`
	DevMessage     string           `json:"devmessage"`
	DisplayMessage string           `json:"displayMessage"`
	Response       *TeacherResModel `json:"TeacherResModel,omitempty"`
}
