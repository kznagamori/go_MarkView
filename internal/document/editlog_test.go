package document

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// hashOf はテストで使う要約を作る。要約の値そのものに意味は無く、互いに違えばよい。
func hashOf(s string) [sha256.Size]byte {
	return sha256.Sum256([]byte(s))
}

// sameEntry は 2 つの Entry が同じ値かを返す（nil と空のスライスを区別しない）。
func sameEntry(a, b Entry) bool {
	if a.Comment != b.Comment || a.Reflow != b.Reflow || a.Count != b.Count || len(a.Change) != len(b.Change) {
		return false
	}
	for i := range a.Change {
		x, y := a.Change[i], b.Change[i]
		if x.Offset != y.Offset || string(x.Old) != string(y.Old) || string(x.New) != string(y.New) {
			return false
		}
	}
	return true
}

// editEntry は、書き換え 1 つだけの、コメントでない記録を作る（UT-113 の e。4.172.0）。
func editEntry(p Patch) Entry { return Entry{Change: Change{p}} }

// commentEntry は、コメントだけの操作の記録を作る（UT-113 の c。4.172.0）。
func commentEntry(p Patch) Entry { return Entry{Change: Change{p}, Comment: true} }

// TestEditLog は取り消し履歴を検証する
// （UT-113 のケース 1〜8。根拠: FR-144, FR-161 / IMP-108）。コメントの分（ケース 9〜13）は下の TestEditLog_Comments。
//
// **ケース 4 が「取り出す」と「確定する」を分けた理由そのものである。** 書き込みに
// 失敗した取り消しで履歴が動くと、次の Ctrl+Z が 1 つ先を取り消す。
func TestEditLog(t *testing.T) {
	h0, h1, h2 := hashOf("h0"), hashOf("h1"), hashOf("h2")

	// p は括弧の中の空白を x にする書き込み。inv はその逆（人が書いた値。UT-031）。
	p := editEntry(Patch{Offset: 3, Old: []byte(" "), New: []byte("x")})
	inv := editEntry(Patch{Offset: 3, Old: []byte("x"), New: []byte(" ")})

	t.Run("1: 作ったばかり", func(t *testing.T) {
		l := NewEditLog(h0)

		if _, ok := l.Undo(); ok {
			t.Error("Undo の ok が真")
		}
		if _, ok := l.Redo(); ok {
			t.Error("Redo の ok が真")
		}
		if l.Known() != h0 {
			t.Error("Known が作るときに渡した値でない")
		}
	})

	t.Run("2: Record の後に Undo", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(p, h1)

		got, ok := l.Undo()
		if !ok {
			t.Fatal("Undo の ok が偽")
		}
		if !sameEntry(got, inv) {
			t.Errorf("Undo = %+v, want %+v（p の Inverse）", got, inv)
		}
		// Record が Known を after へ進め、Undo は確定していないため動かさない（IMP-108）。
		if l.Known() != h1 {
			t.Error("Known が h1 でない")
		}
	})

	t.Run("3: 2 の後に CommitUndo", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(p, h1)
		if _, ok := l.Undo(); !ok {
			t.Fatal("前提: Undo の ok が偽")
		}
		l.CommitUndo(h0)

		if l.Known() != h0 {
			t.Error("Known が h0 でない")
		}
		got, ok := l.Redo()
		if !ok {
			t.Fatal("Redo の ok が偽")
		}
		if !sameEntry(got, p) {
			t.Errorf("Redo = %+v, want %+v", got, p)
		}
	})

	t.Run("4: 確定せずにもう一度 Undo", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(editEntry(Patch{Offset: 1, Old: []byte(" "), New: []byte("x")}), h1)
		l.Record(p, h2)

		first, ok := l.Undo()
		if !ok {
			t.Fatal("1 回目の Undo の ok が偽")
		}
		second, ok := l.Undo()
		if !ok {
			t.Fatal("2 回目の Undo の ok が偽")
		}
		if !sameEntry(first, inv) || !sameEntry(second, inv) {
			t.Errorf("Undo = %+v と %+v, want どちらも %+v（履歴が動いていない）", first, second, inv)
		}
	})

	t.Run("5: 取り消して確定した後に Record", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(p, h1)
		if _, ok := l.Undo(); !ok {
			t.Fatal("前提: Undo の ok が偽")
		}
		l.CommitUndo(h0)
		l.Record(editEntry(Patch{Offset: 5, Old: []byte("1"), New: []byte("2")}), h2)

		if _, ok := l.Redo(); ok {
			t.Error("Redo の ok が真（やり直しの履歴を捨てていない）")
		}
	})

	// ケース 6・7: 上限（MaxUndo = 100）ちょうどと、それを 1 つ超える場合
	undoAll := func(t *testing.T, l *EditLog) []int {
		t.Helper()
		var offsets []int
		for i := 0; i < MaxUndo+5; i++ {
			got, ok := l.Undo()
			if !ok {
				break
			}
			offsets = append(offsets, got.Change[0].Offset)
			l.CommitUndo(hashOf(fmt.Sprintf("undo-%d", i)))
		}
		return offsets
	}

	t.Run("6: ちょうど 100 回 Record", func(t *testing.T) {
		l := NewEditLog(h0)
		for i := 0; i < 100; i++ {
			l.Record(editEntry(Patch{Offset: i, Old: []byte(" "), New: []byte("x")}), hashOf(fmt.Sprintf("r-%d", i)))
		}

		offsets := undoAll(t, l)
		if len(offsets) != 100 {
			t.Fatalf("取り出せた回数 = %d, want 100（101 回目は ok が偽）", len(offsets))
		}
		// 新しいものから取り出す
		if offsets[0] != 99 || offsets[99] != 0 {
			t.Errorf("取り出した順 = 先頭 %d / 末尾 %d, want 99 / 0", offsets[0], offsets[99])
		}
	})

	t.Run("7: 101 回 Record", func(t *testing.T) {
		l := NewEditLog(h0)
		for i := 0; i < 101; i++ {
			l.Record(editEntry(Patch{Offset: i, Old: []byte(" "), New: []byte("x")}), hashOf(fmt.Sprintf("r-%d", i)))
		}

		offsets := undoAll(t, l)
		if len(offsets) != 100 {
			t.Fatalf("取り出せた回数 = %d, want 100", len(offsets))
		}
		for _, off := range offsets {
			if off == 0 {
				t.Error("最初に記録したもの（Offset 0）が取り出せた。古いものから捨てていない")
			}
		}
		if offsets[99] != 1 {
			t.Errorf("最後に取り出したもの = Offset %d, want 1", offsets[99])
		}
	})

	t.Run("8: Redo の後に CommitRedo", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(p, h1)
		if _, ok := l.Undo(); !ok {
			t.Fatal("前提: Undo の ok が偽")
		}
		l.CommitUndo(h0)
		if _, ok := l.Redo(); !ok {
			t.Fatal("前提: Redo の ok が偽")
		}
		l.CommitRedo(h2)

		if l.Known() != h2 {
			t.Error("Known が CommitRedo に渡した値でない")
		}
		got, ok := l.Undo()
		if !ok {
			t.Fatal("Undo の ok が偽（再び取り出せない）")
		}
		if !sameEntry(got, inv) {
			t.Errorf("Undo = %+v, want %+v", got, inv)
		}
	})
}

// TestEditLog_Comments は、編集モードを終えたときに残すコメントの記録と、記録した値が残ることを検証する
// （UT-113 のケース 9〜13。根拠: FR-144, FR-161 / IMP-108。4.172.0）。
//
// **ケース 9 と 10 は対で意味を持つ。** 9 だけなら「コメントの記録をすべて残す」実装が、10 だけなら「何も残さない」
// 実装が通る。途中の本文の書き換えを飛ばして、その前のコメントを取り消すと、位置がずれた所へ書く。
func TestEditLog_Comments(t *testing.T) {
	h0, h1, h2, h3 := hashOf("h0"), hashOf("h1"), hashOf("h2"), hashOf("h3")

	e := editEntry(Patch{Offset: 3, Old: []byte(" "), New: []byte("x")})
	c1 := commentEntry(Patch{Offset: 10, New: []byte("<!-- L1: a -->\n")})
	c2 := commentEntry(Patch{Offset: 25, New: []byte("<!-- L1: b -->\n")})

	// undoOffsets は、取り出して確定することを繰り返し、取り出せた書き換えの位置を返す。
	undoOffsets := func(l *EditLog) []int {
		var offsets []int
		for i := 0; i < 10; i++ {
			got, ok := l.Undo()
			if !ok {
				break
			}
			offsets = append(offsets, got.Change[0].Offset)
			l.CommitUndo(hashOf(fmt.Sprintf("undo-%d", i)))
		}
		return offsets
	}

	t.Run("9: 末尾に続くコメントの分だけを残す", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(e, h1)
		l.Record(c1, h2)
		l.Record(c2, h3)
		l.KeepComments()

		if got := undoOffsets(l); fmt.Sprint(got) != "[25 10]" {
			t.Errorf("取り出せた書き換えの位置 = %v, want [25 10]（3 回目は ok が偽）", got)
		}
	})

	t.Run("10: 最後の本文の書き換えより前のコメントは残さない", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(c1, h1)
		l.Record(e, h2)
		l.KeepComments()

		if got := undoOffsets(l); len(got) != 0 {
			t.Errorf("取り出せた書き換えの位置 = %v, want 無し（途中の本文の書き換えを飛ばせない）", got)
		}
	})

	t.Run("11: やり直しは捨てる", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(c1, h1)
		if _, ok := l.Undo(); !ok {
			t.Fatal("前提: Undo の ok が偽")
		}
		l.CommitUndo(h0)
		if _, ok := l.Redo(); !ok {
			t.Fatal("前提: Redo の ok が偽")
		}
		l.KeepComments()

		if _, ok := l.Redo(); ok {
			t.Error("Redo の ok が真（やり直しの履歴を捨てていない）")
		}
	})

	t.Run("12: Known は変わらない", func(t *testing.T) {
		l := NewEditLog(h0)
		l.Record(e, h1)
		l.Record(c1, h2)
		l.Record(c2, h3)
		l.KeepComments()

		if l.Known() != h3 {
			t.Error("Known が、最後に書き込んだ内容（h3）でない")
		}
	})

	t.Run("13: 記録した Comment・Reflow・Count が、取り消しでもやり直しでも残る", func(t *testing.T) {
		l := NewEditLog(h0)
		moved := commentEntry(Patch{Offset: 4, Old: []byte("ab"), New: []byte("c")})
		moved.Reflow, moved.Count = true, 3
		l.Record(moved, h1)

		undo, ok := l.Undo()
		if !ok || !undo.Comment || !undo.Reflow || undo.Count != 3 {
			t.Errorf("Undo = %+v（ok %v）, want Comment と Reflow が真で Count が 3", undo, ok)
		}
		l.CommitUndo(h0)
		redo, ok := l.Redo()
		if !ok || !redo.Comment || !redo.Reflow || redo.Count != 3 {
			t.Errorf("Redo = %+v（ok %v）, want Comment と Reflow が真で Count が 3", redo, ok)
		}
	})
}
