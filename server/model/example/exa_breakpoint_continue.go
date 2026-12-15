package example

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// file struct, 文件结构体
type ExaFile struct {
	global.GVA_MODEL
	FileName     string         `json:"fileName" gorm:"column:file_name;comment:文件名"`
	FileMd5      string         `json:"fileMd5" gorm:"column:file_md5;comment:文件MD5"`
	FilePath     string         `json:"filePath" gorm:"column:file_path;comment:文件路径"`
	ExaFileChunk []ExaFileChunk `json:"exaFileChunk" gorm:"foreignKey:ExaFileID;references:ID"`
	ChunkTotal   int            `json:"chunkTotal" gorm:"column:chunk_total;comment:切片总数"`
	IsFinish     bool           `json:"isFinish" gorm:"column:is_finish;comment:是否完成"`
}

func (ExaFile) TableName() string {
	return "exa_files"
}

// file chunk struct, 切片结构体
type ExaFileChunk struct {
	global.GVA_MODEL
	ExaFileID       uint   `json:"exaFileID" gorm:"column:exa_file_id;comment:文件ID"`
	FileChunkNumber int    `json:"fileChunkNumber" gorm:"column:file_chunk_number;comment:切片序号"`
	FileChunkPath   string `json:"fileChunkPath" gorm:"column:file_chunk_path;comment:切片路径"`
}

func (ExaFileChunk) TableName() string {
	return "exa_file_chunks"
}
