package repository

import "testing"

func TestCommitLabel(t *testing.T) {
	for _, tc := range []struct{ message, want string }{
		{"A subject longer than the old fixed width of 34 bytes", "A subject longer than the old fixed width of 34 bytes"},
		{"履歴の表示が途中で切れる問題を修正\n\nDetails", "履歴の表示が途中で切れる問題を修正"},
		{"Subject\r\n\r\nBody", "Subject"},
		{"Short\n", "Short"},
	} {
		commit := CommitData{shortHash: "abcd1234", message: tc.message}
		if got := commit.Label(); got != "abcd1234 - "+tc.want {
			t.Errorf("label for %q: got %q, want %q", tc.message, got, "abcd1234 - "+tc.want)
		}
	}
}
