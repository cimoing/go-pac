package geosite

import (
	"fmt"
	"strings"

	routerproto "go-pac/internal/geosite/proto"
	"google.golang.org/protobuf/proto"
)

// ParseEmbeddedDatFile 解析嵌入的 dat 文件
// 使用 v2fly 的 protobuf 格式正确解析
func ParseEmbeddedDatFile() (map[string]*DomainList, error) {
	if !HasEmbeddedDatFile() {
		return nil, fmt.Errorf("未找到嵌入的 dat 文件")
	}

	data := GetEmbeddedDatFile()
	return parseDatFile(data)
}

// parseDatFile 解析 dat 文件（protobuf 格式）
// 参照 https://github.com/v2fly/domain-list-community/blob/master/main.go
func parseDatFile(data []byte) (map[string]*DomainList, error) {
	result := make(map[string]*DomainList)

	// 解析 protobuf 消息为 GeoSiteList
	var geoList routerproto.GeoSiteList
	if err := proto.Unmarshal(data, &geoList); err != nil {
		return nil, fmt.Errorf("解析 protobuf 失败: %w", err)
	}

	// 遍历所有 geosite 条目
	for _, site := range geoList.Entry {
		if site == nil {
			continue
		}

		// 获取列表名称（CountryCode），转换为小写以匹配查询
		listName := strings.ToLower(site.CountryCode)
		
		// 创建 DomainList
		domainList := &DomainList{
			Name:     listName,
			Rules:    make([]DomainRule, 0, len(site.Domain)),
			Includes: make([]string, 0),
		}

		// 转换每个域名规则
		for _, domain := range site.Domain {
			if domain == nil {
				continue
			}
			rule := convertDomainToRule(domain)
			if rule != nil {
				domainList.Rules = append(domainList.Rules, *rule)
			}
		}

		result[listName] = domainList
	}

	return result, nil
}

// convertDomainToRule 将 routerproto.Domain 转换为 DomainRule
// 参照 v2fly/domain-list-community 的实现
func convertDomainToRule(domain *routerproto.Domain) *DomainRule {
	if domain == nil {
		return nil
	}

	rule := &DomainRule{
		Type:       "",
		Value:      strings.ToLower(domain.Value),
		Attributes: make([]string, 0),
	}

	// 转换域名类型（参照 main.go 中的 toProto 方法）
	switch domain.Type {
	case routerproto.Domain_RootDomain:
		rule.Type = "domain"
	case routerproto.Domain_Plain:
		rule.Type = "keyword"
	case routerproto.Domain_Regex:
		rule.Type = "regexp"
	case routerproto.Domain_Full:
		rule.Type = "full"
	default:
		// 默认使用 domain 类型
		rule.Type = "domain"
	}

	// 转换属性（参照 main.go 中的 parseAttribute 方法）
	for _, attr := range domain.Attribute {
		if attr == nil {
			continue
		}
		
		attrKey := strings.ToLower(attr.Key)
		
		// 处理属性值（参照 parseAttribute 方法）
		if attr.TypedValue != nil {
			switch v := attr.TypedValue.(type) {
			case *routerproto.Domain_Attribute_BoolValue:
				// 布尔值为 true 时，只添加 key
				if v.BoolValue {
					rule.Attributes = append(rule.Attributes, attrKey)
				}
			case *routerproto.Domain_Attribute_IntValue:
				// 整数值时，添加 key=value 格式
				rule.Attributes = append(rule.Attributes, fmt.Sprintf("%s=%d", attrKey, v.IntValue))
			default:
				// 其他情况，只添加 key
				rule.Attributes = append(rule.Attributes, attrKey)
			}
		} else {
			// 没有 TypedValue，只添加 key
			rule.Attributes = append(rule.Attributes, attrKey)
		}
	}

	return rule
}

// LoadGeositeFromDat 从 dat 文件中加载指定的 geosite
func LoadGeositeFromDat(geositeName string) (*DomainList, error) {
	// 解析 geosite 名称和属性
	name, attr := parseGeositeName(geositeName)
	name = strings.ToLower(name) // 转换为小写以匹配

	// 解析嵌入的 dat 文件
	allLists, err := ParseEmbeddedDatFile()
	if err != nil {
		return nil, fmt.Errorf("解析 dat 文件失败: %w", err)
	}

	// 查找指定的 geosite（大小写不敏感）
	domainList, ok := allLists[name]
	if !ok {
		// 尝试大小写不敏感匹配
		for k, v := range allLists {
			if strings.EqualFold(k, name) {
				domainList = v
				ok = true
				break
			}
		}
		if !ok {
			// 列出可用的 geosite 列表以便调试
			available := make([]string, 0, len(allLists))
			for k := range allLists {
				available = append(available, k)
			}
			return nil, fmt.Errorf("未找到 geosite: %s (可用列表: %v)", name, available)
		}
	}

	// 如果有属性，过滤规则（参照 v2fly/domain-list-community 的 isMatchAttr 逻辑）
	if attr != "" {
		attr = strings.ToLower(strings.TrimSpace(attr)) // 转换为小写
		filteredList := &DomainList{
			Name:     domainList.Name,
			Rules:    make([]DomainRule, 0),
			Includes: domainList.Includes,
		}
		for _, rule := range domainList.Rules {
			// 检查规则是否包含指定属性
			for _, a := range rule.Attributes {
				// 支持完整匹配或键匹配（忽略值）
				attrKey := strings.ToLower(strings.Split(a, "=")[0])
				if attrKey == attr || strings.ToLower(a) == attr {
					filteredList.Rules = append(filteredList.Rules, rule)
					break
				}
			}
		}
		return filteredList, nil
	}

	return domainList, nil
}
