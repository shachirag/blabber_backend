package addClass

type AddClassReqModel struct {
	ClassName string   `json:"className" form:"className"`
	Grade     string   `json:"grade" form:"grade"`
	Students  []string `json:"students" form:"students"`
}
