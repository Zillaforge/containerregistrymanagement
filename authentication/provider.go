package authentication

import (
	"ContainerRegistryManagement/authentication/common"
	"ContainerRegistryManagement/authentication/iam"
	"ContainerRegistryManagement/services"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

const (
	// IAMType is a authentication type, it must have a IAM server to verify users
	_iamType = "iam"
)

var _provider common.Provider

func Init(kind string) {
	if kind != "" {
		zap.L().Info(fmt.Sprintf("Authentication is %s mode provider", kind))
	}

	switch kind {
	case "":
		service := mviper.GetString("authentication.service")
		zap.L().Info(fmt.Sprintf("Authentication is %s mode service", service))
		switch services.ServiceMap[service].Kind {
		case _iamType:
			_provider = iam.New(&iam.Input{},
				iam.WithServiceName(mviper.GetString("authentication.service")),
			)
		default:
			panic(fmt.Errorf("Authentication does not support %s mode from service", service))
		}
	default:
		panic(fmt.Errorf("Authentication does not support %s mode", kind))
	}
}

func Use() common.Provider {
	return _provider
}

func Replace(p common.Provider) {
	_provider = p
}
