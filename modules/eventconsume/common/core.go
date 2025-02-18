package common

import "context"

type Data struct {
	Action   string            `json:"action"`
	Metadata map[string]string `json:"metadata"`
	Request  interface{}       `json:"request"`
	Response interface{}       `json:"response"`
}

type RouterFunc func(ctx *Context)

type StartConsumerInput struct {
	Routers map[string]RouterFunc
}

type Context struct {
	context.Context
	Data *Data
}

func (c *Context) Action() string {
	if c.Data == nil {
		return ""
	}
	return c.Data.Action
}

func (c *Context) Metadata() map[string]string {
	if c.Data == nil {
		return make(map[string]string)
	}
	return c.Data.Metadata
}
