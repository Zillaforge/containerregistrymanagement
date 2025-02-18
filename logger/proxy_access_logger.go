package logger

import (
	cnt "ContainerRegistryManagement/constants"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _accessProxyLogger *lumberjack.Logger

func NewProxyAccessParams() *AccessFormatterParams {
	p := new(AccessFormatterParams)
	p.CloudInfraLogType = "json"
	p.Source.IP = mviper.GetString("proxy.logger.access_log.default_source_ip")
	p.Action.Time = time.Now().Format(RFC3339Milli)
	p.Service.ID = cnt.GetAccessLoggerServiceIDStr()
	p.Service.Name = cnt.Kind
	p.Meta.Location = mviper.GetString("location_id")
	p.Meta.HostName = mviper.GetString("host_id")
	return p
}

func InitProxyAccessLogger(fileName string) {
	_accessProxyLogger = &lumberjack.Logger{
		Filename:   filepath.Join(mviper.GetString("proxy.logger.access_log.path"), fileName),
		MaxSize:    mviper.GetInt("proxy.logger.access_log.max_size"),    // MB
		MaxBackups: mviper.GetInt("proxy.logger.access_log.max_backups"), // how many backup for log file.
		MaxAge:     mviper.GetInt("proxy.logger.access_log.max_age"),
		Compress:   mviper.GetBool("proxy.logger.access_log.compress"),
	}
}

func proxyWriter(p *AccessFormatterParams) {
	accessMarshal, _ := json.Marshal(p)
	go _accessProxyLogger.Write([]byte(fmt.Sprintf("%s\n", accessMarshal)))
}
