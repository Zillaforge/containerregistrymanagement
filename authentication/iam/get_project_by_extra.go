package iam

import (
	authComm "ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"context"
	"strings"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/anypb"
	"github.com/Zillaforge/pegasusiamclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
)

/*
GetProjectByExtra 回傳同時滿足 Key 與 Value 的專案，
透過 ListProjectsByExtraValue gRPC function 以 Key,Value 作為篩選條件，
取得所有滿足條件的使用者，若超過一個匹配則選第一個回傳 ID, DisplayName 與 Namespace

errors:
- 17000000(internal server error)
*/
func (p *Provider) GetProjectByExtra(ctx context.Context, input *authComm.GetProjectByExtraInput) (output *authComm.GetProjectByExtraOutput, err error) {
	// 將 input.Value 由 string 轉成 *anypb.Any 類別
	upperRegistryName := strings.ToUpper(input.Value)
	anyData, newErr := anypb.New(&pb.GString{Val: &upperRegistryName})
	if newErr != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "anypb.New(...)"),
			zap.String("value", input.Value),
		).Error(newErr.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}

	// 呼叫 ListProjectsByExtraValue gRPC function 根據條件取得所有的使用者
	listProjectsByExtraValueInput := &pb.UpdateProjectExtraInput{
		Key: input.Key,
		Val: anyData,
	}
	listProjectsByExtraValueOutput, listProjectsByExtraValueErr := p.poolHandler.ListProjectsByExtraValue(listProjectsByExtraValueInput, ctx)
	if listProjectsByExtraValueErr != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "p.poolHandler.ListProjectsByExtraValue(...)"),
			zap.Any("input", listProjectsByExtraValueInput),
		).Error(listProjectsByExtraValueErr.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}

	// 若沒有任何使用者滿足條件，則回傳錯誤訊息
	if len(listProjectsByExtraValueOutput.Data) == 0 {
		return nil, tkErr.New(cnt.AuthProjectNotFoundErr)
	}

	// 不論多少位使用者滿足條件，以第一位為準
	project := listProjectsByExtraValueOutput.Data[0]

	return &authComm.GetProjectByExtraOutput{
		ID:          project.ID,
		DisplayName: project.DisplayName,
		Namespace:   project.Namespace,
	}, nil
}
