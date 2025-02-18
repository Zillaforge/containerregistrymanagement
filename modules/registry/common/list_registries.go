package common

type ListRegistriesInput struct {
	Pagination
}

type ListRegistriesOutput struct {
	Registries []RegistryInfo
	TotalCount int64
}
