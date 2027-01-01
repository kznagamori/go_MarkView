package filetree

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// mkTree は t.TempDir() の下に構造を作り、その根を返す。
//
// 末尾が / の要素はディレクトリ、それ以外は空のファイルとして作る。
func mkTree(t *testing.T, spec ...string) string {
	t.Helper()

	root := t.TempDir()
	for _, s := range spec {
		p := filepath.Join(root, filepath.FromSlash(strings.TrimSuffix(s, "/")))

		if strings.HasSuffix(s, "/") {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatalf("ディレクトリを作れない: %v", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("親ディレクトリを作れない: %v", err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatalf("ファイルを作れない: %v", err)
		}
	}
	return root
}

// names は Node の名前だけを取り出す。
func names(nodes []Node) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.Name
	}
	return out
}

// defaultShow は既定の表示する種類（FR-037, UI-110。IMP-134）。図は出し、画像は隠す。
var defaultShow = Show{Diagrams: true, Images: false}

// readDir は既定の表示する種類で ReadDir を呼ぶ（UT-301 の「断りが無ければ既定」）。
func readDir(t *testing.T, dir string) []Node {
	t.Helper()
	return readDirShow(t, dir, defaultShow)
}

// readDirShow は表示する種類を指定して ReadDir を呼ぶ。並び順は既定の名前の昇順
// （UT-302 の「断りが無ければ既定の Sort{Key: SortName}」。FR-038, UI-110）。
func readDirShow(t *testing.T, dir string, show Show) []Node {
	t.Helper()
	return readDirSort(t, dir, show, Sort{Key: SortName})
}

// readDirSort は表示する種類と並び順を指定して ReadDir を呼ぶ（UT-302・UT-303・UT-306。FR-038）。
func readDirSort(t *testing.T, dir string, show Show, sort Sort) []Node {
	t.Helper()

	nodes, err := ReadDir(dir, show, sort)
	if err != nil {
		t.Fatalf("ReadDir(%q, %+v) がエラーを返した: %v", dir, show, err)
	}
	return nodes
}

// TestReadDir_Filter は絞り込み規則を検証する
// （UT-301 のケース 1〜9。根拠: FR-031, FR-037, UI-030 / IMP-130, IMP-132, IMP-134）。
//
// 表示する種類は、断りが無ければ既定の Show{Diagrams: true, Images: false}（4.77.0）。
func TestReadDir_Filter(t *testing.T) {
	kinds := []string{"a.md", "b.txt", "c.png", "d.puml", "e.mmd", "f.iuml"}

	tests := []struct {
		name string
		tree []string
		show Show
		want []string
	}{
		// UT-301 ケース 9: 空のディレクトリ（境界値を先に。UT-013）
		{"9 空のディレクトリ", nil, defaultShow, []string{}},

		// UT-301 ケース 1: 画像は既定で隠す。.iuml と .txt は開けないので出さない
		{"1 既定の表示する種類", kinds, defaultShow, []string{"a.md", "d.puml", "e.mmd"}},
		// UT-301 ケース 2: 画像も出す
		{"2 画像も出す", kinds, Show{Diagrams: true, Images: true}, []string{"a.md", "c.png", "d.puml", "e.mmd"}},
		// UT-301 ケース 3: Markdown は外せない
		{"3 図も画像も隠す", kinds, Show{}, []string{"a.md"}},

		// UT-301 ケース 4: ドットで始まる名前
		{"4 ドットで始まるファイル", []string{"a.md", ".hidden.md"}, defaultShow, []string{"a.md"}},
		{"4 ドットで始まるディレクトリ", []string{"a.md", ".config/x.md"}, defaultShow, []string{"a.md"}},

		// UT-301 ケース 5・6: 既定で除外するディレクトリ（中に Markdown があっても）
		{"5 .git", []string{"x.md", ".git/a.md"}, defaultShow, []string{"x.md"}},
		{"6 除外ディレクトリ", []string{
			"x.md",
			"node_modules/a.md", "vendor/a.md", "dist/a.md", "build/a.md", "target/a.md",
		}, defaultShow, []string{"x.md"}},

		// UT-301 ケース 7: Markdown を含むディレクトリ
		{"7 Markdown を含むディレクトリ", []string{"docs/x.md"}, defaultShow, []string{"docs"}},

		// UT-301 ケース 8: 拡張子の大文字小文字
		{"8 大文字の拡張子", []string{"A.MD", "B.PUML"}, defaultShow, []string{"A.MD", "B.PUML"}},
		{"その他の対応拡張子", []string{"a.markdown", "b.mdown", "c.mkd"}, defaultShow, []string{"a.markdown", "b.mdown", "c.mkd"}},

		// FR-031: 表示する種類を含まないディレクトリは表示しない
		{"表示する種類を含まないディレクトリ", []string{"a.md", "img/x.png"}, defaultShow, []string{"a.md"}},
		{"空のディレクトリは表示しない", []string{"a.md", "empty/"}, defaultShow, []string{"a.md"}},

		// IMP-133: 1 階層下に Markdown があれば表示する
		{"1 階層下に Markdown", []string{"docs/sub/x.md"}, defaultShow, []string{"docs"}},
		// 2 階層下は判定できないため表示する（IMP-133 が許容する状態）
		{"2 階層下は判定できないので表示する", []string{"docs/a/b/x.md"}, defaultShow, []string{"docs"}},
		// 除外対象しか含まないディレクトリは表示しない
		{"除外対象しか含まないディレクトリ", []string{"a.md", "pkg/node_modules/x.md"}, defaultShow, []string{"a.md"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(readDirShow(t, mkTree(t, tt.tree...), tt.show))

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("結果 = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestReadDir_Order は並び順を検証する（UT-302 のケース 1〜4。根拠: FR-031, FR-038 / IMP-132, IMP-137）。
//
// 並び順は既定の名前の昇順。名前の例（ケース 5〜8）は sort_test.go の TestReadDir_NameExamples。
func TestReadDir_Order(t *testing.T) {
	tests := []struct {
		name string
		tree []string
		want []string
	}{
		// UT-302 ケース 1: ディレクトリ優先、名前昇順
		{
			"ディレクトリ優先",
			[]string{"b.md", "a.md", "dir2/x.md", "dir1/x.md"},
			[]string{"dir1", "dir2", "a.md", "b.md"},
		},

		// UT-302 ケース 2: 大文字小文字を区別しない比較
		{"大文字小文字を区別しない", []string{"B.md", "a.md"}, []string{"a.md", "B.md"}},
		{"ディレクトリも同様", []string{"B/x.md", "a/x.md"}, []string{"a", "B"}},

		// UT-302 ケース 3: 名前の中の数字の並びを数の大小で比べる（FR-038。4.118.0 で期待を逆にした——
		// v1.2.0-rc.4 までは文字として比べ、10.md が先だった。4.114.0。利用者の判断）
		{"数字は数として比べる", []string{"10.md", "2.md"}, []string{"2.md", "10.md"}},

		// UT-090 に従って追加
		{"日本語のファイル名", []string{"い.md", "あ.md"}, []string{"あ.md", "い.md"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(readDir(t, mkTree(t, tt.tree...)))

			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Errorf("並び = %v, want %v", got, tt.want)
			}
		})
	}

	// UT-302 ケース 4: 種類で分けて並べない。名前の昇順だけ（FR-031。4.78.0）
	t.Run("4 種類で分けない", func(t *testing.T) {
		got := names(readDirShow(t, mkTree(t, "b.md", "a.png", "c.puml"), Show{Diagrams: true, Images: true}))
		if want := []string{"a.png", "b.md", "c.puml"}; fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("並び = %v, want %v", got, want)
		}
	})
}

// TestReadDir_Truncation は件数の上限を検証する
// （UT-303。根拠: FR-032 / IMP-131）。
//
// **上限ちょうどは切り詰めではない。**
func TestReadDir_Truncation(t *testing.T) {
	tests := []struct {
		name        string
		count       int
		wantLen     int
		wantOmitted int
	}{
		{"上限の 1 つ下", MaxEntriesPerDir - 1, MaxEntriesPerDir - 1, 0},
		{"上限ちょうど", MaxEntriesPerDir, MaxEntriesPerDir, 0},
		{"上限を 1 つ超える", MaxEntriesPerDir + 1, MaxEntriesPerDir, 1},
		{"上限を大きく超える", MaxEntriesPerDir + 234, MaxEntriesPerDir, 234},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := make([]string, tt.count)
			for i := range spec {
				spec[i] = fmt.Sprintf("f%05d.md", i)
			}

			nodes := readDir(t, mkTree(t, spec...))

			if len(nodes) != tt.wantLen {
				t.Errorf("件数 = %d, want %d", len(nodes), tt.wantLen)
			}
			for i, n := range nodes {
				if n.Omitted != tt.wantOmitted {
					t.Errorf("%d 件目の Omitted = %d, want %d", i, n.Omitted, tt.wantOmitted)
					break
				}
			}
		})
	}
}

// TestReadDir_NotRecursive は再帰しないことを検証する
// （UT-304。根拠: FR-032 / IMP-131）。
//
// 深い階層を作って実行時間を測る方法は環境に依存するため採らない（UT-035）。
// **構造で確認する。**
func TestReadDir_NotRecursive(t *testing.T) {
	root := mkTree(t, "a.md", "sub/b.md")
	nodes := readDir(t, root)

	// UT-304 ケース 1: 下位のファイルを含まない
	for _, n := range nodes {
		if n.Name == "b.md" {
			t.Error("下位ディレクトリのファイルが含まれている")
		}
	}

	// UT-304 ケース 2: ディレクトリの子は未読込
	var sub *Node
	for i := range nodes {
		if nodes[i].Name == "sub" {
			sub = &nodes[i]
		}
	}
	if sub == nil {
		t.Fatalf("sub が結果にない: %v", names(nodes))
	}
	if sub.Children != nil {
		t.Errorf("sub.Children = %v, want nil（未読込）", sub.Children)
	}
	if sub.Loaded {
		t.Error("sub.Loaded = true, want false（未読込）")
	}
}

// TestReadDir_Reload は同じディレクトリを読み直すと最新になることを検証する
// （UT-306。根拠: FR-035, FR-037, FR-038 / IMP-131, IMP-137）。
//
// **これは「キャッシュを持たないこと」を固定するテストである。**
// FR-035 は再読み込みの契機を定めているが（v1.1.0 までは 3 つ、v1.2.0 で 5 つ、4.114.0 で並び順の変更を
// 足して 6 つ）、そのどれもが「呼べば最新が返る」ことを前提にしている。前提が崩れればすべての契機が
// 同時に無意味になり、しかも症状は「たまに古い」という形でしか出ない。
//
// **いつ呼び直すかは検証できない。** それを決めるのはフロントエンド
// （IMP-240）であり、UT-002 の対象外である。ここで確かめるのは土台だけ。
func TestReadDir_Reload(t *testing.T) {
	root := mkTree(t, "a.md", "keep.md")

	// UT-306 ケース 1: 間に何もしなければ 2 回とも同じ（境界値を先に。UT-013）
	first := names(readDir(t, root))
	if got := names(readDir(t, root)); !equalNames(first, got) {
		t.Errorf("変更していないのに結果が変わった: %v -> %v", first, got)
	}

	// UT-306 ケース 2: 追加した .md が 2 回目に現れる
	write(t, root, "added.md")
	if got := names(readDir(t, root)); !contains(got, "added.md") {
		t.Errorf("追加した added.md が現れない: %v", got)
	}

	// UT-306 ケース 3: 削除した .md が 2 回目に消える
	if err := os.Remove(filepath.Join(root, "a.md")); err != nil {
		t.Fatalf("削除できない: %v", err)
	}
	if got := names(readDir(t, root)); contains(got, "a.md") {
		t.Errorf("削除した a.md が残っている: %v", got)
	}

	// UT-306 ケース 4: 追加したディレクトリが 2 回目に現れる
	write(t, root, "newdir/inside.md")
	if got := names(readDir(t, root)); !contains(got, "newdir") {
		t.Errorf("追加した newdir が現れない: %v", got)
	}

	// UT-306 ケース 5: 絞り込みは読み直しても効く（UT-301 と対で意味を持つ）
	write(t, root, "note.txt")
	if got := names(readDir(t, root)); contains(got, "note.txt") {
		t.Errorf("読み直しで絞り込みが効いていない: %v", got)
	}

	// UT-306 ケース 6: 表示する種類を変えると、2 回目に画像が現れる
	// （キャッシュをディレクトリのパスだけで引かない。フィルターの切り替えの読み直し。FR-035, FR-037）
	write(t, root, "a.png")
	if got := names(readDir(t, root)); contains(got, "a.png") {
		t.Fatalf("前提: 既定の表示する種類で a.png が出た: %v", got)
	}
	if got := names(readDirShow(t, root, Show{Diagrams: true, Images: true})); !contains(got, "a.png") {
		t.Errorf("画像を表示するようにしても a.png が現れない: %v", got)
	}

	// UT-306 ケース 7: 並び順を変えると、2 回目がその順になる（キャッシュをディレクトリのパスと表示する種類
	// だけで引かない。並び順の切り替えの読み直し。FR-035 の 6 番目の契機。FR-038。4.120.0）
	sorted := mkTree(t, "a.md", "b.md")
	if got := names(readDir(t, sorted)); !equalNames(got, []string{"a.md", "b.md"}) {
		t.Fatalf("前提: 既定の並び順で %v, want [a.md b.md]", got)
	}
	if got := names(readDirSort(t, sorted, defaultShow, Sort{Key: SortName, Desc: true})); !equalNames(got, []string{"b.md", "a.md"}) {
		t.Errorf("並び順を名前の降順にしても %v, want [b.md a.md]", got)
	}
}

// write は root の下にファイルを 1 つ作る（親ディレクトリも作る）。
func write(t *testing.T, root, rel string) {
	t.Helper()

	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("親ディレクトリを作れない: %v", err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatalf("ファイルを作れない: %v", err)
	}
}

func contains(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

func equalNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestReadDir_Path はノードのパスが絶対であることを検証する（IMP-025）。
func TestReadDir_Path(t *testing.T) {
	root := mkTree(t, "a.md", "sub/b.md")

	for _, n := range readDir(t, root) {
		if !filepath.IsAbs(n.Path) {
			t.Errorf("%q の Path = %q, 絶対パスでない", n.Name, n.Path)
		}
		if filepath.Dir(n.Path) != root {
			t.Errorf("%q の Path = %q, want %q の直下", n.Name, n.Path, root)
		}
	}
}

// TestReadDir_Errors は読めないディレクトリの扱いを検証する。
func TestReadDir_Errors(t *testing.T) {
	root := mkTree(t, "a.md")

	if _, err := ReadDir(filepath.Join(root, "nosuch"), defaultShow, Sort{Key: SortName}); err == nil {
		t.Error("存在しないディレクトリでエラーが返らない")
	}
	if _, err := ReadDir(filepath.Join(root, "a.md"), defaultShow, Sort{Key: SortName}); err == nil {
		t.Error("ファイルを指定してもエラーが返らない")
	}
}

// TestPathTo は経路の算出を検証する（UT-305。根拠: FR-032 / IMP-131）。
//
// ファイルシステムには触れないため、存在しないパスで検証できる。
// 区切り文字の違いを持ち込まないよう、比較はスラッシュ区切りで行う（UT-035）。
func TestPathTo(t *testing.T) {
	tests := []struct {
		name   string
		root   string
		target string
		want   []string
	}{
		// UT-305 ケース 2: 直下（境界値を先に。UT-013）
		{"直下のファイル", "/r", "/r/c.md", []string{}},
		{"target が root と同じ", "/r", "/r", []string{}},

		// UT-305 ケース 1: 経路上のディレクトリ
		{"2 階層下", "/r", "/r/a/b/c.md", []string{"/r/a", "/r/a/b"}},
		{"1 階層下", "/r", "/r/a/c.md", []string{"/r/a"}},
		{"4 階層下", "/r", "/r/a/b/c/d/e.md", []string{"/r/a", "/r/a/b", "/r/a/b/c", "/r/a/b/c/d"}},

		// UT-090 に従って追加
		{"冗長な区切りを含む root", "/r/", "/r/a/c.md", []string{"/r/a"}},
		{"target に ./ を含む", "/r", "/r/./a/c.md", []string{"/r/a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PathTo(tt.root, tt.target)
			if err != nil {
				t.Fatalf("PathTo(%q, %q) がエラーを返した: %v", tt.root, tt.target, err)
			}

			slashed := make([]string, len(got))
			for i, p := range got {
				slashed[i] = filepath.ToSlash(p)
			}
			if fmt.Sprint(slashed) != fmt.Sprint(tt.want) {
				t.Errorf("PathTo(%q, %q) = %v, want %v", tt.root, tt.target, slashed, tt.want)
			}
		})
	}
}

// TestPathTo_OutsideRoot はツリー外の対象を検証する（UT-305 ケース 3）。
//
// 期待は `errors.Is(err, ErrOutsideRoot)` が真であること（IMP-131）。**空のスライスで
// 成功にしない。** 空を返すと、ツリー外のファイルを開いたときに「展開する経路がない」
// のか「ツリー外なので経路がない」のかを呼び出し側が区別できない（FR-052）。
func TestPathTo_OutsideRoot(t *testing.T) {
	for _, tt := range []struct{ name, root, target string }{
		{"別のディレクトリ", "/r", "/other/c.md"},
		{"root の親", "/r/sub", "/r/c.md"},
		{"相対的に上へ出る", "/r", "/r/../c.md"},
		// UT-305 ケース 4: 名前の頭が同じ兄弟（文字列の前方一致で判定しない。4.78.0）
		{"名前の頭が同じ兄弟", "/r", "/r2/a.md"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PathTo(tt.root, tt.target)
			if !errors.Is(err, ErrOutsideRoot) {
				t.Errorf("PathTo(%q, %q) = %v, %v。want ErrOutsideRoot", tt.root, tt.target, got, err)
			}
		})
	}
}

// TestPathTo_CaseInsensitiveRoot は、大文字小文字だけが異なるルートの扱いを
// 検証する（IMP-025）。
//
// 期待値が OS で異なるのは仕様どおりである。Windows のパス比較は大文字小文字を
// 区別せず、Linux は区別する。
func TestPathTo_CaseInsensitiveRoot(t *testing.T) {
	got, err := PathTo("/R", "/r/a/c.md")

	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("Windows では大文字小文字を区別しないはず: %v", err)
		}
		if len(got) != 1 || filepath.ToSlash(got[0]) != "/R/a" {
			t.Errorf("PathTo = %v, want [/R/a]", got)
		}
		return
	}

	if !errors.Is(err, ErrOutsideRoot) {
		t.Errorf("Linux では別のディレクトリとして扱うはず: %v, %v", got, err)
	}
}
