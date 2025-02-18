package common

type ListRepositoriesInput struct {
	RegistryName string

	Pagination
}

type ListRepositoriesOutput struct {
	Repositories []RepositoryInfo
	TotalCount   int64
}
