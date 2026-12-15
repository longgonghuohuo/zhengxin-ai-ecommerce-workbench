package service

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
)

// uctrTolerance 是表内 UCTR 与「点击UV÷曝光UV」允许的偏差。
// 超过这个偏差说明源表口径有问题，必须在确认页里让人看到，而不是悄悄用其中一个。
const uctrTolerance = 0.0005

// smallSampleUV 低于这个曝光量的版本直接标记样本过小。
// 依据：基线 17% 时检出 +5pt 需每组约 985 曝光，300 以下连 +8pt 都很勉强。
const smallSampleUV = 300

// RawRow 是源表一行，已经把合并单元格向下填充过。
type RawRow struct {
	Row          int
	Name         string
	SKU          string
	Window       string
	Label        string
	ImageRef     string
	TrafficSplit float64
	ImpressionPV float64
	ImpressionUV float64
	ClickPV      float64
	ClickUV      float64
	SheetCtr     float64
	SheetUctr    float64
	Feedback     string
	Analysis     string
	NextStep     string
}

// 工作簿列名。
var searchSheetColumns = map[string]string{
	"实验产品简称":          "name",
	"实验产品sku":         "sku",
	"测试时间":            "window",
	"实验版本":            "label",
	"实验图片":            "image",
	"流量配比":            "split",
	"搜索曝光PV":          "impressionPv",
	"曝光UV":            "impressionUv",
	"点击PV":            "clickPv",
	"点击UV":            "clickUv",
	"CTR(点击PV/曝光PV)":  "ctr",
	"UCTR(点击UV/曝光UV)": "uctr",
	"数据反馈":            "feedback",
	"分析":              "analysis",
	"下一步测试的方向":        "nextStep",
}

// AssembleRows 把源表的二维字符串还原成 RawRow。
//
// 源表用合并单元格表达「一轮实验多个版本」：产品名、SKU、测试时间只写在该组第一行，
// 后续行留空。不做向下填充就会把同一轮实验拆成互不相干的孤行。
func AssembleRows(records [][]string) ([]RawRow, error) {
	if len(records) < 2 {
		return nil, fmt.Errorf("表格至少需要表头和一行数据，当前只有 %d 行", len(records))
	}

	index := map[string]int{}
	for i, raw := range records[0] {
		key := normalizeHeader(raw)
		if field, ok := searchSheetColumns[key]; ok {
			index[field] = i
		}
	}
	for _, required := range []string{"label", "impressionUv", "clickUv"} {
		if _, ok := index[required]; !ok {
			return nil, fmt.Errorf("表头缺少必需列，未找到 %s 对应的列（需要「实验版本」「曝光UV」「点击UV」）", required)
		}
	}

	rows := make([]RawRow, 0, len(records)-1)
	var name, sku, window string
	for i, record := range records[1:] {
		get := func(field string) string {
			pos, ok := index[field]
			if !ok || pos >= len(record) {
				return ""
			}
			return strings.TrimSpace(record[pos])
		}

		if v := get("name"); v != "" {
			name = v
		}
		if v := get("sku"); v != "" {
			sku = v
		}
		if v := get("window"); v != "" {
			window = strings.ReplaceAll(v, "\n", "")
		}

		row := RawRow{
			Row:          i + 2,
			Name:         name,
			SKU:          sku,
			Window:       window,
			Label:        get("label"),
			ImageRef:     get("image"),
			TrafficSplit: parseFloat(get("split")),
			ImpressionPV: parseFloat(get("impressionPv")),
			ImpressionUV: parseFloat(get("impressionUv")),
			ClickPV:      parseFloat(get("clickPv")),
			ClickUV:      parseFloat(get("clickUv")),
			SheetCtr:     parseFloat(get("ctr")),
			SheetUctr:    parseFloat(get("uctr")),
			Feedback:     get("feedback"),
			Analysis:     get("analysis"),
			NextStep:     get("nextStep"),
		}
		if row.Label == "" && row.ImpressionUV == 0 && row.ClickUV == 0 {
			continue // 完全空行
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// BuildParsedResult 把 RawRow 汇总成确认页要展示的结构，并产出数据质量问题清单。
//
// 三件事必须在这里完成，且都要留痕：
//  1. 去掉同实验同版本的旧快照；
//  2. 校验表内 UCTR 与复算值是否一致；
//  3. 标记样本过小的版本。
func BuildParsedResult(rows []RawRow) (model.IntakeParsedResult, []model.IntakeIssue) {
	issues := make([]model.IntakeIssue, 0)
	result := model.IntakeParsedResult{SourceRows: len(rows)}

	type groupKey struct{ name, sku, window string }
	order := make([]groupKey, 0)
	grouped := map[groupKey]map[string]RawRow{}
	images := map[string]struct{}{}

	for _, row := range rows {
		key := groupKey{row.Name, row.SKU, row.Window}
		if _, ok := grouped[key]; !ok {
			grouped[key] = map[string]RawRow{}
			order = append(order, key)
		}
		if previous, exists := grouped[key][row.Label]; exists {
			result.DuplicateRows++
			issues = append(issues, model.IntakeIssue{
				Kind: model.IssueDuplicateSnapshot, Row: previous.Row,
				Detail: fmt.Sprintf("「%s」的「%s」在第 %d 行重复出现，按旧快照丢弃，保留第 %d 行", row.Name, row.Label, previous.Row, row.Row),
			})
		}
		grouped[key][row.Label] = row
		if row.ImageRef != "" {
			images[row.ImageRef] = struct{}{}
		}
	}

	result.UniqueImages = len(images)
	result.ExperimentCount = len(order)
	result.Experiments = make([]model.ParsedExperiment, 0, len(order))

	for _, key := range order {
		bucket := grouped[key]
		experiment := model.ParsedExperiment{
			Name: key.name, SKU: key.sku, WindowRaw: key.window,
			Variants: make([]model.ParsedVariant, 0, len(bucket)),
		}
		experiment.WindowStart, experiment.WindowEnd = parseWindow(key.window)

		hasControl := false
		for _, row := range sortedByRow(bucket) {
			role := model.VariantRoleChallenger
			if strings.Contains(row.Label, "对照") {
				role = model.VariantRoleControl
				hasControl = true
			}
			if row.Analysis != "" && experiment.Analysis == "" {
				experiment.Analysis = row.Analysis
			}
			if row.NextStep != "" && experiment.NextStep == "" {
				experiment.NextStep = row.NextStep
			}

			issues = append(issues, validateRow(row)...)
			experiment.Variants = append(experiment.Variants, model.ParsedVariant{
				Row: row.Row, Label: row.Label, Role: role, ImageRef: row.ImageRef,
				TrafficSplit: row.TrafficSplit, ImpressionPV: row.ImpressionPV, ImpressionUV: row.ImpressionUV,
				ClickPV: row.ClickPV, ClickUV: row.ClickUV, SheetUctr: row.SheetUctr, Feedback: row.Feedback,
			})
			result.AnalysisRows++
		}

		if !hasControl {
			issues = append(issues, model.IntakeIssue{
				Kind: model.IssueMissingField, Row: experiment.Variants[0].Row,
				Detail: fmt.Sprintf("「%s」没有对照组，无法做任何比较", key.name),
			})
		}
		result.Experiments = append(result.Experiments, experiment)
	}

	return result, issues
}

func validateRow(row RawRow) []model.IntakeIssue {
	issues := make([]model.IntakeIssue, 0)
	if row.ImpressionUV <= 0 {
		issues = append(issues, model.IntakeIssue{
			Kind: model.IssueMissingField, Row: row.Row,
			Detail: fmt.Sprintf("「%s」曝光 UV 为 %g，该行无法参与判定", row.Label, row.ImpressionUV),
		})
		return issues
	}
	if row.ClickUV > row.ImpressionUV {
		issues = append(issues, model.IntakeIssue{
			Kind: model.IssueMissingField, Row: row.Row,
			Detail: fmt.Sprintf("「%s」点击 UV(%g) 超过曝光 UV(%g)，口径有误", row.Label, row.ClickUV, row.ImpressionUV),
		})
	}
	if row.SheetUctr > 0 {
		recomputed := row.ClickUV / row.ImpressionUV
		if diff := recomputed - row.SheetUctr; diff > uctrTolerance || diff < -uctrTolerance {
			issues = append(issues, model.IntakeIssue{
				Kind: model.IssueUCTRMismatch, Row: row.Row,
				Detail: fmt.Sprintf("「%s」表内 UCTR 为 %.4f，按点击UV÷曝光UV 复算为 %.4f，两者不一致", row.Label, row.SheetUctr, recomputed),
			})
		}
	}
	if row.ImpressionUV < smallSampleUV {
		issues = append(issues, model.IntakeIssue{
			Kind: model.IssueSmallSample, Row: row.Row,
			Detail: fmt.Sprintf("「%s」曝光 UV 仅 %g，低于 %d，这一轮很可能判不出输赢", row.Label, row.ImpressionUV, smallSampleUV),
		})
	}
	return issues
}

func sortedByRow(bucket map[string]RawRow) []RawRow {
	rows := make([]RawRow, 0, len(bucket))
	for _, row := range bucket {
		rows = append(rows, row)
	}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].Row < rows[j-1].Row; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	return rows
}

var windowPattern = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(:\d{2})?)`)

// parseWindow 从「2026-05-07 16:00:00至2026-05-21 16:00:00」这类文本里取起止时间。
// 源表里这一列有换行、有全角字符、也有被截断的，取不到就返回 nil 交给人工补。
func parseWindow(raw string) (*time.Time, *time.Time) {
	matches := windowPattern.FindAllStringSubmatch(raw, -1)
	parse := func(s string) *time.Time {
		for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05"} {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return &t
			}
		}
		return nil
	}
	switch len(matches) {
	case 0:
		return nil, nil
	case 1:
		return parse(matches[0][1]), nil
	default:
		return parse(matches[0][1]), parse(matches[1][1])
	}
}

func normalizeHeader(raw string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\t", "", "（", "(", "）", ")", "／", "/")
	return replacer.Replace(strings.TrimSpace(raw))
}

// parseFloat 解析单元格里的数字。
//
// 必须处理百分号：excelize 的 GetRows 返回的是**格式化后**的值，
// 源表里点击率列拿到的是 "11.75%" 而不是 0.1175。
// 不处理的话 UCTR 对账会静默失效——最坏的那种失效方式：功能看起来在跑，实际一条都不检查。
func parseFloat(raw string) float64 {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if raw == "" {
		return 0
	}

	percent := false
	if strings.HasSuffix(raw, "%") {
		percent = true
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "%"))
	}

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0
	}
	if percent {
		return value / 100
	}
	return value
}

// dispImgPattern 匹配 WPS 的单元格图片公式 =DISPIMG("ID_xxx",1)。
var dispImgPattern = regexp.MustCompile(`"(ID_[0-9A-Fa-f]+)"`)

// ParseWorkbook 读取整个工作簿：优先取名为「搜索主图测试」的表，否则取第一张表。
//
// 返回的第三个值是 WPS 单元格图片 ID 到图片字节的映射。
// WPS 把图片存在 xl/cellimages.xml 里、单元格中只留 DISPIMG 公式，
// excelize 不认这套结构，所以要自己解 zip。
func ParseWorkbook(data []byte) (model.IntakeParsedResult, []model.IntakeIssue, map[string][]byte, error) {
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return model.IntakeParsedResult{}, nil, nil, fmt.Errorf("打开表格失败: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			// 关闭失败不影响已读出的数据，但不能静默吞掉。
			logWarn("关闭表格失败", zap.String("error", closeErr.Error()))
		}
	}()

	sheet := pickSheet(file.GetSheetList())
	if sheet == "" {
		return model.IntakeParsedResult{}, nil, nil, fmt.Errorf("表格里没有可读的工作表")
	}

	records, err := file.GetRows(sheet)
	if err != nil {
		return model.IntakeParsedResult{}, nil, nil, fmt.Errorf("读取工作表 %s 失败: %w", sheet, err)
	}

	// GetRows 不返回公式，单元格图片要单独按坐标取公式。
	if err := fillImageRefs(file, sheet, records); err != nil {
		return model.IntakeParsedResult{}, nil, nil, err
	}

	rows, err := AssembleRows(records)
	if err != nil {
		return model.IntakeParsedResult{}, nil, nil, err
	}

	result, issues := BuildParsedResult(rows)
	media, err := ExtractCellImages(data)
	if err != nil {
		// 图片取不到不阻断数据入库，但必须让人看到。
		issues = append(issues, model.IntakeIssue{
			Kind: model.IssueUnmappedImage, Row: 0,
			Detail: "表格里的图片未能还原: " + err.Error(),
		})
		media = map[string][]byte{}
	}
	for _, experiment := range result.Experiments {
		for _, variant := range experiment.Variants {
			if variant.ImageRef == "" {
				continue
			}
			if _, ok := media[variant.ImageRef]; !ok {
				issues = append(issues, model.IntakeIssue{
					Kind: model.IssueUnmappedImage, Row: variant.Row,
					Detail: fmt.Sprintf("「%s」引用的图片 %s 在文件中找不到对应图片", variant.Label, variant.ImageRef),
				})
			}
		}
	}
	return result, issues, media, nil
}

func pickSheet(sheets []string) string {
	for _, name := range sheets {
		if strings.Contains(name, "搜索主图") {
			return name
		}
	}
	if len(sheets) > 0 {
		return sheets[0]
	}
	return ""
}

func fillImageRefs(file *excelize.File, sheet string, records [][]string) error {
	if len(records) == 0 {
		return nil
	}
	imageCol := -1
	for i, raw := range records[0] {
		if normalizeHeader(raw) == "实验图片" {
			imageCol = i
			break
		}
	}
	if imageCol < 0 {
		return nil
	}
	columnName, err := excelize.ColumnNumberToName(imageCol + 1)
	if err != nil {
		return fmt.Errorf("解析图片列失败: %w", err)
	}
	for rowIndex := 1; rowIndex < len(records); rowIndex++ {
		axis := fmt.Sprintf("%s%d", columnName, rowIndex+1)
		formula, err := file.GetCellFormula(sheet, axis)
		if err != nil {
			return fmt.Errorf("读取单元格 %s 的图片引用失败: %w", axis, err)
		}
		match := dispImgPattern.FindStringSubmatch(formula)
		if match == nil {
			continue
		}
		for len(records[rowIndex]) <= imageCol {
			records[rowIndex] = append(records[rowIndex], "")
		}
		records[rowIndex][imageCol] = match[1]
	}
	return nil
}

type cellImagesDoc struct {
	Images []struct {
		Pic struct {
			NvPicPr struct {
				CNvPr struct {
					Name string `xml:"name,attr"`
				} `xml:"cNvPr"`
			} `xml:"nvPicPr"`
			BlipFill struct {
				Blip struct {
					Embed string `xml:"embed,attr"`
				} `xml:"blip"`
			} `xml:"blipFill"`
		} `xml:"pic"`
	} `xml:"cellImage"`
}

type relationships struct {
	Items []struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	} `xml:"Relationship"`
}

// ExtractCellImages 还原 WPS 单元格图片：DISPIMG 的 ID → 图片字节。
func ExtractCellImages(data []byte) (map[string][]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("读取文件结构失败: %w", err)
	}

	entries := map[string]*zip.File{}
	for _, entry := range reader.File {
		entries[entry.Name] = entry
	}

	cellImagesRaw, err := readZipEntry(entries["xl/cellimages.xml"])
	if err != nil {
		return nil, fmt.Errorf("读取单元格图片索引失败: %w", err)
	}
	if cellImagesRaw == nil {
		return map[string][]byte{}, nil // 不是 WPS 单元格图片格式，属正常情况
	}
	relsRaw, err := readZipEntry(entries["xl/_rels/cellimages.xml.rels"])
	if err != nil {
		return nil, fmt.Errorf("读取单元格图片关系表失败: %w", err)
	}

	var doc cellImagesDoc
	if err := xml.Unmarshal(cellImagesRaw, &doc); err != nil {
		return nil, fmt.Errorf("解析单元格图片索引失败: %w", err)
	}
	var rels relationships
	if err := xml.Unmarshal(relsRaw, &rels); err != nil {
		return nil, fmt.Errorf("解析单元格图片关系表失败: %w", err)
	}
	target := map[string]string{}
	for _, item := range rels.Items {
		target[item.ID] = item.Target
	}

	media := map[string][]byte{}
	for _, image := range doc.Images {
		name := image.Pic.NvPicPr.CNvPr.Name
		path, ok := target[image.Pic.BlipFill.Blip.Embed]
		if name == "" || !ok {
			continue
		}
		content, err := readZipEntry(entries["xl/"+strings.TrimPrefix(path, "/")])
		if err != nil {
			return nil, fmt.Errorf("读取图片 %s 失败: %w", name, err)
		}
		if content != nil {
			media[name] = content
		}
	}
	return media, nil
}

func readZipEntry(entry *zip.File) ([]byte, error) {
	if entry == nil {
		return nil, nil
	}
	handle, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := handle.Close(); closeErr != nil {
			logWarn("关闭压缩条目失败", zap.String("entry", entry.Name), zap.String("error", closeErr.Error()))
		}
	}()
	return io.ReadAll(handle)
}
