package configs

import (
	cnt "ContainerRegistryManagement/constants"
	"os"
)

func getLocation() string {
	if uuidBytes, err := os.ReadFile(cnt.ProductUUIDFilePath); err == nil {
		return string(uuidBytes)
	}
	return "Unknown"
}
