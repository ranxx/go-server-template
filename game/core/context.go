package core

import (
	"context"
)

// Context 游戏上下文
type Context struct {
	context.Context
	*Core
}

// NewContext 创建新的游戏上下文
func NewContext(ctx context.Context, core *Core) *Context {
	return &Context{
		Context: ctx,
		Core:    core,
	}
}
