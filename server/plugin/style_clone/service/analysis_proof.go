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

const analysisProofTTL = 24 * time.Hour

type analysisEvidenceEnvelope struct {
	Version            string                         `json:"version"`
	ReferenceImageURLs []string                       `json:"referenceImageUrls"`
	Fields             map[string]string              `json:"fields"`
	PerImage           []model.ReferenceImageAnalysis `json:"perImage"`
	ConsensusGenes     []model.ConsensusGene          `json:"consensusGenes"`
	StyleSummary       string                         `json:"styleSummary"`
	RegenPrompt        string                         `json:"regenPrompt"`
}

type analysisProofPayload struct {
	Version      string `json:"version"`
	UserID       uint   `json:"userId"`
	OrgID        uint   `json:"orgId"`
	EvidenceHash string `json:"evidenceHash"`
	ExpiresAt    int64  `json:"expiresAt"`
}

func issueAnalysisProof(userID, orgID uint, imageURLs []string, fields map[string]string, perImage []model.ReferenceImageAnalysis, genes []model.ConsensusGene, styleSummary, regenPrompt string) (string, error) {
	hash, err := hashAnalysisEvidence(imageURLs, fields, perImage, genes, styleSummary, regenPrompt)
	if err != nil {
		return "", err
	}
	payload := analysisProofPayload{
		Version:      multiReferenceAnalysisVersion,
		UserID:       userID,
		OrgID:        orgID,
		EvidenceHash: hash,
		ExpiresAt:    time.Now().Add(analysisProofTTL).Unix(),
	}
	payloadRaw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("生成分析凭证失败: %w", err)
	}
	signature, err := signAnalysisProof(payloadRaw)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payloadRaw) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func verifyAnalysisProof(proof string, userID, orgID uint, imageURLs []string, fields map[string]string, perImage []model.ReferenceImageAnalysis, genes []model.ConsensusGene, styleSummary, regenPrompt string) error {
	parts := strings.Split(proof, ".")
	if len(parts) != 2 {
		return fmt.Errorf("分析凭证缺失或格式无效，请重新联合拆解")
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return fmt.Errorf("分析凭证无效，请重新联合拆解")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("分析凭证无效，请重新联合拆解")
	}
	expectedSignature, err := signAnalysisProof(payloadRaw)
	if err != nil {
		return err
	}
	if !hmac.Equal(signature, expectedSignature) {
		return fmt.Errorf("分析证据已被修改，请重新联合拆解")
	}

	var payload analysisProofPayload
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return fmt.Errorf("分析凭证无效，请重新联合拆解")
	}
	if payload.Version != multiReferenceAnalysisVersion || payload.UserID != userID || payload.OrgID != orgID {
		return fmt.Errorf("分析凭证与当前账号或组织不匹配，请重新联合拆解")
	}
	if time.Now().Unix() > payload.ExpiresAt {
		return fmt.Errorf("分析凭证已过期，请重新联合拆解")
	}
	hash, err := hashAnalysisEvidence(imageURLs, fields, perImage, genes, styleSummary, regenPrompt)
	if err != nil {
		return err
	}
	if !hmac.Equal([]byte(payload.EvidenceHash), []byte(hash)) {
		return fmt.Errorf("分析证据已被修改，请重新联合拆解")
	}
	return nil
}

func hashAnalysisEvidence(imageURLs []string, fields map[string]string, perImage []model.ReferenceImageAnalysis, genes []model.ConsensusGene, styleSummary, regenPrompt string) (string, error) {
	raw, err := json.Marshal(analysisEvidenceEnvelope{
		Version:            multiReferenceAnalysisVersion,
		ReferenceImageURLs: imageURLs,
		Fields:             fields,
		PerImage:           perImage,
		ConsensusGenes:     genes,
		StyleSummary:       styleSummary,
		RegenPrompt:        regenPrompt,
	})
	if err != nil {
		return "", fmt.Errorf("序列化分析证据失败: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func signAnalysisProof(payload []byte) ([]byte, error) {
	key := strings.TrimSpace(global.GVA_CONFIG.JWT.SigningKey)
	if len(key) < 16 {
		return nil, fmt.Errorf("分析凭证服务未正确配置")
	}
	mac := hmac.New(sha256.New, []byte("style-clone-analysis-proof-v2\x00"+key))
	_, _ = mac.Write(payload)
	return mac.Sum(nil), nil
}
