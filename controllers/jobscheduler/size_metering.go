package jobscheduler

import (
	"ContainerRegistryManagement/authentication"
	"ContainerRegistryManagement/authentication/common"
	cnt "ContainerRegistryManagement/constants"
	"fmt"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/crm"
	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
	"pegasus-cloud.com/aes/meteringtoolkits/metering"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func SizeMetering() (err error) {
	current := time.Now()
	zap.L().Info(fmt.Sprintf("metering all of registries at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	input := &pb.ListInput{
		Limit: -1,
	}
	listRegistriesOutput, err := crm.ListRegistries(input, ctx)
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
		if registry.StorageUsed == 0 {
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

		// 發送用量資料到 Metering Service
		publishInput := &metering.PublishInput{
			Exchange:   mviper.GetString("jobscheduler.tasks.size_metering.metering_service.exchange"),
			RoutingKey: mviper.GetString("jobscheduler.tasks.size_metering.metering_service.routing_key"),
			Body: metering.PublishBody{
				AvailabilityDistrict: mviper.GetString("ContainerRegistryManagement.scopes.availability_district"),
				Service:              cnt.Name,
				ProjectID:            getProjectByExtraOutput.ID,
				UserID:               "99999999-9999-9999-9999-999999999999",
				ResourceType:         "crm-image-size",
				ResourceID:           getProjectByExtraOutput.ID,
				ResourceName:         getProjectByExtraOutput.DisplayName,
				RecordTime:           current,
				StartTime:            current,
				EndTime:              current,
				Value:                uint64(registry.StorageUsed),
				Unit:                 metering.ByteUnit,
			},
		}

		if publishErr := metering.Publish(ctx, publishInput); publishErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "metering.Publish(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", publishInput),
			).Error(publishErr.Error())
			continue
		}
	}

	return nil
}
