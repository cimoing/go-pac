//go:build windows
// +build windows

package wol

import "syscall"

// setBroadcastOption 设置 SO_BROADCAST socket 选项（Windows 平台）
func setBroadcastOption(fd uintptr) error {
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
}
