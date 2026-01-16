package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/imroc/req/v3"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
)

const (
	APIVersion = "v2.0"

	// Header
	HarborHdrXRequestId  = "X-Request-Id"
	HarborHdrXTotalCount = "X-Total-Count"
	// Query
	HarborQryGroupName = "groupname"
	HarborQryPageSize  = "page_size"
)

var (
	logger = &harborReqLogger{}
)

type HarborProvider struct {
	Host       string
	TimeoutSec int
	UserName   string
	Password   string
}

func New() common.Provider {
	h := &HarborProvider{
		Host:       mviper.GetString("image_registry.harbor.host"),
		TimeoutSec: mviper.GetInt("image_registry.harbor.timeout_sec"),
		UserName:   mviper.GetString("image_registry.harbor.username"),
		Password:   mviper.GetString("image_registry.harbor.password"),
	}
	return h
}

func (h *HarborProvider) url(path string, a ...any) string {
	if path == "" {
		return fmt.Sprintf("%s/api/%s", h.Host, APIVersion)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return fmt.Sprintf("%s/api/%s%s", h.Host, APIVersion, fmt.Sprintf(path, a...))
}

func (h *HarborProvider) Req() *req.Request {
	c := req.NewClient().
		SetLogger(logger).
		SetTimeout(time.Duration(h.TimeoutSec) * time.Second)

	if mviper.GetString("ContainerRegistryManagement.logger.system_log.mode") == "debug" {
		c.EnableDebugLog()
	}

	return c.R()
}

func (h *HarborProvider) errorHandler(ctx context.Context, resp *req.Response, e error) (err error) {

	return h.errorHandlerIdempotent(ctx, resp, e, []int{})
}

func (h *HarborProvider) errorHandlerIdempotent(ctx context.Context, resp *req.Response, e error, skipCodes []int) (err error) {
	requestID := utility.MustGetContextRequestID(ctx)

	if e != nil {
		err = tkErr.New(cnt.ModuleInternalServerErrorErr).WithInner(e)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("body", resp.Request.GetBody),
			zap.Any("queryParams", resp.Request.QueryParams),
			zap.String("auth UserName", h.UserName),
		).Error(err.Error())
		return
	}

	for _, c := range skipCodes {
		if c == resp.StatusCode {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.String("method", resp.Request.Method),
				zap.String("path", resp.Request.URL.Path),
				zap.Int("idempotentCode", resp.StatusCode),
				zap.String("Body", resp.String()),
			).Warn("this request is idempotent")
			return
		}
	}
	// HTTP status not into code >= 200 and <= 299
	if !resp.IsSuccess() {
		err = tkErr.New(cnt.ModuleNonSuccessStatusErr, resp.StatusCode).WithInner(fmt.Errorf(resp.String()))
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Int("http status code", resp.StatusCode),
			zap.String("response body", resp.String()),
		).Error("HTTP status not into code >= 200 and <= 299")
		return
	}
	return
}

func (h *HarborProvider) pagination(pg common.Pagination) *hQueryParams {

	if pg.Limit == 0 {
		pg.Limit = 100
	}
	return &hQueryParams{
		PageSize: pg.Limit,
		Page: func() int32 {
			quotient := pg.Offset / pg.Limit
			remainder := pg.Offset % pg.Limit
			if remainder == 0 {
				return quotient + 1
			}
			return quotient
		}(),
	}
}

type harborReqLogger struct{}

func (l *harborReqLogger) Errorf(format string, v ...interface{}) {
	zap.L().Error(fmt.Sprintf(format, v...))
}
func (l *harborReqLogger) Warnf(format string, v ...interface{}) {
	zap.L().Warn(fmt.Sprintf(format, v...))
}
func (l *harborReqLogger) Debugf(format string, v ...interface{}) {
	zap.L().Debug(fmt.Sprintf(format, v...))
}
