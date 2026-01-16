package repository

import (
	"ContainerRegistryManagement/modules/registry/common"
	"time"

	"github.com/Zillaforge/containerregistrymanagementclient/pb"
)

type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeRepositoryCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.RepositoryCRUDControllerServer = (*Method)(nil)

func (m Method) module2pb(input *common.RepositoryInfo) (output *pb.RepositoryInfo) {
	return &pb.RepositoryInfo{
		Name:          input.Name,
		Description:   input.Description,
		ArtifactCount: input.ArtifactCount,
		PullCount:     input.PullCount,
		CreationTime:  input.CreationTime.UTC().Format(time.RFC3339),
		UpdateTime:    input.UpdateTime.UTC().Format(time.RFC3339),
	}
}
