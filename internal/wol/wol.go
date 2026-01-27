package wol

import (
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
)

// WakeOnLAN 发送 Wake-on-LAN 魔术包唤醒设备
// macAddress: MAC 地址，格式如 "00:11:22:33:44:55" 或 "00-11-22-33-44-55"
// broadcastIP: 广播地址，如果为空则使用 "255.255.255.255"
// port: 端口号，默认为 9
func WakeOnLAN(macAddress string, broadcastIP string, port int) error {
	// 解析 MAC 地址
	mac, err := parseMAC(macAddress)
	if err != nil {
		return fmt.Errorf("无效的 MAC 地址: %w", err)
	}

	// 构建魔术包
	// 魔术包格式：6 字节的 0xFF，然后重复 16 次 MAC 地址（共 102 字节）
	packet := make([]byte, 102)
	
	// 前 6 字节填充 0xFF
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	
	// 重复 16 次 MAC 地址
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:6+(i+1)*6], mac)
	}

	// 确定广播地址
	if broadcastIP == "" {
		broadcastIP = "255.255.255.255"
	}

	// 确定端口
	if port == 0 {
		port = 9
	}

	// 创建 UDP 地址
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", broadcastIP, port))
	if err != nil {
		return fmt.Errorf("解析地址失败: %w", err)
	}

	// 创建本地 UDP 连接（使用任意端口）
	localAddr, err := net.ResolveUDPAddr("udp", ":0")
	if err != nil {
		return fmt.Errorf("解析本地地址失败: %w", err)
	}

	conn, err := net.ListenUDP("udp", localAddr)
	if err != nil {
		return fmt.Errorf("创建 UDP 连接失败: %w", err)
	}
	defer conn.Close()

	// 发送数据包到广播地址
	_, err = conn.WriteToUDP(packet, addr)
	if err != nil {
		return fmt.Errorf("发送数据包失败: %w", err)
	}

	return nil
}

// parseMAC 解析 MAC 地址字符串为字节数组
// 支持格式: "00:11:22:33:44:55" 或 "00-11-22-33-44-55"
func parseMAC(macStr string) ([]byte, error) {
	// 移除所有空格并转换为大写
	macStr = strings.ReplaceAll(strings.TrimSpace(macStr), " ", "")
	macStr = strings.ToUpper(macStr)

	// 统一格式：将 "-" 替换为 ":"
	macStr = strings.ReplaceAll(macStr, "-", ":")

	// 验证格式
	macRegex := regexp.MustCompile(`^([0-9A-F]{2}:){5}[0-9A-F]{2}$`)
	if !macRegex.MatchString(macStr) {
		return nil, fmt.Errorf("MAC 地址格式不正确，应为 XX:XX:XX:XX:XX:XX 或 XX-XX-XX-XX-XX-XX")
	}

	// 解析为字节数组
	parts := strings.Split(macStr, ":")
	mac := make([]byte, 6)
	for i, part := range parts {
		var b byte
		if _, err := fmt.Sscanf(part, "%02X", &b); err != nil {
			return nil, fmt.Errorf("解析 MAC 地址字节失败: %w", err)
		}
		mac[i] = b
	}

	return mac, nil
}

// GetMACFromIP 尝试从 IP 地址获取 MAC 地址
// 注意：此功能在不同操作系统上实现方式不同
// Windows: 使用 arp -a 命令查询 ARP 表
// Linux/Mac: 使用 arp 命令或读取 /proc/net/arp
func GetMACFromIP(ip string) (string, error) {
	// 验证 IP 地址格式
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return "", fmt.Errorf("无效的 IP 地址: %s", ip)
	}

	// 根据操作系统选择不同的方法
	switch runtime.GOOS {
	case "windows":
		return getMACFromIPWindows(ip)
	case "linux", "darwin":
		return getMACFromIPUnix(ip)
	default:
		return "", fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
}

// getMACFromIPWindows 在 Windows 上从 IP 获取 MAC 地址
func getMACFromIPWindows(ip string) (string, error) {
	// 执行 arp -a 命令
	cmd := exec.Command("arp", "-a", ip)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("执行 arp 命令失败: %w", err)
	}

	// 解析输出，查找 IP 对应的 MAC 地址
	// Windows arp -a 输出格式示例:
	//   192.168.1.100          00-11-22-33-44-55     dynamic
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ip) {
			// 使用正则表达式提取 MAC 地址
			// Windows 格式: XX-XX-XX-XX-XX-XX
			macRegex := regexp.MustCompile(`([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})`)
			matches := macRegex.FindString(line)
			if matches != "" {
				// 统一转换为冒号格式
				mac := strings.ReplaceAll(matches, "-", ":")
				return strings.ToUpper(mac), nil
			}
		}
	}

	return "", fmt.Errorf("在 ARP 表中未找到 IP 地址 %s 对应的 MAC 地址", ip)
}

// getMACFromIPUnix 在 Linux/Mac 上从 IP 获取 MAC 地址
func getMACFromIPUnix(ip string) (string, error) {
	// 执行 arp 命令
	cmd := exec.Command("arp", "-n", ip)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("执行 arp 命令失败: %w", err)
	}

	// 解析输出
	// Linux/Mac arp 输出格式示例:
	//   ? (192.168.1.100) at 00:11:22:33:44:55 [ether] on eth0
	outputStr := string(output)
	macRegex := regexp.MustCompile(`([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})`)
	matches := macRegex.FindString(outputStr)
	if matches != "" {
		return strings.ToUpper(matches), nil
	}

	return "", fmt.Errorf("在 ARP 表中未找到 IP 地址 %s 对应的 MAC 地址", ip)
}
