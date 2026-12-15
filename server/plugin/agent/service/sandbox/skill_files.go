package sandbox

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"path"
	"regexp"
	"strings"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// SkillFileInput 一个待写入沙箱的技能文件(避免 sandbox 包反向依赖 agent model)。
type SkillFileInput struct {
	Path    string
	Content string
}

// SkillBaseDir 技能文件在沙箱内的根目录。
// 放在沙箱用户(gem)的可写 HOME 下——根目录 / 不可写(Permission denied)。
const SkillBaseDir = "/home/gem/skills"

var slugRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// Slug 把技能名规整为安全且唯一的目录名。
// ASCII 段做可读前缀(非字母数字/下划线/连字符 → 连字符)，再拼技能名哈希后 8 位保证唯一——
// 否则纯中文名的 ASCII 段全空会塌成同一目录，多个技能互相覆盖文件。
func Slug(name string) string {
	trimmed := strings.TrimSpace(name)
	s := strings.Trim(slugRe.ReplaceAllString(trimmed, "-"), "-")
	if len(s) > 40 {
		s = s[:40]
	}
	h := sha1.Sum([]byte(trimmed))
	suffix := hex.EncodeToString(h[:])[:8]
	if s == "" {
		return suffix // 纯非 ASCII 名：仅哈希
	}
	return s + "-" + suffix
}

// safeRelPath 校验并规整技能文件相对路径：拒绝绝对路径与 .. 穿越，返回清理后的相对路径。
func safeRelPath(p string) (string, bool) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", false
	}
	p = strings.ReplaceAll(p, "\\", "/")
	if strings.HasPrefix(p, "/") {
		return "", false
	}
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	return clean, true
}

// CleanRelPath 导出版：返回清理后的安全相对路径，非法返回空串。
func CleanRelPath(p string) string {
	if rel, ok := safeRelPath(p); ok {
		return rel
	}
	return ""
}

// materialized 记录本进程已写过的(skillSlug|hash)，避免每轮重复写。
var materialized sync.Map

func filesHash(files []SkillFileInput) string {
	h := sha1.New()
	for _, f := range files {
		h.Write([]byte(f.Path))
		h.Write([]byte{0})
		h.Write([]byte(f.Content))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// MaterializeSkillFiles 把某技能的文件写入沙箱 /skills/<slug>/。
// 幂等去重(按 slug+内容哈希)；best-effort：单文件失败只记日志不中断。
// 返回实际就绪的相对路径列表(供拼接调用示例)。
func (c *Client) MaterializeSkillFiles(ctx context.Context, skillName string, files []SkillFileInput) []string {
	slug := Slug(skillName)
	base := SkillBaseDir + "/" + slug
	// 去重键带实例地址：多实例时同一技能要在每个实例各物化一份
	key := c.baseURL + "|" + slug + "|" + filesHash(files)
	_, already := materialized.Load(key)

	var ready []string
	for _, f := range files {
		rel, ok := safeRelPath(f.Path)
		if !ok {
			global.GVA_LOG.Warn("[sandbox] 跳过非法技能文件路径", zap.String("skill", skillName), zap.String("path", f.Path))
			continue
		}
		ready = append(ready, rel)
		if already {
			continue // 已写过：仅回填路径清单
		}
		if err := c.WriteFile(ctx, base+"/"+rel, f.Content); err != nil {
			global.GVA_LOG.Warn("[sandbox] 写入技能文件失败", zap.String("skill", skillName), zap.String("path", rel), zap.Error(err))
		}
	}
	if !already {
		materialized.Store(key, true)
	}
	return ready
}

// SkillDir 返回某技能在沙箱内的根目录路径。
func SkillDir(skillName string) string {
	return SkillBaseDir + "/" + Slug(skillName)
}
