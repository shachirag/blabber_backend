package studentsListing

import "go.mongodb.org/mongo-driver/bson/primitive"

type GetStudentsPaginationRes struct {
	Status         bool                       `json:"status"`
	DevMessage     string                     `json:"devMessage"`
	DisplayMessage string                     `json:"displayMessage"`
	Data           StudentsPaginationResponse `json:"data"`
}

type StudentsPaginationResponse struct {
	Total       int             `json:"total"`
	PerPage     int             `json:"perPage"`
	CurrentPage int             `json:"currentPage"`
	TotalPages  int             `json:"totalPages"`
	Students    []GetStudentRes `json:"students"`
}

type GetStudentRes struct {
	Id        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Image     string             `json:"image"`
}
