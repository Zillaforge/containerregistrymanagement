package harbor

import (
	"ContainerRegistryManagement/modules/registry/common"
	"context"
)

func (m *mockHarbor) TestDeleteArtifact() {
	ctx := context.Background()
	out, err := m.harbor.DeleteArtifact(ctx, &common.DeleteArtifactInput{
		RegistryName:   "stanley-test",
		RepositoryName: "aifoundryservice",
		Reference:      "0.3.2",
	})
	m.NotNil(out)
	m.Nil(err)
}
