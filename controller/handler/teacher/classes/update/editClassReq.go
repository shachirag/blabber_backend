package editClass

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditClassReqModel struct {
	ClassName    string     `json:"className"`
	Grade        string     `json:"grade"`
	OldClassIcon string     `json:"oldClassIcon"`
	Students     []Students `json:"students"`
}

type Students struct {
	Id        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Image     string             `json:"image"`
}
