package utils

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

func RegisterApis(apis ...system.SysApi) {
	var existingApis []system.SysApi
	var conditions []string
	var values []interface{}

	// 构建查询条件：path = ? AND method = ?
	for i := range apis {
		conditions = append(conditions, "(path = ? AND method = ?)")
		values = append(values, apis[i].Path, apis[i].Method)
	}

	if len(conditions) > 0 {
		query := "(" + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " OR " + conditions[i]
		}
		query += ")"

		global.GVA_DB.Where(query, values...).Find(&existingApis)
	}

	// 创建已存在API的map，key为"path:method"
	existingMap := make(map[string]bool)
	for _, api := range existingApis {
		key := api.Path + ":" + api.Method
		existingMap[key] = true
	}

	// 筛选出需要注册的API
	var needRegister []system.SysApi
	for _, api := range apis {
		key := api.Path + ":" + api.Method
		if !existingMap[key] {
			needRegister = append(needRegister, api)
		}
	}

	// 注册需要注册的API
	if len(needRegister) > 0 {
		err := global.GVA_DB.Create(&needRegister).Error
		if err != nil {
			fmt.Printf("Error registering APIs: %v\n", err)
		} else {
			fmt.Printf("Successfully registered %d APIs\n", len(needRegister))
		}
	}
}

// ForceRegisterApis 强制注册API（先删除已存在的再创建）
func ForceRegisterApis(apis ...system.SysApi) {
	var conditions []string
	var values []interface{}

	// 构建删除条件：path = ? AND method = ?
	for i := range apis {
		conditions = append(conditions, "(path = ? AND method = ?)")
		values = append(values, apis[i].Path, apis[i].Method)
	}

	if len(conditions) > 0 {
		query := "(" + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " OR " + conditions[i]
		}
		query += ")"

		// 删除已存在的API
		err := global.GVA_DB.Where(query, values...).Delete(&system.SysApi{}).Error
		if err != nil {
			fmt.Printf("Error deleting existing APIs: %v\n", err)
		}
	}

	// 创建所有API
	err := global.GVA_DB.Create(&apis).Error
	if err != nil {
		fmt.Printf("Error force registering APIs: %v\n", err)
	} else {
		fmt.Printf("Successfully force registered %d APIs\n", len(apis))
	}
}

func RegisterMenus(menus ...system.SysBaseMenu) {
	var count int64
	var menuNames []string
	parentMenu := menus[0]
	otherMenus := menus[1:]
	for i := range menus {
		menuNames = append(menuNames, menus[i].Name)
	}
	global.GVA_DB.Find(&[]system.SysBaseMenu{}, "name in (?)", menuNames).Count(&count)
	fmt.Println("count", count)
	if count > 0 {
		return
	}
	err := global.GVA_DB.Create(&parentMenu).Error
	if err != nil {
		fmt.Println(err)
	}
	for i := range otherMenus {
		pid := parentMenu.ID
		otherMenus[i].ParentId = pid
	}
	err = global.GVA_DB.Create(&otherMenus).Error
	if err != nil {
		fmt.Println(err)
	}
}
