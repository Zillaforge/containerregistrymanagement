package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type hProjects struct {
	Projects   []hProject
	TotalCount int64
}

func (h *HarborProvider) ListRegistries(ctx context.Context, input *hComm.ListRegistriesInput) (output *hComm.ListRegistriesOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})

	whereConditions := input.Where

	queryParams := h.pagination(hComm.Pagination{
		Limit: -1,
	}).ToMap()

	for _, condition := range whereConditions {
		parts := strings.SplitN(condition, "=", 2)
		if len(parts) == 2 {
			queryParams[parts[0]] = parts[1]
		}
	}

	projects := &hProjects{}
	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetQueryParams(queryParams).
		SetSuccessResult(&projects.Projects).
		SetBasicAuth(h.UserName, h.Password).
		Get(h.url("/projects"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	if val := resp.Header.Get(HarborHdrXTotalCount); val != "" {
		projects.TotalCount, _ = strconv.ParseInt(val, 10, 64)
	}
	// 可發生錯誤
	quotas, _ := h.listRegistryQuotas(ctx)

	output = &hComm.ListRegistriesOutput{
		Registries: make([]hComm.RegistryInfo, 0),
	}

	for i := int(input.Offset); i < len(projects.Projects); i++ {
		if len(output.Registries) == int(input.Limit) {
			break
		}
		output.Registries = append(output.Registries, hComm.RegistryInfo{
			Name:            projects.Projects[i].Name,
			HarborProjectId: projects.Projects[i].HarborProjectId,
			RepoCount:       projects.Projects[i].RepoCount,
			Quota:           quotas.Get(projects.Projects[i].Name),
			UpdatedAt:       projects.Projects[i].UpdateTime,
			CreatedAt:       projects.Projects[i].CreationTime,
		})
	}
	output.TotalCount = projects.TotalCount
	return
}

type ListRegistryQuotasOutput struct {
	QuotasMap map[string]hComm.Quota
}

func (q *ListRegistryQuotasOutput) Get(key string) hComm.Quota {
	if v, ok := q.QuotasMap[key]; ok {
		return v
	}
	return hComm.Quota{}
}

func (h *HarborProvider) listRegistryQuotas(ctx context.Context) (output *ListRegistryQuotasOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"error": &err,
	})

	quotas := []hQuota{}

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetQueryParams(h.pagination(hComm.Pagination{
			Limit: -1,
		}).ToMap()).
		SetSuccessResult(&quotas).
		SetBasicAuth(h.UserName, h.Password).
		Get(h.url("/quotas"))

	if err = h.errorHandler(ctx, resp, err); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}
	output = &ListRegistryQuotasOutput{
		make(map[string]hComm.Quota, 0),
	}
	for _, q := range quotas {
		output.QuotasMap[q.Ref.Name] = hComm.Quota{
			StorageLimit: q.Hard.Storage,
			StorageUsed:  q.Used.Storage,
		}
	}
	return
}
