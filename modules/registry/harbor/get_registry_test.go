package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"encoding/json"
	"fmt"
)

func (m *mockHarbor) TestGetRegistry() {
	ctx := context.Background()
	out, err := m.harbor.GetRegistry(ctx, &common.GetRegistryInput{
		Name: "stanley-test",
	})

	// m.Equal(0, out.RepoCount)
	b, _ := json.Marshal(out)
	fmt.Println(out, err)
	fmt.Println(string(b))

}
