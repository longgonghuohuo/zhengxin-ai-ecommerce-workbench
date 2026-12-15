package service

import (
	"testing"
)

func TestAssignReferenceIDs(t *testing.T) {
	tests := []struct {
		name       string
		references []uint
		count      int
		want       []*uint
		wantErr    bool
	}{
		{name: "references cycle across seven slots", references: []uint{21, 22}, count: 7, want: uintPointers(21, 22, 21, 22, 21, 22, 21)},
		{name: "empty references produce optional assignments", count: 7, want: make([]*uint, 7)},
		{name: "invalid output count fails", references: []uint{31}, count: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := assignReferenceIDs(tt.references, tt.count)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("assignReferenceIDs(%v, %d) expected error", tt.references, tt.count)
				}
				return
			}
			if err != nil {
				t.Fatalf("assignReferenceIDs(%v, %d) unexpected error: %v", tt.references, tt.count, err)
			}
			if !equalUintPointers(got, tt.want) {
				t.Fatalf("assignReferenceIDs(%v, %d) = %v, want %v", tt.references, tt.count, got, tt.want)
			}
		})
	}
}

func uintPointers(values ...uint) []*uint {
	out := make([]*uint, 0, len(values))
	for _, value := range values {
		copyValue := value
		out = append(out, &copyValue)
	}
	return out
}

func equalUintPointers(left, right []*uint) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] == nil || right[index] == nil {
			if left[index] != nil || right[index] != nil {
				return false
			}
			continue
		}
		if *left[index] != *right[index] {
			return false
		}
	}
	return true
}

func TestAggregateResultStatuses(t *testing.T) {
	tests := []struct {
		name          string
		statuses      []string
		wantStatus    string
		wantSucceeded int
		wantTerminal  bool
		wantErr       bool
	}{
		{name: "all queued", statuses: []string{"queued", "queued", "queued", "queued", "queued"}, wantStatus: "generating"},
		{name: "processing remains active", statuses: []string{"succeeded", "processing", "queued", "queued", "queued"}, wantStatus: "generating", wantSucceeded: 1},
		{name: "all succeeded", statuses: []string{"succeeded", "succeeded", "succeeded", "succeeded", "succeeded"}, wantStatus: "succeeded", wantSucceeded: 5, wantTerminal: true},
		{name: "partial success", statuses: []string{"succeeded", "succeeded", "failed", "failed", "failed"}, wantStatus: "partial_succeeded", wantSucceeded: 2, wantTerminal: true},
		{name: "all failed", statuses: []string{"failed", "failed", "failed", "failed", "failed"}, wantStatus: "failed", wantTerminal: true},
		{name: "unknown status fails", statuses: []string{"succeeded", "mystery"}, wantErr: true},
		{name: "empty fails", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, succeeded, terminal, err := aggregateResultStatuses(tt.statuses)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("aggregateResultStatuses(%v) expected error", tt.statuses)
				}
				return
			}
			if err != nil {
				t.Fatalf("aggregateResultStatuses(%v) unexpected error: %v", tt.statuses, err)
			}
			if status != tt.wantStatus || succeeded != tt.wantSucceeded || terminal != tt.wantTerminal {
				t.Fatalf("aggregateResultStatuses(%v) = (%q, %d, %t), want (%q, %d, %t)", tt.statuses, status, succeeded, terminal, tt.wantStatus, tt.wantSucceeded, tt.wantTerminal)
			}
		})
	}
}

func TestValidateTaskInputRejectsDuplicateAndCrossGroupAssets(t *testing.T) {
	tests := []struct {
		name       string
		products   []uint
		references []uint
	}{
		{name: "duplicate product", products: []uint{1, 1}, references: []uint{2}},
		{name: "duplicate reference", products: []uint{1}, references: []uint{2, 2}},
		{name: "same asset in both groups", products: []uint{1}, references: []uint{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateTaskInput(tt.products, tt.references); err == nil {
				t.Fatalf("validateTaskInput(%v, %v) expected error", tt.products, tt.references)
			}
		})
	}
}
