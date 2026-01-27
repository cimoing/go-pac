package wol

import (
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Options 唤醒选项
type Options struct {
	MACAddress  string        // MAC 地址（必需）
	TargetIP    string        // 目标 IP 地址，空字符串表示广播地址
	Port        int           // 端口号，0 表示使用默认端口 9
	Interface   string        // 网络接口名称（可选）
	Count       int           // 发送次数，0 或 1 表示只发送一次
	Interval    time.Duration // 发送间隔
	Timeout     time.Duration // Socket 超时时间
}

// WakeOnLAN 发送 Wake-on-LAN 魔术包唤醒设备
// macAddress: MAC 地址，格式如 "00:11:22:33:44:55" 或 "00-11-22-33-44-55"
// broadcastIP: 广播地址，如果为空则使用 "255.255.255.255"
// port: 端口号，默认为 9
func WakeOnLAN(macAddress string, broadcastIP string, port int) error {
	opts := Options{
		MACAddress: macAddress,
		TargetIP:   broadcastIP,
		Port:       port,
		Count:      1,
		Interval:   time.Second,
		Timeout:    5 * time.Second,
	}
	return WakeOnLANWithOptions(opts)
}

// WakeOnLANWithOptions 使用选项发送 Wake-on-LAN 魔术包
func WakeOnLANWithOptions(opts Options) error {
	if opts.MACAddress == "" {
		return fmt.Errorf("MAC 地址不能为空")
	}

	// 解析 MAC 地址
	mac, err := parseMAC(opts.MACAddress)
	if err != nil {
		return fmt.Errorf("无效的 MAC 地址: %w", err)
	}

	// 构建魔术包
	packet := createMagicPacket(mac)

	// 确定目标地址
	targetIP := opts.TargetIP
	if targetIP == "" {
		targetIP = "255.255.255.255" // 广播地址
	}

	// 验证 IP 地址
	if targetIP != "255.255.255.255" && targetIP != "<broadcast>" {
		parsedIP := net.ParseIP(targetIP)
		if parsedIP == nil {
			return fmt.Errorf("无效的 IP 地址: %s", targetIP)
		}
	}

	// 确定端口
	if opts.Port == 0 {
		opts.Port = 9
	}

	// 确定发送次数
	count := opts.Count
	if count <= 0 {
		count = 1
	}

	// 确定发送间隔
	interval := opts.Interval
	if interval <= 0 {
		interval = time.Second
	}

	// 确定超时时间
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	// 发送数据包
	successCount := 0
	for i := 0; i < count; i++ {
		if err := sendPacket(packet, targetIP, opts.Port, opts.Interface, timeout); err != nil {
			if count == 1 {
				return err
			}
			// 多次发送时，记录错误但继续尝试
			continue
		}
		successCount++

		// 如果不是最后一次发送，等待间隔
		if i < count-1 {
			time.Sleep(interval)
		}
	}

	if successCount == 0 {
		return fmt.Errorf("所有发送尝试都失败了")
	}

	return nil
}

// createMagicPacket 创建 WoL 魔法数据包
// 格式：6 字节的 0xFF，然后重复 16 次 MAC 地址（共 102 字节）
func createMagicPacket(mac []byte) []byte {
	packet := make([]byte, 102)
	
	// 前 6 字节填充 0xFF
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	
	// 重复 16 次 MAC 地址
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:6+(i+1)*6], mac)
	}

	return packet
}

// sendPacket 发送单个数据包
func sendPacket(packet []byte, targetIP string, port int, interfaceName string, timeout time.Duration) error {
	// 创建 UDP 地址
	var addr *net.UDPAddr
	var err error

	if targetIP == "255.255.255.255" || targetIP == "<broadcast>" {
		// 使用广播地址
		addr, err = net.ResolveUDPAddr("udp", fmt.Sprintf("255.255.255.255:%d", port))
	} else {
		addr, err = net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", targetIP, port))
	}

	if err != nil {
		return fmt.Errorf("解析地址失败: %w", err)
	}

	// 创建本地 UDP 地址
	localAddr, err := net.ResolveUDPAddr("udp", ":0")
	if err != nil {
		return fmt.Errorf("解析本地地址失败: %w", err)
	}

	// 如果指定了网络接口，尝试绑定
	if interfaceName != "" {
		iface, err := net.InterfaceByName(interfaceName)
		if err != nil {
			return fmt.Errorf("找不到网络接口 %s: %w", interfaceName, err)
		}

		addrs, err := iface.Addrs()
		if err != nil || len(addrs) == 0 {
			return fmt.Errorf("网络接口 %s 没有 IP 地址", interfaceName)
		}

		// 使用接口的第一个 IP 地址作为本地地址
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				localAddr.IP = ipnet.IP
				break
			}
		}
	}

	// 创建 UDP 连接
	conn, err := net.ListenUDP("udp", localAddr)
	if err != nil {
		return fmt.Errorf("创建 UDP 连接失败: %w", err)
	}
	defer conn.Close()

	// 设置 SO_BROADCAST 选项（关键：必须设置才能发送广播包）
	// 即使发送到具体 IP，某些网络配置下也需要此选项
	// 这是 Python 代码中 sock.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1) 的等价操作
	// 注意：Go 在 Windows 上可能已自动设置，但为了确保兼容性，我们显式设置
	file, err := conn.File()
	if err == nil {
		defer file.Close()
		
		// 设置 SO_BROADCAST 选项（跨平台）
		if err := setBroadcastOption(file.Fd()); err != nil {
			// 在某些平台上，如果已经自动设置，可能会返回错误，我们忽略它
			// 因为主要目的是确保广播功能可用
		}
	}

	// 设置写入超时
	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("设置超时失败: %w", err)
	}

	// 发送数据包
	_, err = conn.WriteToUDP(packet, addr)
	if err != nil {
		return fmt.Errorf("发送数据包失败: %w", err)
	}

	return nil
}

// parseMAC 解析 MAC 地址字符串为字节数组
// 支持格式: "00:11:22:33:44:55"、"00-11-22-33-44-55"、"00.11.22.33.44.55" 或 "001122334455"
func parseMAC(macStr string) ([]byte, error) {
	// 移除所有空格并转换为大写
	macStr = strings.TrimSpace(macStr)
	macStr = strings.ToUpper(macStr)

	// 移除所有分隔符（支持 :、-、.、空格）
	separators := []string{":", "-", ".", " "}
	for _, sep := range separators {
		macStr = strings.ReplaceAll(macStr, sep, "")
	}

	// 验证长度（移除分隔符后应为 12 个字符）
	if len(macStr) != 12 {
		return nil, fmt.Errorf("无效的 MAC 地址长度: %d (应为12位字符)", len(macStr))
	}

	// 验证十六进制字符
	hexRegex := regexp.MustCompile(`^[0-9A-F]+$`)
	if !hexRegex.MatchString(macStr) {
		return nil, fmt.Errorf("无效的 MAC 地址字符: %s (应只包含 0-9 和 A-F)", macStr)
	}

	// 解析为字节数组
	mac := make([]byte, 6)
	for i := 0; i < 6; i++ {
		var b byte
		if _, err := fmt.Sscanf(macStr[i*2:i*2+2], "%02X", &b); err != nil {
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
