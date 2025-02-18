package common

type DeleteTagInput struct {
	RegistryName   string
	RepositoryName string
	Reference      string
	Name           string
}

type DeleteTagOutput struct {
}
