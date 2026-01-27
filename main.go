package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go-pac/internal/config"
	"go-pac/internal/geosite"
	"go-pac/internal/handler"
	"go-pac/internal/pac"
)

//go:embed assets/dlc.dat
var embeddedDatFile []byte

func main() {
	// 设置嵌入的 dat 文件
	geosite.SetEmbeddedDatFile(embeddedDatFile)

	// 检查是否是命令
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "geosite":
			runGeositeCommand()
			return
		case "pac":
			runPacCommand()
			return
		}
	}

	port := flag.String("port", "8080", "服务监听端口")
	configFile := flag.String("config", defaultConfigPath(), "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Printf("加载配置失败，使用默认配置: %v", err)
		cfg = config.Default()
	}

	// 初始化PAC生成器
	pacGenerator := pac.NewGenerator()

	// 初始化HTTP处理器
	h := handler.New(pacGenerator, cfg)

	// 设置路由
	mux := http.NewServeMux()
	mux.HandleFunc("/pac", h.GeneratePAC)
	mux.HandleFunc("/pac/", h.GeneratePAC)
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/wol", h.WakeOnLAN)

	log.Printf("服务启动在端口 %s", *port)
	log.Printf("PAC文件访问地址: http://localhost:%s/pac", *port)
	log.Printf("Wake-on-LAN接口: http://localhost:%s/wol?mac=XX:XX:XX:XX:XX:XX 或 ?ip=X.X.X.X", *port)
	if err := http.ListenAndServe(":"+*port, mux); err != nil {
		log.Fatal(err)
	}
}

// runGeositeCommand 运行 geosite 命令
func runGeositeCommand() {
	nameFlag := flag.String("name", "", "geosite 名称，如: google 或 google@ads")
	flag.CommandLine.Parse(os.Args[2:]) // 跳过第一个参数（命令名）

	if *nameFlag == "" {
		fmt.Fprintf(os.Stderr, "错误: 必须指定 -name 参数\n")
		fmt.Fprintf(os.Stderr, "用法: %s geosite -name google\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\n示例:\n")
		fmt.Fprintf(os.Stderr, "  %s geosite -name google\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s geosite -name google@ads\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s geosite -name cn\n", os.Args[0])
		os.Exit(1)
	}

	geositeName := strings.TrimSpace(*nameFlag)
	if geositeName == "" {
		fmt.Fprintf(os.Stderr, "错误: geosite 名称不能为空\n")
		os.Exit(1)
	}

	// 从嵌入的 dat 文件加载
	domainList, err := geosite.LoadGeositeFromEmbeddedDat(geositeName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载 geosite 失败: %v\n", err)
		os.Exit(1)
	}

	// 输出域名
	domains := domainList.GetAllDomains()
	if len(domains) == 0 {
		fmt.Fprintf(os.Stderr, "警告: 未找到匹配的域名\n")
		os.Exit(0)
	}

	// 输出统计信息
	fmt.Fprintf(os.Stderr, "找到 %d 个域名\n\n", len(domains))

	// 输出所有域名
	for _, domain := range domains {
		fmt.Println(domain)
	}
}

// runPacCommand 运行 pac 命令
func runPacCommand() {
	configFlag := flag.String("config", defaultConfigPath(), "配置文件路径")
	nameFlag := flag.String("name", "", "配置名称（可选，如果只有一个配置则自动使用）")
	flag.CommandLine.Parse(os.Args[2:]) // 跳过第一个参数（命令名）

	// 加载配置
	cfgMgr, err := config.Load(*configFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 确定要使用的配置名称
	configName := *nameFlag
	if configName == "" {
		// 如果没有指定名称，检查配置数量
		allConfigs := cfgMgr.GetAllConfigs()
		if len(allConfigs) == 0 {
			fmt.Fprintf(os.Stderr, "错误: 配置文件中没有找到任何配置\n")
			os.Exit(1)
		} else if len(allConfigs) == 1 {
			// 只有一个配置，自动使用
			configName = allConfigs[0]
		} else {
			// 多个配置，需要指定名称
			fmt.Fprintf(os.Stderr, "错误: 配置文件中有多个配置，请使用 -name 参数指定\n")
			fmt.Fprintf(os.Stderr, "可用配置: %v\n", allConfigs)
			fmt.Fprintf(os.Stderr, "\n用法: %s pac -config %s -name <配置名称>\n", os.Args[0], *configFlag)
			os.Exit(1)
		}
	}

	// 获取配置
	cfg, err := cfgMgr.GetConfig(configName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 获取配置失败: %v\n", err)
		fmt.Fprintf(os.Stderr, "可用配置: %v\n", cfgMgr.GetAllConfigs())
		os.Exit(1)
	}

	// 初始化PAC生成器
	pacGenerator := pac.NewGenerator()

	// 生成PAC内容
	pacContent := pacGenerator.Generate(cfg.Proxy, cfg.Whitelist, cfg.Blacklist)

	// 输出PAC内容到stdout
	fmt.Print(pacContent)
}

func defaultConfigPath() string {
	if wd, err := os.Getwd(); err == nil {
		return filepath.Join(wd, "config.yaml")
	}
	return "config.yaml"
}
