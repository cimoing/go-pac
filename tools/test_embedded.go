//go:build ignore
// +build ignore

// 测试工具：验证嵌入的 dat 文件是否正确
// 注意：此工具需要在构建后的程序中运行，因为嵌入的文件只在 main 包中
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("检查嵌入的 dat 文件...")
	fmt.Println("注意：此工具需要在构建后的程序中运行")
	fmt.Println("构建程序后，嵌入的文件会在 main 函数中自动设置")
	fmt.Println()

	// 检查 assets 目录下的文件
	datPath := filepath.Join("..", "assets", "dlc.dat")
	if info, err := os.Stat(datPath); err == nil {
		fmt.Printf("✅ 找到本地 dat 文件: %s (%.2f MB)\n", datPath, float64(info.Size())/1024/1024)
	} else {
		fmt.Printf("⚠️  未找到本地 dat 文件: %s\n", datPath)
		fmt.Println("   请确保 assets/dlc.dat 文件存在")
	}

	fmt.Println()
	fmt.Println("要测试嵌入功能，请：")
	fmt.Println("1. 构建程序: go build -o go-pac.exe .")
	fmt.Println("2. 运行程序: go-pac.exe")
	fmt.Println("3. 程序启动时会自动设置嵌入的 dat 文件")
}
