package filetree

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// nameExamples は UT-302 の「名前の例」（期待の順）。**31 章の UT-302 の表を正とする人が書いたリテラル**であり、
// 描画スモークの UT-814 のケース 19・20 も同じ例を使う（BR-054。4.118.0。利用者の判断）。例を変えるときは
// 両方を同じ変更で直す（UT-031）。漢字は入れない（FR-038。4.115.0）。
var nameExamples = []string{
	"1.md",
	"2.md",         // 数字の並びを数として比べる
	"10.md",        // 同上（2 < 10）
	"a.md",         // 数字は文字より前
	"ｂ.md",         // 全角の b。全角と半角を区別しない（b として比べる）
	"chapter2.md",  //
	"chapter10.md", // 名前の中の数字の並びも数として比べる（FR-038 の例）
	"D.md",         // 大文字と小文字を区別しない
	"é.md",         // é（合成済みの 1 文字）。アクセントを区別しない（e として比べる）
	"f.md",         //
	"あ.md",         // あ。かなはラテン文字の後
	"イ.md",         // イ（カタカナ）。かなは読みの順（ひらがなとカタカナを分けない）
	"う.md",         // う
}

// reversed は s を逆順にした写しを返す。
func reversed(s []string) []string {
	r := slices.Clone(s)
	slices.Reverse(r)
	return r
}

// TestReadDir_NameExamples は FR-038 の名前の比べ方を検証する
// （UT-302 のケース 5〜8。根拠: FR-031, FR-038 / IMP-132, IMP-134, IMP-137。4.118.0）。
//
// **v1.2.0-rc.4 までの compareNodes（小文字にしてバイト列で比べる）はケース 5 で落ちる。** 日時の並びと、
// 比べて同じになる名前の並びは UT-310 が見る（Windows は a.md と A.md を同じディレクトリに作れない）。
func TestReadDir_NameExamples(t *testing.T) {
	// ケース 5: 表と違う順に作る（真ん中から交互に。os.ReadDir はバイト順で返すため、作る順は並びに効かないが、
	// 表の順に作って「作った順のまま」の実装を見逃さないようにする）
	var spec []string
	for i := range nameExamples {
		spec = append(spec, nameExamples[(i*5+6)%len(nameExamples)])
	}
	if len(spec) != 13 || slices.Equal(spec, nameExamples) {
		t.Fatalf("前提: 作る順 = %v（13 個で、表と違う順であること）", spec)
	}
	root := mkTree(t, spec...)

	tests := []struct {
		name string
		sort Sort
		want []string
	}{
		{"5 名前の昇順", Sort{Key: SortName}, nameExamples},
		{"6 名前の降順", Sort{Key: SortName, Desc: true}, reversed(nameExamples)},
		// ケース 8: 知らない基準は名前の昇順として扱う（IMP-137）
		{"8 知らない基準", Sort{Key: "size"}, nameExamples},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(readDirSort(t, root, defaultShow, tt.sort))
			if !slices.Equal(got, tt.want) {
				t.Errorf("並び =\n %q\nwant\n %q", got, tt.want)
			}
		})
	}

	// ケース 7: 降順でもディレクトリを先にまとめ、ディレクトリも逆順に並べる（FR-038）
	t.Run("7 名前の降順でディレクトリとファイル", func(t *testing.T) {
		dir := mkTree(t, "d2/x.md", "d10/x.md", "a.md", "b.md")
		got := names(readDirSort(t, dir, defaultShow, Sort{Key: SortName, Desc: true}))
		if want := []string{"d10", "d2", "b.md", "a.md"}; !slices.Equal(got, want) {
			t.Errorf("並び = %v, want %v", got, want)
		}
	})
}

// TestReadDir_SortBeforeTruncate は、並べてから件数の上限で切ることを検証する
// （UT-303 のケース 7・8。根拠: FR-032, FR-038 / IMP-131, IMP-137。4.118.0）。
//
// **名前を 0 で埋めない**（f1.md〜f1001.md）。Go の os.ReadDir は名前のバイト順で返すため、切ってから並べると、
// バイト順で最後の f999.md が欠ける——ケース 7 では f1.md の代わりに、ケース 8 では f1001.md の代わりに。
// 0 で埋めると、バイト順と数の順が同じになり、ケース 8 で見分けられない（4.118.0 の独立したレビュー）。
func TestReadDir_SortBeforeTruncate(t *testing.T) {
	root := t.TempDir()
	base := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 1; i <= 1001; i++ {
		p := filepath.Join(root, fmt.Sprintf("f%d.md", i))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		// 更新日時を数の順に 1 秒ずつ新しくする（f1.md が最も古い）
		mt := base.Add(time.Duration(i) * time.Second)
		if err := os.Chtimes(p, mt, mt); err != nil {
			t.Fatal(err)
		}
	}

	check := func(t *testing.T, nodes []Node, absent, present, first string) {
		t.Helper()
		if len(nodes) != 1000 {
			t.Fatalf("件数 = %d, want 1000", len(nodes))
		}
		got := names(nodes)
		if slices.Contains(got, absent) {
			t.Errorf("%s が入っている（切ってから並べた？）", absent)
		}
		if present != "" && !slices.Contains(got, present) {
			t.Errorf("%s が入っていない", present)
		}
		if first != "" && got[0] != first {
			t.Errorf("先頭 = %s, want %s", got[0], first)
		}
		for i, n := range nodes {
			if n.Omitted != 1 {
				t.Errorf("%d 件目の Omitted = %d, want 1", i, n.Omitted)
				break
			}
		}
	}

	t.Run("7 更新日時の降順", func(t *testing.T) {
		// 新しい 1000 件が残る。最も古い f1.md が入らず、先頭が f1001.md
		check(t, readDirSort(t, root, defaultShow, Sort{Key: SortModified, Desc: true}), "f1.md", "f999.md", "f1001.md")
	})
	t.Run("8 名前の昇順", func(t *testing.T) {
		// 数の順で最後の f1001.md が入らず、f999.md は入る
		check(t, readDirSort(t, root, defaultShow, Sort{Key: SortName}), "f1001.md", "f999.md", "f1.md")
	})
}

// sn は UT-310 の入力の 1 項目（名前・ディレクトリか・作成日時・更新日時。日時は Unix ミリ秒の小さな整数）。
type sn struct {
	name     string
	dir      bool
	created  int64
	modified int64
}

// permutations は items の並べ方をすべて返す（UT-310 は 3 つ以下）。
func permutations(items []sn) [][]sn {
	if len(items) <= 1 {
		return [][]sn{slices.Clone(items)}
	}
	var out [][]sn
	for i := range items {
		rest := slices.Concat(items[:i:i], items[i+1:])
		for _, p := range permutations(rest) {
			out = append(out, append([]sn{items[i]}, p...))
		}
	}
	return out
}

// TestSortNodes は並び順の規則を検証する（UT-310。根拠: FR-038 / IMP-137。4.118.0）。
//
// **作成日時をファイルシステムで自由に決められない**（Linux）ため、非公開の sortNodes に Node の並びを直接渡す
// （UT-041 の「複雑なアルゴリズムを非公開のまま直接テストすることは許容する」）。公開の ReadDir を通す確かめは
// UT-302 と UT-303 のケース 7。日時の – は使わない値（0）とする。
//
// **入力の並べ方をすべて試す**——規則は並びを一通りに決めるため、どの順で渡しても同じ結果になる。入力の順に
// 依る実装（並べ替えが安定であることに頼る・何もしない）を、表の入力の順に関わらず捕まえる。
//
// **ケース 3 と 8 は、降順で逆にするものと逆にしないものを分ける**（IMP-137 の規則 4）。日時の同点は向きに
// 関わらず名前の昇順（3）、名前の比べは降順で全体を逆にする（8）。「昇順に並べてから全体を逆にする」実装は
// 3 の降順で落ちる。**ケース 4〜6 は日時を取れない項目の扱い**（FR-038。5 は 4.117.0 の利用者の判断）。
func TestSortNodes(t *testing.T) {
	c1 := []sn{{"b.md", false, 0, 300}, {"a.md", false, 0, 100}, {"c.md", false, 0, 200}}

	tests := []struct {
		name  string
		sort  Sort
		items []sn
		want  []string
	}{
		{"1 更新日時の昇順", Sort{Key: SortModified}, c1, []string{"a.md", "c.md", "b.md"}},
		{"2 更新日時の降順", Sort{Key: SortModified, Desc: true}, c1, []string{"b.md", "c.md", "a.md"}},
		// ケース 3: 日時が同じものは、向きに関わらず名前の昇順
		{"3 日時の同点（昇順）", Sort{Key: SortModified},
			[]sn{{"b.md", false, 0, 100}, {"a.md", false, 0, 100}, {"c.md", false, 0, 50}}, []string{"c.md", "a.md", "b.md"}},
		{"3 日時の同点（降順）", Sort{Key: SortModified, Desc: true},
			[]sn{{"b.md", false, 0, 100}, {"a.md", false, 0, 100}, {"c.md", false, 0, 50}}, []string{"a.md", "b.md", "c.md"}},
		// ケース 4: 作成日時が 0 なら更新日時で代える（b.md は 200 で並ぶ）
		{"4 作成日時が取れない項目", Sort{Key: SortCreated},
			[]sn{{"a.md", false, 300, 10}, {"b.md", false, 0, 200}, {"c.md", false, 100, 999}}, []string{"c.md", "b.md", "a.md"}},
		// ケース 5: 並べる日時を取れない項目は最も古いもの（昇順では先頭、降順では末尾）
		{"5 どちらも取れない（昇順）", Sort{Key: SortCreated},
			[]sn{{"a.md", false, 0, 0}, {"b.md", false, 5, 5}, {"c.md", false, 9, 9}}, []string{"a.md", "b.md", "c.md"}},
		{"5 どちらも取れない（降順）", Sort{Key: SortCreated, Desc: true},
			[]sn{{"a.md", false, 0, 0}, {"b.md", false, 5, 5}, {"c.md", false, 9, 9}}, []string{"c.md", "b.md", "a.md"}},
		{"6 更新日時が取れない（昇順）", Sort{Key: SortModified},
			[]sn{{"b.md", false, 0, 5}, {"a.md", false, 0, 0}}, []string{"a.md", "b.md"}},
		{"6 更新日時が取れない（降順）", Sort{Key: SortModified, Desc: true},
			[]sn{{"b.md", false, 0, 5}, {"a.md", false, 0, 0}}, []string{"b.md", "a.md"}},
		// ケース 7: ディレクトリを先にまとめ、同じ基準・同じ向きで並べる（ファイルがディレクトリより古くても後ろ）
		{"7 ディレクトリを先に（昇順）", Sort{Key: SortModified},
			[]sn{{"d1", true, 0, 900}, {"d2", true, 0, 100}, {"f.md", false, 0, 1}}, []string{"d2", "d1", "f.md"}},
		{"7 ディレクトリを先に（降順）", Sort{Key: SortModified, Desc: true},
			[]sn{{"d1", true, 0, 900}, {"d2", true, 0, 100}, {"f.md", false, 0, 1}}, []string{"d1", "d2", "f.md"}},
		// ケース 8: 比べて同じになる名前は、区別して比べた順（小文字が先）。降順では名前の比べを全体で逆にする
		{"8 比べて同じになる名前（昇順）", Sort{Key: SortName},
			[]sn{{"A.md", false, 0, 0}, {"a.md", false, 0, 0}}, []string{"a.md", "A.md"}},
		{"8 比べて同じになる名前（降順）", Sort{Key: SortName, Desc: true},
			[]sn{{"A.md", false, 0, 0}, {"a.md", false, 0, 0}}, []string{"A.md", "a.md"}},
		// ケース 9: 知らない基準は名前の昇順として扱う（IMP-137）
		{"9 知らない基準", Sort{Key: "size"}, c1, []string{"a.md", "b.md", "c.md"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, perm := range permutations(tt.items) {
				nodes := make([]Node, len(perm))
				var in []string
				for i, it := range perm {
					nodes[i] = Node{Name: it.name, Path: filepath.Join("root", it.name), IsDir: it.dir, Created: it.created, Modified: it.modified}
					in = append(in, it.name)
				}
				sortNodes(nodes, tt.sort)
				if got := names(nodes); !slices.Equal(got, tt.want) {
					t.Errorf("入力 %v の並び = %v, want %v", in, got, tt.want)
				}
			}
		})
	}
}
