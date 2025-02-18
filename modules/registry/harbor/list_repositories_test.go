package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"encoding/json"
	"fmt"
)

func (m *mockHarbor) TestListRepositories() {
	ctx := context.Background()
	out, err := m.harbor.ListRepositories(ctx, &common.ListRepositoriesInput{
		RegistryName: "stanlet-test2",
	})

	fmt.Println(out, err)
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
