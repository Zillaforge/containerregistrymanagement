package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
)

func (m *mockHarbor) TestDeleteTag() {
	ctx := context.Background()
	out, err := m.harbor.DeleteTag(ctx, &common.DeleteTagInput{
		RegistryName:   "stanley-test",
		RepositoryName: "aifoundryservice",
		Reference:      "sha256:4f670eab612ac637fbcdd4f6741c481760dbdb301451d18a98e45e6158f56cb9",
		Name:           "0.3.2-1",
	})
	m.NotNil(out)
	m.Nil(err)
}
