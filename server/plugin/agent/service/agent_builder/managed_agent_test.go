package agent_builder

import "testing"

func TestManagedAgentRejectsBlankInstructions(t *testing.T) {
	blank := " \n\t"
	if err := validateManagedInstructions(&blank); err == nil {
		t.Fatal("blank managed instructions must fail before model invocation")
	}
}

func TestManagedInstructionsAllowExactNonEmptyPrompt(t *testing.T) {
	if err := validateManagedInstructions(nil); err == nil {
		t.Fatal("nil instructions accepted")
	}
	prompt := "  分析资料\n"
	if err := validateManagedInstructions(&prompt); err != nil {
		t.Fatal(err)
	}
	if prompt != "  分析资料\n" {
		t.Fatal("prompt unexpectedly changed")
	}
}
