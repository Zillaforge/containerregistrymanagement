package registry

import (
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/modules/registry/harbor"
	"fmt"

	"go.uber.org/zap"
)

const (
	_harborType = "harbor"
)

var (
	_provider common.Provider
)

func Init(kind string) {
	zap.L().Info(fmt.Sprintf("registry is %s mode", kind))
	switch kind {
	case _harborType:
		_provider = harbor.New()
	default:
		panic(fmt.Errorf("registry does not support %s mode", kind))
	}
}

// Use returns registry instance which is created by registry.New() function
func Use() common.Provider {
	return _provider
}

// Replace replaces global provider by p
func Replace(p common.Provider) {
	_provider = p
}
