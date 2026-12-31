package main

// 描画スモークの検証用文書（testdata/smoke.md）の要素の並び（BR-054, UT-815）。
//
// **どの要素がどの由来かを、種類ごとの出現順でリテラルとして持つ。** 文書の側に印を足さない——
// サニタイズを通る属性で印を付けると、その印自体が照合の結果に影響しうる。**testdata/smoke.md の
// 要素を足したり消したりしたら、ここも直す。** 食い違うと「数が違う」で落ちる（UT-815 のケース 9）。
// refs.go から分けた（400 行の目安。IMP-011。v1.2.0 で修飾できるブロックの一覧が増えたため）。

// smokeRefLayout は testdata/smoke.md の並び。**testdata/smoke.md と一致させる。**
// 食い違うと「数が違う」で落ちる（UT-815 のケース 9）。
var smokeRefLayout = refLayout{
	Checkboxes: []string{
		originGFM, originGFM, // - [ ] / - [x]
		originWrongKey, originNoKey, originBadShape,
	},
	Tables: []string{
		// 先頭の Front Matter の器の中の表（4.118.0）: 一番外の縦の表、tags の 1 行の表とその中の 1 行の表（4.337.0）、owner の横の表。
		// **目印を持たない GFM の要素**（table: の目印を持たず、並べ替えのボタンも付かない。FR-029。UT-815 のケース 32）
		originGFMNone, originGFMNone, originGFMNone, originGFMNone,
		originGFM, // 本体 2 行（ボタンが付く）
		originGFM, // 本体 1 行（ボタンが付かない）
		originWrongKey, originNoKey, originBadShape,
		originGFM, // 題の無い折りたたみのあるセルの表（1 列。本体 1 行。4.274.0）
		// リストの項目の中の生 HTML の表 3 つ（4.284.0。BUG-209）
		originNoKey, originNoKey, originNoKey,
	},
	Cells: []string{
		// 先頭の Front Matter の器の中のセル（4.118.0。文書の順）: title の th・td、tags の th・td と中の 1 行の表の
		// td 2 つ（1 つ目の中の 1 行の表の td 2 つ（smoke / e2e）と、test。4.337.0）、math の th・td（4.219.0）、owner の th・td と中の横の表の th 2 つ（name / role）・td 2 つ（markview / test）。
		// どれも cell: の目印を持たない（gfm-none）
		originGFMNone, originGFMNone,
		originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone,
		originGFMNone, originGFMNone,
		originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone,
		// 本体 2 行の表: 見出し 2 + 本体 2 行 x 2 列
		originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
		// 本体 1 行の表: 見出し 2 + 本体 1 行 x 2 列
		originGFM, originGFM, originGFM, originGFM,
		// 生 HTML の表（1 列。見出し 1 + 本体 2 行）
		originWrongKey, originWrongKey, originWrongKey,
		originNoKey, originNoKey, originNoKey,
		originBadShape, originBadShape, originBadShape,
		// 題の無い折りたたみのあるセルの表: 見出し 1 + 本体 1 行（4.274.0）
		originGFM, originGFM,
		// リストの項目の中の生 HTML の表 3 つ（1 セルずつ。4.284.0）
		originNoKey, originNoKey, originNoKey,
	},
	Links: []linkSpec{
		{originGFM, "../docs/bugs/2026-09-06-bug-008-broken-image-alt-webkitgtk.md"},
		{originGFM, "../docs/bugs/2026-11-30-bug-033-raw-html-img-relative.md"}, // 生 HTML の画像の説明（4.106.0）
		{originGFM, "../docs/bugs/2026-09-14-bug-011-document-id-collision.md"},
		{originGFM, "./e2e/docs/design.md#api"},
		{originGFM, "https://example.com/p"},
		{Origin: originWrongKey},
		{Origin: originNoKey},
		{Origin: originBadShape},
		{originGFM, "../docs/bugs/2026-09-14-bug-014-diagram-marker-spoofing.md"},
		// v1.2.0 の見える文字の照合の節（脚注の参照・書き手が脚注のクラスを書いた参照（BUG-179）・裸の www・脚注の戻りリンク）
		{Origin: originGFMNone},
		{Origin: originNoKey},
		{originGFM, "www.example.com/q"},
		// 裸の URL の段落と、生 HTML で偽装した範囲（4.163.0。BUG-093）
		{originGFM, "../docs/bugs/2026-12-19-bug-093-bare-url-autolink.md"},
		{originGFM, "https://example.com/a"},
		{originGFM, "https://example.com/b"},
		{originGFM, "www.example.com/c"},
		{Origin: originNoKey},
		// GitHub が文字のまま出す数式の段落（4.204.0。BUG-143）
		{originGFM, "../docs/bugs/2026-12-27-bug-143-github-view-math-text.md"},
		// 段落の途中の $$…$$ の段落（4.206.0。BUG-145）
		{originGFM, "../docs/bugs/2026-12-27-bug-145-math-in-paragraph.md"},
		// GitHub が書いたとおりには渡さない数式の段落（4.213.0。BUG-152）
		{originGFM, "../docs/bugs/2026-12-27-bug-152-github-view-math-backslash.md"},
		// Front Matter の値の数式を装ったものの説明の段落（4.219.0。BUG-158）
		{originGFM, "../docs/bugs/2026-12-27-bug-158-front-matter-math.md"},
		// リストや折りたたみの中の $$…$$ の説明の段落（4.220.0。BUG-159）
		{originGFM, "../docs/bugs/2026-12-27-bug-159-github-view-nested-display-math.md"},
		// GitHub が文字だけで出すリンクの段落（4.250.0。BUG-178）。Markdown の 2 つと、生 HTML の 2 つ（後ろは印を装ったもの）
		{originGFM, "../docs/bugs/2026-12-29-bug-178-colon-in-link-target.md"},
		{originGFM, "#fig:a"},
		{originGFM, "dtw.html#eq:b"},
		{Origin: originNoKey},
		{Origin: originNoKey},
		// コードブロックから始まる項目の段落（4.264.0。BUG-192）
		{originGFM, "../docs/bugs/2026-12-29-bug-192-list-marker-before-code-block.md"},
		// 空のコードブロックの段落（4.265.0。BUG-193）
		{originGFM, "../docs/bugs/2026-12-29-bug-193-empty-code-block-height.md"},
		// 数式のある見出しの段落（4.266.0。BUG-194）
		{originGFM, "../docs/bugs/2026-12-29-bug-194-github-view-heading-math-height.md"},
		// 数式の中の空きの段落（4.305.0。BUG-225）
		{originGFM, "../docs/bugs/2026-12-30-bug-225-math-space-lost.md"},
		// 式から始まる項目の段落（4.309.0。BUG-228）
		{originGFM, "../docs/bugs/2026-12-30-bug-228-github-view-math-item-height.md"},
		// 題の無い折りたたみの段落（4.274.0。BUG-200）
		{originGFM, "../docs/bugs/2026-12-30-bug-200-details-without-summary.md"},
		// HTML の表から始まる項目の段落（4.284.0。BUG-209）
		{originGFM, "../docs/bugs/2026-12-30-bug-209-list-item-html-table-gap.md"},
		// 中身の無い要素の後ろの文字と、水平線から始まる項目の段落（4.294.0。BUG-219）
		{originGFM, "../docs/bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md"},
		{Origin: originNoKey}, // 中身の無い <a name>
		{Origin: originGFMNone},
	},
	Blocks: []blockSpec{
		// Mermaid の 7 種類
		{Origin: originGFM, Kind: blockMermaid}, {Origin: originGFM, Kind: blockMermaid}, {Origin: originGFM, Kind: blockMermaid},
		{Origin: originGFM, Kind: blockMermaid}, {Origin: originGFM, Kind: blockMermaid}, {Origin: originGFM, Kind: blockMermaid},
		{Origin: originGFM, Kind: blockMermaid},
		// PlantUML の 2 種類
		{Origin: originGFM, Kind: blockPlantUML}, {Origin: originGFM, Kind: blockPlantUML},
		// ラベルに id を書いた Mermaid
		{Origin: originGFM, Kind: blockMermaid},
		// 生 HTML で偽装したブロック
		{Origin: originWrongKey, Kind: blockPlantUML}, // !include を含む
		{Origin: originNoKey, Kind: blockMermaid},
		{Origin: originBadShape, Kind: blockMermaid},
		{Origin: originNoKey, Kind: blockCode}, // data-source だけを偽装したコードブロック
		// WaveDrom の節（4.133.0）。描ける 4 つ（標準の形の signal・narrow の signal・reg・assign）と、描けない 2 つ
		// （式で書いた原文・上限を超える原文）と、取り込み指令で拒んだ PlantUML
		{Origin: originGFM, Kind: blockWaveDrom}, {Origin: originGFM, Kind: blockWaveDrom},
		{Origin: originGFM, Kind: blockWaveDrom}, {Origin: originGFM, Kind: blockWaveDrom},
		{Origin: originGFM, Kind: blockWaveDrom, Undrawable: true}, {Origin: originGFM, Kind: blockWaveDrom, Undrawable: true},
		{Origin: originGFM, Kind: blockPlantUML, Undrawable: true},
		// 生 HTML で偽装した WaveDrom
		{Origin: originWrongKey, Kind: blockWaveDrom},
		{Origin: originNoKey, Kind: blockWaveDrom},
		{Origin: originBadShape, Kind: blockWaveDrom},
	},
	Codes: []string{
		originGFM,     // ```go
		originGFMNone, // 字下げ形式のコードブロック（目印を持たない）
		originWrongKey, originNoKey, originBadShape,
		originGFM, originGFM, // リストの項目の先頭の囲み 2 つ（4.264.0。生 HTML の <pre> は目印を持たず、数えない）
		originGFM, originGFM, // 中身が空の囲み 2 つ（4.265.0。同じ）
	},
	Texts:        smokeTextLayout,
	Lines:        smokeLineLayout,
	FrontMatters: smokeFrontMatterLayout,
}

// smokeFrontMatterLayout は testdata/smoke.md の div.front-matter の並び（4.118.0。UT-815 のケース 29〜31）。
// 先頭の Front Matter から Go が出す器（本文の先頭）と、「行番号と Front Matter の目印」の節の生 HTML の器 3 つ
// （data-ref が別の鍵の `…:frontmatter`・無し・`…:frontmatter:0`。最後のものはサニタイズで data-ref が落ちる。
// UT-209 のケース 44）。
var smokeFrontMatterLayout = []string{originGFM, originWrongKey, originNoKey, originBadShape}

// smokeTextLayout は testdata/smoke.md の p / h1〜h6 / li の並び（144 個）。**testdata/smoke.md と一致させる。**
//
// 見出しと Markdown の段落・詰まったリストの項目は gfm。Alerts の見出しの p と、広いリストと脚注の li は
// gfm-none（目印は中の p に付く）。生 HTML のブロックの p（偽の目印の節）は目印を持たないので raw-no-key。
// **先頭の Front Matter の器は p / h / li を持たない**（表と原文の pre だけ。4.118.0）。
var smokeTextLayout = []string{
	// 0〜6: 冒頭（見出し・段落 2・IMPORTANT 2 つ）
	originGFM, originGFM, originGFM, originGFMNone, originGFM, originGFMNone, originGFM,
	// 7〜15: Mermaid の見出し（h2・h3 x 7）と PlantUML の h2
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 16〜19: PlantUML の IMPORTANT 2 つ
	originGFMNone, originGFM, originGFMNone, originGFM,
	// 20〜25: PlantUML の h3 x 2、数式の h2 と段落 3
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 26〜29: 画像の h2・段落・IMPORTANT
	originGFM, originGFM, originGFMNone, originGFM,
	// 30〜39: 画像の説明 5 つと画像の段落 4 つと、生 HTML の画像を Go が包んだ段落 1 つ（35。目印を持たないので
	// raw-no-key。IMP-116。4.181.0。BUG-113。それまでは包まず、説明だけが段落だった）
	originGFM, originGFM, originGFM, originGFM, originGFM, originNoKey, originGFM, originGFM, originGFM, originGFM,
	// 40〜43: 文書の id の h2・段落・IMPORTANT
	originGFM, originGFM, originGFMNone, originGFM,
	// 44〜48: Status の h3 と段落、ラベルの h3 と段落、目印の照合の h2
	originGFM, originGFM, originGFM, originGFM, originGFM,
	// 49〜51: 目印の照合の IMPORTANT（本文の段落 2 つ）
	originGFMNone, originGFM, originGFM,
	// 52〜57: GFM の表・タスク・リンクの節（h3・段落 2・タスクの li 2・リンクの段落）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 58〜65: 偽の目印の節（h3・段落と、生 HTML の p x 6）
	originGFM, originGFM,
	originNoKey, originNoKey, originNoKey, originNoKey, originNoKey, originNoKey,
	// 66〜71: 偽装した図の節、コードブロックと修飾の目印の節
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 72〜75: 広いリスト（li は gfm-none、中の p は gfm）
	originGFMNone, originGFM, originGFMNone, originGFM,
	// 76〜78: 生 HTML で偽装した修飾の目印
	originWrongKey, originNoKey, originBadShape,
	// 79〜82: 行番号と Front Matter の目印の節（h2・段落 2 と、生 HTML の `<p data-line="<別の鍵>:5">`。4.118.0）。
	// 生 HTML の p は text の目印を持たないので raw-no-key（UT-815）。偽の器 3 つは p を持たない
	originGFM, originGFM, originGFM, originNoKey,
	// 83〜92: 見える文字の照合の節（h2・段落 7・入れ子のリストの li 2。大きく出す絵文字の段落は 4.187.0）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 93〜95: 詰まったリストの項目の中の生 HTML（段落と、詰まったリストの li 2。中の生 HTML の div は数えない。
	// IMP-266。4.125.0）
	originGFM, originGFM, originGFM,
	// 96〜105: WaveDrom の節（h2 と段落 9 つ。生 HTML で偽装したブロックは p を持たない。4.133.0）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 106〜108: 裸の URL の段落・偽装した範囲の説明と生 HTML の p（4.163.0）
	originGFM, originGFM, originNoKey,
	// 109〜111: GitHub が文字のまま出す数式の段落・偽装したものの説明と生 HTML の p（4.204.0）
	originGFM, originGFM, originNoKey,
	// 112・113: 段落の途中の $$…$$ の段落と、$$…$$ を 2 つ並べた段落（4.206.0）
	originGFM, originGFM,
	// 114・115: GitHub が書いたとおりには渡さない数式の段落と、生 HTML で偽装したものの p（4.213.0）
	originGFM, originNoKey,
	// 116・117: Front Matter の値の数式を装ったものの説明と、生 HTML の p（4.219.0）
	originGFM, originNoKey,
	// 118〜120: リストや折りたたみの中の $$…$$ の節（段落と、広いリストの li と中の p。4.220.0）
	originGFM, originGFMNone, originGFM,
	// 121: GitHub が文字だけで出すリンクの段落（4.250.0）
	originGFM,
	// 122〜127: コードブロックから始まる項目の節（段落と、文字のブロックを持たない li 5 つ。li は修飾の目印を持たない。4.264.0）
	originGFM, originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone,
	// 128: 空のコードブロックの段落（4.265.0）
	originGFM,
	// 129〜131: 数式のある見出しの節（段落と見出し 2 つ。4.266.0）
	originGFM, originGFM, originGFM,
	// 132: 数式の中の空きの段落（4.305.0）
	originGFM,
	// 133〜135: 式から始まる項目の節（段落と、文字のブロックを持たない li 2 つ。4.309.0）
	originGFM, originGFMNone, originGFMNone,
	// 136: 題の無い折りたたみの段落（4.274.0）
	originGFM,
	// 137〜142: HTML の表から始まる項目の節（段落と、文字のブロックを持たない li 5 つ。4.284.0）
	originGFM, originGFMNone, originGFMNone, originGFMNone, originGFMNone, originGFMNone,
	// 143〜145: 中身の無い要素の後ろの文字と、水平線から始まる項目の節（段落・文字の li・文字のブロックを持たない li。4.294.0）
	originGFM, originGFM, originGFMNone,
	// 146・147: 脚注（li は gfm-none、中の p は gfm）
	originGFMNone, originGFM,
}

// smokeLineLayout は testdata/smoke.md の data-line を持つ要素の並び（219 個。4.118.0。WaveDrom の節の
// 20 個は 4.133.0、裸の URL の 3 個は 4.163.0、大きく出す絵文字の 1 個は 4.187.0、文字のまま出す数式の 3 個は 4.204.0、
// 段落の途中の $$…$$ の 2 個は 4.206.0、書いたとおりには渡さない数式の 3 個は 4.213.0、Front Matter の値の数式の 3 個（表の行 1 つと、
// 装ったものの 2 個。**ここから後ろのコメントの番号は、1 つずつ小さい**）は 4.219.0、リストや折りたたみの中の $$…$$ の 8 個は 4.220.0、文字だけで出すリンクの 1 個は 4.250.0、
// コードブロックから始まる項目の 10 個は 4.264.0、空のコードブロックの節の 2 個は 4.265.0、数式のある見出しの節の 3 個は 4.266.0、数式の中の空きの 2 個は 4.305.0、式から始まる項目の 5 個は 4.309.0、題の無い折りたたみの節の 3 個は 4.274.0、HTML の表から始まる項目の節の 10 個は 4.284.0、水平線から始まる項目の節の 4 個は 4.294.0。UT-815 の
// ケース 26〜28）。
// **testdata/smoke.md と一致させる。**
//
// **IMP-129 の表を testdata/smoke.md に当てて人が数えた**（v1.2.0-rc.4 までの実装は data-line を出さないため、
// 列挙では得られない）。付くのは、段落の p（Alert・リスト・脚注の中を含む。文字の行を持つもの）・見出し・リストの
// li・表の thead と本体の tr・コードブロックと図の器（div.code-block）・数式のブロック（div.math-block）・Alert の
// div・生 HTML のブロックの直前の span.line-mark・Front Matter の器と一番外の縦の表の tr である。**付かないのは**、
// Alert の見出しの p・脚注の定義の li・表の見出しの行の tr（目印は thead）・コードの各行の span.line・Go が脚注の
// 一覧の前に出す hr・生 HTML の要素そのもの。並びは文書の順（親が子より前。脚注は文書の末尾）。
// 図の器と svg の子孫は集めない（collect.js の outsideDiagram）。
//
// 由来は gfm と raw-wrong-key だけである（形の崩れた値はサニタイズが落とし、鍵の無い要素は data-line を持たない）。
// **行の値は持たない**——判定は lineOf の結果と data-line に書かれた行を比べる（marks.go）。
var smokeLineLayout = []string{
	// 0〜4: 先頭の Front Matter の器（1 行目）と、一番外の縦の表の tr 4 つ（title / tags / math / owner。キーの行）
	originGFM, originGFM, originGFM, originGFM, originGFM,
	// 4〜10: 冒頭（h1・段落 2・IMPORTANT の Alert の div と中の p を 2 組）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 11〜25: Mermaid の h2 と、h3 と図の器を 7 組
	originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 26〜34: PlantUML の h2、IMPORTANT の Alert の div と p を 2 組、h3 と図の器を 2 組
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 35〜40: 数式の h2・段落 2・$$ の数式のブロック・段落・```math の数式のブロック
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 41〜55: 画像の h2・段落・IMPORTANT の Alert の div と p・説明と画像の段落 5 つ（生 HTML の img と <picture> の HTML
	// ブロックの前の span.line-mark 2 つを挟む。<picture> は 4.172.0。**ここから後ろの番号は 1 つずつ大きい**）・説明と
	// 画像の段落 4 つ
	originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM,
	// 55〜63: 文書の id の h2・段落・IMPORTANT の Alert の div と p・Status の h3 と段落・ラベルの h3 と段落・図の器
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 64〜67: 目印の照合の h2・IMPORTANT の Alert の div と p 2 つ
	originGFM, originGFM, originGFM, originGFM,
	// 68〜78: GFM の表・タスク・リンクの節（h3・段落・表の thead と tr 2・段落・表の thead と tr 1・タスクの li 2・
	// リンクの段落）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM,
	// 79〜89: 偽の目印の節（h3・段落と、生 HTML のブロック 9 つの前の span.line-mark。チェックボックスの p 3・表 3・
	// リンクの p 3）
	originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 90〜95: 偽装した図の節（h3・段落と、生 HTML のブロック 4 つの前の span.line-mark）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 96〜111: コードブロックと修飾の目印の節（h2・段落・```go の器・段落・字下げ形式の器・段落・広いリストの li と
	// 中の p を 2 組・生 HTML のブロック 6 つの前の span.line-mark）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 112〜119: 行番号と Front Matter の目印の節（h2・段落 2・生 HTML の器 3 つと生 HTML の p の前の span.line-mark 4 つ・
	// 別の鍵の data-line を書いた生 HTML の p）
	originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM,
	originWrongKey,
	// 120〜129: 見える文字の照合の節（h2・段落 7・入れ子のリストの li 2。大きく出す絵文字の段落は 4.187.0）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 130〜134: 詰まったリストの項目の中の生 HTML の節（段落・li と中の生 HTML の前の span.line-mark を 2 組。4.125.0）
	originGFM, originGFM, originGFM, originGFM, originGFM,
	// 135〜154: WaveDrom の節（h2・段落・段落と図の器を 7 組（WaveDrom 6 つと、拒んだ PlantUML）・段落・生 HTML の
	// ブロック 3 つの前の span.line-mark。4.133.0）
	originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM,
	originGFM, originGFM, originGFM,
	// 155〜157: 裸の URL の段落・偽装した範囲の説明と、生 HTML の p の前の span.line-mark（4.163.0）
	originGFM, originGFM, originGFM,
	// 158〜160: 文字のまま出す数式の段落・偽装したものの説明と、生 HTML の p の前の span.line-mark（4.204.0）
	originGFM, originGFM, originGFM,
	// 161・162: 段落の途中の $$…$$ の段落と、$$…$$ を 2 つ並べた段落（4.206.0）
	originGFM, originGFM,
	// 163〜165: GitHub が書いたとおりには渡さない数式の段落と、数式のブロックと、偽装したものの前の目印（4.213.0）
	originGFM, originGFM, originGFM,
	// 166・167: Front Matter の値の数式を装ったものの説明と、生 HTML の p の前の span.line-mark（4.219.0）
	originGFM, originGFM,
	// 168〜175: リストや折りたたみの中の $$…$$ の節（段落・広いリストの li と中の p・数式のブロック 2 つ・折りたたみの開きの前の
	// span.line-mark・数式のブロック・閉じの前の span.line-mark。4.220.0）
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 176: GitHub が文字だけで出すリンクの段落（4.250.0）
	originGFM,
	// 177〜186: コードブロックから始まる項目の節（段落・囲みの項目の li と器・入れ子の外の li と中の li と器・生 HTML の <pre> の
	// 項目の li とその前の span.line-mark を 2 組。4.264.0）
	originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM,
	originGFM, originGFM, originGFM, originGFM,
	// 187・188: 空のコードブロックの節（段落と、生 HTML の <pre> の前の span.line-mark。**囲みの器は、中身の行が無いので付かない**。
	// IMP-129。4.265.0）
	originGFM, originGFM,
	// 189〜191: 数式のある見出しの節（段落と見出し 2 つ。4.266.0）
	originGFM, originGFM, originGFM,
	// 192・193: 数式の中の空きの節（段落と、数式のブロック。4.305.0）
	originGFM, originGFM,
	// 194〜198: 式から始まる項目の節（段落と、li とその中の数式のブロックが 2 組。4.309.0）
	originGFM, originGFM, originGFM, originGFM, originGFM,
	// 199〜201: 題の無い折りたたみの節（段落と、表の見出しの行・本文の行。4.274.0）
	originGFM, originGFM, originGFM,
	// 202〜211: HTML の表から始まる項目の節（段落と、li とその中の span.line-mark。2 つ目は入れ子で、li が 2 つ。4.284.0）
	originGFM,
	originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM, originGFM,
	// 212〜215: 中身の無い要素の後ろの文字と、水平線から始まる項目の節（段落・文字の li・水平線の li と hr。4.294.0）
	originGFM, originGFM, originGFM, originGFM,
	// 216: 脚注の中の p（定義の行。脚注は文書の末尾に描かれる。定義の li には付かない）
	originGFM,
}
