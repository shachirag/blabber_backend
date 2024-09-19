package addimagepassword

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddImagePassordReqDto struct {
	Id       primitive.ObjectID `json:"id" form:"id"`
	Role     string             `json:"role" form:"role"`
	Password string             `json:"password" form:"password"`
}
