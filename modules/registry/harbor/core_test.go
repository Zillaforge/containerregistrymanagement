package harbor

import (
	"testing"

	"github.com/stretchr/testify/suite"
	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockHarbor struct {
	tests.BaseSuite
	harbor *HarborProvider
}

func TestHarborSuite(t *testing.T) {
	s := &mockHarbor{
		harbor: &HarborProvider{
			Host:       "http://10.78.19.208",
			TimeoutSec: 5,
			UserName:   "admin",
			Password:   "Harbor12345",
		},
	}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockHarbor) SetupTest() {
	mviper.SetDefault("containerregistrymanagement.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
}
