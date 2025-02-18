package common

import (
	"time"
)

type Pagination struct {
	Where  []string
	Limit  int32
	Offset int32
}
type RepositoryInfo struct {
	HarborRepositoryId int32
	Name               string
	Description        string
	ArtifactCount      int32
	PullCount          int32
	HarborProjectId    int32
	UpdateTime         time.Time
	CreationTime       time.Time
}

type RegistryInfo struct {
	Quota
	Name            string
	HarborProjectId int32
	RepoCount       int64
	UpdatedAt       time.Time
	CreatedAt       time.Time
	Public          bool
}

type Quota struct {
	StorageLimit int64
	StorageUsed  int64
}

type GroupInfo struct {
	HarborGroupId int
	Name          string
}

type ArtifactInfo struct {
	Digest            string
	ExtraAttrs        []byte
	ManifestMediaType string
	MediaType         string
	Size              int64
	Type              string
	Tags              []TagInfo
}

type TagInfo struct {
	Name     string
	PullTime time.Time
	PushTime time.Time
}
type ArtifactTagInfo struct {
	Digest            string
	ExtraAttrs        []byte
	ManifestMediaType string
	MediaType         string
	Size              int64
	Type              string
	Name              string
	PullTime          time.Time
	PushTime          time.Time
	Uri               string
}
