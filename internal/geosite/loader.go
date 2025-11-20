package geosite

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Loader 域名列表加载器
type Loader struct {
	parser *Parser
}

// NewLoader 创建新的加载器
func NewLoader(dataDir string) *Loader {
	return &Loader{
		parser: NewParser(dataDir),
	}
}

// LoadGeosite 加载 geosite 列表
// geositeName 可以是文件名（如 "cn"）或带属性的格式（如 "google@ads"）
func (l *Loader) LoadGeosite(geositeName string) (*DomainList, error) {
	// 解析 geosite 名称和属性
	name, attr := l.parseGeositeName(geositeName)

	// 加载基础列表
	domainList, err := l.parser.ParseFile(name)
	if err != nil {
		return nil, fmt.Errorf("加载 geosite %s 失败: %w", name, err)
	}

	// 如果有属性，过滤规则
	if attr != "" {
		filteredList := &DomainList{
			Name:      domainList.Name,
			Rules:     make([]DomainRule, 0),
			Includes:  domainList.Includes,
		}
		for _, rule := range domainList.Rules {
			// 检查规则是否包含指定属性
			for _, a := range rule.Attributes {
				if a == attr {
					filteredList.Rules = append(filteredList.Rules, rule)
					break
				}
			}
		}
		return filteredList, nil
	}

	return domainList, nil
}

// parseGeositeName 解析 geosite 名称
// 格式: "name" 或 "name@attr"
func (l *Loader) parseGeositeName(geositeName string) (name, attr string) {
	parts := strings.Split(geositeName, "@")
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// LoadDatFile 加载 dat 文件（二进制格式）
// 注意：dat 文件格式较复杂，这里提供基础框架
func (l *Loader) LoadDatFile(datPath string) (map[string]*DomainList, error) {
	parser := NewDatFileParser(datPath)
	return parser.Parse()
}

// LoadEmbeddedDatFile 加载嵌入的 dat 文件
func (l *Loader) LoadEmbeddedDatFile() (map[string]*DomainList, error) {
	parser, err := NewEmbeddedDatFileParser()
	if err != nil {
		return nil, err
	}
	return parser.Parse()
}

// LoadGeositeFromEmbeddedDat 从嵌入的 dat 文件加载指定的 geosite
func LoadGeositeFromEmbeddedDat(geositeName string) (*DomainList, error) {
	return LoadGeositeFromDat(geositeName)
}

// parseGeositeName 解析 geosite 名称
// 格式: "name" 或 "name@attr"
func parseGeositeName(geositeName string) (name, attr string) {
	parts := strings.Split(geositeName, "@")
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// ListAvailableGeosites 列出可用的 geosite 列表
func (l *Loader) ListAvailableGeosites() ([]string, error) {
	if l.parser.dataDir == "" {
		return nil, fmt.Errorf("data 目录未设置")
	}

	files, err := os.ReadDir(l.parser.dataDir)
	if err != nil {
		return nil, fmt.Errorf("读取 data 目录失败: %w", err)
	}

	geosites := make([]string, 0)
	for _, file := range files {
		if !file.IsDir() && !strings.HasPrefix(file.Name(), ".") {
			geosites = append(geosites, file.Name())
		}
	}

	return geosites, nil
}

// SetDataDir 设置 data 目录
func (l *Loader) SetDataDir(dataDir string) {
	l.parser.dataDir = dataDir
	l.parser.cache = make(map[string]*DomainList)
	l.parser.processed = make(map[string]bool)
}

// ReadDatFileHeader 读取 dat 文件头（用于未来实现）
func ReadDatFileHeader(reader io.Reader) error {
	// TODO: 实现 dat 文件头解析
	// v2fly 的 dat 文件格式需要 protobuf 定义
	return fmt.Errorf("dat 文件解析暂未实现")
}

