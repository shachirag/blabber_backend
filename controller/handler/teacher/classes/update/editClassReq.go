package editClass

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditClassReqModel struct {
	ClassName    string               `json:"className" bson:"className"`
	Grade        string               `json:"grade" bson:"grade"`
	OldClassIcon string               `json:"oldClassIcon" bson:"oldClassIcon"`
	Students     []primitive.ObjectID `json:"students" bson:"students"`
}
