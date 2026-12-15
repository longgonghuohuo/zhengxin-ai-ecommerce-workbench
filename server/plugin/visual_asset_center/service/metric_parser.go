package service

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	vacResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/response"
)

const metricDateLayout = "2006-01-02"

type parsedMetricRow struct {
	AssetVersionID uint
	Platform       string
	StoreName      string
	ListingID      string
	Placement      string
	StartDate      time.Time
	EndDate        time.Time
	Impressions    int64
	Clicks         int64
	Orders         int64
	GMVCents       int64
	SourceRow      int
	SourceHash     string
	BatchMarker    uint
}

var metricHeaderAliases = map[string]string{
	"asset_version_id": "asset_version_id", "assetversionid": "asset_version_id", "素材版本id": "asset_version_id", "素材版本ID": "asset_version_id",
	"platform": "platform", "平台": "platform",
	"store_name": "store_name", "storename": "store_name", "店铺": "store_name",
	"listing_id": "listing_id", "listingid": "listing_id", "商品标识": "listing_id",
	"placement": "placement", "投放位置": "placement",
	"start_date": "start_date", "startdate": "start_date", "开始日期": "start_date",
	"end_date": "end_date", "enddate": "end_date", "结束日期": "end_date",
	"impressions": "impressions", "曝光量": "impressions",
	"clicks": "clicks", "点击量": "clicks",
	"orders": "orders", "订单量": "orders",
	"gmv": "gmv", "GMV": "gmv",
}

var requiredMetricHeaders = []string{
	"asset_version_id", "platform", "placement", "start_date", "end_date", "impressions", "clicks",
}

func parseMetricCSV(reader io.Reader, batchMarker uint) ([]parsedMetricRow, []vacResponse.MetricRowError) {
	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1
	csvReader.TrimLeadingSpace = true
	records := make([]parsedMetricRow, 0)
	errorsOut := make([]vacResponse.MetricRowError, 0)
	header, err := csvReader.Read()
	if err != nil {
		return records, []vacResponse.MetricRowError{{Row: 1, Message: "读取表头失败: " + err.Error()}}
	}
	columns, headerErr := metricColumns(header)
	if headerErr != nil {
		return records, []vacResponse.MetricRowError{{Row: 1, Message: headerErr.Error()}}
	}
	seen := make(map[string]struct{})
	for rowNumber := 2; ; rowNumber++ {
		record, readErr := csvReader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			errorsOut = append(errorsOut, vacResponse.MetricRowError{Row: rowNumber, Message: "读取行失败: " + readErr.Error()})
			continue
		}
		if blankCSVRow(record) {
			continue
		}
		row, messages := parseMetricRecord(record, columns, rowNumber, batchMarker)
		if len(messages) > 0 {
			errorsOut = append(errorsOut, vacResponse.MetricRowError{Row: rowNumber, Message: strings.Join(messages, "；")})
			continue
		}
		if _, duplicate := seen[row.SourceHash]; duplicate {
			errorsOut = append(errorsOut, vacResponse.MetricRowError{Row: rowNumber, Message: "与本批次前序行重复"})
			continue
		}
		seen[row.SourceHash] = struct{}{}
		records = append(records, row)
	}
	return records, errorsOut
}

func metricColumns(header []string) (map[string]int, error) {
	columns := make(map[string]int, len(header))
	for index, raw := range header {
		normalized := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
		key, ok := metricHeaderAliases[normalized]
		if !ok {
			key, ok = metricHeaderAliases[strings.ToLower(strings.ReplaceAll(normalized, " ", ""))]
		}
		if ok {
			columns[key] = index
		}
	}
	missing := make([]string, 0)
	for _, required := range requiredMetricHeaders {
		if _, ok := columns[required]; !ok {
			missing = append(missing, required)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("缺少必填列: %s", strings.Join(missing, ", "))
	}
	return columns, nil
}

func parseMetricRecord(record []string, columns map[string]int, rowNumber int, batchMarker uint) (parsedMetricRow, []string) {
	value := func(key string) string {
		index, ok := columns[key]
		if !ok || index >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[index])
	}
	messages := make([]string, 0)
	versionID, err := strconv.ParseUint(value("asset_version_id"), 10, 64)
	if err != nil || versionID == 0 {
		messages = append(messages, "素材版本ID无效")
	}
	platform := value("platform")
	if platform == "" {
		messages = append(messages, "平台不能为空")
	}
	placement := value("placement")
	if placement == "" {
		messages = append(messages, "投放位置不能为空")
	}
	startDate, err := time.ParseInLocation(metricDateLayout, value("start_date"), time.Local)
	if err != nil {
		messages = append(messages, "开始日期格式必须为 YYYY-MM-DD")
	}
	endDate, err := time.ParseInLocation(metricDateLayout, value("end_date"), time.Local)
	if err != nil {
		messages = append(messages, "结束日期格式必须为 YYYY-MM-DD")
	} else if !startDate.IsZero() && endDate.Before(startDate) {
		messages = append(messages, "结束日期不能早于开始日期")
	}
	impressions, err := parseNonNegativeInt(value("impressions"))
	if err != nil {
		messages = append(messages, "曝光量必须为非负整数")
	}
	clicks, err := parseNonNegativeInt(value("clicks"))
	if err != nil {
		messages = append(messages, "点击量必须为非负整数")
	}
	if impressions >= 0 && clicks > impressions {
		messages = append(messages, "点击量不能大于曝光量")
	}
	orders, err := parseOptionalNonNegativeInt(value("orders"))
	if err != nil {
		messages = append(messages, "订单量不能为负数且必须为整数")
	}
	gmvCents, err := parseMoneyCents(value("gmv"))
	if err != nil {
		messages = append(messages, "GMV不能为负数且最多保留两位小数")
	}
	row := parsedMetricRow{
		AssetVersionID: uint(versionID), Platform: platform, StoreName: value("store_name"),
		ListingID: value("listing_id"), Placement: placement, StartDate: startDate, EndDate: endDate,
		Impressions: impressions, Clicks: clicks, Orders: orders, GMVCents: gmvCents,
		SourceRow: rowNumber, BatchMarker: batchMarker,
	}
	row.SourceHash = metricRowHash(row)
	return row, messages
}

func parseNonNegativeInt(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return -1, fmt.Errorf("invalid non-negative integer")
	}
	return parsed, nil
}

func parseOptionalNonNegativeInt(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	return parseNonNegativeInt(value)
}

func parseMoneyCents(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	if strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
		return 0, fmt.Errorf("invalid money")
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, fmt.Errorf("invalid money")
	}
	yuan, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || yuan < 0 {
		return 0, fmt.Errorf("invalid money")
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if len(fraction) > 2 {
		return 0, fmt.Errorf("invalid money precision")
	}
	fraction += strings.Repeat("0", 2-len(fraction))
	cents := int64(0)
	if fraction != "" {
		cents, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid money fraction")
		}
	}
	if yuan > (1<<63-1-cents)/100 {
		return 0, fmt.Errorf("money overflow")
	}
	return yuan*100 + cents, nil
}

func metricRowHash(row parsedMetricRow) string {
	canonical := fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s|%d|%d|%d|%d",
		row.AssetVersionID, row.Platform, row.StoreName, row.ListingID, row.Placement,
		row.StartDate.Format(metricDateLayout), row.EndDate.Format(metricDateLayout),
		row.Impressions, row.Clicks, row.Orders, row.GMVCents)
	hash := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(hash[:])
}

func blankCSVRow(record []string) bool {
	for _, value := range record {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}
