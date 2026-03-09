package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/xiaoshuguang/plugin/manager"
	"github.com/xiaoshuguang/plugin/plugin"
)

func main() {
	// 1. 初始化日志（输出到控制台+文件）
	logFile, err := os.OpenFile("plugin-demo.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("创建日志文件失败：%v", err)
	}
	defer logFile.Close()
	logger := log.New(logFile, "[plugin-manager] ", log.LstdFlags|log.Lshortfile)

	// 2. 创建插件管理器
	pm := manager.NewPluginManager(logger)

	// 3. 注册插件
	if err = pm.Register(plugin.NewLogPlugin()); err != nil {
		logger.Fatalf("注册日志插件失败：%v", err)
	}
	if err = pm.Register(plugin.NewRateLimitPlugin()); err != nil {
		logger.Fatalf("注册限流插件失败：%v", err)
	}

	// 4. 定义插件配置（JSON字符串）
	pluginConfig := map[string]string{
		"log-plugin":        `{"enable_request_id": true, "log_level": "debug"}`, // 日志插件配置
		"rate-limit-plugin": `{"limit": 3}`,                                      // 限流插件配置（每秒最多3个请求）
	}

	// 5. 加载并初始化所有插件
	if err := pm.LoadPlugins(pluginConfig); err != nil {
		logger.Fatalf("加载插件失败：%v", err)
	}

	// 6. 初始化Gin引擎
	r := gin.Default()

	// 7. 定义测试接口，执行插件链
	r.GET("/test", func(c *gin.Context) {
		// 运行所有插件（按优先级执行）
		pm.RunAll(c)
		// 插件执行完成后，返回响应
		if !c.IsAborted() {
			rid, _ := c.Get("request_id")
			c.JSON(http.StatusOK, gin.H{
				"code":       200,
				"message":    "请求成功",
				"request_id": rid,
			})
		}
	})

	// 8. 启动服务
	logger.Println("服务启动成功，监听端口：8080")
	if err = r.Run(":8080"); err != nil {
		logger.Fatalf("服务启动失败：%v", err)
	}
}
