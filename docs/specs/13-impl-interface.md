# 13. 実装仕様: Go ↔ フロントエンド インターフェース

> 索引: [README](README.md) | 実装仕様: [10](10-impl-overview.md) / [11](11-impl-backend.md) / [12](12-impl-frontend.md) / **13**

本文書は、Go 側（`desktop` パッケージの `App`。IMP-011）がフロントエンドへ公開するメソッドと、Go 側から送出するイベント、およびその間でやり取りするデータ型を定める。ここが両者の唯一の接点であり、**この境界の規約は厳密に守る**（AR-061）。

## 13.1 方針（IMP-300 系）

### IMP-300: 設計原則 **MUST**

1. **往復回数を最小化する。** 1 つの利用者操作に対する呼び出しは原則 1 回とし、必要な情報をまとめて返す（AR-061）。
2. **判断は Go 側に置く。** パスの解釈、リンク先の種類判定、拡張子の判定、サイズ判定をフロントエンドで行わない。フロントエンドは「利用者が何をしたか」を伝え、結果を描画する。
3. **フロントエンドから任意のパスを渡せる API を作らない。** ファイルを開く経路は、ダイアログ・ドロップ・引数・ツリー・リンク・履歴の 6 つに限る（IMP-192）。**ファイルツリーの操作（IMP-196。4.75.0）はパスを受け取るが、Go 側で「いまのツリーが見せているもの」であることを確かめてから使う**（IMP-135, FR-036）。任意のパスを開く・起動する汎用の API ではない。**書き込み（IMP-316）も例外ではない。** フロントエンドが渡すのは目印（IMP-120）と文字列（修飾では、選んだ位置と見えている文字。IMP-124）だけであり、書き込み先は Go 側が持つ表示中の文書に限る（FR-143）。**コメントの書き込み（IMP-324。4.169.0）で渡すのは、行番号・控える文字・コメントの文・どのコメントか・一覧の版だけである**（FR-161）。**図の PNG 保存（FR-123。4.116.0）も、フロントエンドが渡すのは画像のバイト列と「どの図か」（種類と番号）と文書の版（パスではない。FR-123 に 4.116.0 で書き足した。利用者の判断）だけであり、保存先は Go 側が OS の保存ダイアログで得る**（IMP-310, IMP-318）。
4. **状態の正は Go 側にある。** フロントエンドの `state`（IMP-210）は写しである。

### IMP-301: 命名と型 **MUST**

- バインドメソッドは Go の慣習どおり大文字始まり。Wails は JavaScript 側で先頭小文字に変換する。
- DTO は `desktop/dto*.go`（IMP-011）に定義し、`json` タグで JavaScript 側のフィールド名（キャメルケース）を明示する。
- 時刻は RFC 3339 の文字列、パスは絶対パスの文字列とする（パスの例外: `png-exists` / `png-permission` / `png-same-file` の `ErrorDTO.Path` はベース名、`link-not-found` と、リンクの経路の `open-failed` の `ErrorDTO.Path` はリンクの生値。IMP-315。4.116.0）。**ただし、ツリーの項目の日時（`TreeNodeDTO` の `created` / `modified`。IMP-304）は Unix ミリ秒の整数とする**（4.116.0。Claude の案）——フロントエンドはローカル時刻に書き直すだけで（UI-034）、作成日時を取れないことを 0 で表すため（`filetree.Node` と同じ値。IMP-130, IMP-136）。
- `null` を返しうるフィールドはポインタ型とし、その旨を本文書に記す。

## 13.2 データ型（IMP-302 系）

### IMP-302: DocumentDTO **MUST**

```go
type DocumentDTO struct {
    Path          string             `json:"path"`          // 絶対パス
    DisplayPath   string             `json:"displayPath"`   // ステータス表示用（UI-060）
    Name          string             `json:"name"`          // ベース名（画面の中の表示に使う。**ウィンドウタイトルは Go 側が変える**。UI-013, IMP-192）
    OutsideTree   bool               `json:"outsideTree"`   // FR-052
    HTML          string             `json:"html"`          // サニタイズ済み（IMP-116）
    Headings      []renderer.Heading `json:"headings"`      // FR-040
    LineCount     int                `json:"lineCount"`     // UI-060。行番号の列の幅（桁数。IMP-267。4.116.0）
    Encoding      string             `json:"encoding"`      // 常に "UTF-8"
    NeedsMermaid  bool               `json:"needsMermaid"`  // AR-021
    NeedsKaTeX    bool               `json:"needsKaTeX"`    // AR-021
    NeedsPlantUML bool               `json:"needsPlantUML"` // AR-021, MD-085
    NeedsWaveDrom bool               `json:"needsWaveDrom"` // AR-021, MD-090（4.131.0）
    Scroll        ScrollDTO          `json:"scroll"`        // 描画後のスクロール指示
    Warnings      []string           `json:"warnings"`      // 警告の Kind（IMP-315）

    // v1.1.0（FR-120〜FR-144）
    SameDocument  bool               `json:"sameDocument"`  // 直前の表示と同じファイルか（1.7。IMP-192）
    Trigger       string             `json:"trigger"`       // "open" | "reload" | "watch" | "edit"（IMP-192）
    RefKey        string             `json:"refKey"`        // 目印の鍵（IMP-120）
    Editable      bool               `json:"editable"`      // 編集モードを開始できるか（FR-140 の表）
    EditMode      bool               `json:"editMode"`      // いま編集モードか（Go 側が正。IMP-109）
    EditSeq       uint64             `json:"editSeq"`       // 編集モードの状態の版（IMP-109）。古い値で上書きしないため

    // v1.2.0（FR-025〜FR-027, FR-145〜FR-147。4.75.0）
    Kind          string             `json:"kind"`          // "markdown" | "plantuml" | "mermaid" | "wavedrom" | "image"（IMP-105。wavedrom は 4.131.0）
    FileSize      int64              `json:"fileSize"`      // ファイルの大きさ（バイト）。画像ファイルのステータス表示（UI-060）
    NoDiagrams    bool               `json:"noDiagrams"`    // 図のファイルで図が 1 つも無い（No diagrams found. を出す。IMP-126, IMP-127）
    TextRefs      bool               `json:"textRefs"`      // 修飾の目印（text:<n>）を付けた描画か（IMP-120）

    // v1.2.0 の追加要望（FR-123。4.116.0）
    DocSeq        uint64             `json:"docSeq"`        // 表示している文書の版。文書が切り替わるたびに増える（同じ文書の再描画では変わらない。IMP-190, IMP-192）

    // コメント（FR-160。4.169.0）
    Comments      []CommentDTO       `json:"comments"`      // コメント。ファイルに書かれた順（IMP-324）。無いとき・Markdown でないときは空配列
    CommentRev    uint64             `json:"commentRev"`    // その一覧の版（IMP-109）。コメントの書き込みの指示に添える
}

type ScrollDTO struct {
    Mode   string `json:"mode"`   // "top" | "anchor" | "restore" | "keep"
    Anchor string `json:"anchor"` // mode == "anchor" のとき。リンクのフラグメント（復号済み。接頭辞の有無を問わない）
    Top    int    `json:"top"`    // mode == "restore" のときの位置
}
```

| `Mode` | 動作 | 使う場面 |
| --- | --- | --- |
| `top` | 文書の先頭へ | ファイルを開く、ツリー選択、リンク遷移（アンカーなし） |
| `anchor` | `Anchor` の見出しがペイン上端付近に来る位置へ（無ければ `Top` の値へ。リンクでは 0。4.196.0） | アンカー付きリンク |
| `restore` | `Top` の値へ復元する | 履歴移動（FR-051。**見出しを上端に保っている間に離れたものは `anchor`**。IMP-311。4.196.0） |
| （上の 3 つのどれか） | 確認画面を出した時点で控えた指示（`pendingScroll`）をそのまま渡す | 確認画面の `Open anyway` と、確認画面の間の `F5` でそのまま描画できたとき（FR-016, IMP-192, IMP-314。4.132.0） |
| `keep` | **フロントエンドが現在の位置をそのまま保つ**。`Top` は使わない | 再読み込み、更新の自動検知（FR-014, FR-015） |

`restore` と `keep` を分けているのは、位置の出どころが異なるためである。`restore` は Go 側が履歴に記録した値を渡すのに対し、`keep` はフロントエンドが持っている現在位置を使う。両者を 1 つのモードで表そうとすると「`Top` に 0 を入れて現在位置を維持させる」といった約束が必要になり、意味が読み取れなくなる。

`Scroll` を Go 側が決めるのは、スクロールの扱いが「どの経路で開いたか」（IMP-192）に依存するためである。フロントエンドに経路を意識させない。

**`Anchor` には、リンクのフラグメント（`#` を除き、`net/url` が復号した値。IMP-312）を入れる。** `user-content-` を Go 側で付けない。フロントエンドの `findInDocument` は生のままの値を先に試すため、復号済みの値でも見つかる。フロントエンドは IMP-223 の `findInDocument` で本文の中だけを探す（AR-053）。`LinkResultDTO.Anchor`（IMP-305）も同じ扱いとする。

`Warnings` には**文言ではなく IMP-315 の `Kind` を入れる**（例: 不正な UTF-8 を置換したときは `encoding`）。文言そのものを Go 側が組み立てると、`strings.js` の `warnEncoding`（IMP-290）が使われないまま残り、同じ文言の定義が 2 箇所になる。`ErrorDTO.Kind` と同じ扱いに揃え、フロントエンドが `Kind` から文言を選ぶ。空でも `null` ではなく空配列を返す。

同じ理由で、`Headings`（と `Comments`。4.169.0）も、無いとき空配列を返す。`null` を渡すとフロントエンドの走査が落ち、アウトラインだけでなく描画全体が止まる。

**v1.1.0 で足した 6 つは、再描画のたびに状態をどう引き継ぐかをフロントエンドに伝えるためにある**（DSP-352）。**判断はすべて Go 側で済ませて渡す**（IMP-300 の 2）。

**`HTML` には、行番号の目印（`data-line`。IMP-129）と Front Matter の器（表と原文の両方。IMP-125）を、設定に関わらず常に含める**（4.116.0）。行番号と Front Matter の見せ方の切り替えは再描画ではない（FR-028, FR-029）ため、フロントエンドは届いた本文の中で出し入れする（IMP-267, IMP-268）。**2 つの設定を `DocumentDTO` に載せない**——どちらも Go 側の変換を変えない値であり、載せると「どちらの値に従うか」が 2 つになる（設定の写しは `state`。IMP-210）。**`GitHub view`（FR-072。4.131.0）も同じとする**——Go が出す HTML は 1 通りで、見せ方の違いはフロントエンドが作る（AR-031, IMP-269）。

| フィールド | フロントエンドの使い方 |
| --- | --- |
| `SameDocument` | 真なら同じ文書の再描画（1.7）として、折りたたみ・フォーカス・並べ替え・原寸表示・拡大画面を引き継ぐ（IMP-220）。偽なら解除する。**パスを比べて自分で判断しない**——同じファイルかどうかはシンボリックリンクと大文字小文字の規則を要し（`session.SameFile`。IMP-191）、**直前が状態画面なら同じファイルでも偽**になる（IMP-192） |
| `Trigger` | `edit` のときだけ、並べ替えを並べ直さずに行の並びを保つ（FR-130, IMP-229）。**編集欄が開いている間に届いた再描画を控えるとき、警告を出すか（`edit` なら出さない）と、確定してよいか（`edit` だけを控えているなら確定してよい）を決める**（どの警告を出すかは IMP-264 の順。4.75.0 / 4.76.0）。**修飾の選択を当て直すのも `edit` のときだけ**（IMP-265）。それ以外の用途に使わない |
| `RefKey` | 目印（`data-ref` / `data-link`。**図のブロックの `data-ref` を含む**）の値がこの鍵で始まるものだけを本物として扱う（IMP-120, IMP-260）。図の描画とコピーする原文の選択も、鍵の合うブロックに限る（NFR-030） |
| `Editable` | 偽なら編集モードのボタンを淡色にする（UI-021） |
| `EditMode` | ボタンの押下状態と本文の装飾に写す（IMP-260）。**フロントエンドが独自に保持している値より、こちらを優先する** |
| `Kind` | **文書の種類による違いは、これだけで決める**（4.75.0）。画像ファイルの表示（市松模様・拡大画面のボタンを常に出す・ステータスの寸法と大きさ・エディタで開くを淡色。IMP-228, IMP-202, DSP-129, DSP-150）、図のファイルの `No diagrams found.`（IMP-220）、**`GitHub view` の体裁を当てて PlantUML と WaveDrom を描かない文書か（Markdown だけ。IMP-220 の手順 1a, IMP-230, IMP-269。4.131.0）、行番号の列を出すか（IMP-267）**。**`class="image-file"` の有無で判断しない**——生 HTML でも同じ `class` を書ける（IMP-128） |
| `FileSize` | 画像ファイルのステータス領域の右端に出す（UI-060。書き方は DSP-150）。他の種類では使わない |
| `NoDiagrams` | 真なら、本文の先頭に `No diagrams found.` を出す（FR-025, FR-026, FR-151。IMP-220） |
| `TextRefs` | **真のときだけ修飾の操作を使える**（IMP-265）。編集モードを始めた直後は、目印付きの描き直し（IMP-195）が届くまで偽である |
| `EditSeq` | **`Editable` / `EditMode` を写すかどうかの判断にだけ使う。** フロントエンドがそれまでに受け取った版（`DocumentDTO.EditSeq` と `EditModeDTO.Seq` の大きいほう）より小さければ、`Editable` / `EditMode` を写さない（本文の再描画はする。IMP-260）。**イベントとバインドメソッドの戻り値は到着順が決まっていない**ため、`SetEditMode` の結果の後に、それより前に作られた `document:changed` が届きうる |
| `Comments` / `CommentRev`（4.169.0） | コメントペインの●とハイライトのもと（IMP-280）。**コメントの書き込みの後は `document:changed` が届かず、書き込みの戻り値（`CommentResultDTO` / `EditResultDTO.Comments`）で新しい一覧が届く**（FR-161）。**本文の行番号が動く操作（途中のコメントを消す・まとめ直すなど。`CommentResultDTO.Redraw`）だけは、`document:changed` で届く**（4.170.0）。どちらの経路でも、手元より小さい版は写さない |
| `DocSeq`（4.116.0） | **図の PNG 保存（FR-123）の途中に文書が切り替わったかを見分けるためにだけ使う**（IMP-254, IMP-197）。保存を始めたときの値を `SaveDiagramPNG` に渡し（IMP-310）、Go 側が `App.docSeq` と比べて、違えば書かずに取りやめる。**`png:dialog` も受け取った値を運び、フロントエンドは今の保存の知らせかを見分ける**（IMP-320。4.117.0。利用者の判断）。**`RefKey` で代えない**——同じ文書の再描画でも変わるため、続けるべき保存（FR-123 の「同じ文書の再描画では続ける」）まで取りやめてしまう。**状態画面へ移ったときも Go 側の値は増える**（`DocumentDTO` は届かないが、画面の対象が変わる。IMP-192）。フロントエンドは届いた値を `state.doc.docSeq` に持ち（`state` に別の値を足さない。IMP-210）、状態画面へ移ったら保存を自分でも取りやめる（IMP-254 の `leavePngPanel`）。比べるのは等しいかどうかだけで、大小は見ない。**同じ文書の再描画で状態画面へ移ったときも増える**——図が無くなるので保存を取りやめる（FR-123, UI-058 に 4.116.0 で書き足した。利用者の判断） |

| 経路 | `Trigger` |
| --- | --- |
| ダイアログ・ドロップ・引数・ツリー・リンク・履歴・確認画面の `Open anyway` | `open` |
| 手動の再読み込み（FR-015） | `reload` |
| ファイル更新の自動検知（FR-014） | `watch` |
| 編集モードの書き込み・取り消し・やり直しの直後の読み直し（IMP-195 の 8）**と、本文の行番号が動いたコメントの操作の直後の読み直し（IMP-199 の 8。4.170.0）**、書き込み前の不一致による読み直し（IMP-195 の 4、IMP-199 の 4） | 前の 2 つは `edit`、後者は `reload` |
| **編集モードを始めたときの、修飾の目印付きの描き直し**（IMP-195。4.75.0） | `reload`（自分の書き込みではない。鍵も新しくなる。FR-143） |

### IMP-303: InitialStateDTO **MUST**

```go
type InitialStateDTO struct {
    Config     ConfigDTO     `json:"config"`
    Extensions ExtensionsDTO `json:"extensions"` // ツリーのフィルターの文言に出す拡張子（FR-037。4.75.0）
    History    HistoryDTO    `json:"history"`    // 戻れるか・進めるか（FR-051, IMP-323。4.75.0）
    TreeRoot   string        `json:"treeRoot"`   // 絶対パス。未確定なら空文字
    Document  *DocumentDTO `json:"document"`  // 表示対象がなければ null
    StateKind string       `json:"stateKind"` // "" | "welcome" | "confirm-large" | "too-large" | "render-error"
    Error     *ErrorDTO    `json:"error"`     // StateKind が "" 以外で情報を要する場合

    // 図の PNG 保存の大きさの上限（FR-123。4.116.0）。値の正は Go の pngsave（IMP-185）
    PNGMaxPixels int64 `json:"pngMaxPixels"` // 面積の上限（pngsave.MaxPixels）
    PNGMaxSide   int   `json:"pngMaxSide"`   // 一辺の上限（pngsave.MaxSide）

    // Platform は runtime.GOOS（"windows" / "linux"。4.186.0）。#app の data-platform に入れる（IMP-211）
    Platform string `json:"platform"`
}

type ConfigDTO struct {
    Theme           string `json:"theme"`           // "light" | "dark"（解決済み。FR-071）
    OutlineVisible  bool   `json:"outlineVisible"`
    FileTreeVisible bool   `json:"fileTreeVisible"`
    OutlineWidth    int    `json:"outlineWidth"`
    FileTreeWidth   int    `json:"fileTreeWidth"`
    TreeShowDiagrams bool  `json:"treeShowDiagrams"` // ツリーのフィルター（FR-037。4.75.0）
    TreeShowImages   bool  `json:"treeShowImages"`

    // v1.2.0 の追加要望（4.116.0）。往路も復路も同じ意味（下記）
    LineNumbers    bool   `json:"lineNumbers"`    // 行番号を出すか（FR-028）
    FrontMatter    string `json:"frontMatter"`    // "hidden" | "table" | "source"（FR-029）
    PNGScale       int    `json:"pngScale"`       // 図の PNG 保存の倍率 1〜4（FR-123）
    PNGTransparent bool   `json:"pngTransparent"` // 図の PNG 保存の背景を透明にするか（FR-123）
    TreeSortKey    string `json:"treeSortKey"`    // "name" | "created" | "modified"（FR-038）
    TreeSortDesc   bool   `json:"treeSortDesc"`   // ツリーの並びを降順にするか（FR-038）
    GitHubView     bool   `json:"gitHubView"`     // GitHub と同じ見た目にするか（FR-072。4.131.0）

    // v1.2.0-rc.7 の追加要望（4.169.0）。値は IMP-150
    MermaidTheme    string `json:"mermaidTheme"`    // "default" | "mono" | "classic" | "github"（FR-073）
    MermaidColor    string `json:"mermaidColor"`    // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"
    PlantUMLTheme   string `json:"plantumlTheme"`   // "default" | "mono" | "classic"
    PlantUMLColor   string `json:"plantumlColor"`   // MermaidColor と同じ
    WaveDromTheme   string `json:"wavedromTheme"`   // "default" | "mono"
    CommentsVisible bool   `json:"commentsVisible"` // コメントペインを出すか（FR-160）
    CommentGrayDone bool   `json:"commentGrayDone"` // コメントを Done にしたら灰に変えるか（FR-163。4.317.0）
    OverlayButtons  bool   `json:"overlayButtons"`  // 本文に重ねるボタンを出すか（FR-127。4.318.0）
}

// ExtensionsDTO は開けるファイルの拡張子の並び（mdfile の定義。IMP-105。4.75.0）。
type ExtensionsDTO struct {
    Markdown []string `json:"markdown"` // mdfile.Extensions
    Diagrams []string `json:"diagrams"` // PlantUMLExtensions・MermaidExtensions・WaveDromExtensions（4.131.0）の順
    Images   []string `json:"images"`   // ImageTypes の Ext
}
```

**表示倍率を含めない。** 倍率は保存しない（UI-111, UI-115）ため、往路では渡すものがなく、復路でも Go 側に受け取る先がない（IMP-150）。倍率はフロントエンドの `state` だけが持つ（IMP-210, IMP-242）。ウィンドウの大きさと最大化状態も同様に含めない（サイズは Go 側が Wails のランタイムから直接読む。IMP-194）。

`Theme` は Go 側で OS 設定への追従（FR-071）まで解決済みの値を返す。OS 設定の取得は `ostheme`（IMP-175）が行う。フロントエンドで `prefers-color-scheme` を判定して上書きしない。

**`ConfigDTO` は往路（Go → JS）と復路（JS → Go, `UpdateConfig`）で同じ型を用いるが、`Theme` の意味だけが異なる。**

| 向き | `Theme` の値 | 意味 |
| --- | --- | --- |
| 往路 | `light` / `dark` | 解決済み。そのまま画面へ適用する |
| 復路 | `light` / `dark` | 利用者が明示的に切り替えた |
| 復路 | 空文字 | 利用者は**このウィンドウでは**まだ選んでいない。**Go 側は保存値を変えない**（`config.ThemeFromPatch`。IMP-151。4.97.0）。設定が無ければ空文字のまま残り、OS 設定への追従を保つ |

復路で解決済みの値を常に返すと、**ペインを開閉しただけで `config.Config.Theme` が空文字から `light` へ書き換わり、初回起動の OS 追従が最初の保存で失われる。** フロントエンドは「利用者が自分で切り替えたか」を別に持ち（IMP-210 の `state.themeExplicit`）、切り替えるまでは空文字を送る。

**Go 側は、空文字を受け取っても `App.cfg.Theme` を変えない**（`UpdateConfig`。`config.ThemeFromPatch`。4.97.0）。**往路の `Theme` は解決済みの値だけで、保存値が利用者の選んだものか（空文字か）を運ばない**ため、起動時に保存値を当てても `state.themeExplicit` は立たない。`v1.2.0-rc.1` までは Go 側が空文字をそのまま写しており、**保存したテーマのあるウィンドウで、テーマに触れずにペインを開閉する・ペインの境界を押して離す・ツリーのフィルターを変えると、テーマが空文字（OS 設定への追従）へ戻った**（[BUG-031](../bugs/2026-11-12-bug-031-theme-reset.md)。v1.0.0 から。そのウィンドウは選んだテーマのまま残り、次に開くウィンドウが OS のテーマで出る）。**この表は初回起動の OS 追従だけを考え、保存値がある場合を考えていなかった**——ツリーのフィルターで起きた「写さないと最初の保存で保存値を上書きする」（IMP-211。4.76.0）と同じ形である。テーマを OS 設定への追従へ戻す操作は無い（FR-070 は Light と Dark の切り替えだけ）ため、空文字で保存値を消す経路は要らない。

**ツリーのフィルター（`TreeShowDiagrams` / `TreeShowImages`）は往路も復路も同じ意味である**（4.75.0）。切り替えたら、フロントエンドは `saveConfig`（IMP-210）の送信が終わるのを待ってから `ReadDir` を呼ぶ（IMP-271）。**Go 側は `UpdateConfig` で受け取った値をすぐに `App.cfg` に写し**（保存は UI-114 の契機）、以後の `ReadDir` とツリーの操作の検査がその値で絞る（IMP-134, IMP-196）。

**4.116.0 で足した 6 つ（行番号・Front Matter の見せ方・PNG 保存の倍率と背景・ツリーの並び順。UI-110）と、4.131.0 で足した `GitHubView` も、往路と復路で同じ意味である**（Claude の案）。テーマと違い「このウィンドウで選んだか」を区別しない——起動したときの値をそのまま送り返しても、`config.SaveChanges` は変えていない項目を書かない（UI-115, IMP-151）。

- Go 側は `UpdateConfig` で受け取った値をすぐに `App.cfg` に写し、`Normalize`（IMP-153）で範囲の外を既定へ丸める（知らない `frontMatter` は `hidden`、1〜4 の外の `pngScale` は 2、知らない `treeSortKey` は `name`）。保存は UI-114 の契機で行う。
- **ツリーの並び順は、フィルターと同じく、`saveConfig`（IMP-210）の送信が終わるのを待ってから `ReadDir` を呼ぶ**（IMP-272）。`ReadDir` は `App.cfg` の並び順で並べ（IMP-137, IMP-196）、**並び順を引数で受け取らない**——フィルターの `Show` と同じく、値を Go 側の 1 か所に置く。
- **行番号と Front Matter の見せ方と `GitHub view`（FR-072。4.131.0）は、Go 側の変換を変えない**（目印と器は常に出す。IMP-302, IMP-129, IMP-125）。Go 側は保存するだけである。
- **4.169.0 で足した 6 つ（図の見た目の 5 つと `CommentsVisible`）も、往路と復路で同じ意味である。** 図の見た目は Go 側の変換を変えない（保存するだけ。知らない値は `Normalize` が既定へ丸める。IMP-153）。**`CommentsVisible` は保存に加えて、コメントの書き込みを受け付けるかの判断に使う**（IMP-109 の `CanComment`。ペインを出していない間に届いた指示を拒む。FR-161）。**フロントエンドは、ペインを出す `saveConfig()` の送信が終わるのを待ってから、最初のコメントの書き込みを送る**（Go 側の値が新しくなる前に届くと拒まれる）。
- **`CommentGrayDone`（4.317.0。FR-163）も、往路と復路で同じ意味である。** Go 側は保存するだけで、`MarkComment` の動きを変えない（色を決めるのは画面。IMP-282）。
- **`OverlayButtons`（4.318.0。FR-127）も、往路と復路で同じ意味である。** Go 側の変換は変えない（保存するだけ。ボタンは画面が作り、画面が隠す。IMP-274）。
- **PNG 保存の倍率と背景は、保存の枚で選んだその場で送る**（UI-058, IMP-254）。色（`Light` / `Dark`）は送らない（保存しない。UI-111）。

**`PNGMaxPixels` / `PNGMaxSide` は、図の保存の枚で作れない倍率を淡色にするためにある**（UI-058, IMP-254。4.116.0）。**値の正は Go の `pngsave`（IMP-185）であり、フロントエンドに数を書き写さない**——Go 側は受け取った画像を同じ値で確かめる（IMP-197）ため、2 か所に書くと、枚では選べたのに保存で `png-invalid` になる食い違いが起きうる。`MaxPixels` の値は 2^26 である（4.126.0 で、W1 と CI のランナー（Linux）で測って決めた。FR-123, IMP-185）。設定ではないため `ConfigDTO` に置かない。

**`Extensions` は、フィルターの文言の拡張子の並びを `mdfile` の定義から渡すためにある**（FR-037 の「2 か所に書かない」）。文言の枠（`Markdown (` … `)`）は `strings.js` に置き（IMP-290）、拡張子の並びは書かない。拡張子を足したときに、文言だけが古くならない。

`StateKind` が `welcome` 以外の値を取るのは、**起動時の引数に大きすぎるファイルや壊れたファイルが指定された場合**である（FR-012）。この場合 `Document` は null となり、`Error` に対象パスとサイズと表示用パス（`DisplayPath` / `OutsideTree`）と対象の種類（`TargetKind`。4.76.0）が入る（IMP-307）。フロントエンドは通常の状態画面（IMP-250）と同じ処理でこれを描画する。起動経路のためだけの専用画面を作らない。

### IMP-304: TreeNodeDTO **MUST**

```go
type TreeNodeDTO struct {
    Name      string `json:"name"`
    Path      string `json:"path"`      // 絶対パス
    IsDir     bool   `json:"isDir"`
    Kind      string `json:"kind"`      // ファイルの種類（"markdown" | "plantuml" | "mermaid" | "wavedrom" | "image"）。ディレクトリは空（UI-030 のアイコン。4.75.0）
    HasChild  bool   `json:"hasChild"`  // 展開可能か（FR-032 の先読み結果）
    Omitted   int    `json:"omitted"`   // 件数上限で除かれた数。0 なら全件（FR-032）
    Created   int64  `json:"created"`   // 作成日時（Unix ミリ秒）。取れなければ 0（FR-038。IMP-136。4.116.0）
    Modified  int64  `json:"modified"`  // 更新日時（Unix ミリ秒）。取れなければ 0（同上）
}
```

子ノードは含めない。展開のたびに `ReadDir` を呼ぶ（FR-032 の遅延展開）。

**`Kind` でアイコンを決める**（Markdown・図・画像。UI-030, DSP-112）。PlantUML・Mermaid・WaveDrom は同じ「図」のアイコンにする。**拡張子をフロントエンドで判定しない**（IMP-300 の 2）。

`Omitted` は**その要素が属する一覧から件数上限で除かれた数**である（IMP-130）。切り詰めが起きた場合、返すすべての要素に同じ値が入る。フロントエンドは先頭の要素を見て、一覧の末尾に `… and N more` を表示する（DSP-112, IMP-290 の `treeMore`）。

`HasChild` はディレクトリかどうかと一致する。`filetree.ReadDir` が表示している種類を含まないディレクトリを既に除いており（FR-031, IMP-133）、返ってきたディレクトリはすべて展開する価値があるためである。**先読みの判定を DTO 側でやり直さない。**

**`Created` / `Modified` は、項目のツールチップ（UI-030, UI-034）にだけ使う**（4.116.0）。**並べ替えは Go 側が済ませて返す**（`ReadDir` が `App.cfg` の並び順で並べる。IMP-137, IMP-196）ため、フロントエンドは並べ直さない（IMP-300 の 2）。値は `filetree.Node` と同じ（IMP-130, IMP-136。シンボリックリンクはリンク先の日時）。フロントエンドはローカル時刻の `YYYY-MM-DD HH:mm` に書き、`Created` が 0 なら `Created:  not available`、**`Modified` が 0 なら `Modified: not available`** とする（UI-034。更新日時は 4.116.0 で書き足した。利用者の判断。IMP-247）。**日時はツリーを読み込んだ時点のもの**であり、書き込みや外部の更新では送り直さない（FR-038）。Unix ミリ秒の整数とする理由は IMP-301。ツリールートの名前の行は `TreeNodeDTO` ではなく、ツールチップは今どおり絶対パスだけである（FR-038）。

### IMP-305: LinkResultDTO **MUST**

```go
type LinkResultDTO struct {
    Kind     string       `json:"kind"`     // "document" | "external" | "anchor" | "error"
    Document *DocumentDTO `json:"document"` // kind == "document" のとき
    Anchor   string       `json:"anchor"`   // kind == "anchor" のとき
    Error    *ErrorDTO    `json:"error"`    // kind == "error" のとき
}
```

`external`（外部 URL・**開けないファイル**）の場合、Go 側が既に OS へ委譲済みであり、フロントエンドは何もしない。**画像ファイルへのリンクは 4.73.0 から `document` である**（FR-053。MarkView で開く）。

失敗は文言ではなく `ErrorDTO` をそのまま載せる（IMP-307）。リンク先が大きな Markdown だった場合、`Kind` は `error`、`Error.Kind` は `needs-confirm` となり、フロントエンドは他の経路と同じ確認画面を出せる（FR-016）。文言だけを渡すとサイズと上限が失われ、確認画面を組み立てられない。理由は IMP-308 と同じである。

### IMP-306: AboutDTO **MUST**

```go
type AboutDTO struct {
    Version     string              `json:"version"`
    Commit      string              `json:"commit"`
    BuildTime   string              `json:"buildTime"`
    Author      string              `json:"author"`
    Repository  string              `json:"repository"`
    License     string              `json:"license"`
    Environment string              `json:"environment"`
    Vendors     []buildinfo.VendorEntry `json:"vendors"`  // UI-100 の Bundled 行
    Licenses    string              `json:"licenses"`     // THIRD_PARTY.md の全文（FR-101）
}
```

- **`Vendors` には `buildinfo.Bundled()` の結果を入れる**（IMP-181）。`Vendors()` の全体ではない。同梱物の中に含まれるもの（Viz.js / Graphviz / Expat と、Mermaid（4.168.0）・WaveDrom・JSON5 の中のもの（4.131.0）、PlantUML のテーマ（4.169.0））は `Bundled` 行に出さず、`Licenses` の中に全文として現れる（UI-100）。

### IMP-307: ErrorDTO **MUST**

```go
type ErrorDTO struct {
    Kind        string `json:"kind"`        // IMP-315 の分類
    Message     string `json:"message"`     // 表示用の英語文言
    Path        string `json:"path"`        // 対象がある場合
    Size        int64  `json:"size"`        // サイズ関連のときのみ
    Limit       int64  `json:"limit"`       // サイズ関連のときのみ
    DisplayPath string `json:"displayPath"` // 状態画面の種別のときのみ。ステータス表示用（UI-060, DSP-302）
    OutsideTree bool   `json:"outsideTree"` // 同上。ツリー外か（FR-052）
    TargetKind  string `json:"targetKind"`  // 同上。対象の種類（IMP-105 の Kind。4.75.0）。状態画面の間のボタンの淡色に使う（UI-021）
}
```

- **`DisplayPath` / `OutsideTree` / `TargetKind` は、状態画面を出す種別（`needs-confirm` / `too-large` / `render-error`）でだけ設定する**（IMP-192, IMP-193）。**`TargetKind` は、画像ファイルの状態画面（大きすぎる画像。FR-027, FR-016）で「エディタで開く」を淡色にするためにある**（UI-021, IMP-202）。状態画面では `DocumentDTO.Kind` が届かず、フロントエンドは拡張子から種類を判断しない（IMP-300 の 2）。値は**画面の対象**（`target`）について求める。`DisplayPath` / `OutsideTree` は `DocumentDTO` の同名のフィールドと同じ規則（`session.DisplayPath`。IMP-191）、`TargetKind` は `DocumentDTO.Kind` と同じ規則（`mdfile.KindOf`。IMP-105。4.76.0）とする。
- **状態画面の間、ステータス領域の左は画面の対象を指す**（FR-016, DSP-302）。状態画面では `DocumentDTO` が届かないため、フロントエンドは表示用のパスをここから得る（IMP-250）。**パスを自分で相対化しない**（IMP-300 の 2）。**v1.0.0 はこの値を持たず、状態画面の間も前の文書のパスが残っていた**（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md)）。
- ステータスに出す種別（`not-found` など）では空のままとする。表示を変えない失敗であり、パスの表示も直前のまま保つ（FR-110）。

### IMP-308: OpenResultDTO **MUST**

```go
type OpenResultDTO struct {
    Document *DocumentDTO `json:"document"` // 成功したとき。失敗時は null
    Error    *ErrorDTO    `json:"error"`    // 失敗したとき。成功時は null
}
```

文書を開くバインドメソッド（IMP-310）の戻り値。**失敗を Go の `error` ではなく、この構造体で返す。**

> [!IMPORTANT]
> Wails v2 は Go の `error` を**メッセージ文字列としてしか**フロントエンドへ渡せない（`dispatcher.NewErrorCallback(message string, ...)` を経て、JavaScript 側は `new Error(message)` を受け取る）。`(*DocumentDTO, error)` のまま返すと `ErrorDTO` の `Kind` / `Size` / `Limit` が失われ、**大きなファイルの確認画面（FR-016, IMP-314）を組み立てられない。** 失敗が値として渡る形にする必要がある。

`Document` と `Error` がどちらも `null` の場合は「**何も起きなかった**」を表す。フロントエンドは表示を変えない。次の 5 つがこれにあたる。

| 場面 | メソッド |
| --- | --- |
| ダイアログを取り消した | `OpenFileDialog` |
| 履歴の端で戻る・進むを呼んだ | `HistoryBack` / `HistoryForward` |
| ツリーに出していないパスを渡された（IMP-135 の `ErrNotInTree`） | `OpenFromTree` |
| 画面の対象が無い状態（文書未表示）で再読み込みした | `Reload` |
| 確認待ちでないパスで `Open anyway` を押した（二度押し、確認待ちが消えた後。IMP-314） | `OpenConfirmed` |

**履歴の先の文書を開けなかった場合は「何も起きなかった」ではない**（4.75.0。FR-051。[BUG-023](../bugs/2026-11-08-bug-023-history-step-on-open-failure.md)）。その項目を履歴から取り除き（IMP-191）、`Error`（`not-found` など）を返してステータスに出す。

**ダイアログを開けなかった場合は、取り消しと分けて `Error`（`Kind` は `dialog-failed`。IMP-315）を返す**（4.130.0。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）。`dialog-failed` は状態画面の種別ではないため、フロントエンドは表示中の文書を残したままステータス領域に出す（FR-110）。**4.129.0 までは「何も起きなかった」に数えていた**——「利用者から見れば、ファイルが選ばれなかったことに変わりはない」としていたが、ダイアログを見ていない利用者には当てはまらず、ボタンが壊れたように見えていた。

`ReadDir` と `CopyToClipboard` と `ReadClipboard` は `error` を返したままとする。前者はツリーの一部が読めないだけであり、後の 2 つは失敗の種類が 1 つしかない。いずれも `Kind` を伴う分岐を必要としない（IMP-315）。**`ReadDir` の失敗は、フロントエンドがその文言（Go の `error` のメッセージ）をステータスに出し、展開しない。** 展開しようとしたディレクトリが既に無い（`filetree.ErrMissing`）ときの文言は `File not found: <path>`（`not-found` と同じ。FR-036, FR-110。4.76.0）とする。**ツリーに出していないパス（`filetree.ErrNotInTree`）は失敗にせず、空の一覧と `nil` を返す**（何もしない。IMP-135, IMP-196。4.105.0。[BUG-040](../bugs/2026-11-30-bug-040-readdir-not-in-tree.md)）——`error` で返すと、Go の内部の文言がそのままステータスに出る。

### IMP-309: EditorListDTO / EditorDTO / EditorResultDTO **MUST**

エディタ選択ウィンドウ（[UI-103](03-ui.md)）とその実行の DTO。

```go
// EditorListDTO は選択ウィンドウの中身（UI-103）。
type EditorListDTO struct {
    Editors  []EditorDTO `json:"editors"`
    FileName string      `json:"fileName"` // 開くファイルのベース名（UI-103。4.75.0）。ウィンドウを開いた時点で控えた対象
    Error    *ErrorDTO   `json:"error"`
}

// EditorDTO は一覧の 1 行。
type EditorDTO struct {
    ID        string `json:"id"`        // プリセットの ID、または "custom"
    Name      string `json:"name"`      // 画面に出す表示名
    Available bool   `json:"available"` // 選択できるか（見つかったか）
    Selected  bool   `json:"selected"`  // 初期選択（UI-116）
}

// EditorResultDTO は起動の結果。
type EditorResultDTO struct {
    Name  string    `json:"name"`  // 起動したエディタの表示名。ステータス表示に使う
    Error *ErrorDTO `json:"error"` // 失敗したとき。成功時は null
}
```

> [!IMPORTANT]
> **`EditorDTO` に実行ファイルのパスを載せてはならない**（[NFR-035](07-nonfunctional.md) の 3）。画面に出す必要がなく、載せた時点でフロントエンドをパスが通ることになる。これは IMP-300 の 3 が禁じている形そのものである。

- 一覧を返すときは、末尾に常に **`ID` が `custom` の行**を置く。`Other...` にあたる（対象が無く一覧を空で返すときは置かない。IMP-310）。
  - まだ何も選ばれていなければ `Name` は空、`Available` は `false`。
  - `BrowseEditor` で選ばれた後、または設定のエディタがどのプリセットとも一致しない場合は、**実行ファイル名（`filepath.Base`。パスではない）**を `Name` に入れ、`Available` を `true` にする（UI-103）。**ただし、その実行ファイルが存在するときに限る**——保存したエディタが消えていれば、まだ何も選ばれていないときと同じにする（UI-116。v1.0.0 からの実物を 4.132.0 で書いた）。
- `Selected` が真の行は高々 1 つとする。設定にエディタが無い、または見つからない場合は**どの行も真にしない**（UI-116）。
- `Editors` の順序は [IMP-172](11-impl-backend.md) の定義順に `custom` を足したものとし、**並べ替えない**（UI-103）。
- **`FileName` は表示だけのためにある**（UI-103 の「項目を追加してはならない」に当たらない）。ベース名であり、パスを載せない。**`BrowseEditor` の戻り値にも、控えた対象（`editorTarget`）のベース名を載せる**（フロントエンドは戻り値で一覧全体を描き直すため、空にすると名前が消える。IMP-252。4.76.0）。`Editors` が空なら、フロントエンドはウィンドウを出さない（IMP-196 の `ErrNotInTree`）。

## 13.3 バインドメソッド（IMP-310 系）

すべて `App`（`desktop` パッケージ）のメソッドとして定義する。Wails のバインディングにより、JavaScript からは `window.go.desktop.App.*` として呼べる（`wails build` が `frontend/wailsjs/go/desktop/App.js` を生成する）。`js/api.js` がこれを薄くラップする（IMP-201）。**`App` の公開メソッドはこの一覧に限る**——公開メソッドはすべてフロントエンドから呼べる（11 章 11.12 の前書き。4.116.0 で `pngsave` の節を足して 11.11 から繰り下がった）。

### IMP-310: 一覧 **MUST**

| メソッド | 引数 | 戻り値 | 対応要求 |
| --- | --- | --- | --- |
| `GetInitialState()` | — | `InitialStateDTO` | FR-012, FR-013, UI-110 |
| `OpenFileDialog()` | — | `OpenResultDTO` | FR-010 |
| `OpenFromTree(path string)` | 絶対パス | `OpenResultDTO` | FR-033, FR-036 |
| `OpenConfirmed(path string)` | 絶対パス | `OpenResultDTO` | FR-016 |
| `FollowLink(href string)` | リンクの生値 | `LinkResultDTO` | FR-050, FR-053 |
| `HistoryBack()` / `HistoryForward()` | — | `OpenResultDTO` | FR-051 |
| `Reload()` | — | `OpenResultDTO` | FR-015 |
| `ReadDir(path string)` | 絶対パス。**空文字はツリールート**（`filetree.js` の `loadTreeRoot` はパスを組み立てずに空文字を渡す）。**並び順は受け取らない**（`App.cfg` の値。IMP-303。4.116.0） | `([]TreeNodeDTO, error)` | FR-032, FR-035, FR-036, FR-037, FR-038 |
| `SetTreeRoot(path string)` | 絶対パス | `TreeActionDTO` | FR-030, FR-036 |
| `SetTreeRootUp()` | — | `TreeActionDTO` | FR-030, FR-036, FR-039 |
| `CanSetTreeRootUp()` | — | `bool` | FR-036, FR-039, UI-032, UI-035 |
| `OpenInNewWindow(path string)` | 絶対パス | `TreeActionDTO`（4.186.0。使うのは `error` だけ） | FR-054, FR-036, NFR-035 |
| `OpenLinkInNewWindow(href string)` | リンクの生値 | `LinkResultDTO`（4.186.0。`kind` は `external` か `error`） | FR-054, FR-063, NFR-035 |
| `OpenInFileManager(path string)` | 絶対パス | `TreeActionDTO` | FR-036, NFR-035 |
| `OpenContainingFolder(path string)` | 絶対パス | `TreeActionDTO` | FR-036, NFR-035 |
| `CopyTreePath(path string)` | 絶対パス | `TreeActionDTO`（絶対パスをコピーする。`Copy absolute path`） | FR-036, AR-062 |
| `CopyTreeRelativePath(path string)` | 絶対パス（ツリールートそのものは受け付けない） | `TreeActionDTO`（ツリールートからの相対パスをコピーする。`Copy relative path`。4.101.0） | FR-036, AR-062 |
| `GetTreeRoot()` | — | `string`（フロントエンドは呼ばない。ツリールートは `InitialStateDTO.TreeRoot`・`tree:root-changed`・`TreeActionDTO` で受け取る） | FR-030 |
| `SetScrollTop(top int, anchor string)` | 現在のスクロール位置と、上端に保っている行き先の名前（無ければ空。4.196.0） | — | FR-051 |
| `NoteWindowSize()` | — | —（最大化も最小化もしていなければ、いまのウィンドウの大きさを `App.cfg` に控える。ディスクへは書かず、保存も予約しない（UI-114 の例外）。`OnBeforeClose` の後は何もしない。IMP-194。4.104.0。最小化と `OnBeforeClose` の後は 4.105.0。[BUG-032](../bugs/2026-11-29-bug-032-window-size-maximized.md)） | UI-110, UI-111, UI-114 |
| `UpdateConfig(patch ConfigDTO)` | 変更後の設定（テーマは light / dark のときだけ受け取る。IMP-303） | — | UI-110, UI-114 |
| `CopyToClipboard(text string)` | コピー対象 | `error` | FR-061, FR-063, AR-062 |
| `ReadClipboard()` | — | `(string, error)` | FR-063, AR-062 |
| `SaveDiagramPNG(docSeq uint64, kind string, number int, data string)` | 画像を作った文書の `DocSeq`（IMP-302）、図の種類（`"mermaid"` / `"plantuml"` / `"wavedrom"`。最後は 4.131.0）、その種類の図の番号（目印の n。0 起点。IMP-120）、PNG の base64（`data:` の接頭辞なし。IMP-255） | `SavePNGResultDTO`（IMP-318。4.116.0） | FR-123, NFR-030, NFR-031 |
| `SetEditMode(on bool)` | 開始なら真 | `EditModeDTO` | FR-140 |
| `SetTask(ref string, checked bool)` | 目印の値、望む状態 | `EditResultDTO` | FR-141, FR-143 |
| `GetCellSource(ref string)` | 目印の値 | `CellSourceDTO` | FR-142 |
| `SetCell(ref string, text string)` | 目印の値、確定した文字列 | `EditResultDTO` | FR-142, FR-143 |
| `GetCodeSource(ref string)` | 目印の値 | `CodeSourceDTO` | FR-145 |
| `SetCode(ref string, text string)` | 目印の値、確定した文字列 | `EditResultDTO` | FR-145, FR-143 |
| `ApplyFormat(ref string, start, end int, visible string, style FormatStyleDTO)` | 目印の値、選んだ位置（符号位置）、ブロックの見える文字、操作 | `EditResultDTO` | FR-146, FR-147, FR-143 |
| `UndoEdit()` / `RedoEdit()` | — | `EditResultDTO` | FR-144, FR-161 |
| `AddComment(req CommentRequestDTO)` | 付ける行・控える文字・文・一覧の版（IMP-324） | `CommentResultDTO`（IMP-324。4.169.0） | FR-161, FR-143 |
| `UpdateComment(index int, req CommentRequestDTO)` | 一覧の何番目か（0 起点）、直した後の内容 | `CommentResultDTO`（4.169.0） | FR-161, FR-143 |
| `DeleteComment(index int, rev uint64)` | 一覧の何番目か、一覧の版 | `CommentResultDTO`（4.169.0） | FR-161, FR-143 |
| `MoveCommentsToEnd(lines []int, rev uint64)` | 一覧の順に、いま●が出ている行の番号、一覧の版 | `CommentResultDTO`（4.170.0） | FR-162, FR-143 |
| `DeleteAllComments(rev uint64)` | 一覧の版 | `CommentResultDTO`（4.170.0） | FR-162, FR-143 |
| `MarkComment(index int, color string, done bool, rev uint64)` | 一覧の何番目か、色（`""` / `"red"` / `"blue"` / `"green"`）、完了か、一覧の版 | `CommentResultDTO`（4.186.0） | FR-163, FR-143 |
| `DeleteDoneComments(rev uint64)` | 一覧の版 | `CommentResultDTO`（4.186.0） | FR-163, FR-143 |
| `SetEditBoxOpen(open bool)` | 編集欄が開いたら真、閉じたら偽 | — | FR-140 |
| `ListEditors()` | — | `EditorListDTO` | FR-091 |
| `ListEditorsForTree(path string)` | 絶対パス | `EditorListDTO` | FR-036, FR-091 |
| `CloseEditor()` | — | — | FR-091 |
| `BrowseEditor()` | — | `EditorListDTO` | FR-091 |
| `OpenInEditor(id string)` | プリセットの ID または `"custom"` | `EditorResultDTO` | FR-090 |
| `GetAbout()` | — | `AboutDTO` | FR-100, FR-101 |
| `Quit()` | — | — | UI-090 |

このほかに、フロントエンドから任意のパスを開く汎用メソッドを**定義しない**（IMP-300 の 3）。**ファイルツリーの操作（`OpenFromTree` / `ReadDir` / `SetTreeRoot` / `OpenInFileManager` / `OpenContainingFolder` / `CopyTreePath` / `CopyTreeRelativePath` / `ListEditorsForTree`）はパスを受け取るが、IMP-135 の検査を通ったものだけを使う**（IMP-196。4.75.0）。**エディタのメソッドも例外ではない。** 実行ファイルのパスは Go 側で生まれて Go 側で消費され、フロントエンドは識別子しか扱わない（IMP-309, NFR-035）。**図の PNG 保存（`SaveDiagramPNG`。4.116.0）はファイルを書くが、パスを受け取らない**（FR-123, NFR-030, NFR-031）。保存先は Go 側が OS の保存ダイアログで得て、フロントエンドへはベース名だけを返す（IMP-318）。初めのディレクトリとファイル名も、Go 側が画面の対象（`target`）から決める（IMP-197, IMP-186）。種類と番号はファイル名を組み立てるためだけに使い、どの図かを Go 側で確かめない（Go は描いた図を持たない）。

- `BrowseEditor` は Go 側でファイル選択ダイアログを開き、**選ばれたパスを「確定前の候補」として 1 つだけ保持する。** `OpenInEditor("custom")` が用いてよいのは、**この候補か、設定に保存されたエディタ（UI-116）のどちらかだけ**とする。フロントエンドから受け取った値は使わない。任意の実行ファイルを無条件に起動する経路を作らないためであり、`OpenConfirmed` が確認待ちのパスを 1 つだけ保持するのと同じ考え方である（IMP-314）。
- **`ListEditors` は、そのときの画面の対象（`target`）を `editorTarget` に控える**（FR-091。4.75.0。利用者の判断）。**対象が文字のファイルでなければ（画像ファイル・文書未表示）控えは空とし、一覧（`Editors`）を空で返す**（フロントエンドはウィンドウを出さない。IMP-252。`ListEditorsForTree` の `ErrNotInTree` と同じ形）。`FileName` に控えたファイルのベース名を載せる。`ListEditorsForTree` は IMP-196 の検査を通ったファイルを控える。**`CloseEditor` は控え（`editorTarget`）と確定前の候補（`pendingEditor`）を捨てる**（ウィンドウを `Cancel` / 右上の閉じるボタン / `Esc` / 外のクリックで閉じたとき。FR-036, FR-091）。**`ListEditorsForTree` も `ListEditors` と同じく確定前の候補を捨てる。**
- **`ListEditors` は確定前の候補を捨てる。** 押すたびに選択ウィンドウを出す設計であり（[UI-103](03-ui.md)）、初期選択は設定に保存されたエディタだけから決まる（[UI-116](03-ui.md)）。`Browse` したまま閉じた候補が次に開いたときも残っていると、利用者には「閉じた場合は何も保存しない」（FR-091）が破れたように見える。
- **`OpenInEditor("custom")` は、確定前の候補が無ければ設定に保存されたエディタを使う**（UI-116）。`ListEditors` が候補を捨てる以上、候補だけを見ると**保存されたエディタは 2 回目以降けっして起動できない。** 一覧では選択済みとして出るのに `Open` が必ず `editor-failed` になる、という食い違いになる。用いてよいかどうかの判定は `EditorDTO.Available`（IMP-309）と同じ条件にする。**「一覧で選べる行」と「起動できる行」を一致させる。**
- `OpenInEditor` が成功したとき、**そのとき初めて設定へ保存する**（UI-116）。選択しただけ、`Browse` しただけでは保存しない。
- **`OpenInEditor` が開くファイルは、ウィンドウを開いた時点で控えた `editorTarget`（IMP-190）である**（4.75.0）。v1.1.0 は押した時点の `App.target` を開いていた。**ウィンドウを開いている間にドロップで文書が切り替わると、ウィンドウに出ている名前と違うファイルが開く**（UI-090 は、エディタ選択ウィンドウの表示中もドロップを受け付ける）。「表示中の文書」（`current`）を使わないことは変わらない（状態画面の間 `current` は前の文書のまま残る。FR-090, NFR-035）。控えが空のときは `Error.Kind` を `editor-failed` として返す。**ボタンが淡色である以上（UI-021）通常は起こらないが、防御的に扱う。** 起動の成否に関わらず、終わったら控えを捨てる。

- **`GetAbout` は WebView のバージョンを取得して渡す**（[UI-100](03-ui.md), [IMP-181](11-impl-backend.md)）。空文字を固定で渡さない。取得手段と OS ごとの実装は IMP-181 が定める。**空文字は取得に失敗したときだけ**であり、そのとき `Environment` は当該区画を省く。
- **`Reload` は画面の対象（`target`。IMP-190）を読み直す。** 状態画面の間はその対象をもう一度開く（`confirm-large` なら確認画面、`render-error` なら変換をやり直す）。**表示中の文書（`current`）を開き直さない**——状態画面を見ながら `F5` を押すと、画面に無い前の文書が表示される（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md)。v1.0.0 は `current` を開き直していた）。`target` が空なら何もしない（IMP-308）。**`target` は `ioMu` を取ってから読み、同じ `ioMu` の中で `openLocked`（IMP-192）を呼ぶ**——錠の外で読むと、読み直すまでの間に別の文書を開く処理が済み、画面に無くなった古い対象を読み直す（IMP-190。`OpenConfirmed` の確認待ちも同じ。IMP-314。4.105.0 で実物に合わせて書いた）。
- **`ReadDir` はキャッシュを持たない。** 呼ばれるたびにディスクを読む。**いつ呼び直すかを決めるのはフロントエンドである**（FR-035 の 6 契機。[IMP-240](12-impl-frontend.md)）。

- **失敗は戻り値の DTO で伝える**（IMP-308, IMP-305）。Go の `error` を返すのは `ReadDir` と `CopyToClipboard` と `ReadClipboard` だけとする。
- **`ReadClipboard` は Wails の `runtime.ClipboardGetText` を使う**（AR-062）。WebView の `navigator.clipboard.readText` は読み取りに権限を求めるため使わない。**テキスト以外（画像など）しか入っていなければ空文字を返し、失敗にしない。**
- **`OpenFileDialog` の初めのディレクトリは `session.DialogDir(ツリールート)`（IMP-198）とする**（FR-010。4.130.0。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）。**Wails のエラーと取り消し（空文字）を分け、エラーは `dialog-failed` を返す**（IMP-308）。`BrowseEditor` も同じに分ける（一覧はそのまま返し、`EditorListDTO.Error` に入れる。IMP-309。出ているウィンドウは閉じない。IMP-252）。
- **`OpenFileDialog` のフィルタは 5 つとする**（FR-010。4.75.0）。`Supported files`（既定。開けるファイルのすべての拡張子）・`Markdown files`・`Diagrams`（PlantUML・Mermaid・WaveDrom）・`Images`・`All files`。拡張子は `mdfile` の定義から組み立てる（IMP-105）。**開けないファイルを選んだときは `not-supported`** とし、ツリールートも表示も変えない（FR-010, IMP-192）。
- **`SetEditBoxOpen` は、ドロップを拒むためにだけある**（FR-140。4.75.0）。値は `App.editBoxOpen`（IMP-190）に写し、ドロップの受け口（IMP-313）だけが読む。**フロントエンドは前の呼び出しの応答を待ってから次を送る**（到着順が入れ替わりうるため。`UpdateConfig` と同じ事情。IMP-264。4.76.0）。書き込みの判断には使わない（Go 側の判断は IMP-109）。**フロントエンドから渡すのは真偽値だけであり、パスも目印も渡さない。**
- **コメントの 5 つ（`AddComment` / `UpdateComment` / `DeleteComment` / `MoveCommentsToEnd` / `DeleteAllComments`）は、書き込み先のパスを受け取らない**（FR-143。書くのは表示中のファイルの、決まった形の注釈だけ。IMP-199, IMP-139。4.169.0。後の 2 つは 4.170.0）。**`MoveCommentsToEnd` が受け取るのは行の番号だけで、どのコメントが途中にあるかは Go 側が決める**（一覧の版が違えば `Stale`、数が一覧と違うか行数の外の番号があっても `Stale`）。**`SetEditBoxOpen` は、コメントの入力欄を開いたときにも呼ぶ**（ドロップを拒む。FR-140）。
- **`CanSetTreeRootUp` は、ツリールートが根（ファイルシステムの根・ドライブの根）でないかを返す**（UI-032）。フロントエンドはパスから根かどうかを判断しない（IMP-300 の 2）。
- **`HistoryBack` / `HistoryForward` は、`ioMu` の中で IMP-191 の「戻る・進むの手順」を行う**（4.75.0）。開けなかったら、その項目を履歴から取り除き、`Error` を返す（BUG-023）。
- **`SaveDiagramPNG` は、受け取った画像を確かめてから保存ダイアログを出す**（手順は IMP-197。4.116.0）。画像を作ってからダイアログを出すのは、保存先のパスをフロントエンドへ返さないためである（FR-123）。**保存ダイアログを出す直前に `png:dialog` を送る**（受け取った `docSeq` を運ぶ。IMP-320）。**画像を作った文書と画面の文書が違えば（`docSeq` が `App.docSeq` と違う）、書かずに `Canceled` を返す**——入口・保存ダイアログを出す直前・閉じた後の 3 回、`docSeq` と `showing` を比べる（IMP-197 の手順 1・4・6。FR-123 の「保存の途中に文書が切り替わったら、その保存を取りやめる」。4.117.0 で回数を IMP-197 と IMP-333 に合わせた。4.116.0 は 2 回と書いていた）。**`ioMu` を取らない**（表示中の文書の読み書きではない。IMP-190）。保存ダイアログを出している間に届く同じ文書の再描画は止めない（FR-123 の「同じ文書の再描画では続ける」）。**状態画面へ移ったときは `docSeq` が増える**（IMP-192）ので、書かずに `Canceled` を返す（図が無くなる。FR-123。4.116.0。利用者の判断）。**保存は 1 つずつ**であり、フロントエンドは結果が返るまで次を呼ばない（保存の途中は `#app` に `is-png-saving` を付け、すべての保存のボタンを淡色にする。IMP-254）。**ただし文書の切り替え（状態画面への移行を含む）で取りやめた保存は、結果を待たずに、新しい文書で次の保存を始めてよい**（4.117.0。利用者の判断）——取りやめた呼び出しは `docSeq` の確かめで書かずに終わり、その `png:dialog` は運ぶ `docSeq` で見分ける（IMP-254, IMP-320）。そのため Go 側では、取りやめた呼び出しと新しい呼び出しが重なりうる（錠で拒まない。IMP-197）。
- 各メソッドの入口で `recover` する（IMP-022, FR-111）。回復したパニックは `Error.Kind` が `render-error` の失敗として返す。**ただしエディタのメソッド（`ListEditors` / `ListEditorsForTree` / `BrowseEditor` / `OpenInEditor`）は `editor-failed`、編集モードの書き込みの 6 つ（`SetTask` / `SetCell` / `SetCode` / `ApplyFormat` / `UndoEdit` / `RedoEdit`）とコメントの書き込みの 7 つ（`AddComment` / `UpdateComment` / `DeleteComment` / `MoveCommentsToEnd` / `DeleteAllComments` / `MarkComment` / `DeleteDoneComments`。4.169.0。`MoveCommentsToEnd` と `DeleteAllComments` は 4.170.0、後の 2 つは 4.186.0）は `edit-failed`、**`OpenLinkInNewWindow` は `new-window-failed`**（`LinkResultDTO.Error`。4.188.0。いまのウィンドウを変えない操作なので、状態画面へ移さない）、図の PNG 保存（`SaveDiagramPNG`）は `png-failed`（`SavePNGResultDTO.Error`。IMP-318。4.116.0）とする。** ツリーの操作（`OpenFromTree` と `ListEditorsForTree` と `ReadDir` を除く）は通知しない（IMP-196）。**`ReadDir` は Go の `error` として返す**（IMP-308。展開せずにステータスに出る。4.89.0）。**検査で `ErrNotInTree` になったときは失敗にせず、空の一覧と `nil` を返す**（パニックの回復ではないが、通知しないものとして並べておく。IMP-196, IMP-308。4.105.0。[BUG-040](../bugs/2026-11-30-bug-040-readdir-not-in-tree.md)）。**DTO に失敗の欄を持たないバインドメソッド（戻り値なし・真偽値・文字列・設定など）は、パニックを回復しても通知しない**（4.105.0 で一般化した。それまでは `CloseEditor` / `SetEditBoxOpen` / `NoteWindowSize` だけを挙げていた）——`SetScrollTop` / `UpdateConfig` / `NoteWindowSize` / `SetEditBoxOpen` / `CloseEditor` / `Quit` は何もしなかったものとし、`CanSetTreeRootUp` は偽、`GetTreeRoot` は空文字、`GetAbout` と `GetInitialState` はゼロ値を返す。**`GetInitialState` のゼロ値（`Document` が null、`StateKind` が空）を受け取ったフロントエンドは、操作案内（`welcome`）を出す**（IMP-211, IMP-250）。`CopyToClipboard` / `ReadClipboard` は Go の `error` として返す（`clipboard` / `paste`。IMP-308）。 これらの結果はステータス領域に出るものであり（IMP-315）、`render-error` の文言「Failed to render this document.」は状況と合わない。利用者は「エディタを開こうとしたのに文書の変換に失敗した」と受け取ることになる。
- **文書を開くメソッド（`OpenFileDialog` / `OpenFromTree` / `OpenConfirmed` / `FollowLink` / `HistoryBack` / `HistoryForward` / `Reload`）で回復したパニックは、Go 側の状態も状態画面へ移す。** IMP-192 の「状態画面を出した」と同じ反映を行う——`showing` を偽にし、監視を外し、`edit.Left()` を呼び、確認待ちを消し、**`docSeq` を 1 増やす**（IMP-190, IMP-302。保存の途中の図の PNG を書かせない。4.116.0）。`ioMu` を取って行う。**表示履歴とツリールートは回復では動かさない**（パニックは想定外の失敗であり、どこまで進んだかを推し量らない。回復の時点までに動いたものはそのままにする）。**回復の後に `history:changed` を送る**（履歴の写しを Go 側にそろえる。IMP-323。4.76.0）。**画面の対象（`target`）は、そのメソッドが開こうとしていたパスが分かっていればそれ（ツリーの検査（IMP-135）を通ったパス・確認待ちのパス・履歴のエントリ・再読み込みの対象・ダイアログで選ばれたパス）、分からなければ空とする**（`FollowLink` と、戻る・進むで項目を得る前と、`OpenFromTree` で検査を通る前）。**フロントエンドから受け取ったツリーのパスを、検査の前に `target` にしない**——その後の `F5` と「エディタで開く」が、検査していないパスを使う（IMP-300 の 3、NFR-035 の 2。4.105.0 で実物に合わせた。それまでは「ツリーの選択」と書いていた）。空のときは `ErrorDTO.DisplayPath` も空になり、ウィンドウタイトルはアプリケーション名だけになる。**フロントエンドは `render-error` の状態画面を出す**（IMP-250）ため、Go 側を「前の文書を表示中」のまま残すと、監視のイベントや `F5` で状態画面が前の文書の表示に置き換わる（BUG-012 と同じ形の食い違い）。**前の文書を `target` に残さない**——`F5` と「エディタで開く」が画面に無い文書を指す（IMP-190）。**回復が錠を取れるように、`ioMu` と `mu` は途中でパニックが起きても `defer` で解く形で取る。**
- **`SetEditMode` と `GetCellSource` と `GetCodeSource` は、回復したパニックを通知しない。** `edit-failed` の文言は「Failed to save: <path>」であり、保存していない操作には合わない。`SetEditMode` はその時点の `edit.On()` を返し（ボタンの表示が Go 側と揃う）、`GetCellSource` と `GetCodeSource` は `Stale` を真で返す（編集欄が開かないだけで済む）。
- `Quit` は `Ctrl+Q`（UI-090）の受け口である。`Alt+F4` と閉じるボタンは OS とウィンドウマネージャが処理するためこの経路を通らない。**終了処理そのものは Wails に任せ、ここで設定を保存しない。** `OnBeforeClose` / `OnShutdown`（IMP-194）を通ることで、閉じるボタンで終了した場合とまったく同じ後始末になる。
- **Go が整数で受ける引数と項目には、整数だけを渡す**（4.197.0。[BUG-136](../bugs/2026-12-27-bug-136-open-blocked-display-scale.md)）。画面の寸法と位置は、表示スケールが 100 % でないと端数になる。画面の寸法から来るのは `SetScrollTop` の `top` と、`UpdateConfig` のペインの幅（`panes.js` の `clampWidth` が丸める）の 2 つである。
- `UpdateConfig` を**立て続けに 2 つ呼ばない**。バインドメソッドの呼び出しは Wails がメッセージごとに処理するため、到着順が入れ替わりうる。フロントエンドは `saveConfig`（IMP-210）を経由し、前の応答を待ってから次を送る。

### IMP-311: SetScrollTop の扱い **MUST**

- フロントエンドは、文書を離れる直前（リンク遷移・ツリー選択・履歴移動・再読み込み・**ファイル選択ダイアログを開く**前）に呼ぶ。**ドロップは Go が直接受け取る（IMP-313）ため、OS からのファイルのドラッグがウィンドウに入ったときに呼ぶ**（IMP-245。4.81.0。ダイアログは v1.0.0 からの実装を書き写し、ドラッグは利用者の判断で足した）。
- スクロールのたびに呼ばない。呼び出し頻度を抑えるため、離脱時の 1 回に限る。
- **渡す値は `readpos.js` の `readingPlace()`（`{ top, anchor }`。4.195.0 までの `readingTop()`）とする**（4.192.0。[BUG-124](../bugs/2026-12-26-bug-124-scroll-position-diagrams.md)）。図と数式を描き終え、画像を読み終える（4.325.0）のを待っている間は、画面の位置ではなく、当て直すつもりの値である（IMP-220）——描きかけの本文は短く、そこまで動かせていないことがある。待っている倍率があれば、先に反映する（IMP-242）。
- **見出しなどを上端に保っている間に離れるときは、`anchor` にその名前（`id` か `<a name>` の値から、接頭辞を 1 つ除いたもの）を渡す**（4.196.0）。そのときの `scrollTop` は描きかけの本文でのものなので、戻って描き終えると、上の図の高さの分だけ違う所になる（検査の文書で 7,595px）。Go 側は `Entry.ScrollAnchor` に控え、戻るときは `restore` ではなく `anchor` を返す（IMP-192）。保っていなければ空とし、前の値を消す。
- **`top` は整数に丸めて渡す**（`readingPlace()` が丸める。4.197.0。[BUG-136](../bugs/2026-12-27-bug-136-open-blocked-display-scale.md)）。表示スケールが 100 % でないと、`scrollTop` は `232.8` のような端数になる。Go は `int` で受けるので、丸めないと Wails が引数を読めず、呼び出しごと断る（Go 側のメソッドは走らない）。
- **記録できなくても、文書を開く操作は続ける**（FR-051。`navigate.js` の `recordScroll()` が例外を受け止める。4.197.0。BUG-136）。失うのは戻ったときの位置だけである。4.196.0 までは、例外が後ろの「開く」まで止めていた。
- **状態画面と文書未表示の間は呼ばない**（`state.doc` が無い。v1.0.0 からの実物を 4.132.0 で書いた）。呼ぶと、履歴が指す状態画面の対象（IMP-192）の、記録してある位置が 0 で上書きされる。
- Go 側は受け取った値を現在の履歴エントリに記録する（IMP-191）。

### IMP-312: FollowLink の判定順序 **MUST**

FR-050 の表を実装する。Go 側で以下の順に判定する。

```mermaid
flowchart TD
    A["FollowLink(href)"] --> B{"# で始まる"}
    B -->|Yes| R1["kind: anchor"]
    B -->|No| C{"スキームあり"}
    C -->|あり| D["opener.OpenURL<br/>(http / https / mailto のみ)"]
    D -->|成功| R2["kind: external"]
    D -->|失敗| R5["kind: error<br/>(open-failed)"]
    C -->|なし| F["baseDir を基準に絶対パス化 (AR-042)"]
    F --> G{"存在するか"}
    G -->|No| R3["kind: error<br/>(link-not-found)"]
    G -->|Yes| H{"開けるファイルか<br/>(mdfile.IsOpenable。IMP-105)"}
    H -->|"Markdown・図・画像"| I["open(openFromLink)"] --> R4["kind: document"]
    H -->|"その他（ディレクトリを含む）"| J["opener.OpenFile (FR-050)"]
    J -->|成功| R2
    J -->|失敗| R5
```

- `href` にアンカーが付いた Markdown（`./a.md#sec`）は、パス部分とアンカー部分を分離し、`DocumentDTO.Scroll` を `anchor` モードで返す。
- **図のファイルと画像ファイルへのリンクも MarkView で開く**（FR-050, FR-053。4.73.0）。v1.1.0 は画像へのリンクを `opener.OpenFile` で OS の既定のビューアへ渡していた。**`.iuml` は開けるファイルに入らず**、`opener.OpenFile` へ渡る（FR-025）。
- **ディレクトリへのリンク（`./docs/`）も `opener.OpenFile` へ渡り、OS の既定のファイルマネージャが開く**（FR-050, NFR-035。v1.0.0 からの振る舞いを 4.132.0 で書いた。利用者の判断）。分類は拡張子で行う（`mdfile.IsOpenable`）ため、`x.md` のような名前のディレクトリは開けるファイルとして扱われ、読み込みで `not-supported` になる（IMP-102）。
- 基準ディレクトリは**表示中の文書のディレクトリ**であり、ツリールートではない（AR-042）。**開けるファイルなら、在ることを確かめた後に実物の綴りへ直してから開く**（`session.ActualPath`。IMP-192。4.144.0。[BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）。相対パスの解決規則は画像（IMP-118）と同一のものを使う。別々に書くと、`[x](./a.png)` が開くファイルと `![x](./a.png)` が表示するファイルが食い違いうる。
- **Windows のドライブレターをスキームと取り違えない。** `net/url` は `C:/docs/a.md` のスキームを `c` と解釈する。1 文字のスキームは存在しないため、これはローカルパスとして扱う。**Markdown のリンクでは、ドライブ文字の前に `/` を付けた形（`/C:/docs/a.md`）で届く**（IMP-120。4.141.0。[BUG-074](../bugs/2026-12-14-bug-074-drive-letter-link.md)）。**初めに `renderer.WrittenHref` でその `/` を除き**、以後の判定も、見つからないときの知らせ（`link-not-found` の `Path`。IMP-315）も、書かれたとおりの形で行う。`v1.2.0-rc.5` までは、サニタイズが `href` を落としており、ここへ届かなかった。
- **OS への委譲の失敗は `kind: error`、`Error.Kind` は `open-failed` とする**（IMP-315）。`opener.ErrUnsupportedScheme`・`opener.ErrNotFound`・プロセスを起動できない（Linux で `xdg-open` が無いなど）のいずれも同じである。**文書を開く経路の分類（`not-found` / `render-error`）を使い回さない**——分類できないエラーを `render-error` に落とすと、フロントエンドは状態画面を出して本文が消える（[BUG-013](../bugs/2026-09-14-bug-013-link-open-failure-state-screen.md)。FR-050 と FR-110 はステータス領域への通知を求める）。v1.0.0 はこの形だった。エディタの失敗を `newEditorErrorDTO` で分けているのと同じ考え方である（IMP-315）。
- **`opener` が受け付けないスキームは `kind: error` とする**（IMP-170, NFR-030）。FR-050 は「`mailto:` 等のその他スキームは OS の既定ハンドラに委譲する」と定めるが、委譲してよいのは `http` / `https` / `mailto` に限る。文書は任意の第三者から受け取りうるため、`javascript:` や `file:` を OS へ渡さないことを優先する。

**新しいウィンドウで開くとき**（`OpenLinkInNewWindow`。FR-054。4.186.0）

- 上の図の `C`〜`H` と同じ関数で解決し、**開けるファイル（`mdfile.IsOpenable`）のときだけ**起動する。`#` で始まるもの（同じ文書の見出し）は、表示中の文書のパスと、その見出しにする。Web のリンク・開けないファイル・ディレクトリは何もしない（`kind: external`。項目を出していないので、ふつうは届かない）。
- 起動に渡すツリールートは、`session.DisplayPath`（IMP-191）で、リンク先がいまのツリールートの中ならそのツリールート、外ならリンク先の親ディレクトリとする。
- 見つからなければ `link-not-found`、起動の失敗は `new-window-failed`。**在ると確かめてから起動するまでの間に消えたとき（`opener.ErrNotFound`。IMP-174）も `link-not-found` とする**（4.188.0）。**`open` を呼ばない**——履歴・`target`・監視は動かない。
- **`#` だけのリンクは、表示中の文書を、見出しを付けずに（先頭から）開く**（4.188.0。同じウィンドウで押したときに先頭へ移るのと同じ。FR-050）。表示中の文書が無いとき（状態画面の間）は `link-not-found` とする——本文のリンクが無いので、ふつうは起きない。
- **リンクの種類（開けるファイルか）は、右クリックメニューを出す前にフロントエンドが知る必要がある。** 拡張子の判定を JS に書き写さず、`InitialStateDTO.Extensions`（IMP-303）の 3 種類の拡張子の一覧で見る（IMP-249）。在るかどうかは見ない——無ければ、選んだときに `link-not-found` を出す。

### IMP-313: ドロップの受け口 **MUST**

Wails のファイルドロップは、バインドメソッドではなくコールバックで受け取る。

```go
runtime.OnFileDrop(ctx, func(x, y int, paths []string) {
    // FR-011 の規則に従って 1 つを選び、open(openFromDrop) を呼ぶ
    // 結果は "document:opened" イベントでフロントエンドへ送る
})
```

- **選んだファイルも、ツリールートにするディレクトリも、実物の綴りに直してから使う**（`session.ActualPath`。IMP-192。4.144.0。BUG-075）。
- **初めに、空のパスを取り除き（`session.DropPaths`）、1 つも残らなければ何もしない**（FR-011。4.339.0。[BUG-248](../bugs/2027-01-01-bug-248-drag-inside-window-error.md)）。**編集欄の確かめ（`edit-busy`）より先に行う**——後にすると、編集の途中で図をなぞっただけで警告が出る。Linux の Wails v2.15.0（`window.c` の `onDragDataReceived`）は、ドロップされた一覧の中にファイルのパスに直せないもの（`data:`・`https:` など）があると、そこで一覧を打ち切り、**直せたパスが 1 つも無くても、空の文字列を 1 つのパスとして渡す**。画像を `<img>` で出している図をなぞって窓の中で離すだけで、これが起きる。
- 複数パスから対象を選ぶ判定（FR-011）は Go 側で行う。**対象は開けるファイル（`mdfile.IsOpenable`。Markdown・図・画像）である**（4.75.0）。
- **フロントエンドで編集欄が開いている間（`App.editBoxOpen`。`SetEditBoxOpen`）は、開かずに拒み、`error` イベントで `ErrorDTO{Kind: "edit-busy"}` を送る**（FR-140。4.75.0）。ツリールートも変えない。**Linux ではドロップが JavaScript を通らずにここへ届く**（下の IMPORTANT）ため、フロントエンドだけでは止められない。
- **README の無いディレクトリのドロップでは、文書のイベント（`document:opened`）が続かない。** 表示中の文書の表示用パスを運べるのは `tree:root-changed` だけなので、`TreeRootDTO`（IMP-319）に新しいツリールートから求めたものを載せる（4.130.0。[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）。
- ディレクトリがドロップされた場合、ツリールートを変更し、直下の README を探して開く。**README が無ければ、何も開かず通知もしない**（FR-011。4.89.0。v1.0.0 から「開けないファイル」をステータスに出していた。起動時の引数でディレクトリを渡したときと同じにした。E2E-214）。

> [!IMPORTANT]
> **`runtime.OnFileDrop`（Go）は購読であって、発火ではない。** 中身は `EventsOn(ctx, "wails:file-drop", ...)` だけである。**これを書いただけではパスは届かない。**
>
> | OS | 発火させるもの |
> | --- | --- |
> | **Windows**（WebView2） | **フロントエンドの `window.runtime.OnFileDrop()`**（[IMP-245](12-impl-frontend.md)）。これが `drop` リスナを取り付け、ドロップされた File オブジェクトを `postMessageWithAdditionalObjects` で Go へ渡して初めて絶対パスが得られる |
> | **Linux**（WebKitGTK） | GTK の `drag-data-received` / `drag-drop` シグナル。**JS 側の登録は要らない** |
>
> **この差があるため、Go 側だけを見て「配線した」と判断してはならない。** IMP-245 の JS 側の登録と対で成立する。片方を欠いた状態は、**オーバーレイだけが正しく出てドロップが無反応になる**という、原因を取り違えやすい形で現れる（[調査報告](../bugs/2026-09-04-bug-001-file-drop-windows.md)）。

### IMP-314: 大きなファイルの確認 **MUST**

FR-016 を実装する。**画像ファイルにも同じ規則を当てはめる**（FR-027。大きさは `os.Stat` で測る。IMP-102）。

1. 通常の `open` が `ErrNeedsConfirm`（`*SizeError`）を返す。
2. `desktop`（`errors.go`。IMP-315）はこれを `OpenResultDTO{Error: &ErrorDTO{Kind: "needs-confirm", Path, Size, Limit}}` に変換して返す（IMP-308）。リンクから開いた場合は `LinkResultDTO{Kind: "error", Error: ...}` となる（IMP-305）。
3. フロントエンドは状態画面 `confirm-large` を表示する（IMP-250）。
4. `Open anyway` の押下で `OpenConfirmed(path)` を呼ぶ。Go 側は `LoadOptions{Confirmed: true}` で再試行する。**描画の `Scroll` には、確認画面を出した時点で控えた指示（`pendingScroll`。IMP-192）を載せる**——アンカー付きのリンクならその見出し、履歴の移動なら記録した位置になる（FR-016。4.132.0）。

`OpenConfirmed` は、直前に確認画面を出したパスに対してのみ有効とする。Go 側が「確認待ちのパス」を 1 つだけ保持し、それ以外のパスを渡された場合は拒否する。任意のサイズのファイルを無条件に開く経路を作らないため。**確認待ちは `ioMu` の内側で読む**（`Reload` の `target` と同じ。IMP-310）。錠の外で読むと、`Open anyway` と `Alt+←` がほぼ同時に届いたとき、戻る処理が確認待ちを消した後に、消えた確認待ちのパスを開いてしまう（画面は確認の対象を表示するのに、履歴の位置は戻った先を指す。4.89.0）。

**拒否は失敗として返さず、「何も起きなかった」（IMP-308）とする。** 拒否が起きるのは、`Open anyway` の二度押し（1 回目で本文が出た後に 2 回目が届く）と、確認画面の間に確認以外の失敗（履歴の移動で消えたファイルへ戻ろうとした・ダイアログで読めないファイルを選んだなど）で確認待ちが消えた後の押下である（IMP-192）。**ツリーの操作の検査（IMP-135）で落ちたとき（ツリーで消えたファイルを選ぶなど）は開く処理を通らないため、確認待ちは残る**——表示も変わっておらず、出ている `Open anyway` がそのまま効く（4.89.0。利用者の判断。v1.1.0 は検査を持たず、開く処理の `not-found` で確認待ちが消えていた）。**v1.0.0 は分類できないエラーとして `render-error` を返しており**、二度押しでは出たばかりの本文が状態画面に置き換わり、Go 側は文書を表示中のまま食い違った（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md) と同じ形）。確認待ちが消えた後は、`F5` で確認画面を出し直せる（`Reload` は画面の対象を読み直す。IMP-310）。

**確認画面を出した時点で、ツリールートと表示履歴は対象へ移す**（FR-016）。FR-016 は「確認画面を表示した時点でタイトルとパス表示を対象のものに更新し、履歴に積む。`Alt+←` で直前の文書へ戻れること」を求めており、積まないと戻る先が 1 つずれる。適用する規則は成功時と同じ表（IMP-192）に従う。**監視は張らず、前の文書の監視も外し、表示中の文書（`current`）は差し替えない。** 描画を始めていないファイルは FR-014 の対象外であり（FR-016）、前の文書は表示対象ではなくなっている（FR-014）。ステータス領域のパスは確認画面の対象を指す（`ErrorDTO.DisplayPath`。IMP-307）。

**`Open anyway` で描画した文書は、同じ文書の再描画（1.7）では確認し直さない**（FR-016）。App は同意を `currentConfirmed`（IMP-190）に持ち、同じファイルの読み直しで `LoadOptions.Confirmed` を渡す（IMP-192）。文書の切り替えと状態画面で同意は消える。

したがって `OpenConfirmed` から呼ぶ `open` は `openFromConfirm` を使い、ツリールートと履歴を二重に動かさない（IMP-192）。

### IMP-315: エラーの分類と文言 **MUST**

Go 側の番兵エラー（IMP-021）を `ErrorDTO.Kind` へ写像し、フロントエンドが `strings.js` の文言（IMP-290）を選ぶ。

| Go のエラー | `Kind` | 表示先 | 文言（英語） |
| --- | --- | --- | --- |
| `document.ErrNotFound` | `not-found` | ステータス | `File not found: <path>` |
| `document.ErrPermission`、**ツリーの操作の検査が権限の失敗を返した**（FR-036。IMP-196。4.81.0 で書き足した）、**ツリールートにするディレクトリを読めない**（`filetree.CanRead` の失敗のうち、下の `not-found` に当たらないものすべて。FR-039。IMP-196。4.131.0）、**起動時の引数のパスを確かめられない**（`os.Stat` の失敗のうち、`fs.ErrNotExist` でないものすべて。FR-012。IMP-193。4.141.0） | `permission` | ステータス | `Cannot access: <path>` |
| `document.ErrNotSupported` | `not-supported` | ステータス | `Not a supported file: <path>`（4.75.0。v1.1.0 の `not-markdown` / `Not a Markdown file: <path>`） |
| `document.ErrNeedsConfirm` | `needs-confirm` | 状態画面 | `This file is large.` ほか（UI-052） |
| `document.ErrTooLarge` | `too-large` | 状態画面 | `<size>` / `Maximum size is <limit>.`（DSP-181） |
| 変換エラー・パニック回復、**分類できない読み込みの失敗**（ほかのプログラムがファイルを排他で開いているなど。v1.0.0 からの実物を 4.140.0 で書いた） | `render-error` | 状態画面 | `Failed to render this document.` と、その下に失敗の内容（`Message`。下記） |
| リンク先が見つからない（FR-050） | `link-not-found` | ステータス | `Link target not found: <href>` |
| リンク先を OS へ委譲できない（`opener.ErrUnsupportedScheme` / `opener.ErrNotFound` / 起動の失敗。FR-050。IMP-312）、**ファイルマネージャを起動できない**（`opener.ErrNotDir` を含む。FR-036。IMP-196） | `open-failed` | ステータス | `Cannot open: <href または path>` |
| **ツリーで選んだものが既に無い**（`filetree.ErrMissing`。FR-036。4.75.0）、**ツリールートにするディレクトリが無い・ディレクトリでない**（`filetree.CanRead` の `fs.ErrNotExist` / `filetree.ErrNotDir`。FR-039。IMP-196。4.131.0） | `not-found` | ステータス | `File not found: <path>` |
| ファイルのダイアログ（選択と、図の PNG 保存の保存ダイアログ）を開けない（FR-010, FR-091, FR-123。4.130.0。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)） | `dialog-failed` | ステータス | `Cannot open the file dialog.` |
| クリップボード失敗 | `clipboard` | ステータス | `Failed to copy.` |
| 監視対象が削除された | `removed` | ステータス | `File was deleted: <path>` |
| エディタを起動できない | `editor-failed` | ステータス | `Failed to start the editor.` |
| **新しいウィンドウを起動できない**（`os.Executable` か起動の失敗。FR-054。IMP-174。4.186.0） | `new-window-failed` | ステータス | `Failed to open a new window.` |
| `opener.ErrSelf` | `editor-self` | ステータス | `MarkView cannot be used as an editor.` |
| 不正な文字コードを置換（FR-021。`ErrorDTO` ではなく `DocumentDTO.Warnings` で届き、IMP-220 の手順 10 が出す） | `encoding` | ステータス（警告） | `Some characters were replaced.` |
| 書き込む前にファイルが変更されていた（FR-143） | `edit-conflict` | ステータス | `The file changed on disk and was not saved.` |
| 書き込めない（`document.ErrPermission` ほか、不正なバイト列・位置の食い違いの `document.ErrNotEditable`。FR-143） | `edit-failed` | ステータス | `Failed to save: <path>` |
| **書き込む内容の確かめで拒んだ**（`document.ErrRejected`。セル・コードブロック・図。FR-143。4.75.0。v1.1.0 のセルは `edit-failed` だった） | `edit-rejected` | ステータス（警告） | `This change would alter the document structure and was not saved.` |
| **前置きが行ごとに違うコードブロック**（`document.ErrLocked`。**`data-locked` のブロックをダブルクリックしたときはフロントエンドが作る**。IMP-264。FR-145。4.75.0） | `code-locked` | ステータス（警告） | `This code block cannot be edited in MarkView.` |
| **修飾を分けられない・確かめで拒んだ**（`document.ErrCannotFormat`。FR-146, FR-147。4.75.0） | `format-rejected` | ステータス（警告） | `This formatting cannot be applied here.` |
| **コメントを書くと文書の見え方が変わる**（`document.ErrNoCommentPlace`。閉じていないコードブロックなどで終わる文書。FR-161。IMP-139。4.169.0。まとめ直しも。FR-162） | `comment-rejected` | ステータス（警告） | `Comments cannot be added here: the document ends inside an unclosed block.` |
| **手書きの取り消し線を全体で外した**（`EditResultDTO.Notice`。FR-146。4.75.0） | `format-widened` | ステータス（警告） | `The whole strikethrough was removed.` |
| **編集欄が開いているため、操作を受け付けなかった**（FR-140。フロントエンドが決める。**ドロップのときだけ Go が作る**——IMP-313。IMP-264。4.75.0） | `edit-busy` | ステータス（警告） | `Save or cancel the open edit first.` |
| **編集欄が開いている間に外部で変更された・その間に確定した**（FR-014, FR-145。フロントエンドだけで決める。4.75.0） | `edit-held` | ステータス（警告） | `The file changed on disk. Cancel the edit to see the changes.` |
| **削除された後に確定した**（FR-140。フロントエンドだけで決める。4.75.0） | `edit-removed` | ステータス（警告） | `The file was deleted. The edit cannot be saved.` |
| **編集欄が開いている間に、表示中のファイルが削除された**（FR-110。フロントエンドだけで決める。4.75.0） | `removed-editing` | ステータス（警告） | `File was deleted: <path>. Edit mode ends when you close the edit.`（**編集モードでないとき——コメントの入力欄だけが開いているとき——は `File was deleted: <path>. Your comment cannot be saved.`**。4.171.0。利用者の判断） |
| **編集欄が開いている間に、読み直した内容の不正なバイト列を置き換えた**（FR-110。フロントエンドだけで決める。4.75.0） | `encoding-editing` | ステータス（警告） | `Some characters were replaced. Edit mode ends when you close the edit.`（**編集モードでないときは `Some characters were replaced. Your comment cannot be saved.`**。4.171.0。利用者の判断） |
| クリップボードを読めない（FR-063） | `paste` | ステータス | `Failed to paste.` |
| **図の PNG を作れなかった**（`toBlob` が null・`SecurityError`・保存のための描き直しや読み込みの失敗。**フロントエンドだけが作る**。IMP-255。FR-123。4.116.0） | `png-create` | ステータス（エラー） | `Cannot save the PNG: the image could not be created.` |
| **受け取った画像を確かめて拒んだ**（`kind` が不正・`number` が負・base64 の誤り・**base64 の長さが上限を超える（復号の前に確かめる）**・`pngsave.ErrInvalid` / `pngsave.ErrTooLarge`。IMP-185, IMP-197。4.116.0） | `png-invalid` | ステータス（エラー） | `Cannot save the PNG: the image is not valid.` |
| **`.png` を足した名前のファイルが既にある**（保存ダイアログの上書きの確認を通っていない。`document.ErrExists` を含む。FR-123。4.116.0） | `png-exists` | ステータス（エラー） | `Cannot save the PNG: <name> already exists.` |
| **置き換えるファイルが読み取り専用・権限が無い・ディレクトリに書けない**（`document.ErrPermission`。FR-123。4.116.0） | `png-permission` | ステータス（エラー） | `Cannot save the PNG: cannot write to <name>.` |
| **選んだ場所が表示中の文書そのもの**（`session.SameFile`。FR-123。4.116.0） | `png-same-file` | ステータス（エラー） | `Cannot save the PNG: <name> is the open document.` |
| **その他の書き込みの失敗・パニックの回復**（FR-123。4.116.0。**保存ダイアログを開けないときは、4.130.0 で `dialog-failed` に分けた**——まだ何も書いておらず、この文言は当てはまらない。BUG-067） | `png-failed` | ステータス（エラー） | `Cannot save the PNG: the file could not be written.` |

- **コメントの書き込みの失敗は、ほかに `edit-conflict`・`edit-failed`・`edit-busy` を使う**（編集モードの書き込みと同じ文言。4.169.0）。**`document.ErrBadComment` は `Stale` にし、`Kind` を作らない。**
- **指示を作った描画の後に再描画が起きていた場合（IMP-195 の `Stale`）は、`Kind` を作らない。** 失敗ではなく、通知もしない（FR-143）。
- **「警告」と書いた種別は、DSP-151 の警告の色で出す**（UI-060。4.75.0。利用者の判断）。拒んだ知らせはすべて警告とし、情報を出す場面（エディタの起動の成功と、4.116.0 で足した図の PNG の保存とその準備の途中と、4.170.0 で足したコメントのまとめ直し・すべて削除を終えたとき。UI-060）を増やさない。**`edit-held` / `edit-removed` / `removed-editing` / `encoding-editing` は Go 側では作らない**——編集欄はフロントエンドにしか無い（IMP-195）。**`edit-busy` を Go が作るのは、編集欄が開いている間のドロップを拒んだときだけである**（IMP-313。Linux ではドロップが JavaScript を通らない）。文言の定義は他の種別と同じく `strings.js` に置く（IMP-290）。
- **`open-failed` の `Path` には、リンクの経路ではリンクの生値（`href`）を、ファイルマネージャの経路では開こうとしたディレクトリの絶対パスを入れる**（4.75.0）。実行ファイルのパスは入らない（OS の既定のハンドラが起動されるため、MarkView はそれを知らない）。
- **分類できないエラーを状態画面の種別へ落とすのは、文書を開く経路（IMP-192）だけとする。** ステータスに出る操作（リンクの委譲・エディタ・書き込み・クリップボード）は、それぞれの経路で種別を決める。
- **図の PNG 保存の失敗（`png-*`。4.116.0）は、すべてエラーの色で出す**（UI-060, DSP-151。文言は Claude の案）。拒んだ知らせ（警告）ではなく、保存できなかったことを知らせる。**`png-create` は Go 側では作らない**（画像を作るのはフロントエンド。IMP-255）。**`png-exists` / `png-permission` / `png-same-file` の `<name>` は保存先のベース名とし、`ErrorDTO.Path` に入れる**——保存先のパスをフロントエンドへ渡さないためである（FR-123。Claude の案）。`Path` が絶対パスでないのは、この 3 つ（ベース名）と、リンクの種別（`link-not-found` と、リンクの経路の `open-failed`。リンクの生値）だけである。保存した知らせ `Saved <name>` と準備の途中の `Preparing the PNG...` は情報であり、この表の種別ではない（`SavePNGResultDTO.Name` と IMP-254 の手順でフロントエンドが出す。文言は IMP-290）。保存ダイアログで取り消したときと、文書が切り替わって取りやめたときは何も出さない（`Canceled`。IMP-318）。

- 文言の組み立てはフロントエンドで行う。Go 側は `Kind` と要素（パス・サイズ）を渡す。これにより、文言の定義が `strings.js` の 1 箇所に集約される（IMP-290）。
- **`Kind` は戻り値の DTO に載せて渡す**（IMP-308, IMP-305）。Go の `error` として返すとメッセージ文字列しか渡らず、`Kind` も `Size` / `Limit` も失われる。
- `ErrorDTO.Message` には Go 側が組み立てた英語文言も入れる。フロントエンドが未知の `Kind` を受け取った場合のフォールバックとして用いる。**例外として、`render-error` では、この `Message` を状態画面の副テキストに出す**（UI-052, DSP-181。IMP-250）。**そのため `render-error` の `Message` には、定型文ではなく失敗の内容（Go のエラー値の文。先頭の `<パス>: ` は除く）を入れる**（4.140.0。[BUG-071](../bugs/2026-12-14-bug-071-render-error-detail.md)。`v1.2.0-rc.5` までは `Failed to render this document.` を入れており、同じ文が 2 行並んで、理由が画面に出なかった）。

### IMP-316: 編集モードの DTO **MUST**

FR-140〜FR-147 のバインドメソッド（IMP-310）の戻り値。処理の中身は IMP-195 が定める。

```go
// EditModeDTO は SetEditMode の結果。失敗を伝える欄を持たない（開始できない場合も、
// 回復したパニックも失敗としない。IMP-195, IMP-310）。
type EditModeDTO struct {
    On  bool   `json:"on"`  // 結果として編集モードか
    Seq uint64 `json:"seq"` // 編集モードの状態の版（IMP-109。DocumentDTO.EditSeq と同じ系列）
}

// EditResultDTO は書き込み・取り消し・やり直しの結果。
type EditResultDTO struct {
    Changed bool      `json:"changed"` // ファイルを書き換えたか
    Stale   bool      `json:"stale"`   // 指示を作った描画が古かった（FR-143）。通知しない
    Error   *ErrorDTO `json:"error"`   // edit-conflict / edit-failed / edit-rejected / code-locked / format-rejected（IMP-195 の 3〜6）。成功と Stale では null
    Notice  string    `json:"notice"`  // 成功したが知らせることがある（"format-widened"。FR-146。4.75.0）。無ければ空

    // Comments は、取り消し・やり直しがコメントだけの操作で、本文の行番号が動かなかったときの新しい一覧（FR-161。4.169.0）。
    // このとき document:changed は届かない。ほかのときは null
    Comments *CommentListDTO `json:"comments"`
}

// CellSourceDTO はセルの編集欄に入れるソース（FR-142）。
type CellSourceDTO struct {
    Text  string    `json:"text"`
    Stale bool      `json:"stale"` // 読めない・古い指示・編集できないセル。通知しない（IMP-195）
    Error *ErrorDTO `json:"error"` // edit-conflict のときだけ
}

// CodeSourceDTO はコードブロック・図の編集欄に入れるソース（FR-145。4.75.0）。
// 前置きを除き、改行は LF にそろえたもの（IMP-122）。
type CodeSourceDTO struct {
    Text  string    `json:"text"`
    Stale bool      `json:"stale"` // 読めない・古い指示。通知しない
    Error *ErrorDTO `json:"error"` // edit-conflict / code-locked のときだけ
}

// FormatStyleDTO は修飾の操作（FR-146, FR-147。document.FormatStyle と同じ。4.75.0）。
type FormatStyleDTO struct {
    Strike bool   `json:"strike"` // 取り消し線のトグル
    Color  string `json:"color"`  // "red" / "orange" / "yellow" / "green" / "blue" / "purple" / "gray" / "default"
}
```

- **`Changed` が偽で `Stale` も `Error` も無い**のは、「内容が変わらなかった」または「取り消すものが無かった」ことを表す（FR-142, FR-144）。フロントエンドは見た目を戻すだけにし、通知しない。
- **表示の更新はこれらの戻り値ではなく `document:changed`（IMP-320）で届く**（AR-061）。**例外は `Comments` が null でないとき**（コメントだけの取り消しとやり直し。本文が変わらないので描き直さない。IMP-195。4.169.0）。**コメントの書き込み（IMP-324 の `List`）も同じ。**フロントエンドは、戻り値とイベントのどちらが先に届いても成り立つように書く（IMP-195）。
- **`ApplyFormat` の `start` / `end` は、ブロックの見える文字の中の Unicode の符号位置での位置**（半開区間）である（IMP-123, IMP-266）。JavaScript の文字列の位置（UTF-16）から変換して渡す。`visible` はそのブロックの見える文字の全体であり、Go 側が組み立てたものと 1 文字でも違えば `Stale`（FR-146）。`style` は `Strike` と `Color` のどちらか一方だけを使う。
- **`Notice` は、成功（`Changed` が真）のときだけ設定する**（`format-widened`）。フロントエンドは警告として出す（IMP-315）。
- **目印の値（`ref`）はフロントエンドが HTML から読んだ文字列をそのまま渡す。** 解くのは Go 側である（`document.ParseRef`）。フロントエンドで番号へ分解して渡さない——鍵の照合（IMP-195 の 2）を省く経路を作らないためである。

### IMP-317: TreeActionDTO **MUST**

ファイルツリーの操作（IMP-196。FR-036）のうち、文書を開かないものの戻り値（4.75.0）。

```go
// TreeActionDTO はファイルツリーの操作の結果。すべて空なら「何もしなかった」（IMP-135 の ErrNotInTree など）。
type TreeActionDTO struct {
    Root        string    `json:"root"`        // ツリールートを変えたときの新しいルート。変えなければ空
    DisplayPath string    `json:"displayPath"` // 同上のとき、画面の対象の表示用パス（FR-052）。対象が無ければ空
    OutsideTree bool      `json:"outsideTree"` // 同上のとき、画面の対象がツリールートの外か
    Error       *ErrorDTO `json:"error"`       // not-found / permission / open-failed / clipboard（IMP-315）
}
```

- **`Root` が空でなければ、フロントエンドは表示用パス（`DisplayPath` / `OutsideTree`）を差し替えてから、ツリーを新しいルートで読み直す**（FR-030, FR-052。IMP-270）。表示中の文書・履歴・編集モードは変わっていない。**この値は、ステータス領域のパスだけでなく、ツリーの強調と経路の展開（`revealCurrent`。DSP-331）にも使う**ため、読み直すより先に差し替える（4.130.0。[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)。4.129.0 までは順序が逆で、ステータス領域に使うことしか書いていなかった）。
- **`Error` があるとき、`Root` は空であり、ツリールートは変わっていない**（新しいルートを読めることを確かめてから変える。IMP-196。4.131.0）。
- 表示用パスは Go 側が求める（`session.DisplayPath`。IMP-300 の 2）。状態画面の間は、その対象について求める（`target`。IMP-190）。

### IMP-318: SavePNGResultDTO **MUST**

図の PNG 保存（FR-123。手順は IMP-197）の `SaveDiagramPNG`（IMP-310）の戻り値（4.116.0）。置き場所は `desktop/dto_png.go`（IMP-011）。

```go
// SavePNGResultDTO は図の PNG 保存の結果。Saved・Canceled・Error のどれか 1 つだけが立つ。
type SavePNGResultDTO struct {
    Saved    bool      `json:"saved"`    // 保存した
    Canceled bool      `json:"canceled"` // 保存ダイアログで取り消した、または文書が切り替わって取りやめた（知らせを出さない）
    Name     string    `json:"name"`     // 保存したファイルのベース名（Saved <name>）。Saved のときだけ
    Error    *ErrorDTO `json:"error"`    // 失敗。Kind は png-invalid / png-exists / png-permission / png-same-file / png-failed / dialog-failed（保存ダイアログを出せない。4.130.0）（IMP-315）。失敗でなければ null
}
```

- **保存先のパスを載せない**（FR-123, NFR-042）。`Name` はベース名だけであり、ステータス領域の `Saved <name>`（UI-060）に使う。
- **取り消しと取りやめを 1 つの `Canceled` にまとめる。** どちらも知らせを出さず（FR-123）、フロントエンドのすることが同じである。失敗（`Error`）と分けるのは、失敗だけを知らせるためである。
- **フロントエンドは保存ごとに番号を持ち、その保存の番号が今の番号のときだけ画面に触る**（IMP-254。Claude の案）——取りやめた保存に遅れて届いた結果で、次の保存の枚や知らせを動かさないため。**今の番号の結果なら、どの結果でも `Preparing the PNG...` を消し、保存の枚を閉じ、保存のボタンを押せる状態へ戻す**（UI-058, UI-060）。`Saved` なら情報、`Error` ならエラーをステータス領域に出し（IMP-315）、`Canceled` なら何も出さない。
- **ただし `Saved` が真なら、応答の時点で文書が切り替わっていても（番号が今の番号でなくても）`Saved <name>` を出す**（4.116.0）。Go の最後の確かめ（保存ダイアログを閉じた後の `docSeq`。IMP-197）より後に切り替わったときは、ファイルは書かれている。知らせだけを出し、枚とボタンには触らない。
- すべてが偽で `Error` も null のものは返さない。届いたら、フロントエンドは `Canceled` と同じに扱う（何も出さない。防御のため）。

### IMP-319: TreeRootDTO **MUST**

`tree:root-changed`（IMP-320）のペイロード（FR-030, FR-052。4.130.0。[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）。置き場所は `desktop/dto_tree.go`（IMP-011）。

```go
// TreeRootDTO は、変わったツリールートと、画面の対象を新しいツリールートから見た表示用パス。
type TreeRootDTO struct {
    Root        string `json:"root"`        // 新しいツリールート（絶対パス）
    Path        string `json:"path"`        // 画面の対象（App.target）の絶対パス。無ければ空
    DisplayPath string `json:"displayPath"` // Path の、新しいツリールートからの表示用パス（session.DisplayPath。IMP-191）
    OutsideTree bool   `json:"outsideTree"` // Path がツリールートの外か
}
```

- **4.129.0 までは新しいツリールートの文字列だけを送っていた。** 文書を開く経路（ダイアログ・ファイルのドロップ）では、続けて届く文書のイベントが新しい表示用パスを運ぶため困らないが、**README の無いディレクトリのドロップでは後に何も届かず**（IMP-313）、ステータス領域に前のツリールートからの相対パスが残っていた。
- 送るのは `desktop/open.go`（文書を開いてツリールートが変わったとき）と `desktop/drop.go`（ディレクトリのドロップ）の 2 か所である。**値は `TreeActionDTO`（IMP-317）と同じ求め方にし、1 つの関数にまとめる**（`desktop/tree.go`）。`target` とツリールートは `mu` の内側で 1 回だけ読み、送出は錠の外で行う（IMP-192）。
- **フロントエンドの受け方**（`main.js` が購読し、`treeroot.js` の `applyTreeRoot` が反映する。4.142.0）: ① `state.treeRoot` を `root` にする。② `state.doc ?? state.target` があり、**その `path` がペイロードの `path` と同じときだけ**、`displayPath` / `outsideTree` を差し替えて `updateStatus()` を呼ぶ。③ ツリーを読み直す（`loadTreeRoot(root)`）。**順序は IMP-270 と同じ**（②を③より先に）。**`path` を照合するのは、文書を開く経路でもこのイベントが届くためである**——届くまでに別の文書へ切り替わっていれば、その文書の表示用パスは新しいツリールートで求めてあり、触らない。

## 13.4 イベント（IMP-320 系）

Go からフロントエンドへの一方向通知。`runtime.EventsEmit` で送出し、フロントエンドは `runtime.EventsOn` で購読する。

### IMP-320: 一覧 **MUST**

| イベント名 | ペイロード | 契機 | 対応要求 |
| --- | --- | --- | --- |
| `document:opened` | `DocumentDTO` | ドロップなど、フロントエンドの呼び出し以外で表示対象が変わったとき（**起動時の文書はイベントでなく `GetInitialState` の戻り値で渡す**。IMP-211, IMP-303。4.81.0 で「引数」を外した） | FR-011 |
| `document:changed` | `DocumentDTO` | 表示中ファイルの更新を検知して再変換したとき。**編集モードの書き込みの直後に Go 側が読み直したとき**（IMP-195 の 8）、**編集モードを始めたときの目印付きの描き直し**（IMP-195。4.75.0）と、書き込み前の不一致で読み直したとき（IMP-195 の 4）、**コメントの書き込みで本文の行番号が動いたときと、書き込み前の不一致で読み直したとき（IMP-199 の 8 と 4。4.170.0）** | FR-014, FR-143, FR-161, FR-162 |
| `document:removed` | `ErrorDTO` | 表示中ファイルが削除されたとき（**画面が表示している文書のものに限る**。IMP-192 の「イベントの照合」）。**編集モードも同時に終える**（IMP-195） | FR-014, FR-110, FR-140 |
| `tree:root-changed` | `TreeRootDTO`（IMP-319。4.130.0。4.129.0 までは絶対パスの `string`） | ツリールートが変わったとき（ダイアログ・ドロップで開いた結果。**起動時のツリールートは `InitialStateDTO.TreeRoot` で渡す**（4.81.0 で「引数」を外した）。**ツリーの右クリックメニューと「上へ」（ボタンと `Alt+↑`。4.131.0）で変えたときは送らない**——戻り値の `TreeActionDTO` で伝える。IMP-196） | FR-030 |
| `history:changed` | `HistoryDTO` | 表示履歴が変わったとき（積む・戻る・進む・取り除く。IMP-323。4.75.0） | FR-051 |
| `error` | `ErrorDTO` | 非同期処理で発生したエラー。**監視のイベントによる読み直しと、編集モードとコメントの書き込みの前後の読み直し（IMP-195 の 4 と 8、IMP-199 の 4 と 8）・編集モードを始めたときの描き直し（IMP-195。4.76.0）に失敗したとき**を含む。**編集欄が開いている間のドロップを拒んだとき（`edit-busy`。IMP-313。4.75.0）** | FR-014, FR-016, FR-110, FR-143, FR-140 |
| `png:dialog`（4.116.0） | `number`（`SaveDiagramPNG` が受け取った `docSeq`。4.117.0） | 図の PNG 保存で、Go 側が受け取った画像を確かめ終え、**保存ダイアログを出す直前**（IMP-197） | FR-123, UI-060 |

- **`error` の `Kind` が状態画面の種別（`needs-confirm` / `too-large` / `render-error`）なら、フロントエンドは状態画面を出す**（IMP-250。`document:opened` と同じ扱い）。**ただし編集欄が開いている間は控え、閉じた時点で出す**（IMP-264。4.75.0）。Go 側は既に状態画面へ移っている（IMP-192 の `target` / `showing` / 監視の解除、IMP-109 の `Left`）。**ステータスに出すだけにすると、画面は前の文書と編集モードの表示のまま残る。**
- **`png:dialog` は、`Preparing the PNG...`（UI-060）を「保存ダイアログを出すまで」出し続けるためにある**（4.116.0。Claude の案）。フロントエンドは `SaveDiagramPNG` を呼んでも、画像が Go 側へ渡り終えた時点を知らない（大きな画像では数秒かかる。FR-123）。受けたら途中の知らせを消す（IMP-254）。**ペイロードは、`SaveDiagramPNG` が受け取った `docSeq`（JSON の数）とする**（4.117.0。利用者の判断）。フロントエンドは、保存の途中で、運ばれた値が保存を始めたときに控えた `docSeq` と同じときだけ知らせを消す（IMP-254 の `onDialogShown`）——文書の切り替えで取りやめた保存は、結果を待たずに次の保存が始まる（IMP-310）ため、取りやめた保存の `png:dialog` が遅れて届いても、次の保存の知らせを消さない。**同じ文書の保存は重ならない**（保存の途中はボタンを押せない。FR-123）ため、`docSeq` で見分けられる。4.116.0 は「保存は 1 つずつだから区別は要らない」としてペイロードを持たせず、取りやめた後の重なりと食い違っていた（4.117.0 の横断レビュー）。
- **フロントエンドは、`state.editable` が偽の間に届いた `EditModeDTO` の `On` が真でも写さない**（IMP-260）。状態画面へ移るときと `document:removed` は版（`EditSeq`）を運ばないため、それより前に送った `SetEditMode(true)` の結果が後から届くと、版の比較だけでは止められない。**DTO に版を足さずに済むのは、状態画面と削除の後は編集モードを始められない（`Editable` が偽）ためである。** 次に文書が届けば、その `EditSeq` が以後の比較の基準になる。

### IMP-321: document:changed の扱い **MUST**

FR-014 を実装する。

- ペイロードの `Scroll.Mode` は **`keep`** とする（IMP-302）。位置はフロントエンドが保持している現在値を用い、Go 側は `Top` を設定しない。
- 再描画時、フロントエンドは検索状態をリセットし（FR-080）、ツリーの展開状態は維持する（FR-014。**表示中の文書までの経路も開き直さず、ツリーをスクロールしない**。IMP-211 の `showDocument`。4.171.0。[BUG-101](../bugs/2026-12-20-bug-101-tree-reopens-on-update.md)）。
- 再描画後、Mermaid・KaTeX・PlantUML・WaveDrom の描画も再実行する（**`GitHub view` の間、Markdown の中の PlantUML と WaveDrom は描かない**。IMP-269。4.131.0）。資産の再読み込みは行わない（AR-021）。
- **監視のイベントで読み直した内容が表示中のものと同じなら、送らない**（FR-014, IMP-192）。書き込みの直後に Go 側が送った `document:changed` の後から、同じ内容のイベントが届くためである。**ただし削除の後（`document:removed` を送った後）は、同じ内容でも送る**（削除の後に同じ内容で戻る場合。送らないと、淡色にしたボタンとステータスの表示が戻らない。IMP-192。4.76.0）。
- **`SameDocument` は常に真である。** `document:changed` を送るのは、画面が表示している文書（`showing` が真）を同じファイルとして読み直したときだけであり（IMP-192 の「イベントの照合」、IMP-195 の 4 と 8、IMP-199 の 4 と 8）、状態画面の間のイベントは読み直さずに捨てるためである（IMP-302）。フロントエンドは DSP-352 の「同じ文書の再描画」の列に従って状態を引き継ぐ（IMP-220）。
- **ペイロードの `EditMode` が偽になっていれば、フロントエンドは編集モードの表示を解く**（読み直した結果、不正なバイト列を含んでいた場合。IMP-109 の `Loaded` の表。4.105.0 で参照を直した。それまでは「IMP-192 の表」と書いていた）。**ただし編集欄が開いていれば、閉じるまで解かない**（FR-140。IMP-264）。
- **編集欄（セル・コードブロック・コメントの入力欄（4.169.0））が開いている間に届いた `document:changed` は、画面へ当てずに控える**（FR-140 の表の「保留する」。4.75.0。IMP-264）。控えるのは最新の 1 つだけとし、編集欄を閉じた時点で当てる。どの警告を出すか（`edit-held` / `encoding-editing`。自分の書き込みの直後（`edit`）なら出さない）は IMP-264 の順に従う（4.76.0）。
- **編集モードを始めたときの描き直し**（`trigger` が `reload`、`TextRefs` が真。IMP-195）も、同じ文書の再描画として扱う（DSP-352）。

### IMP-322: イベントの購読解除 **SHOULD**

フロントエンドは単一ページであり、購読は起動時の 1 回のみ行う。動的な購読・解除を繰り返さない。

### IMP-323: history:changed **MUST**

FR-051 を実装する（4.75.0）。**戻れるか・進めるかを、Go 側の履歴（IMP-191）から専用のイベントで送る**（利用者の判断）。ツールバーの戻る・進むのボタンは、これに従って淡色にする（UI-021。IMP-202）。

```go
// HistoryDTO は戻れるか・進めるか（FR-051）。
type HistoryDTO struct {
    CanBack    bool   `json:"canBack"`    // session.History.CanBack()
    CanForward bool   `json:"canForward"` // session.History.CanForward()
    Seq        uint64 `json:"seq"`        // App.historySeq。送るたびに 1 増やす
}
```

- **送る場所**: 履歴を変える処理（`Push`・`Step`・`Drop`。IMP-191。4.77.0 で `Remove` から直した）を呼んだ後。文書を開く共通処理（IMP-192。積む経路での成功と状態画面）と、戻る・進む（IMP-191 の手順）である。**加えて、文書を開くメソッドでパニックを回復した後にも送る**（履歴を変えていなくても、写しを Go 側にそろえる。IMP-310。4.105.0 で書き足した）。**値は送る直前に `mu` の内側で読み、送出は錠を解いた後で行う**（IMP-192 の Wails の呼び出しと同じ）。
- **ドロップのように、イベントで文書が届く経路も同じ受け口になる**（`document:opened` と別に `history:changed` が届く）。経路ごとに DTO へ載せる形（実現性検討の H2）にしない——確認画面・ドロップ・失敗のように `DocumentDTO` を伴わない場面で載せ漏れが起きうる。
- **到着順は決まっていない。** フロントエンドは、それまでに受け取った `Seq` より小さいものを捨てる（`EditModeDTO` と同じ考え方。IMP-316）。
- **起動時の値は `InitialStateDTO.History`（IMP-303）で渡す**（イベントの購読より前に起きた積む処理を取りこぼさない）。
- **フロントエンドの受け口は `toolbar.js` の `applyHistory(dto)` の 1 つとする**（4.75.0）。`main.js` が `history:changed` を購読してこれを呼び、起動時（IMP-211）も同じ関数を通す。`dto.seq` が `state.history.seq` より小さければ写さず、写したら `#btn-back` / `#btn-forward` の `disabled` を決める（IMP-202, IMP-210）。
- **フロントエンドで履歴を数え直さない**（FR-051）。履歴の正は Go 側にあり、2 か所で数えるとずれる（IMP-300 の 4）。
- 履歴を変えないもの（再読み込み・監視・確認画面の `Open anyway`・ツリールートの変更）では送らない（パニックを回復したときを除く。上の「送る場所」）。

### IMP-324: コメントの DTO **MUST**

FR-160 / FR-161 / FR-162 のコメントの受け渡しに使う型（4.169.0。FR-162 の分は 4.170.0）。処理の中身は IMP-199 と IMP-139 が定める。

```go
// CommentDTO はコメント 1 つ（document.Comment と同じ。IMP-139）。文字はエスケープを解いたもの。
type CommentDTO struct {
    Line   int    `json:"line"`   // 書いてある行番号（1 起点）。いまの位置ではない
    Kind   string `json:"kind"`   // "" | "text" | "line"（MD-093 の表）
    Before string `json:"before"`
    Quote  string `json:"quote"`
    After  string `json:"after"`
    Text   string `json:"text"`   // コメントの文。改行は LF
    Color  string `json:"color"`  // ""（黄。ファイルに書かれているかは区別しない）| "red" | "blue" | "green" | "gray"（FR-163。4.186.0。灰は 4.317.0）
    Done   bool   `json:"done"`   // 完了したか（同上）。AddComment / UpdateComment では見ない
}

// CommentRequestDTO は AddComment / UpdateComment の引数。
type CommentRequestDTO struct {
    Comment CommentDTO `json:"comment"` // 書く内容。Line はいまの位置の行番号
    Rev     uint64     `json:"rev"`     // 見ていた一覧の版（DocumentDTO.CommentRev ほか）
}

// CommentListDTO はコメントの一覧と、その版。
type CommentListDTO struct {
    Comments  []CommentDTO `json:"comments"`  // 空なら空配列
    Rev       uint64       `json:"rev"`
    LineCount int          `json:"lineCount"` // 書き込んだ後の総行数（UI-060）
}

// CommentResultDTO はコメントの書き込みの結果。
type CommentResultDTO struct {
    Changed bool            `json:"changed"` // ファイルを書き換えたか
    Stale   bool            `json:"stale"`   // 見ていた一覧が古かった・ペインを出していない。通知しない
    Error   *ErrorDTO       `json:"error"`   // edit-conflict / edit-failed / comment-rejected
    Redraw  bool            `json:"redraw"`  // 本文の行番号が動き、document:changed で描き直す（4.170.0。IMP-199 の 8）
    Count   int             `json:"count"`   // まとめ直しで移した数・すべて削除で消した数（FR-162。4.170.0）
    List    *CommentListDTO `json:"list"`    // 新しい一覧。Changed が真で Redraw が偽のときだけ
}
```

- **位置を渡すのは Go からフロントエンドへは「書いてある行番号」、フロントエンドから Go へは「いまの行番号」である。** いまの位置を求めるのはフロントエンド（IMP-281）で、Go 側はファイルに書かれているものをそのまま返す。
- **コメントを番号と版で指す。** 中身で指すと、同じ文のコメントが 2 つあるときに決まらない。版が違えば `Stale` とし、フロントエンドは入力を残す（IMP-280）。**フロントエンドは、前の応答が届くまで次のコメントの操作を受け付けない**（IMP-280 の「1 つずつ」。4.171.0）——続けて送ると、2 つ目は必ず `Stale` になる。
- **`List` は書き込みの後の一覧の全体**である（差分にしない。コメントは多くても数百個で、1 つあたり数百バイトのため）。
- **色と完了だけを変えるときは `MarkComment` を使い、文や控えた文字を送り直さない**（4.186.0）。Go は注釈の印の所だけを書き換える（IMP-139）ので、手で書いたコメントのほかの所も、元の文字が見つからないコメントも、そのまま残る。
- `Count` は、完了したものの削除でも、消した数を返す（4.186.0）。
- パスを含めない。

## 13.5 呼び出しの流れ（例）

### IMP-330: 文書内リンクをクリックしたとき

```mermaid
sequenceDiagram
    participant U as 利用者
    participant FE as フロントエンド
    participant APP as App (Go)
    participant DOC as document/renderer
    participant OS as OS

    U->>FE: リンクをクリック
    FE->>FE: preventDefault (AR-060)
    FE->>APP: SetScrollTop(現在位置)
    FE->>APP: FollowLink(href)
    APP->>APP: 種類を判定 (IMP-312)
    alt 開けるファイル（Markdown・図・画像）
        APP->>DOC: Load + 種類ごとの変換 (IMP-102)
        DOC-->>APP: Document
        APP->>APP: 履歴に積む / ツリールートは変えない
        APP-->>FE: event history:changed (IMP-323)
        APP-->>FE: LinkResultDTO(kind=document)
        FE->>FE: renderDocument (IMP-220)
    else 外部 URL / 開けないファイル
        APP->>OS: 既定ブラウザ・既定アプリで開く
        APP-->>FE: LinkResultDTO(kind=external)
        FE->>FE: 何もしない
    else 見つからない・OS へ委譲できない
        APP-->>FE: LinkResultDTO(kind=error)
        FE->>FE: ステータスに表示 (link-not-found / open-failed。IMP-315)
    end
```

### IMP-331: エディタで開くとき

**押すたびに選択ウィンドウを出す**（FR-091）。往復は最大 3 回で、`Browse` を使わなければ 2 回で済む。

```mermaid
sequenceDiagram
    participant U as 利用者
    participant FE as フロントエンド
    participant APP as App (Go)
    participant OS as OS

    U->>FE: エディタで開くボタン / Ctrl+E / ツリーの Open in editor...
    FE->>APP: ListEditors() / ListEditorsForTree(path)
    APP->>APP: 対象を editorTarget に控える (target、またはツリーの検査 IMP-135 を通ったファイル)
    APP->>APP: プリセットを検出 (IMP-172) + 設定と突き合わせ (UI-116)
    APP-->>FE: EditorListDTO (FileName を含む)
    FE->>FE: 選択ウィンドウを表示 (IMP-252)
    opt Other... を選んで Browse
        FE->>APP: BrowseEditor()
        APP->>OS: ファイル選択ダイアログ
        OS-->>APP: 実行ファイルのパス
        APP->>APP: 確定前の候補として保持
        APP-->>FE: EditorListDTO (custom に実行ファイル名)
    end
    U->>FE: Open / Enter
    FE->>APP: OpenInEditor(id)
    APP->>APP: id を絶対パスへ解決 + 対象は editorTarget (IMP-190)
    APP->>APP: 起動前の検査 (IMP-171)
    alt 成功
        APP->>OS: exec.Command(editor, path).Start()
        APP->>APP: 設定へ保存 (UI-116)
        APP-->>FE: EditorResultDTO(name)
        FE->>FE: ウィンドウを閉じ、ステータスに表示 (DSP-151)
    else 失敗
        APP-->>FE: EditorResultDTO(error)
        FE->>FE: ウィンドウを閉じ、ステータスに表示 (IMP-315)
    end
    opt Cancel / 右上の閉じるボタン / Esc / 外のクリック
        FE->>APP: CloseEditor()
        APP->>APP: editorTarget と確定前の候補を捨てる
    end
```

`ListEditors` は**画面の対象を控えるだけで、対象が無いことを失敗にしない。** 対象の有無はボタンの活性（UI-021）で表す。対象が文字のファイルでなければ、一覧を空で返し、フロントエンドはウィンドウを出さない（IMP-310, IMP-252。ボタンも淡色である。UI-021）。控えが空のときの `OpenInEditor` の `editor-failed` は防御のためだけにある（4.76.0）。**4.75.0 で、ウィンドウを開いた時点の対象を控えるようにした**（FR-091。開いている間のドロップで文書が切り替わっても、ウィンドウに出ている名前のファイルを開く）。

**対象が無いときに呼ばない判定は、フロントエンド側の 1 か所に置く。** ツールバーのボタンとショートカット（`Ctrl+E`）の両方が同じ入口を通るようにする。ボタンは淡色で防げるが（UI-021）、ショートカットはそれだけでは止まらない。判定が抜けると、操作案内の表示中に `Ctrl+E` を押したときだけ `Failed to start the editor.` が出る、原因の分からない失敗になる。

**保存は起動できたあとに行う。** 図の順序どおり、`Start()` が成功してから設定へ書く（IMP-310, UI-116）。先に保存すると、起動に失敗したエディタが次回の初期選択として残る。

**`ListEditors` を起動時に先読みしない。** プリセットの検出はファイルシステムを触るため、押されるまで行わない（NFR-013）。また、MarkView の実行中にエディタがインストール・アンインストールされうる。

### IMP-332: 編集モードでチェックボックスを切り替えるとき

**見た目は先に変え、ファイルからの再描画は後から届く**（FR-141, NFR-012）。セルの確定（FR-142）と取り消し（FR-144）も同じ形である（取り消しは見た目を先に変えない）。

```mermaid
sequenceDiagram
    participant U as 利用者
    participant FE as フロントエンド
    participant APP as App (Go)
    participant DOC as document / renderer
    participant FS as ファイル

    U->>FE: チェックボックスをクリック / Space
    FE->>FE: 見た目を反転（100 ms 以内。IMP-261）
    FE->>APP: SetTask(ref, checked)
    APP->>APP: ioMu を取る（IMP-190）
    APP->>DOC: 編集モードか・鍵が current.RefKey と合うか（EditSession.Check。IMP-109）
    alt 鍵が合わない
        APP-->>FE: EditResultDTO(stale)
        FE->>FE: 見た目を戻す（通知しない）
    else 合う
        APP->>FS: 実体を読む
        APP->>DOC: SHA-256 が Known() と一致するか（EditSession.Plan。IMP-109）
        alt 一致しない
            APP->>DOC: 取り消し履歴を捨てる（EditSession.Discard。IMP-109）
            APP->>DOC: openLocked で読み直し（trigger: reload。IMP-192）
            APP-->>FE: event document:changed
            APP-->>FE: EditResultDTO(edit-conflict)
            FE->>FE: 見た目を戻し、ステータスに表示
        else 一致する
            DOC->>DOC: PlanTask（IMP-106 → IMP-121）
            APP->>FS: 一時ファイル + リネーム（IMP-107）
            APP->>DOC: 履歴に記録（EditSession.Commit。IMP-109 → IMP-108）
            APP->>DOC: openLocked で読み直し（trigger: edit。内容が書き込んだものと同じなら鍵を引き継ぐ。監視を待たない）
            APP-->>FE: event document:changed
            APP-->>FE: EditResultDTO(changed)
            FE->>FE: 再描画（同じ文書として状態を引き継ぐ。DSP-352）
        end
    end
    Note over APP,FS: 150 ms 後に監視のイベントが届くが、内容が同じなので送らない（IMP-192）
```

- **イベントと戻り値の到着順は図のとおりとは限らない。** フロントエンドは、先に再描画が来てから戻り値が来ても、先に戻り値が来てから再描画が来ても、同じ結果になるように書く（IMP-261）。
- **利用者が続けて別のチェックボックスをクリックした場合**、2 つ目の `SetTask` は 1 つ目の `ioMu` が解けるまで待つ。**2 つ目は 1 つ目の書き込みの後の内容に対して位置を求め直す**（IMP-106）。**1 つ目の読み直しは鍵を引き継ぐ**（IMP-195 の 8）ため、2 つ目が 1 つ目の再描画より前の描画で作られていても `stale` にならない（FR-143 の「続けてクリックしただけで拒まない」）。

### IMP-333: 図を PNG で保存するとき

**画像はフロントエンドが作り、保存先は Go 側が決める**（FR-123。4.116.0）。往復は 1 回で、その間に Go 側からイベントが 1 つ届く。

```mermaid
sequenceDiagram
    participant U as 利用者
    participant FE as フロントエンド
    participant APP as App (Go)
    participant PS as pngsave
    participant DOC as document
    participant OS as OS

    U->>FE: 図の PNG 保存のボタン（本文・拡大画面・S）
    FE->>FE: 保存の枚を開く（倍率と背景は設定、色は表示中のテーマ。作れない倍率は淡色。IMP-254）
    U->>FE: Save...
    FE->>FE: 保存のボタンをすべて淡色・Preparing the PNG...（消えない情報。UI-060）
    opt 色が表示中のテーマと違う、または WaveDrom の図
        FE->>FE: 保存のためだけに図を描き直す（本文には入れない。IMP-255）
    end
    FE->>FE: SVG を複製して data URL で読み、canvas から PNG の base64 を作る（IMP-255）
    alt 作れなかった
        FE->>FE: エラー png-create・枚を閉じる
    else 作る間に文書が切り替わった（docSeq が違う）
        FE->>FE: 何も出さずにやめる
    else 作れた
        FE->>APP: SaveDiagramPNG(docSeq, kind, number, data)
        APP->>APP: docSeq が App.docSeq と同じで showing が真か（手順 1。違えば canceled）
        APP->>PS: ValidKind と number、MaxBase64Len を確かめてから復号し、Check（署名・IHDR・一辺と面積。手順 2・3。IMP-185）
        APP->>APP: 同じ錠の中で docSeq と showing を比べ直し、target を控える（手順 4）
        alt 復号と確かめの間に文書が切り替わった・状態画面へ移った
            APP-->>FE: SavePNGResultDTO(canceled)（保存ダイアログを出さない）
        else 同じ文書のまま
        APP->>PS: DefaultName（控えた target の名前・種類・番号。手順 4。IMP-186）
        APP-->>FE: event png:dialog(docSeq)（IMP-320）
        FE->>FE: 今の保存の docSeq なら Preparing the PNG... を消す
        APP->>OS: 保存ダイアログ（初めは target のディレクトリ。PNG だけ）
        alt 保存ダイアログを出せなかった
            APP-->>FE: SavePNGResultDTO(error: dialog-failed)
            FE->>FE: エラー・枚を閉じる
        else 取り消した・閉じる間に文書が切り替わった
            APP-->>FE: SavePNGResultDTO(canceled)
            FE->>FE: 何も出さない・枚を閉じる
        else 保存先を選んだ
            APP->>PS: EnsureExt（.png を足したか。手順 7）
            APP->>APP: SameFile で表示中の文書でないか（同じなら png-same-file。手順 8）
            APP->>PS: Plan（.png を足した名前が既にあれば png-exists。手順 9）
            alt 既にあるファイル
                APP->>DOC: Replace（pngMu の中。読み取り専用は置き換えない・リンクは実体。IMP-107）
            else 新しいファイル
                APP->>DOC: Create（pngMu の中。0666 から umask を引いた権限。IMP-107）
            end
            APP-->>FE: SavePNGResultDTO(saved, name) か (error)
            FE->>FE: 情報 Saved かエラー・枚を閉じてフォーカスを戻す（UI-058）
        end
        end
    end
```

- **文書の切り替えで取りやめる場所は 4 つある**（FR-123）。画像を作り終えたとき（フロントエンド）、`SaveDiagramPNG` の入口、画像を確かめた後の保存ダイアログを出す直前（`docSeq` と `showing` を同じ錠の中で比べ直す）、保存ダイアログを閉じた後（後の 3 つは Go 側。IMP-310, IMP-197）。**状態画面へ移ったときも取りやめる**（図が無くなる。FR-123, UI-058 に 4.116.0 で書き足した。利用者の判断。Go 側では `docSeq` が増える。IMP-192）。**大きな画像は Go 側へ渡るまでに数秒かかり、その間も文書を切り替えられる**ため、フロントエンドの確かめだけでは足りない。どの場所で取りやめても、知らせは出さない。
- **同じ文書の再描画（外部の更新・`F5`）では取りやめない**（FR-123。ただし再描画の結果が状態画面なら取りやめる。上）。保存ダイアログを出している間に、`Ctrl+O` などの別のダイアログが重なることも防がない——閉じた後の `docSeq` の確かめで書き込みを止める。作り始めた画像のまま保存を続け、保存の枚は保存ダイアログを閉じるまで開いたまま残す（UI-058）。
- **保存は 1 つずつである**（FR-123）。画像を作り始めてから結果が返るまで、すべての図の保存のボタン（本文・拡大画面・`S`）を淡色にする（IMP-254）。**文書の切り替えで取りやめたときは、結果を待たずに淡色を解く**（新しい文書で次の保存を始めてよい。取りやめた呼び出しの `png:dialog` は `docSeq` で見分ける。IMP-310, IMP-320。4.117.0。利用者の判断）。
- 図は IMP-197 の手順の順に描いた（4.117.0。4.116.0 の図は、名前を決めてから比べ直し、`png-exists` を `SameFile` より先に描いていた）。**書き込み（`Replace` / `Create`）は `pngMu` を取って行う**——終了処理がその書き込みを待つ（IMP-194。4.117.0。利用者の判断）。
- **保存ダイアログ自身が記録する履歴**（Windows のレジストリの、アプリごとに最後に使ったディレクトリなど）は MarkView が書くものではなく、NFR-033 / NFR-042 の例外である（FR-123）。MarkView は保存先を設定にもログにも残さない。

### IMP-334: コメントを付けるとき

**本文を描き直さないことが、編集モードの書き込み（IMP-332）との違いである**（FR-161。4.169.0）。直す・消すも同じ形になる。**途中にあるコメントを消す・まとめ直すなど、本文の行番号が動くものだけは、最後が IMP-332 と同じ形（`document:changed` で描き直す）になる**（FR-161, FR-162。4.170.0）。

```mermaid
sequenceDiagram
    participant U as 利用者
    participant FE as フロントエンド
    participant APP as App (Go)
    participant DOC as document / renderer
    participant FS as ファイル

    U->>FE: 文字を選んで Comment / ペインの行を押す
    FE->>APP: SetEditBoxOpen(true)（ドロップを拒む。IMP-264）
    FE->>FE: 控える文字と行を決め、入力欄を出す（IMP-280, IMP-281）
    U->>FE: 書いて Ctrl+Enter
    FE->>FE: ●とハイライトを先に出す（100 ms 以内）
    FE->>APP: AddComment(行・控える文字・文・一覧の版)
    APP->>APP: ioMu を取る（IMP-190）
    APP->>DOC: ペインを出す設定か・一覧の版が合うか（EditSession.Check。IMP-109）
    alt 合わない
        APP-->>FE: CommentResultDTO(stale)
        FE->>FE: ●を消し、入力欄を入力ごと残す
    else 合う
        APP->>FS: 実体を読む
        APP->>DOC: SHA-256 が Known() と一致するか、末尾に足す Change を作って解き直す（Plan。IMP-139）
        alt 内容が変わっていた
            APP-->>FE: event document:changed（読み直し。入力欄が開いているので控える）
            APP-->>FE: CommentResultDTO(edit-conflict)
            FE->>FE: 理由を出し、入力欄を残す
        else 見え方が変わる（閉じていないコードブロックで終わる）
            APP-->>FE: CommentResultDTO(comment-rejected)
            FE->>FE: 警告を出し、入力欄を残す
        else 書ける
            APP->>FS: 一時ファイル + リネーム（IMP-107）
            APP->>DOC: 履歴に記録（Commit）
            APP->>APP: current の要約・大きさ・行数・一覧だけを替える（本文はそのまま。IMP-199）
            APP-->>FE: CommentResultDTO(changed, 新しい一覧)
            FE->>FE: 入力欄を閉じ、●を合わせる（本文は描き直さない）
            FE->>APP: SetEditBoxOpen(false)
        end
    end
    Note over APP,FS: 150 ms 後に監視のイベントが届くが、要約が同じなので送らない（IMP-192）
```

## 13.6 要求一覧

| ID | 概要 | 必須度 |
| --- | --- | --- |
| IMP-300 | 設計原則 | MUST |
| IMP-301 | 命名と型 | MUST |
| IMP-302 | DocumentDTO | MUST |
| IMP-303 | InitialStateDTO | MUST |
| IMP-304 | TreeNodeDTO | MUST |
| IMP-305 | LinkResultDTO | MUST |
| IMP-306 | AboutDTO | MUST |
| IMP-307 | ErrorDTO | MUST |
| IMP-308 | OpenResultDTO | MUST |
| IMP-309 | EditorListDTO / EditorDTO / EditorResultDTO | MUST |
| IMP-310 | バインドメソッド一覧 | MUST |
| IMP-311 | SetScrollTop の扱い | MUST |
| IMP-312 | FollowLink の判定順序 | MUST |
| IMP-313 | ドロップの受け口 | MUST |
| IMP-314 | 大きなファイルの確認 | MUST |
| IMP-315 | エラーの分類と文言 | MUST |
| IMP-316 | 編集モードの DTO | MUST |
| IMP-317 | TreeActionDTO | MUST |
| IMP-318 | SavePNGResultDTO | MUST |
| IMP-319 | TreeRootDTO | MUST |
| IMP-320 | イベント一覧 | MUST |
| IMP-321 | document:changed の扱い | MUST |
| IMP-322 | イベントの購読解除 | SHOULD |
| IMP-323 | history:changed | MUST |
| IMP-324 | コメントの DTO | MUST |
| IMP-330 | 呼び出しの流れ（リンク遷移） | — |
| IMP-331 | 呼び出しの流れ（エディタで開く） | — |
| IMP-332 | 呼び出しの流れ（編集モードでの書き込み） | — |
| IMP-333 | 呼び出しの流れ（図の PNG 保存） | — |
| IMP-334 | 呼び出しの流れ（コメント） | — |
