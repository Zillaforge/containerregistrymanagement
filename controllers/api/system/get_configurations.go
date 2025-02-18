package system

import (
	"ContainerRegistryManagement/utility"
	"fmt"
	"net/http"
	"reflect"
	"sort"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
	"pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type Configurations struct {
	Configurations []Configuration `json:"configurations"`
	UnknownKeys    []string        `json:"unknownKeys"`
}

type Configuration struct {
	Key          string      `json:"key"`
	Value        interface{} `json:"value"`
	DefaultValue interface{} `json:"defaultValue"`
	TypeOf       string      `json:"typeOf"`
}

func GetSystemConfigurations(c *gin.Context) {
	output := &Configurations{Configurations: make([]Configuration, 0), UnknownKeys: make([]string, 0)}
	k := mviper.AllKeys()
	sort.Strings(k)
	for _, key := range k {
		cfg := configs.Get(key)
		if cfg == nil {
			output.UnknownKeys = append(output.UnknownKeys, key)
			continue
		}
		switch t := mviper.Get(cfg.Key).(type) {
		case []interface{}:
			if len(t) > 0 {
				switch t[0].(type) {
				case int:
					output.Configurations = append(output.Configurations, Configuration{
						Key:          cfg.Key,
						Value:        fmt.Sprintf("%+v", t),
						TypeOf:       "[]int",
						DefaultValue: fmt.Sprintf("%+v", cfg.DefaultValue),
					})
				case string:
					output.Configurations = append(output.Configurations, Configuration{
						Key:          cfg.Key,
						Value:        fmt.Sprintf("%+v", t),
						TypeOf:       "[]string",
						DefaultValue: fmt.Sprintf("%+v", cfg.DefaultValue),
					})
				case map[interface{}]interface{}, map[string]interface{}:
					for idx, itm := range t {
						y, _ := yaml.Marshal(itm)
						output.Configurations = append(output.Configurations, Configuration{
							Key:          fmt.Sprintf("%s.%d", cfg.Key, idx),
							Value:        string(y),
							TypeOf:       "yaml",
							DefaultValue: "none",
						})
					}

				default:
					output.Configurations = append(output.Configurations, Configuration{
						Key:          cfg.Key,
						Value:        t,
						TypeOf:       "unknown",
						DefaultValue: cfg.DefaultValue,
					})
				}
			} else {
				output.Configurations = append(output.Configurations, Configuration{
					Key:          cfg.Key,
					Value:        fmt.Sprintf("%+v", t),
					TypeOf:       "[]interface{}",
					DefaultValue: cfg.DefaultValue,
				})
			}
		default:
			output.Configurations = append(output.Configurations, Configuration{
				Key:          cfg.Key,
				Value:        t,
				TypeOf:       reflect.TypeOf(mviper.Get(cfg.Key)).Name(),
				DefaultValue: cfg.DefaultValue,
			})
		}

	}
	utility.ResponseWithType(c, http.StatusOK, output)
}
