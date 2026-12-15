// @Tags {{.StructName}}
// @Summary {{.Description}}
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {string} string "{"success":true,"data":{},"msg":"成功"}"
// @Router /{{.Abbreviation}}/{{.Router}} [{{.Method}}]
export const {{.FuncName}} = () => {
  return service({
    url: '/{{.Abbreviation}}/{{.Router}}',
    method: '{{.Method}}',
  })
} 