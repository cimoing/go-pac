//go:build ignore
// +build ignore

// 下载工具：用于在构建前下载 dat 文件
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const (
	datURL      = "https://github.com/v2fly/domain-list-community/releases/latest/download/dlc.dat"
	datFilePath = "internal/geosite/embedded/dlc.dat"
)

func main() {
	fmt.Println("正在下载 dlc.dat 文件...")
	fmt.Printf("URL: %s\n", datURL)

	// 创建目录
	dir := filepath.Dir(datFilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录失败: %v\n", err)
		os.Exit(1)
	}

	// 下载文件
	resp, err := http.Get(datURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "下载失败: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "下载失败，状态码: %d\n", resp.StatusCode)
		os.Exit(1)
	}

	// 创建文件
	file, err := os.Create(datFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "创建文件失败: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	// 复制数据
	written, err := io.Copy(file, resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "写入文件失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("下载完成: %s (%d 字节)\n", datFilePath, written)
}

