package common

type CreateRegistryInput struct {
	Name         string
	IsPublic     *bool
	StorageLimit int64
}

type CreateRegistryOutput struct {
	RegistryInfo
}
