package tui

import (
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/i18n"
)

// The review states a choice's machine value whenever the label is not that
// value. A translated label no longer contains the value as a substring, so
// "contains" was the wrong test: it printed only the label and hid what the
// feature would receive. The rule is equality, not containment.
func TestChoiceReviewPrintsTheMachineValueWheneverTheLabelDiffers(t *testing.T) {
	cases := []struct {
		name  string
		value string
		label string
		want  string
	}{
		{
			name:  "label equals the machine value",
			value: "runtime",
			label: "runtime",
			want:  "runtime",
		},
		{
			name:  "translated label contains the machine value",
			value: "runtime",
			label: "실행 시점 (runtime)",
			want:  "runtime (실행 시점 (runtime))",
		},
		{
			name:  "label does not contain the machine value",
			value: "runtime",
			label: "실행 시점",
			want:  "runtime (실행 시점)",
		},
		{
			name:  "empty machine value is named by its label",
			value: "",
			label: "직접 입력",
			want:  "직접 입력",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form := &formState{choices: map[string]int{"when": 0}}
			field := core.InputField{
				Key:  "when",
				Kind: core.InputChoice,
				Options: []core.InputOption{
					{Value: tc.value, Label: i18n.Raw(tc.label)},
				},
			}
			if got := form.reviewValue(field, testCopy); got != tc.want {
				t.Fatalf("reviewValue = %q, want %q", got, tc.want)
			}
		})
	}
}
