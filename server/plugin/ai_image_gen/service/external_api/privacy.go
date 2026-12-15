package external_api

import (
	"fmt"

	"go.uber.org/zap"
)

const privateProviderLogPlaceholder = "[redacted-private-image-task]"

func providerLogValue(privateContent bool, value string) string {
	if privateContent && value != "" {
		return privateProviderLogPlaceholder
	}
	return value
}

func providerErrorField(privateContent bool, err error) zap.Field {
	if !privateContent {
		return zap.Error(err)
	}
	if err == nil {
		return zap.String("errorType", "<nil>")
	}
	return zap.String("errorType", fmt.Sprintf("%T", err))
}
