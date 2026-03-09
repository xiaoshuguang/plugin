package plugin

import "github.com/gin-gonic/gin"

type Plugin interface {
	// Name 插件名称（唯一标识）
	Name() string
	// Priority 插件优先级（数值越小，执行越靠前）
	Priority() int
	SetPriority(priority int)
	// Init 插件初始化（接收JSON配置字符串）
	Init(configJSON string) error
	// Handle 处理请求（核心方法，接收gin.Context）
	Handle(c *gin.Context)
}
