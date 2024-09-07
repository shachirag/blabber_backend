package editClass

type EditClassReqModel struct {
	ClassName    string   `json:"className" bson:"className"`
	Grade        string   `json:"grade" bson:"grade"`
	OldClassIcon string   `json:"oldClassIcon" bson:"oldClassIcon"`
	Students     []string `json:"students" bson:"students"`
}
