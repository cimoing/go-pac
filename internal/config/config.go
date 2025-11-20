package config

import (
	"fmt"
	"os"
	"strings"
	"sync"

	geositepkg "go-pac/internal/geosite"
	"gopkg.in/yaml.v3"
)

// Config 表示一个配置项
type Config struct {
	Name      string   `yaml:"name"`
	Proxy     string   `yaml:"proxy"`      // 代理地址，如 "PROXY 127.0.0.1:8080"
	Whitelist []string `yaml:"whitelist"`  // 白名单域名列表
	Blacklist []string `yaml:"blacklist"`  // 黑名单域名列表
	// v2fly 域名列表支持
	V2flyDataDir string   `yaml:"v2fly_data_dir"` // v2fly data 目录路径
	V2flyWhitelist []string `yaml:"v2fly_whitelist"` // v2fly 白名单，格式: geosite:cn 或 geosite:google@ads
	V2flyBlacklist []string `yaml:"v2fly_blacklist"` // v2fly 黑名单，格式: geosite:category-ads-all
}

// ConfigManager 配置管理器
type ConfigManager struct {
	configs map[string]*Config
	mu      sync.RWMutex
}

var globalManager *ConfigManager
var once sync.Once

// Load 从文件加载配置
func Load(filename string) (*ConfigManager, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var configs []Config
	if err := yaml.Unmarshal(data, &configs); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	manager := &ConfigManager{
		configs: make(map[string]*Config),
	}

	for i := range configs {
		cfg := &configs[i]
		if cfg.Name == "" {
			cfg.Name = fmt.Sprintf("config_%d", i)
		}
		
		// 解析 v2fly 域名列表
		if err := cfg.loadV2flyDomains(); err != nil {
			return nil, fmt.Errorf("配置 %s 加载 v2fly 域名列表失败: %w", cfg.Name, err)
		}
		
		// 解析 whitelist 和 blacklist 中的 geosite: 项
		if err := cfg.expandGeositeInLists(); err != nil {
			return nil, fmt.Errorf("配置 %s 展开 geosite 配置失败: %w", cfg.Name, err)
		}
		
		manager.configs[cfg.Name] = cfg
	}

	return manager, nil
}

// loadV2flyDomains 加载 v2fly 域名列表并合并到白名单/黑名单
func (c *Config) loadV2flyDomains() error {
	// 如果没有设置 v2fly 相关配置，直接返回
	if c.V2flyDataDir == "" && len(c.V2flyWhitelist) == 0 && len(c.V2flyBlacklist) == 0 {
		return nil
	}

	// 确定使用 data 目录还是嵌入的 dat 文件
	dataDir := c.V2flyDataDir
	useEmbeddedDat := false
	
	// 如果设置了 data 目录，检查是否存在
	if dataDir != "" {
		if _, err := os.Stat(dataDir); err != nil {
			// 目录不存在，回退到使用嵌入的 dat 文件
			useEmbeddedDat = true
			dataDir = ""
		}
	} else {
		// 如果没有设置 data 目录，尝试使用默认路径
		possiblePaths := []string{
			"./data",
			"./v2fly-data",
			"../domain-list-community/data",
		}
		for _, path := range possiblePaths {
			if _, err := os.Stat(path); err == nil {
				dataDir = path
				break
			}
		}
		if dataDir == "" {
			// 如果没有找到 data 目录，使用嵌入的 dat 文件
			useEmbeddedDat = true
		}
	}

	// 加载白名单
	for _, geosite := range c.V2flyWhitelist {
		geositeName := strings.TrimPrefix(geosite, "geosite:")
		if geositeName == geosite {
			// 如果没有 geosite: 前缀，添加它
			geositeName = geosite
		}
		
		var domainList *geositepkg.DomainList
		var err error
		if useEmbeddedDat {
			domainList, err = geositepkg.LoadGeositeFromEmbeddedDat(geositeName)
		} else {
			loader := geositepkg.NewLoader(dataDir)
			domainList, err = loader.LoadGeosite(geositeName)
		}
		if err != nil {
			return fmt.Errorf("加载 geosite %s 失败: %w", geositeName, err)
		}
		
		// 合并域名到白名单
		domains := domainList.GetAllDomains()
		c.Whitelist = append(c.Whitelist, domains...)
	}

	// 加载黑名单
	for _, geosite := range c.V2flyBlacklist {
		geositeName := strings.TrimPrefix(geosite, "geosite:")
		if geositeName == geosite {
			geositeName = geosite
		}
		
		var domainList *geositepkg.DomainList
		var err error
		if useEmbeddedDat {
			domainList, err = geositepkg.LoadGeositeFromEmbeddedDat(geositeName)
		} else {
			loader := geositepkg.NewLoader(dataDir)
			domainList, err = loader.LoadGeosite(geositeName)
		}
		if err != nil {
			return fmt.Errorf("加载 geosite %s 失败: %w", geositeName, err)
		}
		
		// 合并域名到黑名单
		domains := domainList.GetAllDomains()
		c.Blacklist = append(c.Blacklist, domains...)
	}

	return nil
}

// expandGeositeInLists 展开 whitelist 和 blacklist 中的 geosite: 项
func (c *Config) expandGeositeInLists() error {
	// 确定使用 data 目录还是嵌入的 dat 文件
	dataDir := c.V2flyDataDir
	useEmbeddedDat := false
	
	// 如果设置了 data 目录，检查是否存在
	if dataDir != "" {
		if _, err := os.Stat(dataDir); err != nil {
			// 目录不存在，回退到使用嵌入的 dat 文件
			useEmbeddedDat = true
			dataDir = ""
		}
	} else {
		// 如果没有设置 data 目录，尝试使用默认路径
		possiblePaths := []string{
			"./data",
			"./v2fly-data",
			"../domain-list-community/data",
		}
		for _, path := range possiblePaths {
			if _, err := os.Stat(path); err == nil {
				dataDir = path
				break
			}
		}
		if dataDir == "" {
			// 如果没有找到 data 目录，使用嵌入的 dat 文件
			useEmbeddedDat = true
		}
	}

	// 展开白名单中的 geosite: 项
	newWhitelist := make([]string, 0, len(c.Whitelist))
	for _, item := range c.Whitelist {
		if strings.HasPrefix(item, "geosite:") {
			// 解析 geosite 配置
			geositeName := strings.TrimPrefix(item, "geosite:")
			var domainList *geositepkg.DomainList
			var err error
			if useEmbeddedDat {
				domainList, err = geositepkg.LoadGeositeFromEmbeddedDat(geositeName)
			} else {
				loader := geositepkg.NewLoader(dataDir)
				domainList, err = loader.LoadGeosite(geositeName)
			}
			if err != nil {
				return fmt.Errorf("加载 geosite %s 失败: %w", geositeName, err)
			}
			// 展开为域名列表
			domains := domainList.GetAllDomains()
			newWhitelist = append(newWhitelist, domains...)
		} else {
			// 普通域名，直接添加
			newWhitelist = append(newWhitelist, item)
		}
	}
	c.Whitelist = newWhitelist

	// 展开黑名单中的 geosite: 项
	newBlacklist := make([]string, 0, len(c.Blacklist))
	for _, item := range c.Blacklist {
		if strings.HasPrefix(item, "geosite:") {
			// 解析 geosite 配置
			geositeName := strings.TrimPrefix(item, "geosite:")
			var domainList *geositepkg.DomainList
			var err error
			if useEmbeddedDat {
				domainList, err = geositepkg.LoadGeositeFromEmbeddedDat(geositeName)
			} else {
				loader := geositepkg.NewLoader(dataDir)
				domainList, err = loader.LoadGeosite(geositeName)
			}
			if err != nil {
				return fmt.Errorf("加载 geosite %s 失败: %w", geositeName, err)
			}
			// 展开为域名列表
			domains := domainList.GetAllDomains()
			newBlacklist = append(newBlacklist, domains...)
		} else {
			// 普通域名，直接添加
			newBlacklist = append(newBlacklist, item)
		}
	}
	c.Blacklist = newBlacklist

	return nil
}

// GetConfig 获取指定名称的配置
func (cm *ConfigManager) GetConfig(name string) (*Config, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	cfg, ok := cm.configs[name]
	if !ok {
		return nil, fmt.Errorf("配置 '%s' 不存在", name)
	}
	return cfg, nil
}

// GetAllConfigs 获取所有配置名称
func (cm *ConfigManager) GetAllConfigs() []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	names := make([]string, 0, len(cm.configs))
	for name := range cm.configs {
		names = append(names, name)
	}
	return names
}

// AddConfig 添加配置
func (cm *ConfigManager) AddConfig(cfg *Config) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cfg.Name == "" {
		cfg.Name = fmt.Sprintf("config_%d", len(cm.configs))
	}
	cm.configs[cfg.Name] = cfg
}

// Default 返回默认配置管理器
func Default() *ConfigManager {
	once.Do(func() {
		globalManager = &ConfigManager{
			configs: map[string]*Config{
				"default": {
					Name:      "default",
					Proxy:     "PROXY 127.0.0.1:8080",
					Whitelist: []string{},
					Blacklist: []string{},
				},
			},
		}
	})
	return globalManager
}

