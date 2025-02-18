package common

type GetRepositoryInput struct {
	RegistryName string
	Name         string
}

type GetRepositoryOutput struct {
	RepositoryInfo
}
