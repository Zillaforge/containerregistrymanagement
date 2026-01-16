package registry

import (
	"ContainerRegistryManagement/modules/registry/common"

	"github.com/Zillaforge/containerregistrymanagementclient/pb"
)

type Method struct {
	// Embed UnsafeRegistryCRUDControllerServer to have mustEmbedUnimplementedRegistryCRUDControllerServer()
	pb.UnsafeRegistryCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.RegistryCRUDControllerServer = (*Method)(nil)

func (m Method) registry2pb(r *common.RegistryInfo) (output *pb.RegistryInfo) {
	return &pb.RegistryInfo{
		Name:         r.Name,
		RepoCount:    r.RepoCount,
		StorageLimit: r.StorageLimit,
		StorageUsed:  r.StorageUsed,
		Public:       r.Public,
	}
}
