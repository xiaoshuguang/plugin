package plugin

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

// ---------------- 插件2：限流插件（RateLimitPlugin） ----------------
// RateLimitPluginConfig 限流插件配置结构体
type RateLimitPluginConfig struct {
	Limit    int64 `json:"limit"` // 每秒允许的请求数
	Priority int   `json:"priority"`
}

// RateLimitPlugin 限流插件实现
type RateLimitPlugin struct {
	name     string
	priority int
	config   RateLimitPluginConfig
	counter  int64 // 每秒请求计数器
	lastTime int64 // 上次重置计数器的时间（秒级）
}

// NewRateLimitPlugin 创建限流插件实例
func NewRateLimitPlugin() *RateLimitPlugin {
	return &RateLimitPlugin{
		name:     "rate-limit-plugin",
		priority: 20, // 优先级20（比日志插件后执行）
	}
}

// Name 实现Plugin接口的Name方法
func (rp *RateLimitPlugin) Name() string {
	return rp.name
}

// Priority 实现Plugin接口的Priority方法
func (rp *RateLimitPlugin) Priority() int {
	return rp.priority
}

func (rp *RateLimitPlugin) SetPriority(priority int) {
	rp.priority = priority
}

// Init 实现Plugin接口的Init方法（解析配置）
func (rp *RateLimitPlugin) Init(configJSON string) error {
	// 默认配置：每秒最多5个请求
	defaultConfig := RateLimitPluginConfig{
		Limit: 5,
	}
	if configJSON == "" {
		rp.config = defaultConfig
		return nil
	}
	// 解析JSON配置
	if err := json.Unmarshal([]byte(configJSON), &rp.config); err != nil {
		return fmt.Errorf("解析配置失败：%v", err)
	}
	if rp.config.Priority != 0 {
		rp.SetPriority(rp.config.Priority)
	}
	return nil
}

// Handle 实现Plugin接口的Handle方法（处理请求）
func (rp *RateLimitPlugin) Handle(c *gin.Context) {
	now := time.Now().Unix()
	// 1. 每秒重置计数器
	if now != atomic.LoadInt64(&rp.lastTime) {
		atomic.StoreInt64(&rp.lastTime, now)
		atomic.StoreInt64(&rp.counter, 0)
	}
	// 2. 累加请求计数
	count := atomic.AddInt64(&rp.counter, 1)
	// 3. 判断是否超限
	if count > rp.config.Limit {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"code":    429,
			"message": "请求过于频繁，请稍后再试",
			"limit":   rp.config.Limit,
		})
		c.Abort() // 终止请求链
		return
	}
	// 4. 记录限流信息
	log.Printf("[%s] 当前秒请求数：%d | 限流阈值：%d", rp.Name(), count, rp.config.Limit)
}
