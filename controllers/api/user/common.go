package user

import (
	"context"

	"github.com/Zillaforge/containerregistrymanagementclient/pb"
)

type pagination struct {
	Limit  int `json:"limit" form:"limit,default=100" binding:"max=100"`
	Offset int `json:"offset" form:"offset,default=0" binding:"min=0"`
	_      struct{}
}

type Repository struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ArtifactCount int32  `json:"artifactCount"`
	PullCount     int32  `json:"pullCount"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	ProjectId     string `json:"projectId"`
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
	r.CreatedAt = proto.CreationTime
	r.UpdatedAt = proto.UpdateTime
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
	Uri               string `json:"uri"`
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
	t.PullAt = func(p string) string {
		// 表示沒有任何的Pull
		if proto.PullTime == "0001-01-01T00:00:00.000Z" {
			return ""
		}
		return p
	}(proto.PullTime)
	t.PushAt = proto.PushTime
	t.Uri = proto.Uri
}
