package example

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	exampleModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example"
	"gorm.io/gorm"
)

func TestUploadFileReturnsGeneratedID(t *testing.T) {
	originalDB := global.GVA_DB
	originalConfig := global.GVA_CONFIG
	t.Cleanup(func() {
		global.GVA_DB = originalDB
		global.GVA_CONFIG = originalConfig
	})

	db, err := gorm.Open(sqlite.Open("file:upload-id-test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&exampleModel.ExaFileUploadAndDownload{}); err != nil {
		t.Fatalf("迁移上传记录表失败: %v", err)
	}
	if err := db.Callback().Create().Before("gorm:create").Register(
		"test:assign-generated-id",
		func(tx *gorm.DB) {
			tx.Statement.SetColumn("ID", uint(42))
		},
	); err != nil {
		t.Fatalf("注册测试 ID 回填回调失败: %v", err)
	}
	global.GVA_DB = db
	global.GVA_CONFIG.System.OssType = "local"
	global.GVA_CONFIG.Local.Path = "/uploads"
	global.GVA_CONFIG.Local.StorePath = t.TempDir()

	header := newTestFileHeader(t, "return-id.txt", []byte("return generated id"))
	saved, err := (&FileUploadAndDownloadService{}).UploadFile(header, "0", 0)
	if err != nil {
		t.Fatalf("上传文件失败: %v", err)
	}
	if saved.ID == 0 {
		t.Fatalf("UploadFile() 返回 ID=0，期望返回数据库生成的非零 ID")
	}
}

func newTestFileHeader(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("创建测试文件字段失败: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 multipart writer 失败: %v", err)
	}

	req := httptest.NewRequest("POST", "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatalf("解析测试 multipart 请求失败: %v", err)
	}
	_, header, err := req.FormFile("file")
	if err != nil {
		t.Fatalf("读取测试文件头失败: %v", err)
	}
	return header
}
