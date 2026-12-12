package campus

import "testing"

func TestQuestionValidationAndObjectiveScoring(t *testing.T) {
	qs := []Question{{Kind: "multiple", Prompt: "选择两个正确答案", Options: []string{"正确", "错误", "正确"}, Answer: "c,a", Points: 20}, {Kind: "short", Prompt: "说明理由", Answer: "合理理由", Points: 10}}
	if err := validateQuestions(qs); err != nil {
		t.Fatal(err)
	}
	if qs[0].Answer != "A,C" || qs[0].ID == "" || qs[1].ID == qs[0].ID {
		t.Fatal("question normalization failed")
	}
	for _, tc := range []struct {
		answer string
		want   int
	}{{"C,A", 20}, {"A", 0}, {"A,A,C", 0}, {"A,B,C", 0}, {"", 0}} {
		m := gradeObjective(qs, map[string]string{qs[0].ID: tc.answer})
		if m[qs[0].ID] != tc.want {
			t.Errorf("answer %q got %d", tc.answer, m[qs[0].ID])
		}
		if _, ok := m[qs[1].ID]; ok {
			t.Fatal("subjective question was automatically graded")
		}
	}
	invalid := []Question{{Kind: "single", Prompt: "题干", Options: []string{"一", "二"}, Answer: "C", Points: 10}}
	if validateQuestions(invalid) == nil {
		t.Fatal("out-of-range answer accepted")
	}
	invalid[0].Answer = "A"
	invalid[0].Points = -1
	if validateQuestions(invalid) == nil {
		t.Fatal("negative points accepted")
	}
	if validAnswers(qs, map[string]string{"unknown": "A"}) == nil {
		t.Fatal("unknown question answer accepted")
	}
}
