package request

type ProjectQuery struct {
	ProjectID uint `json:"projectID" form:"projectID"`
}
type CreateProject struct {
	Name        string    `json:"name" form:"name" binding:"required,max=100"`
	Description string    `json:"description" form:"description" binding:"max=2000"`
	MemberKeys  *[]string `json:"memberKeys" form:"memberKeys"`
}
type CopyProject struct {
	SourceProjectID uint   `json:"sourceProjectID" form:"sourceProjectID" binding:"required"`
	Name            string `json:"name" form:"name" binding:"required,max=100"`
	Description     string `json:"description" form:"description" binding:"max=2000"`
}
type UpdateProject struct {
	ProjectID uint `json:"projectID" form:"projectID" binding:"required"`
	CreateProject
	Status int `json:"status" form:"status" binding:"required,oneof=1 2"`
}
