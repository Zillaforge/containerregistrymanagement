package jobscheduler

import (
	"ContainerRegistryManagement/authentication"
	"ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/modules/lbmevents"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/littlebell"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

const UNLIMITED = -1

/*
SizeHardLimitedExceed ...

errors:
- 18000000(internal server error)
*/
func SizeHardLimitedExceed() (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	listRegistriesInput := &pb.ListInput{}
	listRegistriesOutput, err := crm.ListRegistries(listRegistriesInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Task, "crm.ListRegistries(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listRegistriesOutput),
		).Warn(err.Error())
		err = tkErr.New(cnt.TaskInternalServerErr, err)
		return
	}

	for _, registry := range listRegistriesOutput.Data {
		if registry.StorageLimit == UNLIMITED || registry.StorageUsed < registry.StorageLimit {
			continue
		}

		getProjectByExtraInput := &common.GetProjectByExtraInput{
			Key:   mviper.GetString("containerregistrymanagement.scopes.project_extra_key"),
			Value: registry.Name,
		}
		getProjectByExtraOutput, err := authentication.Use().GetProjectByExtra(ctx, getProjectByExtraInput)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "authentication.Use().GetProjectByExtra(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getProjectByExtraInput),
			).Warn(err.Error())
			continue
		}

		// 額度已滿 觸發警告 發送給 LBM
		event := &lbmevents.SizeHardLimitedExceedEvent{}
		event.With(lbmevents.SizeHardLimitedExceed{
			AvailabilityDistrict: mviper.GetString("ContainerRegistryManagement.scopes.availability_district"),
			ProjectID:            getProjectByExtraOutput.ID,
			ProjectName:          getProjectByExtraOutput.DisplayName,
			Usage:                registry.StorageUsed,
			Limit:                registry.StorageLimit,
		})
		littlebell.Publish(ctx, &littlebell.LittleBellPublishInput{
			Target: getProjectByExtraOutput.ID,
			Event:  event,
		})
	}
	return
}
