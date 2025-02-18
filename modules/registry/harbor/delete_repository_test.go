package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
)

func (m *mockHarbor) TestDeleteRepository() {
	ctx := context.Background()
	out, err := m.harbor.DeleteRepository(ctx, &common.DeleteRepositoryInput{
		RegistryName: "stanlet-test2",
		Name:         "twcc-event-agent",
	})
	m.NotNil(out)
	m.Nil(err)
}
