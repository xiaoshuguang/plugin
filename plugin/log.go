package plugin

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// ---------------- 插件1：日志插件（LogPlugin） ----------------
// LogPluginConfig 日志插件配置结构体
type LogPluginConfig struct {
	EnableRequestID bool   `json:"enable_request_id"` // 是否开启请求ID
	LogLevel        string `json:"log_level"`         // 日志级别
	Priority        int    `json:"priority"`
}

// LogPlugin 日志插件实现
type LogPlugin struct {
	name     string
	priority int
	config   LogPluginConfig
}

// NewLogPlugin 创建日志插件实例
func NewLogPlugin() *LogPlugin {
	return &LogPlugin{
		name:     "log-plugin",
		priority: 10, // 优先级10（数值小，先执行）
	}
}

// Name 实现Plugin接口的Name方法
func (lp *LogPlugin) Name() string {
	return lp.name
}

// Priority 实现Plugin接口的Priority方法
func (lp *LogPlugin) Priority() int {
	return lp.priority
}

func (lp *LogPlugin) SetPriority(priority int) {
	lp.priority = priority
}

// Init 实现Plugin接口的Init方法（解析配置）
func (lp *LogPlugin) Init(configJSON string) error {
	// 默认配置
	defaultConfig := LogPluginConfig{
		EnableRequestID: true,
		LogLevel:        "info",
	}
	// 无配置则使用默认值
	if configJSON == "" {
		lp.config = defaultConfig
		return nil
	}
	// 解析JSON配置
	if err := json.Unmarshal([]byte(configJSON), &lp.config); err != nil {
		return fmt.Errorf("解析配置失败：%v", err)
	}
	if lp.config.Priority != 0 {
		lp.SetPriority(lp.config.Priority)
	}
	return nil
}

// Handle 实现Plugin接口的Handle方法（处理请求）
func (lp *LogPlugin) Handle(c *gin.Context) {
	// 1. 生成请求ID（如果开启）
	if lp.config.EnableRequestID {
		requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
	}
	// 2. 记录请求基础信息
	log.Printf("[%s] 收到请求：%s %s | 客户端IP：%s",
		lp.Name(),
		c.Request.Method,
		c.Request.URL.Path,
		c.ClientIP(),
	)
}
