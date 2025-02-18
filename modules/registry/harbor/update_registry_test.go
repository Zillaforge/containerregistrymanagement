package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestUpdateQuota() {
	ctx := context.Background()
	out, err := m.harbor.UpdateRegistry(ctx, &common.UpdateRegistryInput{
		Name: "a9ce3ce6-ef8c-4672-a2e6-44501fd9ccb8",
		UpdateData: common.UpdateQuotaInfo{
			StorageLimit: 10 * 1024 * 1024 * 1024,
			// Public: false,
		},
	})

	fmt.Println(out, err)
	// b, _ := json.Marshal(out)
	// fmt.Println(string(b))
}
