package geosite

var embeddedDatFile []byte

// SetEmbeddedDatFile 设置嵌入的 dat 文件数据（由 main 包调用）
func SetEmbeddedDatFile(data []byte) {
	embeddedDatFile = data
}

// GetEmbeddedDatFile 获取嵌入的 dat 文件数据
func GetEmbeddedDatFile() []byte {
	return embeddedDatFile
}

// HasEmbeddedDatFile 检查是否有嵌入的 dat 文件
func HasEmbeddedDatFile() bool {
	return len(embeddedDatFile) > 0
}
