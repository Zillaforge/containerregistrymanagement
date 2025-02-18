package eventrouter

import (
	cnt "ContainerRegistryManagement/constants"
	ctl "ContainerRegistryManagement/controllers/iamconsumer"
	eventConsumeCom "ContainerRegistryManagement/modules/eventconsume/common"
	"fmt"

	"pegasus-cloud.com/aes/toolkits/tracer"
)

var _allowedEvents map[string]bool

func init() {
	_allowedEvents = make(map[string]bool)
	_allowedEvents[ctl.EventCreateProject] = true
	_allowedEvents[ctl.EventCreateProjectWithResp] = true
	_allowedEvents[ctl.EventDeleteProject] = true
	_allowedEvents[ctl.EventSyncProjects] = true
}

func IAMConsumerRouter(c *eventConsumeCom.Context) {
	if _allowedEvents[c.Action()] {
		ctx, f := tracer.StartWithContext(
			tracer.StartEntryContext(c.Metadata()[tracer.RequestID]),
			fmt.Sprintf("%s consume %s event", cnt.Kind, c.Action()))
		defer f(tracer.Attributes{
			tracer.RequestID: c.Metadata()[tracer.RequestID],
		})

		switch c.Action() {
		case ctl.EventCreateProject, ctl.EventCreateProjectWithResp:
			ctl.CreateProject(ctx, ctl.UnmarshalCreateProject(c.Data), c.Data)
		case ctl.EventDeleteProject:
			ctl.DeleteProject(ctx, ctl.UnmarshalDeleteProject(c.Data), c.Data)
		case ctl.EventSyncProjects:
			ctl.SyncProjects(ctx, ctl.UnmarshalSyncProjects(c.Data), c.Data)
		}
	}
}
