package editClass

type EditClassReqModel struct {
	ClassName    string   `json:"className" form:"className"`
	Grade        string   `json:"grade" form:"grade"`
	OldClassIcon string   `json:"oldClassIcon" form:"oldClassIcon"`
	Students     []string `json:"students" form:"students"`
}
