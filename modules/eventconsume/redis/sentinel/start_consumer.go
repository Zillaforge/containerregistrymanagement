package sentinel

import (
	cnt "ContainerRegistryManagement/constants"
	eventConsumeCom "ContainerRegistryManagement/modules/eventconsume/common"
	"context"
	"encoding/json"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
	kitUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h *Handler) StartConsumer(ctx context.Context, input *eventConsumeCom.StartConsumerInput) {
	zap.L().With(
		zap.String("StartConsumer", kitUtils.NameOfFunction().Name()),
	).Debug(cnt.Controller)

	ctx, f := tracer.StartWithContext(ctx, kitUtils.NameOfFunction().String())
	defer f(nil)

	for _, channel := range h.channels {
		ch := h.conn.Subscribe(ctx, channel).Channel()
		router := input.Routers[channel]
		go func(c <-chan *redis.Message) {
			for {

				h.toDownStream(router, (<-c).Payload)
			}
		}(ch)
	}
}

func (h *Handler) toDownStream(router eventConsumeCom.RouterFunc, body string) {
	ctx := &eventConsumeCom.Context{Context: tracer.StartEntryContext(tracer.EmptyRequestID)}

	input := &eventConsumeCom.Data{}
	if err := json.Unmarshal([]byte(body), input); err != nil {
		zap.L().With(
			zap.String(cnt.Server, "json.Unmarshal(...)"),
			zap.Any("payloadData", input),
		).Error(err.Error())
		return
	}
	ctx.Data = input
	router(ctx)
}
