package service

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

type sessionRecord struct {
	session   model.CustomerSession
	tenantID  uint
	userID    uint
	title     string
	preview   string
	updatedAt time.Time
	messages  []model.CustomerChatMessage
}

type promptOwnerKey struct {
	tenantID    uint
	userID      uint
	customerUID string
}

type SessionService struct {
	mu              sync.RWMutex
	sessions        map[string]sessionRecord
	promptSettings  map[promptOwnerKey]map[string]string
	customerService *CustomerService
	model           CustomerModel
	ttl             time.Duration
	now             func() time.Time
}

func NewSessionService(customerService *CustomerService, customerModel CustomerModel, ttl time.Duration) *SessionService {
	if ttl <= 0 {
		ttl = time.Hour
	}
	return &SessionService{
		sessions: make(map[string]sessionRecord), promptSettings: make(map[promptOwnerKey]map[string]string), customerService: customerService,
		model: customerModel, ttl: ttl, now: time.Now,
	}
}

func (s *SessionService) CreateSession(ctx context.Context, scope RequestScope, customerUID, eventID string) (model.CustomerSession, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerSession{}, err
	}
	detail, err := s.customerService.GetCustomerDetail(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerSession{}, err
	}
	eventID = strings.TrimSpace(eventID)
	if eventID != "" {
		if _, err := s.customerService.GetEvidence(ctx, scope, detail.Customer.CustomerUID, eventID); err != nil {
			return model.CustomerSession{}, err
		}
	}
	now := s.now().UTC()
	sessionScope := "customer"
	if eventID != "" {
		sessionScope = "meeting"
	}
	session := model.CustomerSession{
		SessionID: uuid.NewString(), CustomerUID: detail.Customer.CustomerUID,
		EventID: eventID, Scope: sessionScope,
		CreatedAt: now, ExpiresAt: now.Add(s.ttl),
	}
	s.mu.Lock()
	title := "客户近况对谈"
	if sessionScope == "meeting" {
		title = "会议复盘对谈"
	}
	s.sessions[session.SessionID] = sessionRecord{session: session, tenantID: scope.TenantID, userID: scope.UserID, title: title, updatedAt: now, messages: make([]model.CustomerChatMessage, 0)}
	s.mu.Unlock()
	return session, nil
}

func (s *SessionService) AskSession(ctx context.Context, scope RequestScope, ask request.AskCustomerSessionRequest) (model.AIAnswer, error) {
	if err := validateScope(scope); err != nil {
		return model.AIAnswer{}, err
	}
	ask.SessionID = strings.TrimSpace(ask.SessionID)
	ask.Prompt = strings.TrimSpace(ask.Prompt)
	if ask.SessionID == "" || ask.Prompt == "" {
		return model.AIAnswer{}, &ContractError{Kind: ErrorInvalidRequest, Message: "session_id 和问题不能为空", RequestID: scope.RequestID}
	}
	if len([]rune(ask.Prompt)) > 2000 {
		return model.AIAnswer{}, &ContractError{Kind: ErrorInvalidRequest, Message: "问题不能超过 2000 字", RequestID: scope.RequestID}
	}

	record, err := s.getSession(scope, ask.SessionID)
	if err != nil {
		return model.AIAnswer{}, err
	}
	detail, err := s.customerService.GetCustomerDetail(ctx, scope, record.session.CustomerUID)
	if err != nil {
		return model.AIAnswer{}, err
	}
	management, err := s.customerService.GetCustomerManagement(ctx, scope, record.session.CustomerUID)
	if err != nil {
		return model.AIAnswer{}, err
	}
	weekly, err := s.customerService.ListWeeklyFollowUps(ctx, scope, record.session.CustomerUID)
	if err != nil {
		return model.AIAnswer{}, err
	}
	var evidence []model.Evidence
	if record.session.EventID != "" {
		item, evidenceErr := s.customerService.GetEvidence(ctx, scope, record.session.CustomerUID, record.session.EventID)
		if evidenceErr != nil {
			return model.AIAnswer{}, evidenceErr
		}
		evidence = []model.Evidence{item}
	} else {
		evidence, err = s.customerService.SearchEvidence(ctx, scope, record.session.CustomerUID, ask.Prompt, 8)
		if err != nil {
			return model.AIAnswer{}, err
		}
	}
	answer, err := s.model.Generate(ctx, CustomerAIContext{
		Detail: detail, Management: management, Weekly: weekly, Evidence: evidence,
		Scope: record.session.Scope, EventID: record.session.EventID,
	}, ask.Prompt)
	if err != nil {
		return model.AIAnswer{}, err
	}
	answer.SessionID = record.session.SessionID
	answer.CustomerUID = record.session.CustomerUID
	if answer.Citations == nil {
		answer.Citations = make([]model.Citation, 0)
	}
	s.mu.Lock()
	if current, ok := s.sessions[record.session.SessionID]; ok && current.tenantID == scope.TenantID && current.userID == scope.UserID {
		now := s.now().UTC()
		if len(current.messages) == 0 {
			current.title = promptTitle(ask.Prompt)
		}
		current.preview = ask.Prompt
		current.updatedAt = now
		current.messages = append(current.messages,
			model.CustomerChatMessage{Role: "user", Content: ask.Prompt, CreatedAt: now},
			model.CustomerChatMessage{Role: "assistant", Content: answerText(answer), CreatedAt: now},
		)
		s.sessions[record.session.SessionID] = current
	}
	s.mu.Unlock()
	return answer, nil
}

func (s *SessionService) ListCustomerChatHistory(ctx context.Context, scope RequestScope, customerUID string) ([]model.CustomerChatHistoryItem, error) {
	if err := validateScope(scope); err != nil {
		return nil, err
	}
	customerUID = strings.TrimSpace(customerUID)
	if customerUID == "" {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "customer_uid 不能为空", RequestID: scope.RequestID}
	}
	if _, err := s.customerService.GetCustomerDetail(ctx, scope, customerUID); err != nil {
		return nil, err
	}
	items := make([]model.CustomerChatHistoryItem, 0)
	s.mu.RLock()
	for _, record := range s.sessions {
		if record.tenantID != scope.TenantID || record.userID != scope.UserID || record.session.CustomerUID != customerUID || len(record.messages) == 0 {
			continue
		}
		items = append(items, model.CustomerChatHistoryItem{
			SessionID: record.session.SessionID, CustomerUID: record.session.CustomerUID, EventID: record.session.EventID,
			Scope: record.session.Scope, Title: record.title, Preview: record.preview, MessageCount: len(record.messages),
			CreatedAt: record.session.CreatedAt, UpdatedAt: record.updatedAt,
		})
	}
	s.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *SessionService) GetCustomerSessionTranscript(scope RequestScope, sessionID string) (model.CustomerSessionTranscript, error) {
	record, err := s.getOwnedSession(scope, strings.TrimSpace(sessionID))
	if err != nil {
		return model.CustomerSessionTranscript{}, err
	}
	messages := append([]model.CustomerChatMessage(nil), record.messages...)
	return model.CustomerSessionTranscript{Session: record.session, Messages: messages}, nil
}

var defaultPromptShortcuts = []model.CustomerPromptShortcut{
	{Key: "deliverable", Label: "产出物", Prompt: "请基于已确认资料，整理该客户已经完成和仍需交付的产出物。"},
	{Key: "next_week", Label: "下周计划", Prompt: "请基于已确认资料，给出该客户下周最重要的三项行动计划。"},
	{Key: "risk", Label: "风险梳理", Prompt: "请基于已确认资料，梳理当前风险、证据和建议处理顺序。"},
}

func (s *SessionService) GetCustomerPromptSettings(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerPromptSettings, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerPromptSettings{}, err
	}
	customerUID = strings.TrimSpace(customerUID)
	if _, err := s.customerService.GetCustomerDetail(ctx, scope, customerUID); err != nil {
		return model.CustomerPromptSettings{}, err
	}
	key := promptOwnerKey{tenantID: scope.TenantID, userID: scope.UserID, customerUID: customerUID}
	s.mu.RLock()
	overrides := s.promptSettings[key]
	s.mu.RUnlock()
	items := make([]model.CustomerPromptShortcut, 0, len(defaultPromptShortcuts))
	for _, item := range defaultPromptShortcuts {
		copyItem := item
		if value := strings.TrimSpace(overrides[item.Key]); value != "" {
			copyItem.Prompt = value
		}
		items = append(items, copyItem)
	}
	return model.CustomerPromptSettings{CustomerUID: customerUID, Items: items}, nil
}

func (s *SessionService) UpdateCustomerPromptShortcut(ctx context.Context, scope RequestScope, input request.UpdateCustomerPromptShortcutRequest) (model.CustomerPromptSettings, error) {
	input.CustomerUID = strings.TrimSpace(input.CustomerUID)
	input.Key = strings.TrimSpace(input.Key)
	input.Prompt = strings.TrimSpace(input.Prompt)
	if input.Prompt == "" || len([]rune(input.Prompt)) > 2000 {
		return model.CustomerPromptSettings{}, &ContractError{Kind: ErrorInvalidRequest, Message: "提示词需为 1 至 2000 字", RequestID: scope.RequestID}
	}
	valid := false
	for _, item := range defaultPromptShortcuts {
		if item.Key == input.Key {
			valid = true
			break
		}
	}
	if !valid {
		return model.CustomerPromptSettings{}, &ContractError{Kind: ErrorInvalidRequest, Message: "提示词按钮不存在", RequestID: scope.RequestID}
	}
	if _, err := s.GetCustomerPromptSettings(ctx, scope, input.CustomerUID); err != nil {
		return model.CustomerPromptSettings{}, err
	}
	key := promptOwnerKey{tenantID: scope.TenantID, userID: scope.UserID, customerUID: input.CustomerUID}
	s.mu.Lock()
	if s.promptSettings[key] == nil {
		s.promptSettings[key] = make(map[string]string)
	}
	s.promptSettings[key][input.Key] = input.Prompt
	s.mu.Unlock()
	return s.GetCustomerPromptSettings(ctx, scope, input.CustomerUID)
}

func answerText(answer model.AIAnswer) string {
	parts := make([]string, 0, 3)
	for _, value := range []string{answer.Facts, answer.Inferences, answer.Suggestions} {
		if value = strings.TrimSpace(value); value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, "\n\n")
}

func promptTitle(prompt string) string {
	chars := []rune(strings.TrimSpace(prompt))
	if len(chars) > 18 {
		return string(chars[:18]) + "…"
	}
	return string(chars)
}

func (s *SessionService) getSession(scope RequestScope, sessionID string) (sessionRecord, error) {
	record, err := s.getOwnedSession(scope, sessionID)
	if err != nil {
		return sessionRecord{}, err
	}
	if !record.session.ExpiresAt.After(s.now().UTC()) {
		return sessionRecord{}, &ContractError{Kind: ErrorNotFound, Message: "客户对谈会话已过期，请新建对谈后继续", RequestID: scope.RequestID}
	}
	return record, nil
}

func (s *SessionService) getOwnedSession(scope RequestScope, sessionID string) (sessionRecord, error) {
	s.mu.RLock()
	record, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return sessionRecord{}, &ContractError{Kind: ErrorNotFound, Message: "客户对谈会话不存在", RequestID: scope.RequestID}
	}
	if record.tenantID != scope.TenantID || record.userID != scope.UserID {
		return sessionRecord{}, &ContractError{Kind: ErrorSessionScopeMismatch, Message: "客户对谈会话不属于当前租户或用户", RequestID: scope.RequestID}
	}
	return record, nil
}
