package service

import (
	"math"
	"reflect"
	"testing"
)

func TestAssignReferenceIDs(t *testing.T) {
	tests := []struct {
		name       string
		references []uint
		count      int
		want       []uint
		wantErr    bool
	}{
		{name: "five references map one to one", references: []uint{11, 12, 13, 14, 15}, count: 5, want: []uint{11, 12, 13, 14, 15}},
		{name: "two references cycle across five slots", references: []uint{21, 22}, count: 5, want: []uint{21, 22, 21, 22, 21}},
		{name: "empty references fail", count: 5, wantErr: true},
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
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("assignReferenceIDs(%v, %d) = %v, want %v", tt.references, tt.count, got, tt.want)
			}
		})
	}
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

func TestOutputSizeForReferencePreservesBenchmarkRatio(t *testing.T) {
	tests := []struct {
		name       string
		width      int
		height     int
		wantWidth  int
		wantHeight int
	}{
		{name: "square", width: 800, height: 800, wantWidth: 1024, wantHeight: 1024},
		{name: "portrait two by three", width: 800, height: 1200, wantWidth: 1024, wantHeight: 1536},
		{name: "landscape three by two", width: 1200, height: 800, wantWidth: 1536, wantHeight: 1024},
		{name: "portrait four by five", width: 800, height: 1000, wantWidth: 1024, wantHeight: 1280},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height, err := outputSizeForReference(tt.width, tt.height)
			if err != nil {
				t.Fatalf("outputSizeForReference() unexpected error: %v", err)
			}
			if width != tt.wantWidth || height != tt.wantHeight {
				t.Fatalf("outputSizeForReference(%d, %d) = %dx%d, want %dx%d", tt.width, tt.height, width, height, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

func TestOutputSizeForReferenceKeepsNonStandardRatioWithinTolerance(t *testing.T) {
	width, height, err := outputSizeForReference(800, 1100)
	if err != nil {
		t.Fatalf("outputSizeForReference() unexpected error: %v", err)
	}
	wantRatio := 800.0 / 1100.0
	gotRatio := float64(width) / float64(height)
	if relativeRatioDifference(gotRatio, wantRatio) > outputAspectRatioTolerance {
		t.Fatalf("output ratio %.6f differs from reference %.6f", gotRatio, wantRatio)
	}
	if width%16 != 0 || height%16 != 0 {
		t.Fatalf("output size %dx%d must use 16-pixel increments", width, height)
	}
}

func TestValidateImageDimensionsRejectsWrongProviderRatio(t *testing.T) {
	if err := validateImageDimensions(1024, 1024, 800, 800); err != nil {
		t.Fatalf("validateImageDimensions() rejected matching square ratio: %v", err)
	}
	if err := validateImageDimensions(1092, 1440, 1024, 1536); err == nil {
		t.Fatal("validateImageDimensions() accepted provider output with wrong ratio")
	}
	if difference := relativeRatioDifference(1092.0/1440.0, 1024.0/1536.0); math.Abs(difference-0.1375) > 0.0001 {
		t.Fatalf("relativeRatioDifference() = %.6f, want 0.1375", difference)
	}
}
