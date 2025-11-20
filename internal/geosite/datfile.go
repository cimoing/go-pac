package geosite

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// DatFileHeader dat 文件头信息
type DatFileHeader struct {
	Version uint32
	Count   uint32
}

// DatFileParser dat 文件解析器
// 注意：v2fly 的 dat 文件使用 protobuf 格式，完整的解析需要 protobuf 定义文件
// 这里提供一个基础的解析框架
type DatFileParser struct {
	filePath string
	data     []byte // 嵌入的数据（如果使用）
}

// NewDatFileParser 创建新的 dat 文件解析器
func NewDatFileParser(filePath string) *DatFileParser {
	return &DatFileParser{
		filePath: filePath,
	}
}

// NewDatFileParserFromData 从内存数据创建 dat 文件解析器
func NewDatFileParserFromData(data []byte) *DatFileParser {
	return &DatFileParser{
		data: data,
	}
}

// NewEmbeddedDatFileParser 创建使用嵌入 dat 文件的解析器
func NewEmbeddedDatFileParser() (*DatFileParser, error) {
	if !HasEmbeddedDatFile() {
		return nil, fmt.Errorf("未找到嵌入的 dat 文件")
	}
	return NewDatFileParserFromData(GetEmbeddedDatFile()), nil
}

// Parse 解析 dat 文件
// 返回: map[列表名称]*DomainList
func (p *DatFileParser) Parse() (map[string]*DomainList, error) {
	var data []byte
	var err error

	// 优先使用内存数据
	if p.data != nil {
		data = p.data
	} else if p.filePath != "" {
		data, err = os.ReadFile(p.filePath)
		if err != nil {
			return nil, fmt.Errorf("读取 dat 文件失败: %w", err)
		}
	} else {
		return nil, fmt.Errorf("未指定 dat 文件路径或数据")
	}

	// 使用 protobuf 解析（调用 datparser.go 中的 parseDatFile）
	return parseDatFile(data)
}

// readHeader 读取文件头（示例实现）
func (p *DatFileParser) readHeader(reader io.Reader) (*DatFileHeader, error) {
	// 这是一个示例实现，实际的 dat 文件格式可能不同
	header := &DatFileHeader{}

	// 尝试读取版本号（4字节）
	if err := binary.Read(reader, binary.LittleEndian, &header.Version); err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("文件为空或格式不正确")
		}
		return nil, err
	}

	// 尝试读取条目数量（4字节）
	if err := binary.Read(reader, binary.LittleEndian, &header.Count); err != nil {
		return nil, err
	}

	return header, nil
}

// ParseWithProtobuf 使用 protobuf 解析 dat 文件
// 这需要导入 v2fly 的 protobuf 定义
// 示例代码（需要实际的 protobuf 定义）:
//
// import "github.com/v2fly/v2ray-core/v4/app/router"
//
// func (p *DatFileParser) ParseWithProtobuf() (map[string]*DomainList, error) {
//     // 读取 protobuf 消息
//     // 解析为 DomainList
//     return nil, nil
// }
func (p *DatFileParser) ParseWithProtobuf() (map[string]*DomainList, error) {
	return nil, fmt.Errorf("protobuf 解析需要导入 v2fly 的 protobuf 定义，请参考 v2fly/v2ray-core 项目")
}

// IsDatFile 检查文件是否是 dat 文件
func IsDatFile(filePath string) bool {
	// 检查文件扩展名
	if len(filePath) < 4 {
		return false
	}
	return filePath[len(filePath)-4:] == ".dat"
}

// LoadDatFileAsText 尝试将 dat 文件作为文本文件加载（用于调试）
// 注意：这通常不会成功，因为 dat 文件是二进制格式
func LoadDatFileAsText(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// 读取前几个字节检查是否是文本
	buf := make([]byte, 1024)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return err
	}

	// 检查是否包含可打印字符
	printable := 0
	for i := 0; i < n; i++ {
		if buf[i] >= 32 && buf[i] < 127 || buf[i] == '\n' || buf[i] == '\r' {
			printable++
		}
	}

	// 如果可打印字符少于 80%，可能是二进制文件
	if float64(printable)/float64(n) < 0.8 {
		return fmt.Errorf("文件似乎是二进制格式，无法作为文本文件读取")
	}

	return nil
}

