package addClass

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddClassReqModel struct {
	ClassName string               `json:"className"`
	Grade     string               `json:"grade"`
	Students  []primitive.ObjectID `json:"students"`
}