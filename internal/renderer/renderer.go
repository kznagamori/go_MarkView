// Package renderer は Markdown を HTML へ変換する（IMP-110 系）。
//
// 変換とシンタックスハイライトは必ずこの Go 側で行う。フロントエンドに
// Markdown パーサやハイライタを置かない（AR-031）。
//
// internal のうち、依存を持たない葉パッケージ（localurl / mdfile / applog）だけを
// 参照する（IMP-012）。
package renderer

import (
	"bytes"
	"fmt"

	"github.com/kznagamori/go_MarkView/internal/applog"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmrenderer "github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading は本文中の見出し 1 つを表す（IMP-110, FR-040）。
//
// JSON のタグはフロントエンドへ渡す形（IMP-302）に合わせる。
type Heading struct {
	Level int    `json:"level"` // 1..6
	Text  string `json:"text"`  // インライン記法を除去したプレーンテキスト
	ID    string `json:"id"`    // 見出しの id 属性の値。user-content- 付き（MD-021, AR-053）
}

// Result は 1 回の変換結果を表す（IMP-110）。
type Result struct {
	HTML          string
	Headings      []Heading
	NeedsMermaid  bool
	NeedsWaveDrom bool // AR-021, MD-090（4.131.0）。IMP-115 と IMP-127 が立てる
	NeedsKaTeX    bool
	NeedsPlantUML bool // AR-021, MD-085。IMP-119 が立てる
	// NoDiagrams は、図のファイルで図が 1 つも無いことを示す（IMP-126, IMP-127。FR-025, FR-026）。
	// 図のファイルの変換（RenderPlantUMLFile / RenderMermaidFile / RenderWaveDromFile）が立てる。`No diagrams found.` の文言はフロントエンドが出す（IMP-290）。
	NoDiagrams bool

	// Comments は、文書の一番外側に単独で置かれた注釈（IMP-139。FR-160。4.169.0・4.170.0）。Markdown だけ。
	Comments CommentBlocks
}

// Options は変換の指定（IMP-110。4.75.0 で位置引数から改めた）。
type Options struct {
	BaseDir string // 相対パス解決の基準ディレクトリ（表示中ファイルのディレクトリ。AR-042）
	RefKey  string // 目印の鍵（IMP-120）。空文字なら目印を付けない
	// TextRefs は修飾の目印（text:<n>）も付けるか（IMP-120。編集モードの間だけ真）。
	// 付けないときも番号は同じに数える（Locate と Visible は付けるかどうかを知らない）。
	TextRefs bool
}

// Renderer は goldmark のパイプラインを保持する（IMP-110）。
//
// 状態を持たないため、複数のゴルーチンから同時に Render を呼んでよい
// （IMP-024）。goldmark の Convert はゴルーチンセーフである。
type Renderer struct {
	md     goldmark.Markdown
	policy *bluemonday.Policy
	body   goldmark.Markdown // TOML の Front Matter を本文として描く（IMP-125。4.160.0。frontmattergh.go）

	unguarded parser.Parser // 数式を守らずに読む。GitHub が数式にするか（IMP-146）と、またいだコード（IMP-113）を見る
}

// New は変換器を作る（IMP-111）。
func New() *Renderer {
	unguarded := newUnguardedParser()
	return &Renderer{
		policy:    Policy(),
		body:      newBodyMarkdown(unguarded),
		unguarded: unguarded,
		md: goldmark.New(
			// 既定の構文解析器のリンクだけを包んだもの（linkend.go。IMP-123）。拡張と構文解析器の
			// 設定より前に置く——後に置くと、それまでに足した設定ごと置き換わる。
			goldmark.WithParser(newParser()),

			goldmark.WithExtensions(
				// GFM の内訳を個別に登録する。表の桁揃えを style 属性ではなく
				// align 属性で出させるためで、これにより出力から style を一掃でき、
				// サニタイズ（IMP-116）で style を許可せずに済む（MD-024, MD-072）。
				tableExtension{},        // 表（tablecolumns.go。4.276.0。BUG-202）
				extension.Strikethrough, // 打消し線（MD-024）
				extension.TaskList,      // タスクリスト（MD-022）
				// 脚注（MD-050）。体裁のクラスに印を付ける（IMP-111。footnoteclass.go。BUG-179）
				footnoteExtension{},
				shortcodeExtension{plain: unguarded}, // 絵文字のショートコード（IMP-147, MD-051。4.208.0。BUG-147）
				// Front Matter（MD-073）は前処理で取り除き、goldmark に渡さない（preprocess。IMP-125）。
				// 4.116.0 で goldmark-meta を外した（利用者の判断。BUG-042）

				alertExtension{}, // GitHub Alerts（IMP-112, MD-040）

				mathExtension{plain: unguarded}, // 数式の保護（IMP-113, MD-060）

				mermaidExtension{}, // Mermaid ブロックの取り出し（IMP-115, MD-080）

				plantUMLExtension{}, // PlantUML ブロックの取り出し（IMP-119, MD-083）

				waveDromExtension{}, // WaveDrom ブロックの取り出し（IMP-115, MD-088。4.131.0）

				bareLinkExtension{}, // 裸の URL とメールアドレスの自動リンク（IMP-138, MD-070。4.163.0。BUG-093）

				refExtension{},   // 編集・並べ替え・リンクの目印（IMP-120）
				fenceExtension{}, // 囲いの行の位置を構文木に残す（IMP-111, IMP-121）

				// ハイライトは Mermaid・PlantUML・WaveDrom・数式の後に置く。いずれも先に
				// 専用ノードへ差し替わり、chroma には渡らない（IMP-114, IMP-115, IMP-119）。
				newHighlighting(),
			),

			goldmark.WithParserOptions(
				// 見出し ID に parser.WithAutoHeadingID() は使わない。GitHub
				// 互換のスラッグ規則（MD-021）と生成結果が異なるためである。
				// 独自の AST 変換で付与する（IMP-111, IMP-117）。
				parser.WithASTTransformers(
					util.Prioritized(headingTransformer{}, 100),
					util.Prioritized(imageTransformer{}, 95), // 画像 URL の書き換え（IMP-118）
					// 生 HTML の有無。サニタイズの後処理を省いてよいかの判断（IMP-116）
					util.Prioritized(rawHTMLTransformer{}, 90),
					// 言語指定の後ろの属性を読ませない（IMP-114。highlight.go）
					util.Prioritized(codeAttrTransformer{}, 85),
				),
			),

			goldmark.WithRendererOptions(
				// 生 HTML を通す。goldmark 段階で落とすと <details> のような
				// 許可要素（MD-072）まで失われるため。安全性の担保は後段の
				// サニタイズ（IMP-116）へ一元化する。この 2 つは必ず対で扱う。
				html.WithUnsafe(),

				// インデント形式のコードブロックもラッパで包む（IMP-115）。
				// 既定の描画器（優先度 1000）より小さい値で上書きする。
				gmrenderer.WithNodeRenderers(
					util.Prioritized(codeBlockRenderer{}, 500),
					// 生 HTML のブロックの前に行番号の目印（IMP-129。4.116.0）。ブロックも行の中の生 HTML も、書き出すときに
					// GFM の tagfilter を当てる（IMP-111。4.160.0。BUG-084）
					util.Prioritized(htmlBlockRenderer{}, 500),
					util.Prioritized(rawHTMLRenderer{}, 500),
					util.Prioritized(strongRenderer{}, 500), // 太字のすぐ内側の太字を 1 つにする（IMP-111。4.283.0。BUG-208）
					// ハイライトしないフェンス付きのコードブロックの各行を包む（IMP-115。4.116.0）。
					// goldmark-highlighting（優先度 200）より小さい値で先に受け、ハイライトするものはそちらへ渡す
					util.Prioritized(newFencedCodeRenderer(), 100),
				),
			),
		),
	}
}

// Render は Markdown を変換する（IMP-110）。
//
// opts.BaseDir は相対パス解決の基準ディレクトリ（表示中ファイルのディレクトリ。
// AR-042）。source は正規化済みの UTF-8 テキストであることを前提とする
// （IMP-103）。opts.RefKey は目印の鍵（IMP-120）。空文字なら目印を付けない。
//
// **アプリケーションは必ず鍵を渡す**（IMP-102）。空にできるのはテストのためである。
func (r *Renderer) Render(source []byte, opts Options) (result Result, err error) {
	baseDir, refKey := opts.BaseDir, opts.RefKey
	// 変換中のパニックをエラーへ変える（IMP-022, FR-111）。
	defer recoverRender(&result, &err)

	// 前処理（Front Matter を本文から除く。IMP-111, IMP-125）。ずれの量は Locate と Visible が使う
	// （IMP-121, IMP-123）。
	original := source
	source, shift, fm := preprocess(source)

	// Context は変換ごとに作る。見出し一覧の受け渡しに使い、同時に走る
	// 変換どうしが干渉しないようにしている（IMP-024, IMP-117）。
	pc := parser.NewContext()
	// 画像 URL の書き換えに使う（IMP-118）。AST 変換器は 1 度しか登録され
	// ないため、変換ごとに変わる値は Context 経由で渡す。
	pc.Set(baseDirKey, baseDir)
	// 目印の鍵（IMP-120）。空なら目印を付けない。修飾の目印は TextRefs が真のときだけ。
	pc.Set(refKeyKey, refKey)
	pc.Set(textRefsKey, opts.TextRefs)
	// TOML の Front Matter があれば、その原文を本文として描いた部分も出す（IMP-125。器は鍵があるときだけ出す）
	pc.Set(tomlBodyKey, refKey != "" && fm != nil && fm.Format == "toml")
	// 行番号の目印（IMP-129）。行は前処理の前のテキストで数え、構文木の位置には前処理のずれを足す。
	if refKey != "" {
		pc.Set(lineInfoKey, &lineInfo{index: newLineIndex(original), shift: shift})
	}

	// goldmark の Convert と同じ 2 段。注釈の位置（IMP-139）を構文木から求めるために分ける。
	var buf bytes.Buffer
	doc := r.md.Parser().Parse(text.NewReader(source), parser.WithContext(pc))
	comments, _ := collectComments(doc, source, shift)
	if needs, _ := pc.Get(needsKaTeXKey).(bool); needs && refKey != "" {
		r.markGitHubMath(doc, source, refKey) // GitHub が文字のまま出す数式の目印（IMP-146。BUG-143）
	}
	alertKey := markUnevenAlerts(doc, source) // 中の開きと閉じがそろわない Alert（alertbox.go。BUG-189）
	if err := r.renderTree(&buf, source, doc); err != nil {
		return Result{}, fmt.Errorf("cannot convert markdown: %w", err)
	}

	headings, _ := pc.Get(headingsKey).([]Heading)
	if headings == nil {
		// 見出しのない文書でも nil ではなく空スライスを返す（UT-203 ケース 5）。
		// JSON では [] になり、フロントエンドが null を場合分けせずに済む。
		headings = []Heading{}
	}

	needsKaTeX, _ := pc.Get(needsKaTeXKey).(bool)
	needsMermaid, _ := pc.Get(needsMermaidKey).(bool)
	needsPlantUML, _ := pc.Get(needsPlantUMLKey).(bool)
	needsWaveDrom, _ := pc.Get(needsWaveDromKey).(bool)
	// 値が無い（変換器が走らなかった）ときは真とみなし、後処理を省かない。
	hasRawHTML, ok := pc.Get(hasRawHTMLKey).(bool)
	if !ok {
		hasRawHTML = true
	}

	// サニタイズは変換パイプラインの最後段に固定で置く（IMP-116, AR-031）。
	// 属性指定だけでは閉じ込められない id の接頭辞と input の除去と、色の span の
	// class への置き換えは、その直後の 1 回の走査で行う（sanitizeAfter）。
	//
	// 色の宣言 1 つだけでない span の style は、サニタイズの**前**に落とす
	// （beforeSanitize）。bluemonday は宣言ごとに絞って color だけを残すため。同じ走査で、生 HTML の img の src と a の href の
	// 空白を %20 に置き換える（IMP-116。4.160.0。BUG-087）。
	// style は生 HTML からしか来ないので、生 HTML が無ければ省く（TOML の本文の中の生 HTML を除く。walksAround）。
	//
	// Front Matter の器（IMP-125）は構文木に入れず、goldmark の出力の前に置いてから、まとめてサニタイズに通す
	// （迂回経路を作らない。AR-031）。鍵が空なら器は無い。
	converted := buf.Bytes()
	// 生 HTML の <pre lang> を、同じ言語のフェンス付きのコードブロックへ置き換える（IMP-115, MD-030。4.160.0。BUG-088）。
	// **Front Matter の器を足す前の本文だけ**を見る（TOML の本文の中の <pre lang> は置き換えない）。
	if hasRawHTML {
		var pre preLangNeeds
		converted, pre = r.replacePreLang(converted, opts)
		needsKaTeX = needsKaTeX || pre.katex
		needsMermaid = needsMermaid || pre.mermaid
		needsPlantUML = needsPlantUML || pre.plantuml
		needsWaveDrom = needsWaveDrom || pre.wavedrom
		mark, _ := pc.Get(htmlMarkKey).(htmlMark)
		// HTML のブロックの文字の中の数式（IMP-148。4.214.0。BUG-153）。リンクと絵文字の前に行う（中を替えない）
		var math bool
		converted, math = mathHTML(converted, mark, refKey)
		needsKaTeX = needsKaTeX || math
		// 生 HTML の文字の中の裸の URL（IMP-138。4.163.0。BUG-093）。pre を置き換えた後に行う（中をリンクにしない）
		converted = linkHTMLText(converted, refKey)
		// HTML のブロックの文字の中の絵文字のショートコード（IMP-147。4.207.0。BUG-146）。リンクにした後に行う（URL の中を替えない）
		marks, _ := pc.Get(headingMarksKey).(*headingMarks)
		converted = expandHTMLShortcodes(converted, mark, marks)
		// Alert の箱を、引用として木に組んでから作る（BUG-189）。HTML のブロックの印を取り除いた後に行う（印は、開きと閉じがそろわない）
		if alertKey != "" {
			if boxed := boxAlerts(converted, alertKey); boxed != nil {
				converted = boxed
			}
		}
	}
	if container := renderFrontMatter(fm, refKey, r.body); container != nil {
		converted = append(container, converted...)
	}
	// TOML の本文（IMP-125。4.160.0）は生 HTML と同じ扱い（書き手の style・空白を含む URL・相対パスの画像がありうる）
	walk := walksAround(pc)
	// 行き先が空か `#` だけのリンクの href は、サニタイズを通る形に替えておき、最後に戻す（emptylink.go。BUG-106）
	links := newEmptyLinks()
	if walk {
		converted = beforeSanitize(converted, links, refKey)
	} else {
		converted = links.hold(converted)
	}
	// 生 HTML の img の src も、同じ走査で画像の記法と同じ規則で書き換える（IMP-118。BUG-033）。
	// 画像の記法から書き換えた URL には imageTransformer が印を付けており、走査はそれを外すだけにする。
	mark, _ := pc.Get(imageMarkKey).(string)
	images := rawImages{on: true, baseDir: baseDir, mark: mark}
	sanitized := links.release(sanitizeAfter(r.policy.SanitizeBytes(converted), walk, images))
	if walk {
		sanitized = wrapRootImages(sanitized)   // 一番外側に直にある生 HTML の画像を段落で包む（rootimage.go。BUG-113）
		sanitized = addDetailsTitles(sanitized) // 題の無い折りたたみに題を足す（detailstitle.go。BUG-200）
	}
	if marks, ok := pc.Get(headingMarksKey).(*headingMarks); ok {
		sanitized, headings = numberHeadings(sanitized, headings, marks) // 生 HTML の見出し（rawheading.go。BUG-139）
	}

	return Result{
		HTML:          wrapLargeEmoji(string(sanitized)), // 最後に 1 度だけ（IMP-145。emojisize.go。BUG-115）
		Headings:      headings,
		NeedsKaTeX:    needsKaTeX,
		NeedsMermaid:  needsMermaid,
		NeedsPlantUML: needsPlantUML,
		NeedsWaveDrom: needsWaveDrom,
		Comments:      comments,
	}, nil
}

// recoverRender は変換中のパニックをエラーへ変換する（IMP-022, FR-111）。
//
// 「どの異常系でも異常終了しない」を実装レベルで保証する 2 か所のうちの 1 つ
// （もう 1 つは app.go の各バインドメソッド）。goldmark の拡張や chroma が
// 想定外の入力で落ちても、その文書が開けないだけで済ませる。
//
// スタックトレースは開発モードでのみ標準エラーへ出す（IMP-023, NFR-041）。
// 環境変数の判定は applog が持つ。ここで os.Getenv しない。
func recoverRender(result *Result, err *error) {
	v := recover()
	if v == nil {
		return
	}

	applog.Recovered("renderer.Render", v)

	// 途中まで組み立てた結果は返さない。呼び出し側は状態画面を出す（UI-052）。
	*result = Result{}
	*err = fmt.Errorf("markdown rendering failed: %v", v)
}
