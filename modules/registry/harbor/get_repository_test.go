package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"encoding/json"
	"fmt"
)

func (m *mockHarbor) TestGetRepository() {
	ctx := context.Background()
	out, err := m.harbor.GetRepository(ctx, &common.GetRepositoryInput{
		RegistryName: "stanlet-test2",
		Name:         "twcc-event-agent",
	})

	// m.Equal("stanley-test", out.Name)
	// m.Equal(0, out.RepoCount)
	b, _ := json.Marshal(out)
	fmt.Println(out, err)
	fmt.Println(string(b))

}
