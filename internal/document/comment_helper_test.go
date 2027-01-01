package document

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// comment_helper_test.go は、コメントのテスト（UT-123〜UT-131。4.172.0）が共に使う道具を持つ。

// spliceAll は raw に ch を前から順に当てた内容を返す（後の Patch の位置は、前の Patch を当てた後の内容の上。IMP-106）。
//
// **テストの側で切り貼りする。** Change.Apply を使うと、Plan の返した位置の誤りと Apply の誤りが打ち消し合いうる。
func spliceAll(t *testing.T, raw []byte, ch Change) []byte {
	t.Helper()

	out := append([]byte(nil), raw...)
	for _, p := range ch {
		out = splice(t, out, p)
	}
	return out
}

// lines は行を LF でつなぎ、最後にも LF を付けた文書を返す。
func lines(l ...string) string {
	return strings.Join(l, "\n") + "\n"
}

// crlf は LF の文書を CRLF にする。
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// readComments は raw を解き直し、コメントの一覧を返す。
//
// **Load と同じ手順**（正規化 → Locate → ParseComments。IMP-100）を、テストの側で行う。
func readComments(t *testing.T, r *renderer.Renderer, raw string) []Comment {
	t.Helper()

	text, replaced := Normalize([]byte(raw))
	if replaced {
		t.Fatalf("前提: 不正なバイト列を含む文書: %q", raw)
	}
	locs, err := r.Locate(text)
	if err != nil {
		t.Fatalf("前提: Locate がエラーを返した: %v", err)
	}
	list, _ := ParseComments(text, locs.Comments)
	return list
}

// sameComments は、コメントの一覧が期待のとおりかを見る（nil と空のスライスを区別しない）。
func sameComments(t *testing.T, got, want []Comment) {
	t.Helper()

	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("コメントの一覧 = %+v\nwant %+v", got, want)
	}
}

// checkInverse は、ch の結果に ch の Inverse を当てると元の内容へ戻るかを見る（FR-144。1 回で全部戻る）。
func checkInverse(t *testing.T, raw []byte, ch Change) {
	t.Helper()

	after := spliceAll(t, raw, ch)
	if back := spliceAll(t, after, ch.Inverse()); string(back) != string(raw) {
		t.Errorf("Inverse を当てた結果 = %q, want 元の内容 %q", back, raw)
	}
}
