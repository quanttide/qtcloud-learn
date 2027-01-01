package domain

import "testing"

func TestAssignmentTypeValidation(t *testing.T) {
	if !IsValidAssignmentType(AssignmentTypePractice) || !IsValidAssignmentType(AssignmentTypeExam) {
		t.Fatal("practice/exam should be valid assignment types")
	}
	if IsValidAssignmentType("其它") || IsValidAssignmentType("") {
		t.Fatal("unknown type must be invalid")
	}
	if got := NormalizeAssignmentType(""); got != AssignmentTypePractice {
		t.Fatalf("empty type = %q, want %q", got, AssignmentTypePractice)
	}
	if got := NormalizeAssignmentType("考试"); got != AssignmentTypeExam {
		t.Fatalf("exam type = %q", got)
	}
}

func TestExamWindowValidation(t *testing.T) {
	cases := []struct {
		name string
		w    ExamWindow
		want bool
	}{
		{"valid", ExamWindow{Open: "2026-12-31T08:00:00Z", Close: "2026-12-31T18:00:00Z"}, true},
		{"equal", ExamWindow{Open: "2026-12-31T08:00:00Z", Close: "2026-12-31T08:00:00Z"}, false},
		{"reversed", ExamWindow{Open: "2026-12-31T18:00:00Z", Close: "2026-12-31T08:00:00Z"}, false},
		{"bad open", ExamWindow{Open: "not-a-time", Close: "2026-12-31T18:00:00Z"}, false},
		{"missing close", ExamWindow{Open: "2026-12-31T08:00:00Z"}, false},
	}
	for _, c := range cases {
		if got := ValidateExamWindow(c.w); got != c.want {
			t.Errorf("%s: ValidateExamWindow = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestExamStepAndStatus(t *testing.T) {
	for _, s := range []string{ExamStepProposal, ExamStepMidterm, ExamStepDelivery, ExamStepRetro} {
		if !IsValidExamStep(s) {
			t.Errorf("step %q should be valid", s)
		}
	}
	if IsValidExamStep("其它") || IsValidExamStep("") {
		t.Error("unknown step must be invalid")
	}
	for _, s := range []string{ExamStatusDraft, ExamStatusOpen, ExamStatusClosed} {
		if !IsValidExamStatus(s) {
			t.Errorf("status %q should be valid", s)
		}
	}
	if IsValidExamStatus("running") || IsValidExamStatus("") {
		t.Error("unknown exam status must be invalid")
	}
}

func TestExamGradeValidation(t *testing.T) {
	passed := []ExamCheck{
		{CriterionID: "c1", Passed: true},
		{CriterionID: "c2", Passed: true},
	}
	failed := []ExamCheck{
		{CriterionID: "c1", Passed: true},
		{CriterionID: "c2", Passed: false, Note: "缺复盘"},
	}
	cases := []struct {
		name       string
		checks     []ExamCheck
		conclusion string
		want       bool
	}{
		{"all passed", passed, ExamConclusionPassed, true},
		{"passed with failed item", failed, ExamConclusionPassed, false},
		{"failed with failed item", failed, ExamConclusionFailed, true},
		{"empty checks", nil, ExamConclusionFailed, false},
		{"bad conclusion", passed, "maybe", false},
		{"missing criterion id", []ExamCheck{{Passed: true}}, ExamConclusionPassed, false},
	}
	for _, c := range cases {
		if got := ValidateExamGrade(c.checks, c.conclusion); got != c.want {
			t.Errorf("%s: ValidateExamGrade = %v, want %v", c.name, got, c.want)
		}
	}
}
