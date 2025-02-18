package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
)

func (m *mockHarbor) TestDeleteRegistry() {
	ctx := context.Background()
	out, err := m.harbor.DeleteRegistry(ctx, &common.DeleteRegistryInput{
		Name: "test1by12",
	})
	m.NotNil(out)
	m.Nil(err)
}
