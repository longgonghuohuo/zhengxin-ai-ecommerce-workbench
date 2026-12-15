package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/datatypes"
)

func jsonValue(value any, fallback string) datatypes.JSON {
	encoded, err := json.Marshal(value)
	if err != nil {
		return datatypes.JSON([]byte(fallback))
	}
	return datatypes.JSON(encoded)
}

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func validateActor(actor Actor) error {
	if actor.UserID == 0 || actor.SourceOrgID == 0 || actor.CompanyID == 0 {
		return fmt.Errorf("用户或公司租户身份无效")
	}
	return nil
}

func uintPointer(value uint) *uint {
	copyValue := value
	return &copyValue
}
