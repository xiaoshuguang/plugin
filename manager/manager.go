package manager

import (
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xiaoshuguang/plugin/plugin"
)

// PluginManager 插件管理器接口：负责加载、管理、运行所有插件
type PluginManager interface {
	RegisterAll() error
	// Register 注册插件实例
	Register(plugin plugin.Plugin) error
	// LoadPlugins 加载所有插件（解析配置，初始化插件）
	// configMap: key=插件名, value=插件JSON配置字符串
	LoadPlugins(configMap map[string]string) error
	// RunAll 运行所有插件（按优先级排序执行）
	RunAll(c *gin.Context)
}

// -------------------------- 2. 实现插件管理器 --------------------------
// pluginManager 插件管理器默认实现
type pluginManager struct {
	plugins []plugin.Plugin // 已注册的插件列表
	loads   []plugin.Plugin // 已加载的插件列表
	logger  *log.Logger     // 全局日志实例
}

// NewPluginManager 创建插件管理器实例
func NewPluginManager(logger *log.Logger) PluginManager {
	return &pluginManager{
		plugins: make([]plugin.Plugin, 0),
		loads:   make([]plugin.Plugin, 0),
		logger:  logger,
	}
}

func (pm *pluginManager) RegisterAll() error {
	var err error
	if err = pm.Register(plugin.NewLogPlugin()); err != nil {
		return err
	}
	if err = pm.Register(plugin.NewRateLimitPlugin()); err != nil {
		return err
	}
	return nil
}

// Register 注册插件
func (pm *pluginManager) Register(plugin plugin.Plugin) error {
	// 检查插件名是否重复
	for _, p := range pm.plugins {
		if p.Name() == plugin.Name() {
			return fmt.Errorf("插件 %s 已注册，不可重复", plugin.Name())
		}
	}
	pm.plugins = append(pm.plugins, plugin)
	pm.logger.Printf("插件 %s 注册成功（优先级：%d）", plugin.Name(), plugin.Priority())
	return nil
}

// LoadPlugins 加载并初始化所有插件
func (pm *pluginManager) LoadPlugins(configMap map[string]string) error {
	loads := make([]plugin.Plugin, 0)
	for _, cp := range pm.plugins {
		// 获取当前插件的配置
		if configJSON, ok := configMap[cp.Name()]; ok {
			if err := cp.Init(configJSON); err != nil {
				return fmt.Errorf("插件 %s 初始化失败：%v", cp.Name(), err)
			}
			pm.logger.Printf("插件 %s 初始化成功（配置：%s）", cp.Name(), configJSON)
			loads = append(loads, cp)
		}
	}
	// 按优先级排序插件（升序：优先级小的先执行）
	sort.Slice(loads, func(i, j int) bool {
		return loads[i].Priority() < loads[j].Priority()
	})
	pm.loads = loads
	return nil
}

// RunAll 按优先级执行所有插件
func (pm *pluginManager) RunAll(c *gin.Context) {
	pm.logger.Printf("开始执行插件链（共 %d 个插件）", len(pm.loads))
	for _, loadPlugin := range pm.loads {
		start := time.Now()
		loadPlugin.Handle(c)
		// 记录插件执行耗时
		pm.logger.Printf("插件 %s 执行完成，耗时 %s", loadPlugin.Name(), time.Since(start))
	}
}
