package document

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// UT-131: コメントの判断。根拠: FR-140, FR-143, FR-144, FR-145, FR-160, FR-161, FR-162, FR-163, NFR-030 / IMP-109, IMP-139,
// IMP-108（4.172.0。色と完了の指示は 4.187.0）。
//
// 断りが無ければ、Loaded(doc, false) を呼んだ状態（編集モードではない）から始める。呼び出し側（desktop/comment.go）は
// ここでは見ない（UT-002, IMP-199）。

// sessionDoc は、タスク・表・コードブロックと、途中の a と末尾の b のコメントを持つ文書（19 行）。
var sessionDoc = lines(
	"- [ ] task", //  1
	"",
	"p1", //  3
	"",
	`<!-- L3 "p1": a -->`, //  5
	"",
	"p2", //  7
	"",
	"| h |", //  9
	"| - |",
	"| 1 |",
	"",
	"```go", // 13
	"x",
	"```",
	"",
	"p3", // 17
	"",
	`<!-- L17 "p3": b -->`, // 19
)

// sessionDone は、sessionDoc の末尾の b を完了にしたもの。sessionDoneA は、途中の a を完了にしたもの（4.187.0）。
var (
	sessionDone  = strings.Replace(sessionDoc, `L17 "p3"`, `L17 [done] "p3"`, 1)
	sessionDoneA = strings.Replace(sessionDoc, `L3 "p1"`, `L3 [done] "p1"`, 1)
)

// commentOps はコメントの 7 つの指示を返す。どれも、sessionDoc に対して書ける中身である（OpDeleteDoneComments だけは、
// 完了したものがある sessionDone に対して）。
func commentOps(rev uint64) map[string]Op {
	return map[string]Op{
		"OpAddComment":         {Kind: OpAddComment, Comment: Comment{Line: 7, Text: "n"}, CommentRev: rev},
		"OpUpdateComment":      {Kind: OpUpdateComment, Index: 1, Comment: Comment{Line: 17, Kind: AnchorText, Quote: "p3", Text: "b2"}, CommentRev: rev},
		"OpDeleteComment":      {Kind: OpDeleteComment, Index: 0, CommentRev: rev},
		"OpMoveComments":       {Kind: OpMoveComments, Lines: []int{3, 17}, CommentRev: rev},
		"OpDeleteAllComments":  {Kind: OpDeleteAllComments, CommentRev: rev},
		"OpMarkComment":        {Kind: OpMarkComment, Index: 1, Comment: Comment{Color: ColorRed, Done: true}, CommentRev: rev},
		"OpDeleteDoneComments": {Kind: OpDeleteDoneComments, CommentRev: rev},
	}
}

// viewing は name のファイルを content で作って読み、表示しただけ（編集モードではない）のセッションを返す。
func viewing(t *testing.T, r *renderer.Renderer, name, content string, opts LoadOptions) (*EditSession, *Document, string) {
	t.Helper()

	p := writeFile(t, t.TempDir(), name, content)
	doc, err := Load(r, p, opts)
	if err != nil {
		t.Fatalf("前提: Load がエラーを返した: %v", err)
	}
	s := &EditSession{}
	s.Loaded(doc, false)
	return s, doc, p
}

// undoable は、いまのファイルの内容に対して取り消せるものがあるかを返す（Markdown）。
func undoable(t *testing.T, s *EditSession, r *renderer.Renderer, path string) bool {
	t.Helper()

	_, changed, err := planMD(s, r, readRaw(t, path), Op{Kind: OpUndo})
	if err != nil {
		t.Fatalf("取り消しの Plan がエラーを返した: %v", err)
	}
	return changed
}

// TestEditSession_CommentCheck は、コメントを書けるかと、指示が有効かの判断を検証する（UT-131 のケース 1〜7）。
//
// **ケース 3〜7 は組で意味を持つ**（31 章の IMPORTANT）。6 を落とすと、編集モードの約束（始めていなければ本文は
// 変わらない。FR-140）が、コメントペインを出しただけで崩れる。
func TestEditSession_CommentCheck(t *testing.T) {
	r := renderer.New()

	t.Run("1: コメントを書けないもの", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		if s.CanComment(nil, true, true) {
			t.Error("文書が nil なのに CanComment が真")
		}
		if s.CanComment(doc, false, true) {
			t.Error("画面が文書を表示していないのに CanComment が真")
		}
		if s.CanComment(doc, true, false) {
			t.Error("コメントペインを出していないのに CanComment が真")
		}

		for name, content := range map[string]string{
			"a.puml":     "@startuml\nA -> B\n@enduml\n",
			"a.mmd":      "graph TD\nA-->B\n",
			"a.wavedrom": "{ signal: [] }\n",
			"a.png":      "x",
			"invalid.md": "p\xFF\n",
		} {
			s, doc, _ := viewing(t, r, name, content, LoadOptions{})
			if s.CanComment(doc, true, true) {
				t.Errorf("%s で CanComment が真", name)
			}
		}

		s.Removed()
		if s.CanComment(doc, true, true) {
			t.Error("削除された後なのに CanComment が真")
		}
	})

	t.Run("2: Markdown で、ペインを出していれば、編集モードでなくても書ける", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		if s.On() {
			t.Fatal("前提: 編集モードになっている")
		}
		if !s.CanComment(doc, true, true) {
			t.Error("CanComment が偽")
		}
	})

	t.Run("3: コメントの 7 つの Check", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		for name, op := range commentOps(s.CommentRev()) {
			if err := s.Check(doc, true, true, op); err != nil {
				t.Errorf("%s: Check のエラー = %v, want nil", name, err)
			}
		}
	})

	t.Run("4: 一覧の版が違う", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Loaded(doc, false) // もう 1 度読む（1 つ小さい版を、0 と別の値にする）
		rev := s.CommentRev()
		if rev < 2 {
			t.Fatalf("CommentRev = %d, want 2 以上", rev)
		}
		for _, bad := range []uint64{rev - 1, rev + 1, 0} {
			for name, op := range commentOps(bad) {
				if err := s.Check(doc, true, true, op); !errors.Is(err, ErrStale) {
					t.Errorf("%s（版 %d）: Check のエラー = %v, want ErrStale", name, bad, err)
				}
			}
		}
	})

	t.Run("5: ペインを隠している", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		for _, mode := range []string{"編集モードでない", "編集モードの間"} {
			for name, op := range commentOps(s.CommentRev()) {
				if err := s.Check(doc, true, false, op); !errors.Is(err, ErrStale) {
					t.Errorf("%s・%s: Check のエラー = %v, want ErrStale", mode, name, err)
				}
			}
			// 2 周目は編集モードの間。**始められなければ、1 周目と同じものを見るだけになる**
			if mode == "編集モードでない" && !s.Start(doc, true) {
				t.Fatal("前提: 編集モードを始められない")
			}
		}
	})

	t.Run("6: ペインを出しても、本文は書き換えられない", func(t *testing.T) {
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{TextRefs: true})
		body := map[string]Op{
			"OpTask":   taskOp(doc.RefKey, 0, true),
			"OpCell":   cellOp(doc.RefKey, 0, 1, 0, "2"),
			"OpCode":   {Kind: OpCode, Ref: doc.RefKey + ":code:0", Text: "y"},
			"OpFormat": {Kind: OpFormat, Ref: doc.RefKey + ":text:1", Format: FormatOp{Start: 0, End: 2, Visible: "p1", Style: FormatStyle{Strike: true}}},
		}
		for name, op := range body {
			if err := s.Check(doc, true, true, op); !errors.Is(err, ErrStale) {
				t.Errorf("%s: Check のエラー = %v, want ErrStale", name, err)
			}
			// Check を通さずに届いても、書き換えを作らない（書き込む経路を 2 重に止める）
			if _, _, _, err := s.Plan(r, readRaw(t, path), mdfile.KindMarkdown, op); !errors.Is(err, ErrStale) {
				t.Errorf("%s: Plan のエラー = %v, want ErrStale", name, err)
			}
		}
		// 対: 編集モードを始めれば、同じ指示が通る（前提の確かめ）
		s.Start(doc, true)
		for name, op := range body {
			if err := s.Check(doc, true, true, op); err != nil {
				t.Errorf("前提: 編集モードの %s の Check のエラー = %v, want nil", name, err)
			}
		}
	})

	t.Run("7: 取り消しとやり直しの Check", func(t *testing.T) {
		s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		for _, kind := range []OpKind{OpUndo, OpRedo} {
			if err := s.Check(doc, true, true, Op{Kind: kind}); err != nil {
				t.Errorf("編集モードでなく、ペインを出している: Check のエラー = %v, want nil", err)
			}
			if err := s.Check(doc, true, false, Op{Kind: kind}); !errors.Is(err, ErrStale) {
				t.Errorf("編集モードでなく、ペインを隠している: Check のエラー = %v, want ErrStale", err)
			}
		}
		s.Start(doc, true)
		for _, kind := range []OpKind{OpUndo, OpRedo} {
			if err := s.Check(doc, true, false, Op{Kind: kind}); err != nil {
				t.Errorf("編集モードで、ペインを隠している: Check のエラー = %v, want nil", err)
			}
		}
	})
}

// TestEditSession_CommentPlan は、コメントの書き換えの判断と、記録する値を検証する（UT-131 のケース 8〜12・28）。
func TestEditSession_CommentPlan(t *testing.T) {
	r := renderer.New()

	t.Run("8: 読んだ内容が把握している内容と違う", func(t *testing.T) {
		s, _, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		for name, op := range commentOps(s.CommentRev()) {
			e, _, err := planMD(s, r, []byte(sessionDoc+"\nmore\n"), op)
			if !errors.Is(err, ErrChanged) || len(e.Change) != 0 {
				t.Errorf("%s: Plan = %+v, %v, want 空, ErrChanged", name, e, err)
			}
		}
	})

	t.Run("9: 範囲外の Index と、数の違う Lines", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		for name, op := range map[string]Op{
			"直す":    {Kind: OpUpdateComment, Index: 2, Comment: Comment{Line: 1, Text: "x"}},
			"消す":    {Kind: OpDeleteComment, Index: -1},
			"まとめ直す": {Kind: OpMoveComments, Lines: []int{3}},
			"印を変える": {Kind: OpMarkComment, Index: 2, Comment: Comment{Color: ColorRed}},
			"知らない色": {Kind: OpMarkComment, Index: 0, Comment: Comment{Color: "orange"}},
		} {
			if _, _, err := planMD(s, r, readRaw(t, path), op); !errors.Is(err, ErrStale) {
				t.Errorf("%s: Plan のエラー = %v, want ErrStale（通知しない。IMP-315）", name, err)
			}
		}
	})

	t.Run("10: コメントを書けない文書は、理由を出す", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", "p\n\n```\nx\n", LoadOptions{})
		op := Op{Kind: OpAddComment, Comment: Comment{Line: 1, Text: "c"}}
		if _, _, err := planMD(s, r, readRaw(t, path), op); !errors.Is(err, ErrNoCommentPlace) {
			t.Errorf("Plan のエラー = %v, want ErrNoCommentPlace（ErrStale に写さない。FR-110）", err)
		}
	})

	t.Run("11: 変わらない", func(t *testing.T) {
		const none = "p\n"
		for name, tt := range map[string]struct {
			doc string
			op  Op
		}{
			"直す内容が同じ":    {sessionDoc, Op{Kind: OpUpdateComment, Index: 0, Comment: Comment{Line: 3, Kind: AnchorText, Quote: "p1", Text: "a"}}},
			"まとめ直すものが無い": {"p\n\n<!-- L1 [yellow]: a -->\n", Op{Kind: OpMoveComments, Lines: []int{1}}},
			"消すものが無い":    {none, Op{Kind: OpDeleteAllComments}},
			"印が同じ":       {sessionDone, Op{Kind: OpMarkComment, Index: 1, Comment: Comment{Done: true}}},
			"完了したものが無い":  {sessionDoc, Op{Kind: OpDeleteDoneComments}},
		} {
			s, _, path := viewing(t, r, "a.md", tt.doc, LoadOptions{})
			if _, changed, err := planMD(s, r, readRaw(t, path), tt.op); err != nil || changed {
				t.Errorf("%s: changed = %v, err = %v, want false, nil", name, changed, err)
			}
		}
	})

	// 途中の 1 行のコメントを取り除くと <!-- --> が残る文書（UT-128 のケース 3）と、途中のコメントだけの文書。
	const keeps = "- a\n\n<!-- L1: x -->\n- b\n"
	for _, tt := range []struct {
		name   string
		doc    string
		op     Op
		reflow bool
		count  int
	}{
		{"末尾に足す", sessionDoc, Op{Kind: OpAddComment, Comment: Comment{Line: 7, Text: "n"}}, false, 0},
		{"末尾のものを消す", sessionDoc, Op{Kind: OpDeleteComment, Index: 1}, false, 0},
		{"途中のものを行ごと消す", sessionDoc, Op{Kind: OpDeleteComment, Index: 0}, true, 0},
		{"途中のものを <!-- --> に替えて消す", keeps, Op{Kind: OpDeleteComment, Index: 0}, false, 0},
		{"途中のものの行番号だけを直す", sessionDoc, Op{Kind: OpUpdateComment, Index: 0, Comment: Comment{Line: 1, Kind: AnchorText, Quote: "p1", Text: "a"}}, false, 0},
		{"途中のものを行ごと取り除いてまとめ直す", sessionDoc, Op{Kind: OpMoveComments, Lines: []int{3, 17}}, true, 1},
		{"途中のものを <!-- --> に替えてまとめ直す", keeps, Op{Kind: OpMoveComments, Lines: []int{1}}, false, 1},
		{"すべて消す", sessionDoc, Op{Kind: OpDeleteAllComments}, true, 2},
		{"途中のものの印を変える", sessionDoc, Op{Kind: OpMarkComment, Index: 0, Comment: Comment{Color: ColorBlue}}, false, 0},
		{"完了した途中のものだけを消す", sessionDoneA, Op{Kind: OpDeleteDoneComments}, true, 1},
		{"完了した末尾のものだけを消す", sessionDone, Op{Kind: OpDeleteDoneComments}, false, 1},
	} {
		t.Run("12: "+tt.name, func(t *testing.T) {
			s, _, path := viewing(t, r, "a.md", tt.doc, LoadOptions{})
			e, changed, err := planMD(s, r, readRaw(t, path), tt.op)
			if err != nil || !changed {
				t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
			}
			if !e.Comment || e.Reflow != tt.reflow || e.Count != tt.count {
				t.Errorf("Comment = %v, Reflow = %v, Count = %d, want true, %v, %d", e.Comment, e.Reflow, e.Count, tt.reflow, tt.count)
			}
		})
	}

	t.Run("28: 取り消しでも、記録したときの値のまま", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		commitWrite(t, s, r, path, Op{Kind: OpMoveComments, Lines: []int{3, 17}})
		e, changed, err := planMD(s, r, readRaw(t, path), Op{Kind: OpUndo})
		if err != nil || !changed {
			t.Fatalf("changed = %v, err = %v, want true, nil", changed, err)
		}
		if !e.Comment || !e.Reflow || e.Count != 1 {
			t.Errorf("Comment = %v, Reflow = %v, Count = %d, want true, true, 1", e.Comment, e.Reflow, e.Count)
		}
	})
}

// TestEditSession_CommentRev は、一覧の版をいつ増やすかを検証する（UT-131 のケース 13〜15・24〜27）。
//
// **26 と 27 は両方向である。** 26 だけなら版を 1 度も増やさない実装が、27 だけなら読み直しのたびに増やす実装が通る。
// 前者は古い一覧の番号で別のコメントを消し、後者は確定したコメントが黙って書かれない。
func TestEditSession_CommentRev(t *testing.T) {
	r := renderer.New()

	t.Run("13: コメントの 7 つを確定する", func(t *testing.T) {
		for name, op := range commentOps(0) {
			content := sessionDoc
			if op.Kind == OpDeleteDoneComments {
				content = sessionDone
			}
			s, doc, path := viewing(t, r, "a.md", content, LoadOptions{})
			s.Start(doc, true) // 編集モードの指示が有効なまま残ることも見る
			rev, seq := s.CommentRev(), s.Seq()
			commitWrite(t, s, r, path, op)
			if s.CommentRev() != rev+1 {
				t.Errorf("%s: CommentRev = %d, want %d", name, s.CommentRev(), rev+1)
			}
			if s.Seq() != seq {
				t.Errorf("%s: Seq = %d, want %d（変わらない。FR-143）", name, s.Seq(), seq)
			}
		}
	})

	t.Run("14: 古い版のまま、次の 1 つを消す", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		op := Op{Kind: OpDeleteComment, Index: 0, CommentRev: s.CommentRev()}
		commitWrite(t, s, r, path, op)
		doc := reload(t, r, path, LoadOptions{})
		s.Loaded(doc, true)

		if err := s.Check(doc, true, true, op); !errors.Is(err, ErrStale) {
			t.Errorf("古い版の Check のエラー = %v, want ErrStale（別のコメントを消すところだった）", err)
		}
		op.CommentRev = s.CommentRev()
		if err := s.Check(doc, true, true, op); err != nil {
			t.Errorf("新しい版の Check のエラー = %v, want nil", err)
		}
	})

	t.Run("15・16: コードブロックの書き換え", func(t *testing.T) {
		// 行数が変わる: コメントの行番号も直り、1 回の取り消しで両方が戻る
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Start(doc, true)
		rev := s.CommentRev()
		grow := Op{Kind: OpCode, Ref: doc.RefKey + ":code:0", Text: "x\ny"}
		e, changed, err := planMD(s, r, readRaw(t, path), grow)
		if err != nil || !changed || len(e.Change) < 2 || e.Comment {
			t.Fatalf("Plan = %+v, changed %v, err %v, want Change が 2 つ以上で Comment が偽", e, changed, err)
		}
		after := string(commitWrite(t, s, r, path, grow))
		want := strings.Replace(strings.Replace(sessionDoc, "x\n```", "x\ny\n```", 1), `<!-- L17 "p3": b -->`, `<!-- L18 "p3": b -->`, 1)
		if after != want {
			t.Errorf("書いた内容 = %q\nwant %q", after, want)
		}
		if s.CommentRev() != rev+1 {
			t.Errorf("CommentRev = %d, want %d（行番号を直したので増える）", s.CommentRev(), rev+1)
		}
		if got := string(commitWrite(t, s, r, path, Op{Kind: OpUndo})); got != sessionDoc {
			t.Errorf("1 回の取り消しの結果 = %q, want 元の文書", got)
		}
		if s.CommentRev() != rev+2 {
			t.Errorf("取り消した後の CommentRev = %d, want %d（一覧が元に戻ったので増える）", s.CommentRev(), rev+2)
		}

		// 行数が変わらない: コードブロックだけを書き換え、一覧の版も変わらない
		s, doc, path = viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Start(doc, true)
		rev = s.CommentRev()
		same := Op{Kind: OpCode, Ref: doc.RefKey + ":code:0", Text: "y"}
		if e, _, err := planMD(s, r, readRaw(t, path), same); err != nil || len(e.Change) != 1 {
			t.Errorf("Plan = %+v, err %v, want Change が 1 つ", e, err)
		}
		commitWrite(t, s, r, path, same)
		if s.CommentRev() != rev {
			t.Errorf("CommentRev = %d, want %d（変わらない）", s.CommentRev(), rev)
		}
	})

	t.Run("17: 図のファイルでは、注釈の形の行を書き換えない", func(t *testing.T) {
		const doc = "@startuml\nA -> B\n@enduml\n\n@startuml\n<!-- L9: x -->\nC -> D\n@enduml\n"
		s, d, path := startedFile(t, r, "a.puml", doc, LoadOptions{})
		got := string(planCommit(t, s, r, path, mdfile.KindPlantUML,
			Op{Kind: OpCode, Ref: d.RefKey + ":plantuml:0", Text: "@startuml\nA -> B\nB -> A\n@enduml"}))
		if want := strings.Replace(doc, "A -> B\n", "A -> B\nB -> A\n", 1); got != want {
			t.Errorf("書いた内容 = %q\nwant %q", got, want)
		}
	})

	t.Run("24: 同じ内容の読み直し", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		commitWrite(t, s, r, path, Op{Kind: OpAddComment, Comment: Comment{Line: 7, Text: "n"}})
		rev := s.CommentRev()
		s.Loaded(reload(t, r, path, LoadOptions{}), true)
		if !undoable(t, s, r, path) {
			t.Error("取り消せない（コメントの履歴が消えた）")
		}
		if s.CommentRev() != rev {
			t.Errorf("CommentRev = %d, want %d", s.CommentRev(), rev)
		}
	})

	t.Run("25: 外部で書き換えた内容の読み直し", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		commitWrite(t, s, r, path, Op{Kind: OpAddComment, Comment: Comment{Line: 7, Text: "n"}})
		rev := s.CommentRev()
		if err := os.WriteFile(path, []byte(sessionDoc+"\nmore\n"), 0o644); err != nil {
			t.Fatalf("前提: 書けない: %v", err)
		}
		s.Loaded(reload(t, r, path, LoadOptions{}), true)
		if undoable(t, s, r, path) {
			t.Error("取り消せる（外部の変更の上から、古い書き込みを戻せてしまう）")
		}
		if s.CommentRev() <= rev {
			t.Errorf("CommentRev = %d, want %d より大きい", s.CommentRev(), rev)
		}
	})

	t.Run("26: 増やさないもの", func(t *testing.T) {
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		rev := s.CommentRev()
		s.Start(doc, true)
		if s.CommentRev() != rev {
			t.Errorf("Start の後の CommentRev = %d, want %d", s.CommentRev(), rev)
		}
		commitWrite(t, s, r, path, taskOp(doc.RefKey, 0, true))
		s.Loaded(reload(t, r, path, LoadOptions{}), true)
		if s.CommentRev() != rev {
			t.Errorf("自分の書き込みの直後の読み直しの後の CommentRev = %d, want %d（増やすと、開いている入力欄が、知らせも無く書けなくなる）", s.CommentRev(), rev)
		}
		s.Stop()
		if s.CommentRev() != rev {
			t.Errorf("Stop の後の CommentRev = %d, want %d", s.CommentRev(), rev)
		}
	})

	t.Run("27: 増やすもの", func(t *testing.T) {
		other, _ := loadDoc(t, r, t.TempDir(), "b.md", "q\n")
		for name, leave := range map[string]func(s *EditSession){
			"Left":         func(s *EditSession) { s.Left() },
			"Removed":      func(s *EditSession) { s.Removed() },
			"別の文書の Loaded": func(s *EditSession) { s.Loaded(other, false) },
		} {
			s, doc, _ := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
			rev := s.CommentRev()
			leave(s)
			if s.CommentRev() <= rev {
				t.Errorf("%s: CommentRev = %d, want %d より大きい", name, s.CommentRev(), rev)
			}
			s.Loaded(doc, false)
			if s.CommentRev() <= rev {
				t.Errorf("%s: 元の文書へ戻った後の CommentRev = %d, want %d より大きい（前の値に戻らない）", name, s.CommentRev(), rev)
			}
		}
	})
}

// TestEditSession_CommentUndo は、コメントの操作の取り消しと、編集モードの境目で残る履歴を検証する
// （UT-131 のケース 18〜23・29・30。FR-144, FR-163）。
func TestEditSession_CommentUndo(t *testing.T) {
	r := renderer.New()
	add := func(text string) Op { return Op{Kind: OpAddComment, Comment: Comment{Line: 7, Text: text}} }
	undo, redo := Op{Kind: OpUndo}, Op{Kind: OpRedo}

	t.Run("18: 編集モードの外で、付けて・取り消して・やり直す", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		one := string(commitWrite(t, s, r, path, add("n1")))
		two := string(commitWrite(t, s, r, path, add("n2")))
		for i, want := range []string{one, sessionDoc} {
			if got := string(commitWrite(t, s, r, path, undo)); got != want {
				t.Errorf("%d 回目の取り消しの結果 = %q, want %q", i+1, got, want)
			}
		}
		if undoable(t, s, r, path) {
			t.Error("3 回目の取り消しの changed が真")
		}
		for i, want := range []string{one, two} {
			if got := string(commitWrite(t, s, r, path, redo)); got != want {
				t.Errorf("%d 回目のやり直しの結果 = %q, want %q", i+1, got, want)
			}
		}
	})

	t.Run("19: 編集モードを終えた後、末尾に続くコメントだけを戻せる", func(t *testing.T) {
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Start(doc, true)
		task := string(commitWrite(t, s, r, path, taskOp(doc.RefKey, 0, true)))
		commitWrite(t, s, r, path, add("n1"))
		commitWrite(t, s, r, path, add("n2"))
		s.Stop()

		commitWrite(t, s, r, path, undo)
		if got := string(commitWrite(t, s, r, path, undo)); got != task {
			t.Errorf("2 回目の取り消しの結果 = %q, want %q（タスクは付いたまま）", got, task)
		}
		if undoable(t, s, r, path) {
			t.Error("3 回目の取り消しの changed が真（本文の書き換えが、編集モードの外で戻せる）")
		}
	})

	t.Run("20: 最後の本文の書き換えより前のコメント", func(t *testing.T) {
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Start(doc, true)
		commitWrite(t, s, r, path, add("n1"))
		commitWrite(t, s, r, path, taskOp(doc.RefKey, 0, true))
		s.Stop()
		if undoable(t, s, r, path) {
			t.Error("取り消しの changed が真")
		}
	})

	t.Run("21: やり直しは、編集モードを終えると捨てる", func(t *testing.T) {
		s, doc, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		s.Start(doc, true)
		commitWrite(t, s, r, path, add("n1"))
		commitWrite(t, s, r, path, undo)
		s.Stop()
		if _, changed, err := planMD(s, r, readRaw(t, path), redo); err != nil || changed {
			t.Errorf("やり直しの changed = %v, err = %v, want false, nil", changed, err)
		}
	})

	t.Run("22: 編集モードを始めても、前のコメントの履歴を続ける", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		noted := string(commitWrite(t, s, r, path, add("n1")))
		doc := reload(t, r, path, LoadOptions{})
		s.Loaded(doc, true)
		s.Start(doc, true)
		commitWrite(t, s, r, path, taskOp(doc.RefKey, 0, true))

		for i, want := range []string{noted, sessionDoc} {
			if got := string(commitWrite(t, s, r, path, undo)); got != want {
				t.Errorf("%d 回目の取り消しの結果 = %q, want %q（行った順に 1 つずつ）", i+1, got, want)
			}
		}
	})

	t.Run("29・30: 印だけを変えて、取り消す", func(t *testing.T) {
		s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
		// 印のほかの欄は、今と違う値を渡しても見ない（画面が古い文を送っても、書き換えない。IMP-109）
		op := Op{Kind: OpMarkComment, Index: 1,
			Comment: Comment{Line: 1, Kind: AnchorText, Quote: "x", Text: "other", Color: ColorRed, Done: true}}
		want := strings.Replace(sessionDoc, `L17 "p3"`, `L17 [red, done] "p3"`, 1)
		if got := string(commitWrite(t, s, r, path, op)); got != want {
			t.Errorf("結果 = %q\nwant %q", got, want)
		}
		if got := string(commitWrite(t, s, r, path, undo)); got != sessionDoc {
			t.Errorf("取り消しの結果 = %q\nwant %q", got, sessionDoc)
		}
	})

	t.Run("23: 文書を離れると、コメントの分も捨てる", func(t *testing.T) {
		other, _ := loadDoc(t, r, t.TempDir(), "b.md", "q\n")
		invalid, _ := loadDoc(t, r, t.TempDir(), "c.md", "q\xFF\n")
		for name, leave := range map[string]func(s *EditSession){
			"別の文書の Loaded": func(s *EditSession) { s.Loaded(other, false) },
			"Left":         func(s *EditSession) { s.Left() },
			"Removed":      func(s *EditSession) { s.Removed() },
			"不正なバイト列を含む読み直し": func(s *EditSession) { s.Loaded(invalid, true) },
		} {
			s, _, path := viewing(t, r, "a.md", sessionDoc, LoadOptions{})
			commitWrite(t, s, r, path, add("n1"))
			if !undoable(t, s, r, path) {
				t.Fatalf("%s: 前提: 離れる前に取り消せない", name)
			}
			leave(s)
			// 元の文書（付けた直後と同じ内容）へ戻っても、取り消せない
			s.Loaded(reload(t, r, path, LoadOptions{}), true)
			if undoable(t, s, r, path) {
				t.Errorf("%s: 取り消しの changed が真", name)
			}
		}
	})
}
