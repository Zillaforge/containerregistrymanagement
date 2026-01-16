package server

import (
	ctlRegistry "ContainerRegistryManagement/controllers/grpc/registry"
	ctlRepository "ContainerRegistryManagement/controllers/grpc/repository"
	ctlTag "ContainerRegistryManagement/controllers/grpc/tag"

	"google.golang.org/grpc"
	"github.com/Zillaforge/containerregistrymanagementclient/pb"
)

func grpcRouters(srv *grpc.Server) {
	pb.RegisterRepositoryCRUDControllerServer(srv, new(ctlRepository.Method))
	pb.RegisterRegistryCRUDControllerServer(srv, new(ctlRegistry.Method))
	pb.RegisterTagCRUDControllerServer(srv, new(ctlTag.Method))
}
