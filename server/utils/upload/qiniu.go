package upload

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"go.uber.org/zap"
)

type Qiniu struct{}

//@author: [piexlmax](https://github.com/piexlmax)
//@author: [ccfish86](https://github.com/ccfish86)
//@author: [SliverHorn](https://github.com/SliverHorn)
//@object: *Qiniu
//@function: UploadFile
//@description: 上传文件
//@param: file *multipart.FileHeader
//@return: string, string, error

func (*Qiniu) UploadFile(file *multipart.FileHeader, pathPrefix ...string) (string, string, error) {
	putPolicy := storage.PutPolicy{Scope: global.GVA_CONFIG.Qiniu.Bucket}
	mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
	upToken := putPolicy.UploadToken(mac)
	cfg := qiniuConfig()
	formUploader := storage.NewFormUploader(cfg)
	ret := storage.PutRet{}
	putExtra := storage.PutExtra{Params: map[string]string{"x:name": "github logo"}}

	f, openError := file.Open()
	if openError != nil {
		global.GVA_LOG.Error("function file.Open() failed", zap.Any("err", openError.Error()))

		return "", "", errors.New("function file.Open() failed, err:" + openError.Error())
	}
	defer f.Close() // 创建文件 defer 关闭
	
	// 生成带路径前缀的文件key
	var fileKey string
	if len(pathPrefix) > 0 && pathPrefix[0] != "" {
		// 确保路径前缀以/结尾
		prefix := pathPrefix[0]
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		fileKey = fmt.Sprintf("%s%d%s", prefix, time.Now().Unix(), file.Filename)
	} else {
		// 如果没有路径前缀，使用原来的逻辑
		fileKey = fmt.Sprintf("%d%s", time.Now().Unix(), file.Filename)
	}
	
	putErr := formUploader.Put(context.Background(), &ret, upToken, fileKey, f, file.Size, &putExtra)
	if putErr != nil {
		global.GVA_LOG.Error("function formUploader.Put() failed", zap.Any("err", putErr.Error()))
		return "", "", errors.New("function formUploader.Put() failed, err:" + putErr.Error())
	}
	return global.GVA_CONFIG.Qiniu.ImgPath + "/" + ret.Key, ret.Key, nil
}


//@author: [piexlmax](https://github.com/piexlmax)
//@author: [ccfish86](https://github.com/ccfish86)
//@author: [SliverHorn](https://github.com/SliverHorn)
//@object: *Qiniu
//@function: DeleteFile
//@description: 删除文件
//@param: key string
//@return: error

func (*Qiniu) DeleteFile(key string) error {
	mac := qbox.NewMac(global.GVA_CONFIG.Qiniu.AccessKey, global.GVA_CONFIG.Qiniu.SecretKey)
	cfg := qiniuConfig()
	bucketManager := storage.NewBucketManager(mac, cfg)
	if err := bucketManager.Delete(global.GVA_CONFIG.Qiniu.Bucket, key); err != nil {
		global.GVA_LOG.Error("function bucketManager.Delete() failed", zap.Any("err", err.Error()))
		return errors.New("function bucketManager.Delete() failed, err:" + err.Error())
	}
	return nil
}

//@author: [SliverHorn](https://github.com/SliverHorn)
//@object: *Qiniu
//@function: qiniuConfig
//@description: 根据配置文件进行返回七牛云的配置
//@return: *storage.Config

func qiniuConfig() *storage.Config {
	cfg := storage.Config{
		UseHTTPS:      global.GVA_CONFIG.Qiniu.UseHTTPS,
		UseCdnDomains: global.GVA_CONFIG.Qiniu.UseCdnDomains,
	}
	// 根据配置文件初始化空间对应的机房。
	//
	// 这里刻意做大小写不敏感匹配：配置里写 ZoneHuaDong / ZoneHuadong / zonehuadong 都能命中。
	// 原因是这个 switch 曾经严格区分大小写，而示例配置里写的是 ZoneHuaDong（大写 D），
	// 两边对不上导致 cfg.Zone 恒为 nil —— SDK 会退化成自动查询区域，
	// 表现为「有时能传、有时超时」，是最难排查的那类静默故障。
	switch strings.ToLower(strings.TrimSpace(global.GVA_CONFIG.Qiniu.Zone)) {
	case "zonehuadong":
		cfg.Zone = &storage.ZoneHuadong
	case "zonehuabei":
		cfg.Zone = &storage.ZoneHuabei
	case "zonehuanan":
		cfg.Zone = &storage.ZoneHuanan
	case "zonebeimei":
		cfg.Zone = &storage.ZoneBeimei
	case "zonexinjiapo":
		cfg.Zone = &storage.ZoneXinjiapo
	default:
		// 留痕：不认识的 zone 会让 SDK 走自动探测，行为不稳定，必须让人看得见。
		if z := strings.TrimSpace(global.GVA_CONFIG.Qiniu.Zone); z != "" {
			global.GVA_LOG.Warn("[七牛] 无法识别的 zone，将由 SDK 自动探测区域（可能不稳定）",
				zap.String("zone", z),
				zap.String("可选值", "ZoneHuadong/ZoneHuabei/ZoneHuanan/ZoneBeimei/ZoneXinjiapo"))
		}
	}
	return &cfg
}
