package editClass

type EditClassReqModel struct {
	ClassName    string   `json:"className" form:"className"`
	ClassIconUrl string   `json:"classIconUrl" form:"classIconUrl"`
	Grade        string   `json:"grade" form:"grade"`
	Students     []string `json:"students" form:"students"`
}
