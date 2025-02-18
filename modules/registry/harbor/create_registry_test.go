package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestCreateRegistry() {
	ctx := context.Background()
	setFalse := false
	out, err := m.harbor.CreateRegistry(ctx, &common.CreateRegistryInput{Name: "123123adfasdf", IsPublic: &setFalse, StorageLimit: 10240000})
	fmt.Println(out)
	m.NotNil(out)
	m.Nil(err)
}
