package jobscheduler

import (
	"ContainerRegistryManagement/cmd/args"
	cnt "ContainerRegistryManagement/constants"
	"path"

	"github.com/spf13/cobra"
)

var (
	jobSchedulerConfig = path.Join(cnt.GlobalConfigPath, "job-scheduler.yaml")
)

func NewJobSchedulerCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "job-scheduler",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.AddCommand(NewServeCmd())
	cmd.PersistentFlags().StringVar(&args.CfgFileJobScheduler, "job-scheduler-config", jobSchedulerConfig, "config file")
	return
}
