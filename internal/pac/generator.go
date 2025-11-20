package pac

import (
	"fmt"
	"strings"
)

// Generator PAC文件生成器
type Generator struct {
}

// NewGenerator 创建PAC生成器
func NewGenerator() *Generator {
	return &Generator{}
}

// Generate 生成PAC文件内容
func (g *Generator) Generate(proxy string, whitelist, blacklist []string) string {
	// 生成匹配函数
	matchFunc := g.generateMatchFunction(whitelist, blacklist)

	// 生成PAC文件
	pac := fmt.Sprintf(`function FindProxyForURL(url, host) {
    // 提取域名
    var domain = host;
    var pos = host.indexOf(':');
    if (pos >= 0) {
        domain = host.substring(0, pos);
    }
    
    // 移除端口号
    pos = domain.indexOf(':');
    if (pos >= 0) {
        domain = domain.substring(0, pos);
    }
    
    // 转换为小写
    domain = domain.toLowerCase();
    
    // 匹配函数
    %s
    
    // 执行匹配
    var result = matchDomain(domain);
    
    if (result.match) {
        if (result.inBlacklist) {
            // 黑名单：使用代理
            return "%s";
        } else if (result.inWhitelist) {
            // 白名单：直连
            return "DIRECT";
        }
    }
    
    // 默认行为
    if (whitelist.length > 0 && blacklist.length == 0) {
        // 只有白名单：不在白名单中则使用代理
        return "%s";
    } else if (blacklist.length > 0 && whitelist.length == 0) {
        // 只有黑名单：不在黑名单中则直连
        return "DIRECT";
    } else if (whitelist.length > 0 && blacklist.length > 0) {
        // 两者都有：默认直连，黑名单走代理，白名单直连
        return "DIRECT";
    }
    
    // 默认直连
    return "DIRECT";
}`, matchFunc, proxy, proxy)

	return pac
}

// generateMatchFunction 生成匹配函数
func (g *Generator) generateMatchFunction(whitelist, blacklist []string) string {
	var sb strings.Builder

	// 生成白名单数组
	sb.WriteString("var whitelist = [")
	for i, domain := range whitelist {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(fmt.Sprintf(`"%s"`, strings.ToLower(domain)))
	}
	sb.WriteString("];\n")

	// 生成黑名单数组
	sb.WriteString("var blacklist = [")
	for i, domain := range blacklist {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(fmt.Sprintf(`"%s"`, strings.ToLower(domain)))
	}
	sb.WriteString("];\n\n")

	// 生成匹配函数
	sb.WriteString(`function matchDomain(domain) {
    var result = {
        match: false,
        inWhitelist: false,
        inBlacklist: false
    };
    
    // 检查黑名单（优先级最高）
    for (var i = 0; i < blacklist.length; i++) {
        if (matchDomainPattern(domain, blacklist[i])) {
            result.match = true;
            result.inBlacklist = true;
            return result;
        }
    }
    
    // 检查白名单
    for (var i = 0; i < whitelist.length; i++) {
        if (matchDomainPattern(domain, whitelist[i])) {
            result.match = true;
            result.inWhitelist = true;
            return result;
        }
    }
    
    return result;
}

function matchDomainPattern(domain, pattern) {
    // 移除前导点
    pattern = pattern.replace(/^\.+/, '');
    
    // 完全匹配
    if (domain === pattern) {
        return true;
    }
    
    // 从右向左多级匹配
    var domainParts = domain.split('.');
    var patternParts = pattern.split('.');
    
    if (patternParts.length > domainParts.length) {
        return false;
    }
    
    // 从右向左比较
    var domainIdx = domainParts.length - 1;
    var patternIdx = patternParts.length - 1;
    
    while (patternIdx >= 0) {
        if (domainIdx < 0) {
            return false;
        }
        if (domainParts[domainIdx] !== patternParts[patternIdx]) {
            return false;
        }
        domainIdx--;
        patternIdx--;
    }
    
    return true;
}`)

	return sb.String()
}

