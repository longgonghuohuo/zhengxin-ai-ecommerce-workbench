package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
)

type productAnalysisEvidence struct {
	Version     string                        `json:"version"`
	ImageURLs   []string                      `json:"imageUrls"`
	ProductInfo string                        `json:"productInfo"`
	Analysis    model.ProductSemanticAnalysis `json:"analysis"`
}

type productAnalysisProofPayload struct {
	Version      string `json:"version"`
	UserID       uint   `json:"userId"`
	OrgID        uint   `json:"orgId"`
	EvidenceHash string `json:"evidenceHash"`
	ExpiresAt    int64  `json:"expiresAt"`
}

func issueProductAnalysisProof(userID, orgID uint, imageURLs []string, productInfo string, analysis model.ProductSemanticAnalysis) (string, error) {
	hash, err := hashProductAnalysisEvidence(imageURLs, productInfo, analysis)
	if err != nil {
		return "", err
	}
	payload := productAnalysisProofPayload{
		Version: productAnalysisVersion, UserID: userID, OrgID: orgID,
		EvidenceHash: hash, ExpiresAt: time.Now().Add(analysisProofTTL).Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("生成产品识别凭证失败: %w", err)
	}
	signature, err := signProductAnalysisProof(raw)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func verifyProductAnalysisProof(proof string, userID, orgID uint, imageURLs []string, productInfo string, analysis model.ProductSemanticAnalysis) error {
	parts := strings.Split(proof, ".")
	if len(parts) != 2 {
		return fmt.Errorf("产品识别凭证缺失或无效，请重新识别产品")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return fmt.Errorf("产品识别凭证无效，请重新识别产品")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("产品识别凭证无效，请重新识别产品")
	}
	expected, err := signProductAnalysisProof(raw)
	if err != nil {
		return err
	}
	if !hmac.Equal(signature, expected) {
		return fmt.Errorf("产品识别结果已被修改，请重新识别产品")
	}

	var payload productAnalysisProofPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("产品识别凭证无效，请重新识别产品")
	}
	if payload.Version != productAnalysisVersion || payload.UserID != userID || payload.OrgID != orgID {
		return fmt.Errorf("产品识别凭证与当前账号或组织不匹配，请重新识别产品")
	}
	if time.Now().Unix() > payload.ExpiresAt {
		return fmt.Errorf("产品识别凭证已过期，请重新识别产品")
	}
	hash, err := hashProductAnalysisEvidence(imageURLs, productInfo, analysis)
	if err != nil {
		return err
	}
	if !hmac.Equal([]byte(payload.EvidenceHash), []byte(hash)) {
		return fmt.Errorf("产品图片、信息或识别结果已变化，请重新识别产品")
	}
	return nil
}

func hashProductAnalysisEvidence(imageURLs []string, productInfo string, analysis model.ProductSemanticAnalysis) (string, error) {
	raw, err := json.Marshal(productAnalysisEvidence{
		Version: productAnalysisVersion, ImageURLs: imageURLs,
		ProductInfo: strings.TrimSpace(productInfo), Analysis: analysis,
	})
	if err != nil {
		return "", fmt.Errorf("序列化产品识别证据失败: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func signProductAnalysisProof(payload []byte) ([]byte, error) {
	key := strings.TrimSpace(global.GVA_CONFIG.JWT.SigningKey)
	if len(key) < 16 {
		return nil, fmt.Errorf("产品识别凭证服务未正确配置")
	}
	mac := hmac.New(sha256.New, []byte("style-clone-product-proof-v1\x00"+key))
	_, _ = mac.Write(payload)
	return mac.Sum(nil), nil
}
