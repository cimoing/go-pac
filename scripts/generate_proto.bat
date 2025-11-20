@echo off
echo 生成 protobuf Go 代码...

REM 检查 protoc 是否安装
where protoc >nul 2>&1
if errorlevel 1 (
    echo 错误: 未找到 protoc 命令
    echo 请先安装 Protocol Buffers Compiler:
    echo https://github.com/protocolbuffers/protobuf/releases
    echo 或使用: choco install protoc
    exit /b 1
)

REM 检查 protoc-gen-go 是否安装
go list -f '{{.Dir}}' -m google.golang.org/protobuf/cmd/protoc-gen-go >nul 2>&1
if errorlevel 1 (
    echo 安装 protoc-gen-go...
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
)

REM 生成 Go 代码
echo 正在生成 proto/routercommon.proto...
protoc --go_out=. --go_opt=paths=source_relative proto/routercommon.proto

if errorlevel 1 (
    echo 生成失败
    exit /b 1
)

echo 生成成功！

