package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"encoding/json"
	"fmt"
)

func (m *mockHarbor) TestListRegistries() {
	ctx := context.Background()
	out, err := m.harbor.ListRegistries(ctx, &common.ListRegistriesInput{
		Pagination: common.Pagination{
			Limit:  -1,
			Offset: 2,
		},
	})

	fmt.Println(out, err)
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
