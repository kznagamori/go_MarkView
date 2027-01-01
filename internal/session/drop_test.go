package session

import (
	"slices"
	"testing"
)

// TestDropPaths は、ドロップで届いたパスから空のものを除くことを検証する（UT-846。根拠: FR-011 / IMP-313。4.339.0。BUG-248）。
func TestDropPaths(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"1 ファイルでないものを落とした（BUG-248 の形）", []string{""}, nil},
		{"2 nil", nil, nil},
		{"2 空の一覧", []string{}, nil},
		{"3 1 つのファイル", []string{"a.md"}, []string{"a.md"}},
		{"4 空に挟まれたディレクトリは 1 つと数える", []string{"", "docs", ""}, []string{"docs"}},
		{"5 順を変えない", []string{"b.md", "", "a.md"}, []string{"b.md", "a.md"}},
		{"6 空白だけの名前は残す", []string{" "}, []string{" "}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.in)

			if got := DropPaths(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("DropPaths(%q) = %q、期待 %q", tt.in, got, tt.want)
			}
			if !slices.Equal(tt.in, before) { // 7 渡した一覧を書き換えない
				t.Errorf("渡した一覧が %q から %q に変わった", before, tt.in)
			}
		})
	}
}
