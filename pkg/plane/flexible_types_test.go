package plane

import (
	"encoding/json"
	"testing"
)

// Plane returns estimate_point as an estimate point UUID for point/category
// estimates, and it may also arrive as a number. Both must decode, and an
// issue must round-trip through JSON (as the output formatter does) unchanged.
func TestIssueEstimatePointDecodesStringOrNumber(t *testing.T) {
	cases := []struct {
		name    string
		field   string // estimate_point JSON, or "" to omit it
		want    string // String() of the decoded value; "" means nil pointer
		encoded string // estimate_point after re-encoding; "" means omitted
	}{
		{"uuid string", `"3dc25664-afa3-49af-a0d1-7e3e32545a37"`,
			"3dc25664-afa3-49af-a0d1-7e3e32545a37", `"3dc25664-afa3-49af-a0d1-7e3e32545a37"`},
		{"integer", `5`, "5", `5`},
		{"fractional", `2.5`, "2.5", `2.5`},
		{"zero", `0`, "0", `0`},
		{"null", `null`, "", ""},
		{"absent", "", "", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := `{"state":"s"}`
			if tc.field != "" {
				payload = `{"state":"s","estimate_point":` + tc.field + `}`
			}
			var issue Issue
			if err := json.Unmarshal([]byte(payload), &issue); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			got := ""
			if issue.EstimatePoint != nil {
				got = issue.EstimatePoint.String()
			}
			if got != tc.want {
				t.Fatalf("decoded %q, want %q", got, tc.want)
			}

			out, err := json.Marshal(issue)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(out, &fields); err != nil {
				t.Fatalf("re-read: %v", err)
			}
			if string(fields["estimate_point"]) != tc.encoded {
				t.Fatalf("re-encoded estimate_point %s, want %s", fields["estimate_point"], tc.encoded)
			}
		})
	}
}

func TestIssueEstimatePointRejectsOtherTypes(t *testing.T) {
	var issue Issue
	if err := json.Unmarshal([]byte(`{"state":"s","estimate_point":{"x":1}}`), &issue); err == nil {
		t.Fatal("expected an error for an object estimate_point")
	}
}

func TestStateOutputFromIssuePrefersExpandedStateName(t *testing.T) {
	issue := Issue{
		State: FlexibleState{
			ID:   "state-1",
			Name: "Done",
		},
		StateName: "Fallback",
	}

	got := StateOutputFromIssue(issue)
	if got.ID != "state-1" {
		t.Fatalf("expected state id state-1, got %q", got.ID)
	}
	if got.Name != "Done" {
		t.Fatalf("expected state name Done, got %q", got.Name)
	}
}

func TestStateOutputFromIssueFallsBackToStateName(t *testing.T) {
	issue := Issue{
		State: FlexibleState{
			ID:   "state-2",
			Name: "",
		},
		StateName: "Todo",
	}

	got := StateOutputFromIssue(issue)
	if got.ID != "state-2" {
		t.Fatalf("expected state id state-2, got %q", got.ID)
	}
	if got.Name != "Todo" {
		t.Fatalf("expected state name Todo, got %q", got.Name)
	}
}
