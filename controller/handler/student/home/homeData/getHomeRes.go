package homeData

import (
	teacherEntity "blabber/dataAccess/entity/teacher"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetHomeResDto struct {
	Status         bool       `json:"status"`
	DevMessage     string     `json:"devMessage"`
	DisplayMessage string     `json:"displayMessage"`
	Data           GetHomeRes `json:"data"`
}

type GetHomeRes struct {
	CurrentStreak int64       `json:"currentStreak"`
	BestStreak    int64       `json:"bestStreak"`
	SchoolName    string      `json:"schoolName"`
	Language      string      `json:"language"`
	TeacherData   TeacherData `json:"teacher"`
	ClassIcon     string      `json:"classIcon"`
	Grade         string      `json:"grade"`
}

type TeacherData struct {
	Id           primitive.ObjectID `json:"id"`
	FirstName    string             `bson:"firstName"`
	LastName     string             `bson:"lastName"`
	ProfileImage string             `bson:"profileImage"`
}

func TeacherEntityToAssignedTeacher(teacher *teacherEntity.Teacher) TeacherData {
	if teacher == nil {
		return TeacherData{}
	}
	return TeacherData{
		Id:           teacher.ID,
		FirstName:    teacher.FirstName,
		LastName:     teacher.LastName,
		ProfileImage: teacher.ProfileImage,
	}
}
