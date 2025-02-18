package common

type UpdateRegistryInput struct {
	Name       string
	IsPublic   *bool
	UpdateData UpdateQuotaInfo
}

type UpdateQuotaInfo struct {
	// Description string `json:"description,omitempty"`
	StorageLimit int64 `json:"storage_limit,omitempty"`
}

type UpdateRegistryOutput struct {
}
