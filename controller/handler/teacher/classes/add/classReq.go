package addClass

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddClassReqModel struct {
	ClassName string               `json:"className" form:"className"`
	Grade     string               `json:"grade" form:"grade"`
	Students  []primitive.ObjectID `json:"students" form:"students`
}
