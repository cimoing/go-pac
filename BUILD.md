# 构建说明

## 嵌入 dat 文件

项目支持在构建时自动嵌入 v2fly 的 dat 文件。dat 文件从本地 `assets/dlc.dat` 读取并嵌入到二进制中。

## 构建方式

### 方式 1: 使用批处理脚本（Windows）

```bash
build.bat
```

### 方式 2: 使用 Makefile

```bash
make build
```

### 方式 3: 直接构建

```bash
go build -o go-pac.exe .
```

## 构建流程

1. **读取本地文件** - 从 `assets/dlc.dat` 读取 dat 文件
2. **嵌入到二进制** - 使用 Go 1.16+ 的 `embed` 功能将文件嵌入到二进制中
3. **编译程序** - 生成包含 dat 文件的独立可执行文件

## 准备 dat 文件

如果 `assets/dlc.dat` 文件不存在，需要先下载：

**手动下载：**
1. 访问 [v2fly/domain-list-community Releases](https://github.com/v2fly/domain-list-community/releases/latest/download/dlc.dat)
2. 下载 `dlc.dat` 文件
3. 保存到 `assets/dlc.dat`

**使用下载工具（如果存在）：**
```bash
go run tools/download.go
```

注意：下载工具会将文件保存到 `assets/dlc.dat`。

## 验证嵌入的文件

构建完成后，可以使用测试工具验证嵌入的文件：

```bash
go run tools/test_embedded.go
```

## 注意事项

1. **文件位置** - dat 文件必须位于 `assets/dlc.dat`
2. **文件大小** - dat 文件约 2MB，会增加二进制文件大小
3. **自动嵌入** - 构建时会自动嵌入，无需额外配置
4. **版本控制** - `assets/dlc.dat` 文件可以提交到版本控制系统

## 清理

清理构建生成的文件：

```bash
# Windows
make clean

# 或手动删除
del go-pac.exe
```
