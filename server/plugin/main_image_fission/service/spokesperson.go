package service

import "fmt"

func validateTaskAssets(product, reference uint, portrait, signature *uint) error {
	if (portrait == nil) != (signature == nil) {
		return fmt.Errorf("启用代言人时，人物画像和签名素材必须同时上传；旧任务请重新创建并补齐素材")
	}
	ids := []uint{product, reference}
	if portrait != nil {
		ids = append(ids, *portrait, *signature)
	}
	seen := make(map[uint]bool, len(ids))
	for _, id := range ids {
		if id == 0 {
			return fmt.Errorf("素材 ID 必须大于 0")
		}
		if seen[id] {
			return fmt.Errorf("产品、参考、人物和签名不能使用同一素材")
		}
		seen[id] = true
	}
	return nil
}

const spokespersonLayoutInstructions = `【代言人组合布局】
最终主图为1:1方形。人物与完整姓名签名由程序原图合成，优先继承参考图背书区域的相对位置、面积关系与留白。模型只画产品与场景，并为指定组合区域保留连续背景；参考图没有背书区域时才选择较少遮挡的下角作为补入位置。不要固定左下角、不要改变产品数量、不要强制商品居中偏右或新增底部信息条。`

const spokespersonFidelityInstructions = `【原始素材锁定】
肖像、签名和素材中已有的姓名文字由服务器使用上传原图直接合成，不提供给图片模型。只允许等比例缩放与移动，完整保留原背景、人物姿势、服装与所有笔画。禁止重绘、换脸、改名、重写、临摹、裁切、变色或OCR后重写。主图模型禁止添加任何人物、肖像、代言人姓名、背书文字或签名。`
