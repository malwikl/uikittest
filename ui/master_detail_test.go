package ui

import (
	"strings"
	"testing"
)

func TestMasterDetailLayoutIsOptIn(t *testing.T) {
	data, err := files.ReadFile("assets/list.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		".ui-master-detail[data-detail-open] > .ui-master { display: none; }",
		"@media (min-width: 62.5rem)",
		".ui-master-detail[data-detail-open]:has(> .ui-master)",
		"--ui-master-width", "--ui-master-detail-height",
		"container: ui-detail / inline-size",
		"height: var(--ui-master-detail-height, auto)",
		"grid-template-rows: minmax(0, 1fr)",
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("master/detail layout missing %q", want)
		}
	}
}
