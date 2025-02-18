package common

type DeleteArtifactInput struct {
	RegistryName   string
	RepositoryName string
	Reference      string
}

type DeleteArtifactOutput struct {
}
