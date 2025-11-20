# Go PAC 生成器

根据配置的域名自动生成 PAC (Proxy Auto-Config) 文件。

## 功能特性

1. ✅ **黑名单/白名单支持** - 可同时设置黑名单和白名单域名
2. ✅ **多级域名匹配** - 从右向左多级匹配（如 `.com`, `example.com`）
3. ✅ **请求参数配置** - 可通过 HTTP 请求参数动态配置代理
4. ✅ **多配置支持** - 支持多个配置，通过参数切换
5. ✅ **v2fly 域名列表支持** - 支持解析和使用 [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) 项目的域名配置文件
6. ✅ **dat 文件解析框架** - 提供 dat 文件解析的基础框架（需要 protobuf 定义）
7. ✅ **嵌入 dat 文件** - 构建时自动嵌入 `assets/dlc.dat` 文件到二进制中
8. ✅ **geosite 命令** - 支持通过命令行查询 geosite 域名列表
9. ✅ **pac 命令** - 支持通过命令行生成并输出 PAC 文件内容

## 快速开始

### 安装依赖

```bash
go mod download
```

### 构建项目

项目会直接使用 `assets/dlc.dat` 文件并嵌入到二进制中。

**使用 Makefile（推荐）：**
```bash
make build
```

**使用批处理脚本（Windows）：**
```bash
build.bat
```

**直接构建：**
```bash
go build -o go-pac.exe .
```

**注意：** 确保 `assets/dlc.dat` 文件存在。如果文件不存在，可以从 [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community/releases/latest/download/dlc.dat) 下载并保存到 `assets/dlc.dat`。

### 运行服务

**直接运行：**
```bash
go run main.go
```

**运行编译后的程序：**
```bash
./go-pac.exe
```

或指定端口和配置文件：

```bash
go run main.go -port 8080 -config config.yaml
```

### geosite 命令

查询 geosite 域名列表（使用嵌入的 dat 文件）：

```bash
# 基本用法
go-pac.exe geosite -name google

# 带属性的查询
go-pac.exe geosite -name google@ads

# 查询其他 geosite
go-pac.exe geosite -name cn

# 输出示例
找到 150 个域名

google.com
google.cn
google.co.jp
...
```

**参数说明：**
- `-name`: geosite 名称，格式为 `name` 或 `name@attr`（不需要 geosite: 前缀）

**注意：** geosite 命令使用嵌入在二进制文件中的 `assets/dlc.dat` 文件，无需额外的配置文件或 data 目录。

### pac 命令

生成并输出 PAC 文件内容（使用配置文件）：

```bash
# 基本用法（自动使用第一个配置）
go-pac.exe pac -config config.yaml

# 指定配置名称
go-pac.exe pac -config config.yaml -name default

# 使用其他配置
go-pac.exe pac -config config.yaml -name office

# 输出 PAC 内容到文件
go-pac.exe pac -config config.yaml -name default > proxy.pac
```

**参数说明：**
- `-config`: 配置文件路径（默认: `config.yaml`）
- `-name`: 配置名称（可选，如果配置文件中只有一个配置则自动使用）

**示例输出：**
```javascript
function FindProxyForURL(url, host) {
    // 提取域名
    var domain = host;
    ...
    return "PROXY 127.0.0.1:8080";
}
```

**注意：** pac 命令会加载配置文件并解析其中的 v2fly 域名列表（如果配置了），然后生成完整的 PAC 文件内容输出到标准输出。

### 访问 PAC 文件

```
http://localhost:8080/pac
```

## 使用方式

### 1. 使用默认配置

```
http://localhost:8080/pac
```

### 2. 指定配置名称

```
http://localhost:8080/pac?config=office
```

### 3. 通过请求参数配置代理

```
http://localhost:8080/pac?proxy=PROXY%20127.0.0.1:8080
```

### 4. 通过请求参数配置域名列表

```
http://localhost:8080/pac?whitelist=github.com,google.com&blacklist=ads.com,.ad
```

### 5. 组合使用

```
http://localhost:8080/pac?config=default&proxy=SOCKS5%20127.0.0.1:1080&whitelist=github.com
```

## 请求参数说明

| 参数 | 说明 | 示例 |
|------|------|------|
| `config` | 配置名称 | `config=office` |
| `proxy` | 代理地址 | `proxy=PROXY%20127.0.0.1:8080` |
| `whitelist` | 白名单域名（逗号分隔） | `whitelist=github.com,google.com` |
| `blacklist` | 黑名单域名（逗号分隔） | `blacklist=ads.com,.ad` |

## 域名匹配规则

### 从右向左多级匹配

- `example.com` 匹配 `.com` 和 `example.com`
- `www.example.com` 匹配 `.com`、`example.com` 和 `www.example.com`
- `sub.www.example.com` 匹配 `.com`、`example.com`、`www.example.com` 和 `sub.www.example.com`

### 匹配优先级

1. **黑名单优先** - 如果域名在黑名单中，使用代理
2. **白名单次之** - 如果域名在白名单中，直连
3. **默认行为**：
   - 只有白名单：不在白名单中则使用代理
   - 只有黑名单：不在黑名单中则直连
   - 两者都有：默认直连，黑名单走代理，白名单直连

## 配置文件格式

配置文件使用 YAML 格式：

```yaml
- name: default
  proxy: "PROXY 127.0.0.1:8080"
  whitelist:
    - "example.com"
    - ".local"
  blacklist:
    - "ads.com"
    - ".ad"
```

### 使用 v2fly 域名列表

支持使用 [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community) 项目的域名配置文件：

```yaml
- name: v2fly_example
  proxy: "PROXY 127.0.0.1:8080"
  v2fly_data_dir: "./domain-list-community/data"  # v2fly data 目录路径
  v2fly_whitelist:
    - "geosite:cn"              # 中国大陆域名列表
    - "geosite:private"         # 私有网络域名
    - "geosite:google@ads"      # Google 的广告域名（带属性）
  v2fly_blacklist:
    - "geosite:category-ads-all" # 广告域名列表
  whitelist: []  # 可以同时使用普通白名单
  blacklist: []  # 可以同时使用普通黑名单
```

#### 准备工作

1. 克隆 v2fly/domain-list-community 项目：
```bash
git clone https://github.com/v2fly/domain-list-community.git
```

2. 在配置文件中设置 `v2fly_data_dir` 指向 `data` 目录：
```yaml
v2fly_data_dir: "./domain-list-community/data"
```

#### 支持的 geosite 格式

- `geosite:cn` - 使用 `cn` 文件中的所有域名
- `geosite:google@ads` - 使用 `google` 文件中带有 `@ads` 属性的域名
- `geosite:category-ads-all` - 使用分类域名列表

#### 域名配置文件格式支持

v2fly 域名配置文件支持以下格式：

- `domain:example.com @attr1 @attr2` - 域名规则（支持属性）
- `keyword:example` - 关键字匹配
- `regexp:www\.example\.com$` - 正则表达式匹配
- `full:www.example.com` - 完全匹配
- `include:another-file` - 包含其他文件
- `# 注释` - 注释行

#### dat 文件支持

项目提供了 dat 文件解析的基础框架。由于 dat 文件使用 protobuf 格式，完整的解析需要 v2fly 的 protobuf 定义文件。目前建议使用文本格式的域名配置文件（`data` 目录下的文件）。

**嵌入 dat 文件：**

项目会在构建时自动将 `assets/dlc.dat` 文件嵌入到二进制中。这样构建后的程序就包含了完整的域名列表数据，无需额外的文件。

**使用嵌入的 dat 文件：**

```go
import "go-pac/internal/geosite"

// 检查是否有嵌入的 dat 文件
if geosite.HasEmbeddedDatFile() {
    // 使用嵌入的文件
    loader := geosite.NewLoader("")
    domainList, err := loader.LoadEmbeddedDatFile()
    // ...
}
```

**获取 dat 文件：**

如果 `assets/dlc.dat` 文件不存在，可以从以下地址下载：

```
https://github.com/v2fly/domain-list-community/releases/latest/download/dlc.dat
```

下载后保存到 `assets/dlc.dat` 即可。

## 代理格式

支持的代理格式：

- `PROXY host:port` - HTTP 代理
- `SOCKS host:port` - SOCKS 代理
- `SOCKS5 host:port` - SOCKS5 代理

## 健康检查

```
http://localhost:8080/health
```

返回所有可用的配置名称。

## 示例

### 示例 1: 广告拦截

```bash
curl "http://localhost:8080/pac?config=adblock"
```

### 示例 2: 自定义代理和白名单

```bash
curl "http://localhost:8080/pac?proxy=PROXY%20127.0.0.1:8080&whitelist=github.com,stackoverflow.com"
```

### 示例 3: 仅黑名单模式

```bash
curl "http://localhost:8080/pac?blacklist=.ad,ads.com,tracking.com&proxy=SOCKS5%20127.0.0.1:1080"
```

## 项目结构

```
go-pac/
├── main.go                 # 主程序入口
├── go.mod                  # Go 模块文件
├── config.yaml             # 配置文件示例
├── README.md               # 说明文档
├── Makefile                # Make 构建脚本
├── build.bat               # Windows 构建脚本
└── internal/
    ├── config/             # 配置管理
    │   └── config.go
    ├── pac/                # PAC 生成
    │   ├── generator.go
    │   └── matcher.go
    ├── handler/            # HTTP 处理器
    │   └── handler.go
    └── geosite/            # geosite 域名列表解析
        ├── parser.go       # 域名配置文件解析器
        ├── loader.go       # 域名列表加载器
        ├── datfile.go      # dat 文件解析器（框架）
        └── embedded.go     # 嵌入的 dat 文件管理
└── assets/                 # 资源文件目录
    └── dlc.dat             # v2fly dat 文件（构建时嵌入）
└── tools/                  # 构建工具
    ├── download.go         # 下载 dat 文件工具（可选）
    └── test_embedded.go   # 测试嵌入文件工具
```

## License

MIT

