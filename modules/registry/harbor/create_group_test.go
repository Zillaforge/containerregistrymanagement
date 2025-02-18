package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
	"fmt"
)

func (m *mockHarbor) TestCreateGroup() {
	ctx := context.Background()
	out, err := m.harbor.CreateGroup(ctx, &common.CreateGroupInput{
		Name:      "4d40d68c-54cb-482b-8fd3-75a768a4f3dc",
		ProjectDN: "cn=4d40d68c-54cb-482b-8fd3-75a768a4f3dc,ou=projects,dc=cloud-infra,dc=asus,dc=com,dc=tw",
	})
	fmt.Println(out)
	m.NotNil(out)
	m.Nil(err)
}
