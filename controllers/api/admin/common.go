package admin

import (
	"context"

	"pegasus-cloud.com/aes/containerregistrymanagementclient/pb"
)

type pagination struct {
	Limit  int `json:"limit" form:"limit,default=100" binding:"max=100"`
	Offset int `json:"offset" form:"offset,default=0" binding:"min=0"`
	_      struct{}
}

type Registry struct {
	Name         string `json:"name"`
	RepoCount    int64  `json:"repoCount"`
	StorageLimit int64  `json:"storageLimit"`
	StorageUsed  int64  `json:"storageUsed"`
	_            struct{}
}

func (r *Registry) ExtractByProto(ctx context.Context, proto *pb.RegistryInfo) {
	if proto == nil {
		return
	}
	r.Name = proto.Name
	r.RepoCount = proto.RepoCount
	r.StorageLimit = proto.StorageLimit
	r.StorageUsed = proto.StorageUsed
}

type Repository struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ArtifactCount int32  `json:"artifactCount"`
	PullCount     int32  `json:"pullCount"`
	CreationTime  string `json:"createdAt"`
	UpdateTime    string `json:"updatedAt"`
	_             struct{}
}

func (r *Repository) ExtractByProto(ctx context.Context, proto *pb.RepositoryInfo) {
	if proto == nil {
		return
	}
	r.Name = proto.Name
	r.Description = proto.Description
	r.ArtifactCount = proto.ArtifactCount
	r.PullCount = proto.PullCount
	r.CreationTime = proto.CreationTime
	r.UpdateTime = proto.UpdateTime
}

type Tag struct {
	Digest            string `json:"digest"`
	ExtraAttrs        []byte `json:"extraAttrs"`
	ManifestMediaType string `json:"manifestMediaType"`
	MediaType         string `json:"mediaType"`
	Size              int64  `json:"size"`
	Type              string `json:"type"`
	Name              string `json:"name"`
	PullAt            string `json:"pullAt"`
	PushAt            string `json:"pushAt"`
	_                 struct{}
}

func (t *Tag) ExtractByProto(ctx context.Context, proto *pb.TagInfo) {
	if proto == nil {
		return
	}
	t.Digest = proto.Digest
	t.ExtraAttrs = proto.ExtraAttrs
	t.ManifestMediaType = proto.ManifestMediaType
	t.MediaType = proto.MediaType
	t.Size = proto.Size
	t.Type = proto.Type
	t.Name = proto.Name
	t.PullAt = proto.PullTime
	t.PushAt = proto.PushTime
}
