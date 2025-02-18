package proxy

import (
	gArgs "ContainerRegistryManagement/cmd/args"
	gComm "ContainerRegistryManagement/cmd/common"
	"ContainerRegistryManagement/configs"
	cnt "ContainerRegistryManagement/constants"
	"ContainerRegistryManagement/server"
	"fmt"

	"github.com/spf13/cobra"
)

func NewServeCmd() (cmd *cobra.Command) {
	description := "Start %s Service"
	cmd = &cobra.Command{
		Use:   "serve",
		Short: fmt.Sprintf(description, cnt.UpperAbbrName),
		Long:  fmt.Sprintf(description, cnt.PascalCaseName),
		Run: func(cmd *cobra.Command, args []string) {
			server.RunProxy()
		},
		PreRun: func(cmd *cobra.Command, args []string) {
			configs.InitProxy()
			gComm.MergeConfig(gArgs.CfgFileProxy)
		},
	}
	return
}
