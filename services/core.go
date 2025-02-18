package services

import (
	"fmt"
	"strings"

	cnt "ContainerRegistryManagement/constants"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type Service struct {
	Kind string
	Conn interface{}
}

const (
	_iamKind           string = "iam"
	_redisSentinelKind string = "redis_sentinel"
)

var ServiceMap = make(map[string]*Service)

func InitServices() (err error) {
	zap.L().Info("initial upstream services")
	for _, service := range cast.ToSlice(mviper.Get("services")) {
		if service == nil {
			continue
		}
		cfg := viper.New()
		cfg.MergeConfigMap(cast.ToStringMap(service))
		switch {
		case !cfg.IsSet("name") || !cfg.IsSet("kind"):
			return tkErr.New(cnt.ServiceNameIsRequiredErr)
		case cfg.GetString("name") == "":
			return fmt.Errorf(cnt.ServiceNameIsRepeatedErrMsg)
		}

		switch cfg.GetString("kind") {
		case _iamKind:
			InitIAM(cfg)
		case _redisSentinelKind:
			UnmarshalRedisSentinel(cfg)
		}
	}
	var svcs = ""
	for k, v := range ServiceMap {
		svcs += fmt.Sprintf("%s[%s],", v.Kind, k)
	}

	zap.L().Info(fmt.Sprintf("available services: %s", strings.TrimSuffix(svcs, ",")))
	return nil
}
