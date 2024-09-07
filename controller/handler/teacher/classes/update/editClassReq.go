package editClass

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditClassReqModel struct {
	ClassName    string               `json:"className"`
	Grade        string               `json:"grade"`
	OldClassIcon string               `json:"oldClassIcon"`
	Students     []primitive.ObjectID `json:"students"`
}
