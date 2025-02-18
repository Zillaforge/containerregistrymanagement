package harbor

import (
	"fmt"
	"reflect"
	"time"
)

type hProject struct {
	Name            string           `json:"name"`
	HarborProjectId int32            `json:"project_id"`
	RepoCount       int64            `json:"repo_count"`
	UpdateTime      time.Time        `json:"update_time"`
	CreationTime    time.Time        `json:"creation_time"`
	Metadata        hProjectMetadata `json:"metadata"`
}

type hRepository struct {
	ID            int32     `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	ProjectId     int32     `json:"project_id"`
	ArtifactCount int32     `json:"artifact_count"`
	PullCount     int32     `json:"pull_count"`
	UpdateTime    time.Time `json:"update_time"`
	CreationTime  time.Time `json:"creation_time"`
}

type hQueryParams struct {
	Q        string `json:"q"`
	Sort     string `json:"sort"`
	Page     int32  `json:"page"`
	PageSize int32  `json:"page_size"`
}

func (q *hQueryParams) ToMap() map[string]string {
	params := make(map[string]string)

	val := reflect.ValueOf(q).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		tag := typ.Field(i).Tag.Get("json")

		if field.Kind() == reflect.String && field.String() != "" {
			params[tag] = field.String()
		} else if field.Kind() == reflect.Int64 || field.Kind() == reflect.Int32 {
			intValue := field.Int()
			if intValue != 0 {
				params[tag] = fmt.Sprintf("%d", intValue)
			}
		}
	}

	return params
}

type hResourceList struct {
	Storage int64 `json:"storage"`
}

type hArtifact struct {
	Digest            string                 `json:"digest"`
	ExtraAttrs        map[string]interface{} `json:"extra_attrs"`
	ManifestMediaType string                 `json:"manifest_media_type"`
	MediaType         string                 `json:"media_type"`
	Size              int64                  `json:"size"`
	Type              string                 `json:"type"`
	Tags              []hTag                 `json:"tags"`
}

type hTag struct {
	Name     string    `json:"name"`
	PullTime time.Time `json:"pull_time"`
	PushTime time.Time `json:"push_time"`
}

type hQuota struct {
	HarborQuotaID int32         `json:"id"`
	Hard          hResourceList `json:"hard"`
	Used          hResourceList `json:"used"`
	Ref           hRef          `json:"ref"`
}

type hRef struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}
