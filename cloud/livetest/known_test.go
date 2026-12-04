//go:build live

package livetest

import (
	"strings"
	"testing"
)

func TestApplyKnownFailure(t *testing.T) {
	const known = "security.GetGridEapRule"
	if _, ok := knownUpstreamFailures[known]; !ok {
		t.Fatalf("%s missing from knownUpstreamFailures", known)
	}

	tests := []struct {
		name    string
		op      string
		in      Result
		want    Result
		wantSub string
	}{
		{"unknown fail stays fail", "ap.GetAp", ResultFail, ResultFail, "HTTP 500"},
		{"unknown pass stays pass", "ap.GetAp", ResultPass, ResultPass, ""},
		{"known fail becomes biz", known, ResultFail, ResultBiz, "known upstream failure"},
		{"known pass asks for removal", known, ResultPass, ResultBiz, "now passes"},
		{"known biz stays biz", known, ResultBiz, ResultBiz, "HTTP 500"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			detail := ""
			if tc.in != ResultPass {
				detail = "HTTP 500"
			}
			got, gotDetail := applyKnownFailure(tc.op, tc.in, detail)
			if got != tc.want {
				t.Errorf("result = %s, want %s", got, tc.want)
			}
			if !strings.Contains(gotDetail, tc.wantSub) {
				t.Errorf("detail = %q, want it to contain %q", gotDetail, tc.wantSub)
			}
		})
	}
}
