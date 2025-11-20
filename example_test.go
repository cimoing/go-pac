package main

import (
	"fmt"
	"go-pac/internal/pac"
)

// 这是一个示例文件，展示如何使用PAC生成器
func ExamplePACGenerator() {
	generator := pac.NewGenerator()

	// 示例1: 仅黑名单
	proxy := "PROXY 127.0.0.1:8080"
	whitelist := []string{}
	blacklist := []string{".ad", "ads.com", "tracking.com"}

	pac1 := generator.Generate(proxy, whitelist, blacklist)
	fmt.Println("示例1 - 仅黑名单:")
	fmt.Println(pac1)
	fmt.Println()

	// 示例2: 仅白名单
	whitelist2 := []string{"github.com", "google.com", ".edu"}
	blacklist2 := []string{}

	pac2 := generator.Generate(proxy, whitelist2, blacklist2)
	fmt.Println("示例2 - 仅白名单:")
	fmt.Println(pac2)
	fmt.Println()

	// 示例3: 同时使用黑名单和白名单
	whitelist3 := []string{"github.com", "stackoverflow.com"}
	blacklist3 := []string{".ad", "ads.com"}

	pac3 := generator.Generate(proxy, whitelist3, blacklist3)
	fmt.Println("示例3 - 黑名单+白名单:")
	fmt.Println(pac3)
}

