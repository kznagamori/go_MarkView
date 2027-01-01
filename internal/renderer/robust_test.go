package renderer

import (
	"strings"
	"testing"
	"time"
)

// renderWithin は制限時間つきで変換する（UT-019）。
//
// UT-213 は「panic しないこと」と「時間内に完了すること」の両方を求める。
// time.Sleep で待つのではなく、チャネルと select で待ち合わせる。
func renderWithin(t *testing.T, source string, opts Options, limit time.Duration) (Result, error) {
	t.Helper()

	type outcome struct {
		res Result
		err error
	}
	done := make(chan outcome, 1)

	go func() {
		res, err := New().Render([]byte(source), opts)
		done <- outcome{res, err}
	}()

	select {
	case o := <-done:
		return o.res, o.err
	case <-time.After(limit):
		t.Fatalf("変換が %s 以内に終わらなかった", limit)
		return Result{}, nil
	}
}

// renderLimit は UT-213 の時間予算を返す。
//
// 最も重いケース（1000 段のネスト＝約 1 MB の入力）で実測 1.3 秒。
// 変換時間は入力量におおむね比例し、二乗で増える箇所はない。予算はその
// 数倍を取り、CI の負荷で揺れても落ちないようにする（UT-019）。
func renderLimit() time.Duration {
	return longLimit(10 * time.Second)
}

// longLimit は、時間の上限 d を返す。`-race` では、どれも 90 秒にする（UT-213 の「時間を見るケースの決まり」）。
//
// 上限を直に書かず、必ずこれを通す。`-race` は 6〜15 倍の時間がかかり、直に書いた 16 か所のうち 6 つのテストが、Linux の CI で落ちた（4.301.0）。
func longLimit(d time.Duration) time.Duration {
	if raceEnabled {
		return 90 * time.Second
	}
	return d
}

// longCount は、長い入力を作る繰り返しの数 n を返す。`-race` では 8 分の 1 にする（UT-213 の「時間を見るケースの決まり」）。
//
// 時間が 2 乗に伸びないことは、n のまま動かす通常の実行（Windows の CI と手元）で見る。`-race` で見るのは競合であり、
// 量を減らしても見えるものは変わらない。量そのものが条件のもの（上限の両側・入れ子の深さ）には使わない。
func longCount(n int) int {
	if raceEnabled {
		return n / 8
	}
	return n
}

// TestRender_DoesNotCrash は異常な入力で落ちないことを検証する
// （UT-213。根拠: FR-111, NFR-050 / IMP-022）。
//
// **この観点に限り「panic しないこと」自体が仕様である**（UT-032 の例外）。
// Render はパニックを recover してエラーへ変えるため、ここではエラーも
// 返らないこと（＝そもそも落ちていないこと）まで見る。
//
// **各入力を、鍵なし（Options{}）と鍵あり（鍵 testRefKey、TextRefs も真）の両方で変換する**（4.120.0）
// ——鍵が空なら、目印（IMP-120）・行番号の目印（IMP-129）・Front Matter の器（IMP-125）を付ける処理が
// 動かず、その中の panic を見られない。
func TestRender_DoesNotCrash(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		// UT-213 ケース 6: 空入力
		{"空入力", ""},
		{"空白のみ", "   \n\n   "},

		// UT-213 ケース 1: 深い入れ子
		{"1000 段のネストしたリスト", nestedList(1000)},
		{"1000 段の入れ子引用", strings.Repeat("> ", 1000) + "x"},

		// UT-213 ケース 2: 閉じていない記法
		{"閉じていない強調", strings.Repeat("*", 10000)},
		{"閉じていないリンク", strings.Repeat("[", 10000)},
		{"閉じていない画像", strings.Repeat("![", 5000)},
		{"閉じていないコードフェンス", "```go\nx"},
		{"閉じていない数式", "$" + strings.Repeat("a", 10000)},
		{"閉じていない HTML", strings.Repeat("<div>", 5000)},

		// UT-213 ケース 3: 不正な UTF-8（正規化前の生バイト）
		{"不正な UTF-8", "a\xffb\xfe\xfec"},
		{"不正なバイトのみ", "\xff\xfe\xfd"},

		// UT-213 ケース 4: 極端に長い 1 行
		{"1 MB の 1 行", strings.Repeat("a", 1<<20)},

		// UT-213 ケース 5: 巨大な表
		{"1000 列の表", wideTable(1000)},

		// UT-090 に従って追加
		{"見出しだけが 10000 個", strings.Repeat("# H\n", 10000)},
		{"NUL バイトを含む", "a\x00b"},
	}

	modes := []struct {
		name string
		opts Options
	}{
		{"鍵なし", Options{}},
		{"鍵あり", Options{RefKey: testRefKey, TextRefs: true}},
	}

	for _, mode := range modes {
		for _, tt := range tests {
			t.Run(mode.name+" "+tt.name, func(t *testing.T) {
				// パニックがここまで漏れれば、テストはその時点で失敗する。
				res, err := renderWithin(t, tt.in, mode.opts, renderLimit())
				if err != nil {
					t.Errorf("Render がエラーを返した: %v", err)
				}
				if res.Headings == nil {
					t.Error("Headings が nil。空スライスを返す規約（UT-203 ケース 5）に反する")
				}
			})
		}
	}
}

// nestedList は depth 段の入れ子リストを組み立てる。
func nestedList(depth int) string {
	var b strings.Builder
	for i := range depth {
		b.WriteString(strings.Repeat("  ", i))
		b.WriteString("- x\n")
	}
	return b.String()
}

// wideTable は cols 列の表を組み立てる。
func wideTable(cols int) string {
	var b strings.Builder
	b.WriteString("|" + strings.Repeat(" a |", cols) + "\n")
	b.WriteString("|" + strings.Repeat(" --- |", cols) + "\n")
	b.WriteString("|" + strings.Repeat(" 1 |", cols) + "\n")
	return b.String()
}

// TestRecoverRender はパニックがエラーへ変換されることを検証する
// （UT-213 の前提。根拠: FR-111 / IMP-022）。
//
// Render を外から panic させる手段がないため、遮断そのものを直接見る。
func TestRecoverRender(t *testing.T) {
	res, err := func() (res Result, err error) {
		defer recoverRender(&res, &err)

		res = Result{HTML: "途中まで組み立てた結果"}
		panic("boom")
	}()

	if err == nil {
		t.Fatal("パニックがエラーに変換されていない")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("エラーにパニックの内容が含まれていない: %v", err)
	}
	if res.HTML != "" {
		t.Errorf("途中の結果が返っている: %q", res.HTML)
	}
}

// TestRecoverRender_NoPanic は、パニックがない場合に結果を壊さないことを
// 検証する（recover を無条件にエラー化していないかの確認）。
func TestRecoverRender_NoPanic(t *testing.T) {
	res, err := func() (res Result, err error) {
		defer recoverRender(&res, &err)

		res = Result{HTML: "ok"}
		return res, nil
	}()

	if err != nil {
		t.Errorf("エラーが返った: %v", err)
	}
	if res.HTML != "ok" {
		t.Errorf("結果が壊れている: %q", res.HTML)
	}
}

// TestRender_LazyLoadFlags は遅延ロードのフラグの組み合わせを検証する
// （UT-212。根拠: AR-021, NFR-013, MD-061, MD-082, MD-085, MD-090 / IMP-113, IMP-115, IMP-119。WaveDrom は 4.133.0）。
//
// **誤って true になると遅延ロードの効果が失われる。** ケース 1・6〜8・10・11 が要。
func TestRender_LazyLoadFlags(t *testing.T) {
	tests := []struct {
		name         string
		in           string
		wantMermaid  bool
		wantKaTeX    bool
		wantPlantUML bool
		wantWaveDrom bool
	}{
		// UT-212 ケース 1・6・7・8・10・11: 立ってはいけない場合
		{"プレーンな Markdown", "# H\n\npara と `code`", false, false, false, false},
		{"コードブロック内の mermaid という文字列", "```go\nmermaid := 1\n```", false, false, false, false},
		{"コードブロック内の plantuml という文字列", "```go\nplantuml := 1\n```", false, false, false, false},
		{"本文中の mermaid という語", "mermaid と katex の話", false, false, false, false},
		{"本文中の plantuml という語", "plantuml と puml の話", false, false, false, false},
		{"通貨表記", "$100 と $200", false, false, false, false},
		// UT-212 ケース 10: 言語指定が wavedrom でなければ対象外（別名の wavejson も。MD-088）
		{"コードブロック内の wavedrom という文字列", "```go\nwavedrom := 1\n```", false, false, false, false},
		{"wavejson のブロックだけ", "```wavejson\n{ signal: [] }\n```", false, false, false, false},
		// UT-212 ケース 8: 生 HTML で書いた図のブロックを数えない（NFR-013, BUG-014）
		{
			"生 HTML で書いた PlantUML のブロック",
			`<div class="code-block" data-plantuml="1" data-source="@startuml&#10;a -> b&#10;@enduml"><pre class="plantuml-source"></pre></div>`,
			false, false, false, false,
		},
		// UT-212 ケース 11: ケース 8 と同じ（4.133.0）
		{
			"生 HTML で書いた WaveDrom のブロック",
			`<div class="code-block" data-wavedrom="1" data-source="{ signal: [] }"><pre class="wavedrom-source"></pre></div>`,
			false, false, false, false,
		},

		// UT-212 ケース 2〜5・9
		{"Mermaid のみ", "```mermaid\ngraph TD\n```", true, false, false, false},
		{"数式のみ", "$a+b$", false, true, false, false},
		{"ブロック数式のみ", "$$a+b$$", false, true, false, false},
		{"math コードブロックのみ", "```math\na+b\n```", false, true, false, false},
		{"PlantUML のみ", "```plantuml\n@startuml\n@enduml\n```", false, false, true, false},
		{"puml のみ", "```puml\n@startuml\n@enduml\n```", false, false, true, false},
		{"WaveDrom のみ", "```wavedrom\n{ signal: [] }\n```", false, false, false, true},
		{"Mermaid と数式", "```mermaid\ngraph TD\n```\n\n$a+b$", true, true, false, false},
		{
			"4 つとも",
			"```mermaid\ngraph TD\n```\n\n$a+b$\n\n```plantuml\n@startuml\n@enduml\n```\n\n```wavedrom\n{ signal: [] }\n```",
			true, true, true, true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := New().Render([]byte(tt.in), Options{})
			if err != nil {
				t.Fatalf("Render がエラーを返した: %v", err)
			}
			if res.NeedsMermaid != tt.wantMermaid {
				t.Errorf("NeedsMermaid = %v, want %v", res.NeedsMermaid, tt.wantMermaid)
			}
			if res.NeedsKaTeX != tt.wantKaTeX {
				t.Errorf("NeedsKaTeX = %v, want %v", res.NeedsKaTeX, tt.wantKaTeX)
			}
			if res.NeedsPlantUML != tt.wantPlantUML {
				t.Errorf("NeedsPlantUML = %v, want %v", res.NeedsPlantUML, tt.wantPlantUML)
			}
			if res.NeedsWaveDrom != tt.wantWaveDrom {
				t.Errorf("NeedsWaveDrom = %v, want %v", res.NeedsWaveDrom, tt.wantWaveDrom)
			}
		})
	}
}
