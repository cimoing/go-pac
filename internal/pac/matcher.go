package pac

import (
	"strings"
)

// DomainMatcher 域名匹配器
type DomainMatcher struct {
	whitelist []string
	blacklist []string
}

// NewDomainMatcher 创建域名匹配器
func NewDomainMatcher(whitelist, blacklist []string) *DomainMatcher {
	return &DomainMatcher{
		whitelist: whitelist,
		blacklist: blacklist,
	}
}

// Match 检查域名是否匹配
// 返回: (是否匹配, 是否在白名单, 是否在黑名单)
func (dm *DomainMatcher) Match(domain string) (bool, bool, bool) {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" {
		return false, false, false
	}

	// 检查黑名单（优先级最高）
	inBlacklist := dm.checkList(domain, dm.blacklist)
	if inBlacklist {
		return true, false, true
	}

	// 检查白名单
	inWhitelist := dm.checkList(domain, dm.whitelist)
	if inWhitelist {
		return true, true, false
	}

	// 如果只有黑名单，不在黑名单中则不匹配
	if len(dm.whitelist) == 0 && len(dm.blacklist) > 0 {
		return false, false, false
	}

	// 如果只有白名单，不在白名单中则不匹配
	if len(dm.whitelist) > 0 && len(dm.blacklist) == 0 {
		return false, false, false
	}

	// 如果两者都为空，默认不匹配
	return false, false, false
}

// checkList 检查域名是否在列表中（从右向左多级匹配）
func (dm *DomainMatcher) checkList(domain string, list []string) bool {
	for _, pattern := range list {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}

		// 从右向左多级匹配
		if dm.matchDomain(domain, pattern) {
			return true
		}
	}
	return false
}

// matchDomain 从右向左多级匹配域名
// 例如: example.com 匹配 .com, .example.com
func (dm *DomainMatcher) matchDomain(domain, pattern string) bool {
	// 移除前导点（如果有）
	pattern = strings.TrimPrefix(pattern, ".")

	// 完全匹配
	if domain == pattern {
		return true
	}

	// 从右向左匹配
	// 例如: www.example.com 匹配 example.com 或 .com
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

