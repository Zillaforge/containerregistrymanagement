package harbor

import (
	cnt "ContainerRegistryManagement/constants"
	hComm "ContainerRegistryManagement/modules/registry/common"
	"ContainerRegistryManagement/utility"
	"context"
	"net/http"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type hUserGroup struct {
	Id          int    `json:"id"`
	GroupName   string `json:"group_name"`
	LDAPGroupDN string `json:"ldap_group_dn"`
	GroupType   int    `json:"group_type"`
}

func (h *HarborProvider) CreateGroup(ctx context.Context, input *hComm.CreateGroupInput) (output *hComm.CreateGroupOutput, err error) {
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

	hReq := &hUserGroup{
		GroupName:   input.Name,
		GroupType:   1, // 1 for LDAP
		LDAPGroupDN: input.ProjectDN,
	}

	resp, err := h.Req().
		SetHeader(HarborHdrXRequestId, requestID).
		SetBasicAuth(h.UserName, h.Password).
		SetBodyJsonMarshal(hReq).
		Post(h.url("/usergroups"))

	if err = h.errorHandlerIdempotent(ctx, resp, err, []int{http.StatusConflict}); err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		return
	}

	hGetIn := &hComm.SearchGroupInput{
		Name: input.Name,
	}
	hGetOut, err := h.SearchGroup(ctx, hGetIn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("hGetIn", hGetIn),
		).Error(err.Error())
		return
	}
	output = &hComm.CreateGroupOutput{
		GroupInfo: hGetOut.GroupInfo,
	}
	return
}
