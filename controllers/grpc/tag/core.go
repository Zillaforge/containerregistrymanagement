package tag

import (
	"ContainerRegistryManagement/modules/registry/common"
	"time"

	"github.com/Zillaforge/containerregistrymanagementclient/pb"
)

type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeTagCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.TagCRUDControllerServer = (*Method)(nil)

func (m Method) module2pb(input *common.ArtifactTagInfo) (output *pb.TagInfo) {
	return &pb.TagInfo{
		Digest:            input.Digest,
		ExtraAttrs:        input.ExtraAttrs,
		ManifestMediaType: input.ManifestMediaType,
		MediaType:         input.MediaType,
		Size:              input.Size,
		Type:              input.Type,
		Name:              input.Name,
		PullTime:          input.PullTime.UTC().Format(time.RFC3339),
		PushTime:          input.PushTime.UTC().Format(time.RFC3339),
		Uri:               input.Uri,
	}
}
