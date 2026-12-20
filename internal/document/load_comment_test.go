package document

import (
	"crypto/sha256"
	"errors"
	"reflect"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// TestLoad_Comments は、読み込みがコメントの一覧を作ることを検証する
// （UT-116 のケース 15・16。根拠: FR-160 / IMP-100, IMP-102, IMP-139。4.172.0）。
//
// 中身の読み方は UT-124、どこに置かれたものを読むかは renderer の UT-233 が見る。ここで見るのは、**Load が、Front
// Matter を含む正規化後のテキストを ParseComments に渡していること**（違うテキストを渡すと、位置がずれて別の所を読む）
// と、どの種類の文書でも空スライスを返すことである。
func TestLoad_Comments(t *testing.T) {
	r := renderer.New()
	dir := t.TempDir()

	t.Run("15: 途中に 1 つ、末尾に 2 つ（YAML の Front Matter・CRLF）", func(t *testing.T) {
		source := crlf(lines(
			"---", "title: a", "---",
			"# T", "", "p1", "",
			`<!-- L6 "p1": 途中 -->`, "",
			"p2", "",
			"<!-- L99: 末尾 1 -->", `<!-- L10 "p2…": 末尾 2`, `2 行目 -->`,
		))
		doc, _ := loadDoc(t, r, dir, "a.md", source)
		want := []Comment{
			{Line: 6, Kind: AnchorText, Quote: "p1", Text: "途中"},
			{Line: 99, Text: "末尾 1"},
			{Line: 10, Kind: AnchorLine, Quote: "p2", Text: "末尾 2\n2 行目"},
		}
		sameComments(t, doc.Comments, want) // 行番号は、書かれたままの値
	})

	// どれも空スライス（nil だと、画面の一覧の走査が止まる。IMP-302）。**図のファイルではコメントを読まない**（FR-160）
	for name, content := range map[string]string{
		"none.md":    "# T\n\np\n\n<!-- TODO -->\n",
		"a.puml":     "@startuml\n<!-- L9: x -->\nA -> B\n@enduml\n",
		"a.mmd":      "graph TD\n\n<!-- L9: x -->\n\nA-->B\n",
		"a.wavedrom": "{ signal: [] }\n\n<!-- L9: x -->\n",
		"a.png":      "<!-- L9: x -->\n",
	} {
		t.Run("16: "+name, func(t *testing.T) {
			doc, _ := loadDoc(t, r, dir, name, content)
			if doc.Comments == nil || len(doc.Comments) != 0 {
				t.Errorf("Comments = %#v, want 空スライス", doc.Comments)
			}
		})
	}
}

// TestDocument_AfterComments は、コメントを書いた後の文書の写しが、描いた本文と鍵を保ち、要約・大きさ・行数・一覧だけを
// 新しくすることを検証する（UT-116 のケース 17。根拠: FR-161, FR-143 / IMP-199。4.178.0）。
//
// 要約を新しくし忘れると、自分の書き込みの監視のイベントで本文を描き直し、鍵や目印を替えると、続けて行った編集モードの
// 操作が黙って戻される。
func TestDocument_AfterComments(t *testing.T) {
	r := renderer.New()
	dir := t.TempDir()
	const source = "# T\n\n- [ ] a\n"
	before, err := Load(r, writeFile(t, dir, "a.md", source), LoadOptions{TextRefs: true})
	if err != nil {
		t.Fatalf("前提: Load がエラーを返した: %v", err)
	}
	was := *before

	raw := []byte(bom + crlf(source+"\n<!-- L1: c -->\n"))
	after, err := before.AfterComments(r, raw)
	if err != nil {
		t.Fatalf("AfterComments がエラーを返した: %v", err)
	}

	sameComments(t, after.Comments, []Comment{{Line: 1, Text: "c"}})
	if after.Digest != sha256.Sum256(raw) || after.Size != int64(len(raw)) || after.LineCount != 5 {
		t.Errorf("Digest・Size = %d・LineCount = %d, want 新しい内容のもの（%d・5）", after.Size, after.LineCount, len(raw))
	}
	// ほかは、どの欄も描いたときのまま
	after.Comments, after.Digest, after.Size, after.LineCount = was.Comments, was.Digest, was.Size, was.LineCount
	if !reflect.DeepEqual(*after, was) {
		t.Errorf("ほかの欄が変わった: %+v\nwant %+v", *after, was)
	}
	if !reflect.DeepEqual(*before, was) {
		t.Errorf("元の文書が変わった: %+v", *before)
	}

	if _, err := before.AfterComments(r, []byte("p\xFF\n")); !errors.Is(err, ErrNotEditable) {
		t.Errorf("不正なバイト列: エラー = %v, want ErrNotEditable", err)
	}
}
