package common

type ListArtifactsInput struct {
	RegistryName   string
	RepositoryName string

	Pagination
	Q string
}

type ListArtifactsOutput struct {
	Artifacts  []ArtifactInfo
	TotalCount int64
}
