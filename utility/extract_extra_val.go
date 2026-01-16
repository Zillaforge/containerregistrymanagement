package utility

import (
	"encoding/json"
	"fmt"
	"strings"

	cnt "ContainerRegistryManagement/constants"

	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/flatten"
	"github.com/Zillaforge/toolkits/mviper"
)

func ExtractProjectExtraKey(extra []byte) (string, error) {
	var extraData map[string]interface{}

	projectExtraKey := mviper.GetString("containerregistrymanagement.scopes.project_extra_key")

	if extra == nil {
		if projectExtraKey == "" {
			return "", nil
		}
		return "", tkErr.New(cnt.ControllerProjectExtraKeyNotFoundErr)
	}

	if projectExtraKey == "" {
		return "", nil
	}

	if err := json.Unmarshal(extra, &extraData); err != nil {
		return "", fmt.Errorf("error parsing Extra: %v", err)
	}

	flattenExtra, err := flatten.Flatten(extraData, "", flatten.DotStyle)
	if err != nil {
		return "", fmt.Errorf("error flattening project Extra: %v", err)
	}

	if pName, ok := flattenExtra[projectExtraKey]; ok {
		return strings.ToLower(pName.(string)), nil
	}

	return "", tkErr.New(cnt.ControllerProjectExtraKeyNotFoundErr)
}
