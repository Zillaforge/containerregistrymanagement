package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestSearchGroup() {
	ctx := context.Background()
	out, err := m.harbor.SearchGroup(ctx, &common.SearchGroupInput{
		Name: "4d40d68c-54cb-482b-8fd3-75a768a4f3dc",
	})

	fmt.Println(out, err)
	// b, _ := json.Marshal(out)
	// fmt.Println(string(b))
}
