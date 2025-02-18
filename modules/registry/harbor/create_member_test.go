package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestCreateMember() {
	ctx := context.Background()
	out, err := m.harbor.CreateMember(ctx, &common.CreateMemberInput{
		GroupName:    "4d40d68c-54cb-482b-8fd3-75a768a4f3dc",
		RegistryName: "test1by13",
	})
	fmt.Println(out, err)
	m.NotNil(out)
	m.Nil(err)
}
