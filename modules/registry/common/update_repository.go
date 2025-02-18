package common

type UpdateRepositoryInput struct {
	RegistryName string
	Name         string
	UpdateData   UpdateRepositoryInfo
}

type UpdateRepositoryInfo struct {
	Description string `json:"description,omitempty"`
}

type UpdateRepositoryOutput struct {
}
