package model

const (
	MaxProductSetImages  = 8
	MaxProductSetPerRole = 3
)

// ProductSetRoles uses the same content definition as detail composition.
// These are output choices inside the apparel.product_set commercial module.
func ProductSetRoles() []DetailModule {
	roles := []DetailModule{
		{Code: "white_background", Name: "白底商品图", Subtitle: "清楚展示服装本身", PromptFragment: "只呈现真实服装的完整正面或实际可见角度，纯白背景，清理杂物。不得生成文字、价格、促销角标或新品牌标识；保留服装原有的真实图案与标识。"},
	}
	for _, code := range []string{"usage_scene", "detail_closeup", "selling_point"} {
		for _, definition := range detailModules {
			if definition.Code == code {
				roles = append(roles, definition)
				break
			}
		}
	}
	return roles
}

func FindProductSetRole(code string) (DetailModule, bool) {
	for _, role := range ProductSetRoles() {
		if role.Code == code {
			return role, true
		}
	}
	return DetailModule{}, false
}
