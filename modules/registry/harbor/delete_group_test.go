package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestDeleteGroup() {
	ctx := context.Background()
	out, err := m.harbor.DeleteGroup(ctx, &common.DeleteGroupInput{
		Name: "4d40d68c-54cb-482b-8fd3-75a768a4f3dc",
	})
	fmt.Println(out)
	m.NotNil(out)
	m.Nil(err)
}
