package geosite

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DomainRule 表示一个域名规则
type DomainRule struct {
	Type      string   // domain, keyword, regexp, full
	Value     string   // 规则值
	Attributes []string // 属性列表，如 @ads, @cn 等
}

// DomainList 表示一个域名列表
type DomainList struct {
	Name      string       // 列表名称（文件名）
	Rules     []DomainRule // 域名规则列表
	Includes  []string     // 包含的其他文件列表
}

// Parser 域名配置文件解析器
type Parser struct {
	dataDir   string                    // data 目录路径
	processed map[string]bool           // 已处理的文件，避免循环引用
	cache     map[string]*DomainList    // 文件缓存
}

// NewParser 创建新的解析器
func NewParser(dataDir string) *Parser {
	return &Parser{
		dataDir:   dataDir,
		processed: make(map[string]bool),
		cache:     make(map[string]*DomainList),
	}
}

// ParseFile 解析指定的域名配置文件
func (p *Parser) ParseFile(filename string) (*DomainList, error) {
	// 检查缓存
	if cached, ok := p.cache[filename]; ok {
		return cached, nil
	}

	// 构建完整路径
	filePath := filepath.Join(p.dataDir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 读取文件
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	domainList := &DomainList{
		Name:     filename,
		Rules:    make([]DomainRule, 0),
		Includes: make([]string, 0),
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析 include
		if strings.HasPrefix(line, "include:") {
			includeFile := strings.TrimPrefix(line, "include:")
			includeFile = strings.TrimSpace(includeFile)
			if includeFile != "" {
				domainList.Includes = append(domainList.Includes, includeFile)
				// 递归解析包含的文件
				if !p.processed[includeFile] {
					p.processed[includeFile] = true
					includedList, err := p.ParseFile(includeFile)
					if err != nil {
						return nil, fmt.Errorf("解析包含文件 %s 失败: %w", includeFile, err)
					}
					// 合并规则
					domainList.Rules = append(domainList.Rules, includedList.Rules...)
					p.processed[includeFile] = false // 重置，允许其他文件包含
				}
			}
			continue
		}

		// 解析规则
		rule, err := p.parseRule(line)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行解析失败: %w", lineNum, err)
		}
		if rule != nil {
			domainList.Rules = append(domainList.Rules, *rule)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	// 缓存结果
	p.cache[filename] = domainList
	return domainList, nil
}

// parseRule 解析单行规则
func (p *Parser) parseRule(line string) (*DomainRule, error) {
	// 提取属性和规则值
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return nil, nil
	}

	rulePart := parts[0]
	var attributes []string

	// 提取属性（@开头的）
	for i := 1; i < len(parts); i++ {
		if strings.HasPrefix(parts[i], "@") {
			attributes = append(attributes, strings.TrimPrefix(parts[i], "@"))
		}
	}

	// 解析不同类型的规则
	if strings.HasPrefix(rulePart, "domain:") {
		value := strings.TrimPrefix(rulePart, "domain:")
		return &DomainRule{
			Type:       "domain",
			Value:      strings.ToLower(strings.TrimSpace(value)),
			Attributes: attributes,
		}, nil
	} else if strings.HasPrefix(rulePart, "keyword:") {
		value := strings.TrimPrefix(rulePart, "keyword:")
		return &DomainRule{
			Type:       "keyword",
			Value:      strings.ToLower(strings.TrimSpace(value)),
			Attributes: attributes,
		}, nil
	} else if strings.HasPrefix(rulePart, "regexp:") {
		value := strings.TrimPrefix(rulePart, "regexp:")
		// 验证正则表达式
		if _, err := regexp.Compile(value); err != nil {
			return nil, fmt.Errorf("无效的正则表达式: %s", value)
		}
		return &DomainRule{
			Type:       "regexp",
			Value:      value,
			Attributes: attributes,
		}, nil
	} else if strings.HasPrefix(rulePart, "full:") {
		value := strings.TrimPrefix(rulePart, "full:")
		return &DomainRule{
			Type:       "full",
			Value:      strings.ToLower(strings.TrimSpace(value)),
			Attributes: attributes,
		}, nil
	} else {
		// 默认作为 domain 处理（省略 domain: 前缀的情况）
		return &DomainRule{
			Type:       "domain",
			Value:      strings.ToLower(strings.TrimSpace(rulePart)),
			Attributes: attributes,
		}, nil
	}
}

// GetAllDomains 获取域名列表中的所有域名（仅 domain 和 full 类型）
func (dl *DomainList) GetAllDomains() []string {
	domains := make([]string, 0)
	for _, rule := range dl.Rules {
		if rule.Type == "domain" || rule.Type == "full" {
			domains = append(domains, rule.Value)
		}
	}
	return domains
}

// GetDomainsByAttribute 根据属性获取域名列表
func (dl *DomainList) GetDomainsByAttribute(attr string) []string {
	domains := make([]string, 0)
	for _, rule := range dl.Rules {
		// 检查是否包含指定属性
		hasAttr := false
		for _, a := range rule.Attributes {
			if a == attr {
				hasAttr = true
				break
			}
		}
		if hasAttr && (rule.Type == "domain" || rule.Type == "full") {
			domains = append(domains, rule.Value)
		}
	}
	return domains
}

// Match 检查域名是否匹配列表中的规则
func (dl *DomainList) Match(domain string) bool {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" {
		return false
	}

	for _, rule := range dl.Rules {
		if dl.matchRule(domain, rule) {
			return true
		}
	}
	return false
}

// matchRule 检查域名是否匹配单个规则
func (dl *DomainList) matchRule(domain string, rule DomainRule) bool {
	switch rule.Type {
	case "domain":
		// 从右向左匹配
		return dl.matchDomain(domain, rule.Value)
	case "full":
		// 完全匹配
		return domain == rule.Value
	case "keyword":
		// 关键字匹配
		return strings.Contains(domain, rule.Value)
	case "regexp":
		// 正则表达式匹配
		matched, err := regexp.MatchString(rule.Value, domain)
		return err == nil && matched
	default:
		return false
	}
}

// matchDomain 从右向左匹配域名
func (dl *DomainList) matchDomain(domain, pattern string) bool {
	// 完全匹配
	if domain == pattern {
		return true
	}

	// 从右向左匹配
	domainParts := strings.Split(domain, ".")
	patternParts := strings.Split(pattern, ".")

	if len(patternParts) > len(domainParts) {
		return false
	}

	// 从右向左比较
	domainIdx := len(domainParts) - 1
	patternIdx := len(patternParts) - 1

	for patternIdx >= 0 {
		if domainIdx < 0 {
			return false
		}
		if domainParts[domainIdx] != patternParts[patternIdx] {
			return false
		}
		domainIdx--
		patternIdx--
	}

	return true
}

