package utils

import (
	"errors"
	"sync"
)

var ErrTenantAccessValidatorUnavailable = errors.New("tenant access validator is unavailable")
var ErrTenantResolverUnavailable = errors.New("tenant resolver is unavailable")

type TenantAccessValidator func(userID, authorityID, tenantID, orgNodeID uint) error
type TenantResolver func(orgNodeID uint) (uint, error)

var tenantAccessValidator struct {
	sync.RWMutex
	fn TenantAccessValidator
}

var tenantResolver struct {
	sync.RWMutex
	fn TenantResolver
}

// RegisterTenantAccessValidator 由组织插件在完成迁移后注册，避免核心鉴权反向依赖业务插件。
func RegisterTenantAccessValidator(validator TenantAccessValidator) {
	tenantAccessValidator.Lock()
	defer tenantAccessValidator.Unlock()
	tenantAccessValidator.fn = validator
}

func RegisterTenantResolver(resolver TenantResolver) {
	tenantResolver.Lock()
	defer tenantResolver.Unlock()
	tenantResolver.fn = resolver
}

// ValidateTenantAccess 校验 JWT 中的租户和组织节点仍然有效，防止停用后旧 token 继续访问。
func ValidateTenantAccess(userID, authorityID, tenantID, orgNodeID uint) error {
	tenantAccessValidator.RLock()
	validator := tenantAccessValidator.fn
	tenantAccessValidator.RUnlock()
	if validator == nil {
		return ErrTenantAccessValidatorUnavailable
	}
	return validator(userID, authorityID, tenantID, orgNodeID)
}

func ResolveTenantID(orgNodeID uint) (uint, error) {
	tenantResolver.RLock()
	resolver := tenantResolver.fn
	tenantResolver.RUnlock()
	if resolver == nil {
		return 0, ErrTenantResolverUnavailable
	}
	return resolver(orgNodeID)
}
