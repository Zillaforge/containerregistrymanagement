package server

import (
	"ContainerRegistryManagement/controllers/jobscheduler"
	"errors"
	"fmt"
	"reflect"

	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/scheduler"
)

const (
	skipTask = "-"
)

type Task struct {
	name         string
	cfg          string
	firstRunOnce bool
	jobFun       interface{}
	params       []interface{}
}

func enableJobSchedulerRouter() {
	addTask(&Task{name: "SyncProjects", cfg: "jobscheduler.tasks.sync_projects.cron_expression", firstRunOnce: true, jobFun: jobscheduler.SyncProjects})
	addTask(&Task{name: "SyncImageRegistryGroup", cfg: "jobscheduler.tasks.sync_image_registry_group.cron_expression", firstRunOnce: true, jobFun: jobscheduler.SyncImageRegistryUserGroup})
	addTask(&Task{name: "SizeHardLimitedExceed", cfg: "jobscheduler.tasks.size_hard_limited_exceed.cron_expression", firstRunOnce: true, jobFun: jobscheduler.SizeHardLimitedExceed})
	addTask(&Task{name: "SizeMetering", cfg: "jobscheduler.tasks.size_metering.cron_expression", firstRunOnce: true, jobFun: jobscheduler.SizeMetering})
}

func addTask(in *Task) {
	if cron := mviper.GetString(in.cfg); cron != skipTask {
		task := scheduler.CreateSchedulerV2(cron)
		if err := task.Time().Do(in.jobFun, in.params...); err != nil {
			panic(fmt.Sprintf(
				"start %s(cronExp: %s) failed: %s", in.name, cron, err.Error()))
		}
		if in.firstRunOnce {
			callJobFuncWithParams(in.jobFun, in.params)
		}
		task.Start()
	}
}

func callJobFuncWithParams(jobFunc interface{}, params []interface{}) ([]reflect.Value, error) {
	f := reflect.ValueOf(jobFunc)
	if len(params) != f.Type().NumIn() {
		fmt.Println("error callJobFuncWithParams")
		return nil, errors.New("the number of params is not adapted")
	}
	in := make([]reflect.Value, len(params))
	for k, param := range params {
		in[k] = reflect.ValueOf(param)
	}
	return f.Call(in), nil
}
