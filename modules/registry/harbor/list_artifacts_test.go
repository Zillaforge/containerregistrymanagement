package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"encoding/json"
	"fmt"
)

func (m *mockHarbor) TestListArtifacts() {
	ctx := context.Background()
	out, err := m.harbor.ListArtifacts(ctx, &common.ListArtifactsInput{
		RegistryName:   "stanley-test",
		RepositoryName: "twcc-event-agent2",
		Pagination: common.Pagination{
			Limit:  -1,
			Offset: 2,
		},
	})

	fmt.Println(out, err)
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
