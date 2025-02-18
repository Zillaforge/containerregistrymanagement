package proxy

import (
	"ContainerRegistryManagement/cmd/args"
	cnt "ContainerRegistryManagement/constants"
	"path"

	"github.com/spf13/cobra"
)

var (
	proxyConfig = path.Join(cnt.GlobalConfigPath, "proxy.yaml")
)

func NewProxyCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "proxy",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.AddCommand(NewServeCmd())
	cmd.PersistentFlags().StringVar(&args.CfgFileProxy, "proxy-config", proxyConfig, "config file")
	return
}
