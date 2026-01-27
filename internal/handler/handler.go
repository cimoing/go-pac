package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go-pac/internal/config"
	"go-pac/internal/pac"
	"go-pac/internal/wol"
)

// Handler HTTP请求处理器
type Handler struct {
	pacGenerator *pac.Generator
	configMgr    *config.ConfigManager
}

// New 创建新的处理器
func New(pacGenerator *pac.Generator, configMgr *config.ConfigManager) *Handler {
	return &Handler{
		pacGenerator: pacGenerator,
		configMgr:    configMgr,
	}
}

// GeneratePAC 生成PAC文件
func (h *Handler) GeneratePAC(w http.ResponseWriter, r *http.Request) {
	// 解析请求参数
	query := r.URL.Query()

	// 从路径中提取配置名称（/pac/{configName} 或 /pac/{configName}/...）
	pathConfigName := ""
	if strings.HasPrefix(r.URL.Path, "/pac/") {
		pathConfigName = strings.TrimPrefix(r.URL.Path, "/pac/")
		pathConfigName = strings.Trim(pathConfigName, "/")
		if decoded, err := url.PathUnescape(pathConfigName); err == nil && decoded != "" {
			pathConfigName = decoded
		}
		// 如果路径中包含额外的段，只取第一个
		if idx := strings.Index(pathConfigName, "/"); idx != -1 {
			pathConfigName = pathConfigName[:idx]
		}
	}

	// 获取配置名称
	configName := query.Get("config")
	if configName == "" {
		configName = pathConfigName
	}
	if configName == "" {
		configName = "default"
	}

	// 获取代理地址（优先使用请求参数）
	proxy := query.Get("proxy")
	if proxy == "" {
		// 从配置中获取
		cfg, err := h.configMgr.GetConfig(configName)
		if err != nil {
			http.Error(w, fmt.Sprintf("配置 '%s' 不存在", configName), http.StatusNotFound)
			return
		}
		proxy = cfg.Proxy
	} else {
		// 验证代理格式
		if !strings.HasPrefix(proxy, "PROXY ") && !strings.HasPrefix(proxy, "SOCKS ") && !strings.HasPrefix(proxy, "SOCKS5 ") {
			proxy = "PROXY " + proxy
		}
	}

	// 获取白名单和黑名单（优先使用请求参数）
	whitelist := h.parseList(query.Get("whitelist"))
	blacklist := h.parseList(query.Get("blacklist"))

	// 如果请求参数中没有，从配置中获取
	if len(whitelist) == 0 || len(blacklist) == 0 {
		cfg, err := h.configMgr.GetConfig(configName)
		if err == nil {
			if len(whitelist) == 0 {
				whitelist = cfg.Whitelist
			}
			if len(blacklist) == 0 {
				blacklist = cfg.Blacklist
			}
		}
	}

	// 生成PAC内容
	pacContent := h.pacGenerator.Generate(proxy, whitelist, blacklist)

	// 设置响应头
	filename := configName
	if filename == "" {
		filename = "default"
	}
	escapedFilename := url.PathEscape(filename + ".pac")

	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", escapedFilename))
	w.Header().Set("Cache-Control", "no-cache")

	// 返回PAC内容
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(pacContent)); err != nil {
		log.Printf("写入响应失败: %v", err)
	}
}

// parseList 解析逗号分隔的列表
func (h *Handler) parseList(listStr string) []string {
	if listStr == "" {
		return nil
	}

	// URL解码
	decoded, err := url.QueryUnescape(listStr)
	if err != nil {
		decoded = listStr
	}

	parts := strings.Split(decoded, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// Health 健康检查接口
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	configs := h.configMgr.GetAllConfigs()
	response := map[string]interface{}{
		"status":  "ok",
		"configs": configs,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// WakeOnLAN 唤醒局域网设备接口
// 支持通过 IP 或 MAC 地址唤醒设备
// 参数:
//   - mac: MAC 地址（格式: XX:XX:XX:XX:XX:XX 或 XX-XX-XX-XX-XX-XX）
//   - ip: IP 地址（如果提供 IP，会尝试从 ARP 表获取 MAC 地址）
//   - broadcast: 广播地址（可选，默认为 255.255.255.255）
//   - port: 端口号（可选，默认为 9）
func (h *Handler) WakeOnLAN(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	
	// 获取参数
	macAddress := strings.TrimSpace(query.Get("mac"))
	ipAddress := strings.TrimSpace(query.Get("ip"))
	broadcastIP := strings.TrimSpace(query.Get("broadcast"))
	portStr := strings.TrimSpace(query.Get("port"))

	// 验证参数：必须提供 mac 或 ip 之一
	if macAddress == "" && ipAddress == "" {
		http.Error(w, "必须提供 mac 或 ip 参数", http.StatusBadRequest)
		return
	}

	// 如果提供了 IP 但没有 MAC，尝试从 ARP 表获取 MAC 地址
	if macAddress == "" && ipAddress != "" {
		mac, err := wol.GetMACFromIP(ipAddress)
		if err != nil {
			response := map[string]interface{}{
				"success": false,
				"error":   fmt.Sprintf("无法从 IP 地址获取 MAC 地址: %v", err),
				"tip":     "请直接提供 MAC 地址，或确保设备在 ARP 表中",
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
			return
		}
		macAddress = mac
		log.Printf("从 IP %s 获取到 MAC 地址: %s", ipAddress, macAddress)
	}

	// 解析端口号
	port := 9 // 默认端口
	if portStr != "" {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("无效的端口号: %s", portStr), http.StatusBadRequest)
			return
		}
		port = p
	}

	// 发送 WOL 魔术包
	err := wol.WakeOnLAN(macAddress, broadcastIP, port)
	if err != nil {
		response := map[string]interface{}{
			"success": false,
			"error":   err.Error(),
			"mac":     macAddress,
		}
		if ipAddress != "" {
			response["ip"] = ipAddress
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
		return
	}

	// 成功响应
	response := map[string]interface{}{
		"success": true,
		"message": "Wake-on-LAN 魔术包已发送",
		"mac":     macAddress,
	}
	if ipAddress != "" {
		response["ip"] = ipAddress
	}
	if broadcastIP != "" {
		response["broadcast"] = broadcastIP
	}
	response["port"] = port

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
