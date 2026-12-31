# 11. 実装仕様: Go 側

> 索引: [README](README.md) | 実装仕様: [10](10-impl-overview.md) / **11** / [12](12-impl-frontend.md) / [13](13-impl-interface.md)

本文書は `internal/` 配下の各パッケージと、Wails との境界の `desktop` パッケージ（`App`。IMP-011）の実装仕様を定める。型定義・シグネチャは実装の指針であり、同等の結果が得られる範囲での変更を妨げない（IMP-002）。

> [!NOTE]
> 本文書の節の並びは ID の番号順とは一致しない。`mdfile`（IMP-105）を先頭に置いているのは、**依存を持たない葉パッケージ**であり `document` / `filetree` / `session` / `assetsrv` / `opener` が参照するためである（IMP-012。`opener` は 4.117.0 で書き足した）。**それ以降は依存の順ではない**——`document`（11.2）は `renderer`（11.3）に依存するが先に置いている。葉の `localurl` と `applog` は節を持たず、10 章（IMP-012, IMP-023）と `assetsrv`（IMP-160）・`renderer`（IMP-118）の中で定める（4.105.0 で書き方を直した。それまでは「依存順（葉から先）」と書いていた）。

## 11.1 mdfile パッケージ（IMP-105）

責務: **開けるファイル（[1.7](01-overview.md)）の拡張子と種類の判定**と、**ファイルとして扱えるかの判定**（`NotFile`。4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。**依存を一切持たない（標準ライブラリしか使わない）葉パッケージ**であり、`document` / `filetree` / `session` / `assetsrv` / `opener` / `desktop` のいずれからも直接参照してよい（IMP-012。`opener` はエディタに渡す文書の検査で `NotFile` を使う。IMP-171。4.117.0 で書き足した）。**パッケージ名は v1.2.0 でも変えない**——Markdown 以外も扱うようになった（FR-025〜FR-027）が、変えると import がすべて変わる。

### IMP-105: 拡張子と種類の判定 **MUST**

```go
package mdfile

// Kind は開けるファイルの種類（1.7 の「開けるファイル」）。
type Kind string

const (
    KindNone     Kind = ""         // 開けない
    KindMarkdown Kind = "markdown" // FR-010
    KindPlantUML Kind = "plantuml" // FR-025
    KindMermaid  Kind = "mermaid"  // FR-026
    KindWaveDrom Kind = "wavedrom" // FR-151（4.131.0）
    KindImage    Kind = "image"    // FR-027
)

// 拡張子の定義は、ここだけに置く（1.7 の「開けるファイル」の正）。
var (
    Extensions         = []string{".md", ".markdown", ".mdown", ".mkd"} // Markdown（FR-031）
    PlantUMLExtensions = []string{".puml", ".pu", ".wsd", ".plantuml"} // FR-025
    MermaidExtensions  = []string{".mmd", ".mermaid"}                  // FR-026
    WaveDromExtensions = []string{".wavedrom"}                         // FR-151（4.131.0）
)

// ImageType は画像の拡張子と、配信するときの Content-Type（FR-022, IMP-161, IMP-162）。
type ImageType struct {
    Ext         string
    ContentType string
}

// ImageTypes は 9 つの画像の拡張子（FR-022）。並びは FR-037 の文言の並びとする。
var ImageTypes = []ImageType{
    {".png", "image/png"}, {".jpg", "image/jpeg"}, {".jpeg", "image/jpeg"},
    {".gif", "image/gif"}, {".svg", "image/svg+xml"}, {".webp", "image/webp"},
    {".avif", "image/avif"}, {".bmp", "image/bmp"}, {".ico", "image/x-icon"},
}

// KindOf は拡張子から種類を返す。比較は常に小文字化して行う。開けなければ KindNone。
func KindOf(path string) Kind

func IsMarkdown(path string) bool // KindOf(path) == KindMarkdown
func IsDiagram(path string) bool  // 図のファイル（PlantUML・Mermaid・WaveDrom。1.7）
func IsImage(path string) bool    // 画像ファイル（1.7）
func IsText(path string) bool     // 文字のファイル（Markdown と図。1.7）。外部エディタで開けるもの（FR-090）
func IsOpenable(path string) bool // 開けるファイル（文字のファイルと画像。1.7）

// ImageContentType は、画像の拡張子なら配信する Content-Type を返す（IMP-161）。
func ImageContentType(path string) (string, bool)

// NotFile は、文書として読み書き・配信してはならないもの（ディレクトリ・名前付きパイプ・デバイス・
// ソケット）かを返す（BUG-034。4.105.0）。fi は os.Stat の結果。Mode().IsRegular() では判定しない（下記）。
func NotFile(fi fs.FileInfo) bool
```

この 1 箇所を、次のすべてが参照する。**定義を分散させない。**

| 使う所 | 使う判定 |
| --- | --- |
| 読み込み（IMP-102） | `KindOf`（`KindNone` なら `ErrNotSupported`） |
| ファイル選択ダイアログのフィルタ（FR-010） | 4 つの拡張子の一覧（`WaveDromExtensions` は 4.131.0）と `ImageTypes`（IMP-310 の `OpenFileDialog`） |
| ドロップ（FR-011, IMP-313）・起動引数（FR-012）・リンク（FR-050, IMP-312） | `IsOpenable` |
| ツリーの絞り込み（FR-031, IMP-134）とツリーの操作の検査（FR-036, IMP-135） | `KindOf` |
| README の探索（FR-013, IMP-193） | `IsMarkdown`（**Markdown のまま**） |
| ローカル画像の配信（AR-041, IMP-161） | `ImageContentType` |
| フィルターの文言の拡張子（FR-037, IMP-303） | 4 つの拡張子の一覧と `ImageTypes` |
| 外部エディタの対象（FR-090, IMP-196） | `IsText` |
| ファイルとして扱えるか: 文書の読み込み（IMP-102）・書き込み（IMP-107）・ローカル画像の配信（IMP-161）・エディタに渡す文書の検査（`opener.OpenWith` の手順 4。IMP-171）・ツリーの種類の判定（`filetree.Classify` の `special`。IMP-135） | `NotFile`（4.105.0） |

- **`NotFile` は `Mode().IsRegular()` で判定しない。** ディレクトリ（`IsDir`）と `ModeNamedPipe` / `ModeDevice` / `ModeCharDevice` / `ModeSocket` のどれかを持つものだけを真とする。**Go 1.23 から、Windows の再解析ポイント（シンボリックリンクと重複除去以外）は `ModeIrregular` になる**ため、`IsRegular` で判定すると v1.1.0 で扱えたファイルを拒む。4.87.0 で読み込み（IMP-102）だけをこの形に直し、**書き込み（IMP-107）と配信（IMP-161）は `IsRegular` のまま残っていた**——`ModeIrregular` のファイルでは、開けて編集モードも始められるのに、書き込むと `edit-failed` になり、ローカル画像が 404 になる（[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。**OneDrive のクラウドのファイルで起きると見立てたが、`v1.2.0-rc.2` の W1 で確かめたところ、OneDrive のファイルは MarkView から通常のファイルとして見え、どの症状も起きなかった**（2026-12-03。利用者。「オンライン時のみ利用可能」にした後で、埋め込んだ画像・編集モードの書き込み・エディタで開く・画像ファイルを開く。理由は確かめていない。4.112.0）。それでも判定を 1 つにそろえるのは、`ModeIrregular` になるファイルがあれば、開く・ツリー・書き込み・配信・エディタの扱いが食い違うためである。**判定を使う所ごとに書かず、ここに 1 つだけ置く**（`document`・`assetsrv`・`opener`（エディタに渡す文書。IMP-171 の手順 4）・`filetree`（`Classify` の `special`。IMP-135）から使う。4.105.0 で範囲を広げた。`io/fs` は標準ライブラリであり、葉の条件（IMP-012）は崩れない）。**エディタの実行ファイルの検査（IMP-171 の手順 2, IMP-172）は `IsRegular` のままとし、対象にしない**——起動するプログラムは通常のファイルに限る（NFR-035）。
- **`IsText` と `IsOpenable` の違いは画像だけである。** 画像はエディタで開かない（FR-027, FR-090）。`IsText` はエディタで開けるかの判断にだけ使う。
- **名前全体が拡張子の文字と一致するもの（`.md` / `.puml` / `.png` など）は `KindNone` とする**（v1.1.0 の `IsMarkdown` と同じ規則を 3 種類に当てはめる。4.77.0 で明記した。UT-105 のケース 4）。拡張子しか持たない名前を、その種類のファイルとして扱わない。
- **`.iuml` は含めない**（FR-025）。取り込み用の断片は単体で図にならない。開けないファイルとして扱い、リンク先なら OS の既定のアプリケーションへ渡す（FR-050）。
- **画像の拡張子と Content-Type の表は、v1.1.0 まで `assetsrv` が持っていた**（`allowedImageExt`。IMP-161）。**画像ファイルを開けるようになって（FR-027）、配信する拡張子と開ける拡張子が同じ一覧になった**ため、ここへ移した（4.75.0）。2 か所に置くと、片方だけ足したときに、開けるのに描けない画像や、描けるのに開けない画像が生まれる。`assetsrv` → `mdfile` は葉への依存であり、IMP-012 が許す。

> [!NOTE]
> 独立したパッケージとしているのは、`filetree`（IMP-132）と `session`（IMP-193）と `assetsrv`（IMP-161）がこの判定を必要とする一方、IMP-012 が `internal/` 同士の依存を禁じているためである。判定を `document` に置くとそれらが `document` を経由して `renderer` に依存し（`document` 自身も、読み込みの種類を決めるためにこの判定を使う。IMP-102）、拡張子を調べるだけのために goldmark と chroma をテストバイナリへ持ち込むことになる。依存を持たない葉パッケージに置くことで、「定義は 1 箇所」（本項）と「内部パッケージ同士を絡ませない」（IMP-012）の双方を満たす。

## 11.2 document パッケージ（IMP-100 系）

責務: 開けるファイル（Markdown・図のファイル・画像ファイル）の読み込み、文字コードの正規化、サイズ判定、`renderer` の呼び出し、結果の組み立て。**編集モードの書き換え（チェックボックス・セル・コードブロックと図・修飾）の判断と、ファイルへの書き込み**（IMP-106〜IMP-109, IMP-122, IMP-124）。**コメントの読み取りと書き込みの判断**（IMP-139。4.169.0）。

### IMP-100: 型定義 **MUST**

```go
package document

// Document は表示対象の 1 文書を表す。
type Document struct {
    Path          string             // 絶対パス（IMP-025）
    Kind          mdfile.Kind        // 種類（IMP-105）。変換の分け方と編集の可否を決める（4.75.0）
    Size          int64              // ファイルの実バイト数
    HTML          string             // サニタイズ済みの本文 HTML
    Headings      []renderer.Heading // アウトライン（FR-040）
    LineCount     int                // 総行数（UI-060 の表示に使う）
    NeedsMermaid  bool               // Mermaid の遅延ロード判定（AR-021）
    NeedsWaveDrom bool               // WaveDrom の遅延ロード判定（AR-021, MD-090。4.131.0）
    NeedsKaTeX    bool               // KaTeX の遅延ロード判定（AR-021）
    NeedsPlantUML bool               // PlantUML の遅延ロード判定（AR-021, MD-085）
    Warnings      []Warning          // 描画は継続するが利用者に伝える事象
    Digest        [sha256.Size]byte  // 読み込んだ生バイト列の要約（FR-143 の「把握している内容」）
    RefKey        string             // この描画の目印の鍵（IMP-120）。描画のたびに作り直す
    TextRefs      bool               // 修飾の目印（text:<n>）を付けて描画したか（IMP-120。編集モードの間だけ真）
    NoDiagrams    bool               // 図のファイルで、図が 1 つも無い（FR-025, FR-026。IMP-126, IMP-127）
    Comments      []Comment          // コメント（FR-160。IMP-139。4.169.0）。ファイルに書かれた順。Markdown 以外と、無いときは空スライス
}

// Editable は編集モードを開始できる文書かを返す（FR-140 の表）。
// 不正なバイト列を置き換えた文書は、表示とファイルの内容が一致しないため偽とする。
// 画像ファイル（Kind が KindImage）も偽とする（書き換える対象を持たない。FR-027）。
func (d *Document) Editable() bool

// AfterComments は、本文が変わらない書き換え（コメントだけの操作で Entry.Reflow が偽のもの）の後の内容 raw に合わせた、
// d の写しを返す（IMP-199 の 8。4.178.0）。替えるのは Digest・Size・LineCount・Comments だけ。
func (d *Document) AfterComments(r *renderer.Renderer, raw []byte) (*Document, error)

// Warning は FR-110 のうち「描画を継続する」事象を表す。
type Warning struct {
    Kind   WarningKind
    Detail string
}

type WarningKind int

const (
    WarnInvalidEncoding WarningKind = iota // 不正な UTF-8 を置換した（FR-021）
)
```

### IMP-101: サイズ閾値 **MUST**

```go
const (
    // FR-016 の閾値。「10 MB」「50 MB」は 2 進接頭辞（specs/README.md の「単位の表記」）。
    ConfirmThreshold int64 = 10 << 20 // 10 MiB = 10,485,760 バイト
    MaxSize          int64 = 50 << 20 // 50 MiB = 52,428,800 バイト
)
```

利用者への表示は小数第 1 位までの MB 表記（`12.4 MB`）とし、`1 MB = 1024 × 1024` で換算する（DSP-181）。**仕様書全体の約束と同じである**（[README](README.md) の「単位の表記」）。

### IMP-102: 読み込み **MUST**

```go
type LoadOptions struct {
    // Confirmed が true の場合、ConfirmThreshold を超えていても描画する。
    // FR-016 の「Open anyway」と、確認して描画した文書を同じファイルとして
    // 読み直すとき（IMP-192 の currentConfirmed）に渡す。
    Confirmed bool

    // RefKey が空でなく、読んだ生バイト列の要約が ExpectDigest と一致すれば、
    // 新しい鍵を作らずにこの値を使う（IMP-120）。
    // 自分の書き込みの直後の読み直しだけが渡す（編集モードは IMP-195 の 8、コメントは IMP-199 の 8。FR-143）。
    RefKey       string
    ExpectDigest [sha256.Size]byte // RefKey を使ってよい内容の要約（書き込んだ内容の SHA-256）

    // TextRefs が true なら、修飾の目印（text:<n>）も付けて描画する（IMP-120, renderer.Options）。
    // 編集モードの間の、同じ文書の読み直しだけが渡す（IMP-192）。
    TextRefs bool
}

// Load はファイルを読み込み、変換して Document を返す。
// 返しうるエラー: ErrNotFound / ErrPermission / ErrNotSupported /
//                 ErrTooLarge / ErrNeedsConfirm / 変換エラー
func Load(r *renderer.Renderer, path string, opts LoadOptions) (*Document, error)
```

処理順序を以下に固定する。

```mermaid
flowchart TD
    A["Load(path)"] --> B{"拡張子が開けるものか<br/>(mdfile.KindOf)"}
    B -->|No| E1["ErrNotSupported"]
    B -->|Yes| C["os.Stat"]
    C -->|存在しない| E2["ErrNotFound"]
    C -->|権限なし| E3["ErrPermission"]
    C -->|"ディレクトリ・パイプ・デバイス・ソケット (mdfile.NotFile)"| E1
    C --> D{"サイズ判定 (IMP-101)"}
    D -->|"> MaxSize"| E4["ErrTooLarge"]
    D -->|"> ConfirmThreshold かつ !Confirmed"| E5["ErrNeedsConfirm"]
    D -->|それ以外| J{"画像か"}
    J -->|Yes| L["版を作る (localurl.Version)<br/>renderer.RenderImageFile (IMP-128)"]
    L --> I
    J -->|No| F["os.ReadFile"]
    F --> K["Digest を求め、鍵（RefKey）を決める"]
    K --> G["Normalize (IMP-103)"]
    G --> H["種類ごとの変換<br/>Render / RenderPlantUMLFile / RenderMermaidFile / RenderWaveDromFile"]
    H --> I["Document を組み立てて返す"]
```

**種類ごとの変換**（4.75.0。FR-025〜FR-027）

| `Kind` | 変換 | 読み込み | `Digest` と鍵 |
| --- | --- | --- | --- |
| `markdown` | `renderer.Render`（IMP-110）。**続けて `ParseComments` でコメントを読む**（IMP-139。4.169.0） | 上の図のとおり | 作る |
| `plantuml` | `renderer.RenderPlantUMLFile`（IMP-126） | 同上（FR-021 の正規化も同じ） | 作る（図の書き換え。FR-145） |
| `mermaid` | `renderer.RenderMermaidFile`（IMP-127） | 同上 | 作る（同上） |
| `wavedrom`（4.131.0） | `renderer.RenderWaveDromFile`（IMP-127） | 同上 | 作る（同上） |
| `image` | `renderer.RenderImageFile`（IMP-128） | **中身を読まない。** `os.Stat` の値だけを使う | **`Digest` は版（`localurl.Version` の文字列）の SHA-256 とする**（版が同じなら同じ内容とみなす。FR-014）。**鍵は作らない**（空文字。編集しない。FR-027） |

- **画像ファイルは中身を読まない。** 大きさの規則（FR-016）は `os.Stat` の大きさで当てはめる（FR-027）。**`Digest` を版から作るのは、監視の読み直しで「同じ内容なら送らない」（IMP-192）を画像にも当てはめるためである**——零値のままにすると常に「同じ」になり、外部で画像を書き換えても再描画が送られない（FR-014, FR-027）。`LineCount` は 0、`Editable()` は偽とする。**版（`localurl.Version`。IMP-118）は `os.Stat` の更新時刻と大きさから作る**——外部で書き換えられたら URL が変わり、WebView が取り直す（FR-027, BUG-026）。
- 画像の寸法（`1920 × 1080 px`）は Go 側で求めない。フロントエンドが読み込んだ後の `naturalWidth` / `naturalHeight` を使う（IMP-128, DSP-150）。ファイルの大きさは `Size` を `DocumentDTO.FileSize` に載せる（IMP-302）。
- **ディレクトリ・名前付きパイプ・デバイス・ソケットは、種類を問わず `ErrNotSupported` とする**（`x.md` / `x.png` という名前のディレクトリ。`os.Stat` の後で判定し、存在しなければ `ErrNotFound` のまま。4.77.0 までは画像だけ `ErrNotFound` とし、図のファイルは決めていなかった。v1.1.0 の Markdown と同じ扱いにそろえた。4.78.0。利用者の判断。UT-106 のケース 5・6）。**名前付きパイプ（FIFO）を読むと書き手が現れるまで戻らず、デバイスは中身を読んでしまう**（Linux。UT-106 のケース 7）。**`Mode().IsRegular()` では判定しない**——Go 1.23 から、Windows の再解析ポイント（シンボリックリンクと重複除去以外。OneDrive のファイルは rc.2 の W1 では通常のファイルとして見えた。IMP-105）は `ModeIrregular` になり、v1.1.0 で開けた文書が開けなくなる（P24 の独立したレビューの指摘。利用者の判断。4.87.0。それまでは「通常のファイルでなければ（ディレクトリなど）」と書いていたが、実装はディレクトリだけを拒んでいた）。**判定は `mdfile.NotFile`（IMP-105）で行い、書き込み（IMP-107）と配信（IMP-161）も同じ関数を使う**（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。
- **`TextRefs` は `renderer.Options` へそのまま渡し、`Document.TextRefs` に写す**（IMP-120）。Markdown 以外では目印を付けないため常に偽とする（FR-146 の対象外）。

- **`Digest` は `os.ReadFile` で得た生バイト列（正規化の前）の SHA-256 とする**（FR-143, FR-144）。内容の写しは保持しない。
- **`RefKey` は `crypto/rand` の 8 バイトを 16 進 16 文字にしたものとし、`Load` のたびに作り直して `renderer.Render` へ渡す**（IMP-120）。同じファイルを読み直しても値は変わる。**鍵が変わること自体が「その描画の後に再描画が起きた」ことの印になる**（FR-143 の「指示を作った描画に対してだけ有効」）。
- **例外は `LoadOptions.RefKey` が空でなく、`Digest` が `LoadOptions.ExpectDigest` と一致するときで、その値をそのまま使う。** 編集モードの書き込みの直後の読み直し（IMP-195 の 8）だけが、表示中の文書の鍵と、書き込んだ内容の要約を渡す。**編集モードを始めたときの描き直し（IMP-195。4.75.0）は鍵を渡さない**（新しい鍵になる。FR-143 の「自分の書き込み以外を契機とする再描画の後の指示は拒む」に従う）。編集モードでない間に作られた指示は、もともと Go 側が拒む（IMP-109 の 1）。**自分の書き込みでは、それより前の描画で作った指示を有効なまま保つ**（FR-143）——作り直すと、続けてクリックした 2 つ目が拒まれる。
  - **要約が一致しなければ、新しい鍵を作る。** 書き込み（IMP-195 の 6）と読み直し（8）の間に外部の書き込みが入ると、読み直した内容は自分の書き込みではない。鍵を引き継ぐと、古い描画で作った指示が `Check`（IMP-109）を通り、`Loaded` が把握している内容を外部の内容で作り直すため要約の照合も通る。**外部で項目が挿入されていれば、別のチェックボックスを書き換える**（FR-143 の「自分の書き込み以外による再描画の後の指示は拒む」）。
  - 要約と鍵は `os.ReadFile` の直後、変換の前に決める（上の図）。
- **`Confirmed` が真でも、`MaxSize` を超えれば `ErrTooLarge` とする。** 同意が効くのは `ConfirmThreshold` だけである（FR-016）。
- `ErrTooLarge` と `ErrNeedsConfirm` は、サイズ情報を添えて返す。呼び出し側が状態画面（UI-052）に表示できるよう、`*SizeError` 型でラップする。**画像ファイルも同じである**（FR-027, UI-052）。
- **`ErrNotSupported` は v1.1.0 の `ErrNotMarkdown` を改名したもの**である（4.75.0。IMP-021, IMP-315 の `not-supported`）。開けるファイルが 3 種類になり、「Markdown でない」では理由を表せなくなった。

```go
type SizeError struct {
    Path  string
    Size  int64
    Limit int64
    Err   error // ErrTooLarge または ErrNeedsConfirm
}

func (e *SizeError) Error() string { ... }
func (e *SizeError) Unwrap() error { return e.Err }
```

### IMP-103: 文字コードの正規化 **MUST**

FR-021 を実装する。

```go
// Normalize は生バイト列を UTF-8 テキストへ正規化する。
// 戻り値の bool は、不正なバイト列を置換したかどうかを示す。
func Normalize(raw []byte) (text []byte, replaced bool)
```

処理内容は以下の順とする。

1. UTF-8 BOM（`EF BB BF`）を先頭にのみ検出し、除去する。
2. 改行コードを LF に統一する。`CRLF` → `LF`、単独の `CR` → `LF` の順で置換する。
3. `utf8.Valid` が false の場合、`strings.ToValidUTF8` 相当の処理で不正バイトを U+FFFD に置換し、`replaced = true` を返す。
4. UTF-16 の BOM（`FF FE` / `FE FF`）を検出した場合も、変換は行わずそのまま 3 の処理へ進む。結果は文字化けするが、読み込み自体は成功させる（FR-021 の「失敗させない」）。

### IMP-104: 行数の算出 **MUST**

`LineCount` は正規化後のテキストの LF の個数に 1 を加えた値とする。末尾が LF で終わる場合は加算しない。

- **行番号（FR-028）も同じ数え方で数える**（4.116.0。IMP-129）。BOM は正規化で除かれ（IMP-103 の 1）、CRLF と CR は LF に直る（IMP-103 の 2）ため、**正規化後のテキストの LF を数えればファイルの物理行になる**（外部エディタの行番号と同じ）。ステータス領域の総行数（UI-060）と、行番号の列の幅を決める最大の行番号（IMP-267）は、この値を使う。

### IMP-106: 書き換え位置の対応 **MUST**

FR-141 / FR-142 / FR-145 / FR-146 / FR-147 / AR-031 を実装する。**書き換える位置を、ファイルの生バイト列の上で求める。** 配置は `internal/document/edit.go`（セルの書き換えの `PlanCell` は `editcell.go`。IMP-011。4.117.0 で実物に合わせた）。

**書き換え処理を置くパッケージは `document` とする。** 位置を求めるには `renderer` と同じ goldmark の構成が要り（IMP-121）、`internal/` 同士の依存で許されているのは `document` → `renderer` だけである（IMP-012）。**`internal/editor` のような新しいパッケージを作らない**——`renderer` を呼べず、構成が 2 か所に複製される。

```go
// RefKind は書き換え対象の種類。
type RefKind int

const (
    RefTask     RefKind = iota // タスクリストのチェックボックス（FR-141）
    RefCell                    // 表のセル（FR-142。修飾の対象にもなる。FR-146）
    RefCode                    // フェンス付きのコードブロック（FR-145。4.75.0）
    RefMermaid                 // Mermaid のブロックと Mermaid ファイル（FR-145）
    RefPlantUML                // PlantUML のブロックと PlantUML ファイルの図（FR-145）
    RefWaveDrom                // WaveDrom のブロックと WaveDrom ファイル（FR-145。4.131.0）
    RefText                    // 修飾できるブロック（FR-146, FR-147）
)

// Ref はフロントエンドから届く書き換え対象の指示を解いたもの（IMP-120 の目印の値）。
type Ref struct {
    Key   string  // 描画の鍵（Document.RefKey と照合する）
    Kind  RefKind
    Index int     // RefTask: 文書の中で何番目のタスクか（0 起点）。RefCell: 何番目の表か。
                  // RefCode / RefMermaid / RefPlantUML / RefWaveDrom / RefText: その種類の中で何番目か
    Row   int     // RefCell: 行（0 が見出し行、1 以降が本体の行。ソース上の順）
    Col   int     // RefCell: 列（0 起点）
}

var (
    ErrBadRef      = errors.New("malformed edit reference")
    ErrRefNotFound = errors.New("edit target not found")
    ErrNotEditable  = errors.New("document is not editable")
    ErrChanged      = errors.New("file changed on disk")
    ErrRejected     = errors.New("edit would change the document structure") // 確かめで拒んだ（FR-143。edit-rejected）
    ErrLocked       = errors.New("code block cannot be edited")              // 前置きが行ごとに違う（FR-145。code-locked）
    ErrCannotFormat = errors.New("formatting cannot be applied")             // 修飾を分けられない・確かめで拒んだ（FR-146。format-rejected）
)

// ParseRef は data-ref 属性の値（IMP-120）を解く。形が違えば ErrBadRef。
// 書き込みの対象（task / cell / code / mermaid / plantuml / wavedrom / text）以外の目印（table と、Front Matter の器の
// frontmatter。IMP-120, IMP-125）も ErrBadRef とする（frontmatter は 4.120.0 で書き足した。UT-108 のケース 13）。
// 数は IMP-116 の正規表現と同じ形（符号なしの 10 進数）だけを受け付け、int に収まらなければ ErrBadRef。
func ParseRef(s string) (Ref, error)

// Patch は生バイト列の 1 か所の置き換え。取り消し（IMP-108）にもそのまま使う。
type Patch struct {
    Offset int    // 生バイト列の上の位置
    Old    []byte // 置き換える前のバイト列
    New    []byte // 置き換えた後のバイト列
}

// Apply は raw に p を適用した新しいバイト列を返す。
// raw[Offset:Offset+len(Old)] が Old と一致しなければ ErrChanged を返す。
func (p Patch) Apply(raw []byte) ([]byte, error)

// Inverse は p を打ち消す Patch を返す（Old と New を入れ替える）。
func (p Patch) Inverse() Patch

// Change は 1 回の操作の書き換え（4.169.0）。書き換える所が 2 つ以上あるとき（コードブロックとコメントの行番号。
// IMP-139）のために、Patch を前から順に並べる。後の Patch の Offset は、前の Patch を当てた後の内容の上の位置とする。
type Change []Patch

// Apply は raw に c を前から順に当てた新しいバイト列を返す。1 つでも Old が合わなければ ErrChanged を返し、何も返さない。
// 文書の写しを Patch の数だけ作らない（1 つのバッファの中に隙間を持ち、書き換える所まで隙間を動かして当てる。Patch が
// 前から順か後ろから順に並んでいれば、動かす量の合計は文書 1 つ分で済む。4.178.0 で実装に合わせた）。
func (c Change) Apply(raw []byte) ([]byte, error)

// Inverse は c を打ち消す Change を返す（並びを逆にし、それぞれを Inverse にする）。
func (c Change) Inverse() Change

// PlanTask は raw の中で ref のチェックボックスを checked にする Patch を返す（FR-141）。
// 既にその状態なら changed は false。
func PlanTask(r *renderer.Renderer, raw []byte, ref Ref, checked bool) (p Patch, changed bool, err error)

// PlanCell は raw の中で ref のセルを text に置き換える Patch を返す（FR-142）。
func PlanCell(r *renderer.Renderer, raw []byte, ref Ref, text string) (p Patch, changed bool, err error)

// CellSource は raw の中の ref のセルのソースを返す（FR-142 の編集欄の初期値）。
func CellSource(r *renderer.Renderer, raw []byte, ref Ref) (string, error)

// コードブロックと図（PlanCode / CodeSource）は IMP-122、修飾（PlanFormat）は IMP-124。
```

**処理の順序を固定する。**

1. `raw` を IMP-103 と同じ規則で正規化し、**正規化後の位置から生バイト列の位置への対応表**を作る。対応が崩れるのは次の 2 つだけである。
   - 先頭の UTF-8 BOM（3 バイト）の除去
   - `CRLF` と単独の `CR` の `LF` への置き換え（除いた `CR` の位置を昇順に持ち、二分探索で数える）
   
   **不正なバイト列の置き換え（IMP-103 の 3）が起きる場合は `ErrNotEditable` を返す。** 置き換えは長さを変え、位置を対応させられない。FR-140 はこの文書で編集モードを始めさせないが、**書き込みの直前に読み直した内容で改めて確かめる**（その間に外部で壊されうる）。
2. 正規化後のテキストを `r.Locate`（IMP-121）に渡し、ソース上の位置を得る。**`Render` と `Locate` は同じ数え方を共有しており**、`Ref.Index` / `Row` / `Col` は描画時の目印（IMP-120）と一致する。
3. 位置を 1 の対応表で生バイト列へ移し、`Patch` を組み立てる。**生バイト列のそれ以外の部分には触れない**（FR-143 の「1 バイトも変えない」）。

**チェックボックス**（`PlanTask`）

- 置き換えるのは括弧の中の 1 バイトだけとする。`checked` が真なら `x`、偽なら半角空白を書く。
- 現在の文字が `x` / `X` なら「オン」、それ以外（goldmark のタスクの正規表現の `\s` に当たる半角空白・タブ・改ページ）なら「オフ」とみなす。**`X` をオフにすると半角空白になる**（FR-141）。
- 指示された状態と既に同じなら `changed` を偽にする。**反転ではなく「この状態にする」で受け取る**のは、同じ指示が 2 度届いても元へ戻らないようにするためである。
- **求めた位置の前後が `[` と `]` であり、中の 1 バイトが半角空白・タブ・改ページ・`x`・`X` のいずれかであることを確かめる。** 違えば `Patch` を返さず `ErrNotEditable` とする。位置の求め方（IMP-121）が構文木と食い違ったときに、別のバイトを書き換えないための防御である（リストの字下げにタブを含むと、goldmark は字下げを桁に換算して扱うため、行の中の位置の数え方がずれうる）。

**セル**（`PlanCell`）

- 入力は次の順で整える。
  1. 改行（`\r\n` / `\r` / `\n`）を半角空白 1 つへ置き換える（FR-142）。
  2. 前後の空白を除く。
  3. **直前の 1 文字が `\` でない `|`** を `\|` にする。**`\` の個数は数えない**——goldmark v1.8.5 の表の解析は、`|` の直前の 1 文字だけを見て区切りかどうかを決める（`extension/table.go`）。`\` を数えて「偶数ならエスケープされていない」とすると、パーサと食い違う。
  4. **新しい内容が `\` で終わり、セルの内容の直後が区切りの `|`（間に空白が無い）なら、内容の末尾に半角空白を 1 つ足す。** そのままでは `\` が区切りの `|` をエスケープし、隣のセルと結合して表の形が変わる。空白があれば何も足さない。
- 置き換える範囲はセルの**内容**（前後の空白を除いた範囲。IMP-121 の `Content`）とする。区切りの `|` と、その内側の前後の空白は残す（FR-142）。
- **空のセルに書き込むときは、区切りの間の空白（`Between`）の 1 文字目の直後へ入れる。** 空白が無ければ前の区切りの直後へ入れる。`|  |` は `| x |` になり、区切りの間の空白の数は変わらない。
- 整えた結果が元の内容と同じなら `changed` を偽にする（FR-142 の「内容が変わっていなければ書き込まない」）。
- **組み立てた `Patch` を適用した生バイト列を、1 と同じ規則で正規化してから `r.Locate` で解き直し**、次のすべてを確かめる。どれかが違えば `Patch` を返さず `ErrRejected` とする（書き込まない。IMP-195 が `edit-rejected` で通知する）。**エスケープの規則はパーサの実装に依存し、手で書いた規則だけでは形が変わらないことを保証できない**（4.43.0 で、`\` の個数を数える規則が goldmark と食い違っていた）。
  - 文書の中の表の数とタスクの数が変わらない（**見出し行の書き換えで表として解析されなくなると、後ろの表とセルの番号がずれる**）
  - その表の行数と、各行のセルの数が変わらない
  - 書き換えたセル以外のセルについて、`Content` の区間が指すバイト列が変わらない（**区間の位置そのものは、書き換えたセルより後ろでずれる。** 比べるのは位置ではなく中身である）
  - 書き換えたセルの `Content` の区間が指すバイト列が、整えた文字列（4 で足した空白を除く）と一致する
- **確かめで拒んだときは `ErrRejected` とする**（4.75.0。v1.1.0 は `ErrNotEditable` を返し、`Failed to save: <path>` で知らせていた）。拒んだのは書き込めなかったからではなく、表の形が変わるためである（IMP-315 の `edit-rejected`）。**`ErrNotEditable` は、不正なバイト列（上の 1）と、求めた位置の中身が食い違ったとき（上のチェックボックス）だけに使う。**
- 表の番号・行・列が文書の範囲を超える場合は `ErrRefNotFound` とする。panic しない。
- **ソース上に存在しないセル**（IMP-121 で `nil`）は `ErrRefNotFound` とする（FR-142）。

> [!IMPORTANT]
> **位置は書き込みのたびに、その時点のファイルの内容から求め直す。** 描画時に求めた位置を持ち回らない。**続けて編集すると前の書き込みで後ろのセルの位置がずれる**（FR-143）。`Ref` が持つのは「何番目か」だけであり、構造を変えない編集（[2.14](02-functional.md) の IMPORTANT）では何番目かは変わらない（セル・コードブロックと図・修飾の確かめ（本項・IMP-122・IMP-124）が、それを書き込みのたびに保証する）。

### IMP-107: 置き換えによる書き込みと新しいファイルの作成 **MUST**

FR-143 / **FR-123** / NFR-031 / NFR-033 を実装する。配置は `internal/document/write.go`。**4.116.0 で、図の PNG 保存（FR-123）のために新しいファイルの作成（`Create`）を足し、上書きにも `Replace` を使うことにした**（書き込みの手順を 1 か所に保つ。IMP-012, IMP-197。利用者の判断）。

```go
// Replace は path の実体を data で置き換える。
// 返しうるエラー: ErrNotFound / ErrPermission / 書き込み時のエラー
func Replace(path string, data []byte) error
```

処理の順序を固定する。**どこで失敗しても、元のファイルは変わらず、一時ファイルは残らない。**

| # | 処理 | 失敗したとき |
| --- | --- | --- |
| 1 | `filepath.EvalSymlinks(path)` で実体のパスを得る。以降はすべて実体に対して行う | `ErrNotFound` |
| 2 | `os.Stat` で権限ビットを控える。**`mdfile.NotFile`（IMP-105）が真なら（ディレクトリ・名前付きパイプなど）書き込まない** | `ErrNotFound` |
| 3 | **`os.OpenFile(実体, os.O_WRONLY, 0)` で開けるかを確かめ、すぐ閉じる**（切り詰めない） | `ErrPermission` |
| 4 | `os.CreateTemp(filepath.Dir(実体), "." + ベース名 + ".markview-*.tmp")` | `ErrPermission`（ディレクトリに書けない） |
| 5 | 一時ファイルへ `data` を書き、`Sync` して閉じる | 一時ファイルを消して返す |
| 6 | Windows 以外では、一時ファイルの権限ビットを 2 で控えた値にする（`Chmod`） | 一時ファイルを消して返す |
| 7 | `os.Rename(一時ファイル, 実体)` | 一時ファイルを消して返す |

- **表の番兵は、その段階の既定である。** どの段階でも、失敗の原因が「存在しない」（`fs.ErrNotExist`）なら `ErrNotFound`、「権限が無い」（`fs.ErrPermission`）なら `ErrPermission` とし、それ以外は表の番兵で包む（4.67.0）。**1 で上位のディレクトリを辿れない場合も `ErrPermission` になる**——`ErrNotFound` にすると、利用者への通知（FR-143）が実態と違う。読み込み（IMP-102）の `os.Stat` と `os.ReadFile` の失敗と同じ分け方である（実物では `document.go` の `classifyError`）。**2 で `mdfile.NotFile` が真なら `ErrNotFound` とする。`Mode().IsRegular()` で判定しない**——`ModeIrregular` のファイル（Windows の再解析ポイント。IMP-105）は、開けて編集モードも始められる（IMP-102）のに、書き込みだけが失敗する（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)。それまでは「通常のファイルでなければ `ErrNotFound`」と書き、実装も `IsRegular` で判定していた）。
- **3 を省かない。** ディレクトリに書き込めればリネームは成功するため、**読み取り専用のファイルを置き換えてしまう**（FR-143 の「元のファイルが書き込み可能でなければ置き換えない」）。Windows でも、読み取り専用属性とアクセス制御の両方をこの 1 回で確かめられる。
- **一時ファイルの名前を `.` で始める。** ファイルツリーは `.` で始まる名前を出さない（FR-031）。書き込みの途中でツリーを読み直しても現れない。
- **一時ファイルを実体と同じディレクトリに置く。** 別のボリュームへのリネームは置き換えにならない（コピーと削除になり、途中の状態が残りうる）。`%TEMP%` に置かない（NFR-033 の例外の範囲。FR-143）。
- **リンクそのものを置き換えない。** 1 で実体を得てから 7 で実体へリネームするため、シンボリックリンクは残る（FR-143）。
- 監視（IMP-141）は実体のディレクトリを見ており、リネームは `Rename` / `Create` として届く。IMP-142 が 150 ms 後に存在を確かめて `Modified` にするため、**削除とは誤認しない**（FR-140 の「保存に伴う一時的な削除」）。
- ハードリンクが切れること、Windows でファイル個別に設定したアクセス制御が引き継がれないことは許容する（FR-143）。
- **図の PNG の上書き（FR-123）にも `Replace` を使う**（4.116.0。IMP-197）。読み取り専用のファイルを置き換えない（3）、シンボリックリンクはリンク先の実体を置き換える（1）、権限を元のまま保つ（6）のどれも、FR-123 が FR-143 と同じと定めている。**シンボリックリンクを上書きするときの一時ファイルは、リンクのあるディレクトリではなく実体のディレクトリに置く**（4 は 1 で得た実体のディレクトリを使う。FR-123 に 4.116.0 で書き足した。利用者の判断）。**PNG の上書きでは、3 の `ErrPermission` を `png-permission` に写す**（IMP-315）。

**新しいファイルの作成**（`Create`。FR-123 の図の PNG 保存。4.116.0）

```go
// Create は path に新しいファイルを data で作る。path に既に何かあれば作らない。
// 返しうるエラー: ErrExists / ErrNotFound（ディレクトリが無い）/ ErrPermission / 書き込み時のエラー
func Create(path string, data []byte) error

var ErrExists = errors.New("file already exists") // IMP-021
```

| # | 処理 | 失敗したとき |
| --- | --- | --- |
| 1 | `os.Lstat(path)` で何も無いことを確かめる（リンクも「ある」とする） | あれば `ErrExists`。**`fs.ErrNotExist` 以外の理由で失敗したら（上位のディレクトリを辿れないなど）、`ErrExists` にせず、下の「失敗の分け方」で分ける**（多くは `ErrPermission`。UT-122 のケース 10。4.120.0） |
| 2 | **`os.OpenFile(filepath.Join(ディレクトリ, "." + ベース名 + ".markview-" + 乱数 + ".tmp"), os.O_CREATE\|os.O_EXCL\|os.O_WRONLY, 0666)`**（乱数の名前が既にあれば作り直す） | `ErrPermission`（ディレクトリに書けない）/ `ErrNotFound`（ディレクトリが無い） |
| 3 | 一時ファイルへ `data` を書き、`Sync` して閉じる | 一時ファイルを消して返す |
| 4 | `os.Lstat(path)` でもう一度、何も無いことを確かめる | あれば一時ファイルを消して `ErrExists` |
| 5 | `os.Rename(一時ファイル, path)` | 一時ファイルを消して返す |

- **権限はカーネルに決めさせる。** 一時ファイルを `0666` で作れば、umask を引いた権限（普通に作ったファイルと同じ。多くは `-rw-r--r--`）になり、名前を変えてもそのまま残る（FR-123）。**`os.CreateTemp` を使わない**——`0600` で作るため、保存した PNG が `-rw-------` になる（実現性検討の試作の発見 13。Linux）。**`syscall.Umask` を呼んで umask を読まない**——プロセス全体の値を一瞬書き換え、他のゴルーチンが同時に作るファイルの権限を変える。`Chmod` もしない。Windows では権限ビットは効かない（Claude の案）。
- **`Replace` と同じく、一時ファイルの名前を `.` で始め、置き先と同じディレクトリに置き、どこで失敗しても一時ファイルを残さない**（ツリーに出ない。FR-031。NFR-031）。
- **4 で確かめても、4 と 5 の間に別のプログラムが同じ名前を作れば、`os.Rename` はそれを置き換える**（Windows も置き換えになる）。利用者自身のディスク上の同時の操作であり、受け入れる（IMP-135 の「検査してから使うまで」と同じ扱い。Claude の案）。
- **既にあるファイルの上書きを `Create` で行わない。** 呼び出し側（IMP-197）が、既にあれば `Replace`、無ければ `Create` を選ぶ。
- 失敗の分け方は `Replace` の表の番兵の規則と同じ（`fs.ErrNotExist` は `ErrNotFound`、`fs.ErrPermission` は `ErrPermission`、それ以外は表の番兵で包む）。

### IMP-108: 取り消し履歴 **MUST**

FR-144 を実装する。配置は `internal/document/editlog.go`。**ファイルに触れない純粋なデータ構造**とし、単体テストでファイルを要さない。

```go
const MaxUndo = 100 // FR-144

// EditLog は、表示中の文書への書き込みの記録（編集モードの書き換えと、コメントの操作。4.169.0）。文書を読み込んだときに
// 作り、文書の切り替えと外部の変更で作り直す（FR-144）。編集モードを終えたときは KeepComments で縮める
// （4.168.0 までは、編集モードを始めたときに作り、終えたときに捨てていた）。
type EditLog struct {
    known [sha256.Size]byte // 把握している内容の要約（FR-143）
    undo  []Entry           // 古い順。末尾が直前の書き込み
    redo  []Entry           // 取り消した書き込み。末尾が直前に取り消したもの
}

// Entry は 1 回の操作の記録（4.169.0。それまでは Patch をそのまま持っていた）。
type Entry struct {
    Change  Change
    Comment bool // コメントだけの操作（FR-161, FR-162）。編集モードの外でも取り消せる（FR-144）
    Reflow  bool // Comment のうち、本文の行番号が動くもの（途中のコメントを取り除いた・行数を変えた。IMP-139 の Reflows。4.170.0）。
                 // 書いた後に同じ文書の再描画をする。取り消しとやり直しでも同じ（IMP-195, IMP-199）
    Count   int  // まとめ直しで移した数・すべて削除で消した数（FR-162 の知らせ。4.170.0）。ほかの操作では 0
}

func NewEditLog(known [sha256.Size]byte) *EditLog

// Known は把握している内容の要約を返す。
func (l *EditLog) Known() [sha256.Size]byte

// Record は書き込みを記録する。known を after にし、redo を捨て、undo が MaxUndo を超えたら先頭を捨てる。
func (l *EditLog) Record(e Entry, after [sha256.Size]byte)

// Undo は取り消しに使う Entry（直前の書き込みの Change の Inverse）を返す。無ければ ok は偽。
// 返しただけでは履歴を動かさない。書き込みに成功してから CommitUndo を呼ぶ。
// CommitUndo は known を after にし、undo の末尾を redo へ移す。
func (l *EditLog) Undo() (e Entry, ok bool)
func (l *EditLog) CommitUndo(after [sha256.Size]byte)

// Redo / CommitRedo は Undo / CommitUndo の逆向き。
func (l *EditLog) Redo() (e Entry, ok bool)
func (l *EditLog) CommitRedo(after [sha256.Size]byte)

// KeepComments は、undo の末尾に続くコメントだけの操作（Comment が真）を残し、それより前と redo を捨てる（4.169.0）。
// 編集モードを終えるときに呼ぶ（FR-144）。known は変えない。
func (l *EditLog) KeepComments()
```

- **`KeepComments` で残せるのは末尾に続くものだけである。** 位置（`Offset`）は直前の書き込みの後の内容に対するものなので、途中の本文の書き換えを飛ばして、その前のコメントの操作を取り消すことはできない。
- **履歴に文書全体の写しを持たない。** `Patch` は書き換えた箇所の前後の文字列だけを持ち、内容の一致は要約で確かめる（FR-144, NFR-020）。50 MB の文書でも、1 回の記録は書き換えた範囲の大きさで済む——チェックボックスとセルは数文字、修飾は最初の変更から最後の変更まで、**コードブロックはそのブロックの大きさ、Mermaid ファイルと WaveDrom ファイルはファイル全体**である（FR-144 の例外。IMP-122, IMP-124。4.76.0）。
- **「取り出す」と「確定する」を分ける。** 書き込みに失敗した取り消しで履歴が動くと、次の `Ctrl+Z` が 1 つ先を取り消してしまう。
- `Undo` が返す `Entry` の `Change` を適用できるのは、ファイルの内容が `Known()` と一致しているときだけである。**位置（`Offset`）は直前の書き込みの後の内容に対するもの**であり、他者の変更の上に適用すると別の箇所を壊す。一致を確かめるのは呼び出し側（IMP-109 の `Plan`）である。

### IMP-109: 編集モードの判断 **MUST**

FR-140〜FR-147 / NFR-030 を実装する。配置は `internal/document/editsession.go`（コメントの分は `commentsession.go`、編集欄の初期値を返す `CellSource` / `CodeSource` は `editsource.go`。400 行の目安（IMP-011）。4.178.0）。

**編集モードの状態と、書き込んでよいかの判断をすべてここに置く。** ファイルにも Wails にも触れず、錠も持たない。**バインドメソッドの側（IMP-195）は、錠を取り、ファイルを読み書きし、イベントを送るだけにする。** 判断を `desktop` に置くと単体テストの対象外になり（UT-002, IMP-012）、**書き込みの安全性を担う部分が検証されない。**

```go
// ErrStale は、指示を作った描画の後に再描画が起きていたことを表す（FR-143）。通知しない。
var ErrStale = errors.New("edit instruction is stale")

// OpKind は書き込みの種類。
type OpKind int

const (
    OpTask OpKind = iota // SetTask（FR-141）
    OpCell               // SetCell（FR-142）
    OpUndo               // UndoEdit（FR-144）
    OpRedo               // RedoEdit（FR-144）
    OpCode               // SetCode（FR-145。4.75.0）
    OpFormat             // ApplyFormat（FR-146, FR-147。4.75.0）
    OpAddComment         // AddComment（FR-161。4.169.0）
    OpUpdateComment      // UpdateComment（同上）
    OpDeleteComment      // DeleteComment（同上）
    OpMoveComments       // MoveCommentsToEnd（FR-162。4.170.0）
    OpDeleteAllComments  // DeleteAllComments（同上）
    OpMarkComment        // MarkComment（FR-163。4.186.0）
    OpDeleteDoneComments // DeleteDoneComments（同上）
)

// Op はフロントエンドから届いた 1 回の書き込みの指示。
type Op struct {
    Kind    OpKind
    Ref     string   // OpTask / OpCell / OpCode / OpFormat: data-ref の値そのもの（IMP-316）
    Checked bool     // OpTask
    Text    string   // OpCell / OpCode
    Format  FormatOp // OpFormat（IMP-124）

    // コメント（4.169.0。IMP-139）
    Comment    Comment // OpAddComment / OpUpdateComment: 書く内容
    Index      int     // OpUpdateComment / OpDeleteComment: 一覧の何番目か（0 起点。ファイルに書かれた順）
    Lines      []int   // OpMoveComments: 一覧の順に、いま●が出ている行の番号（4.170.0）
    // OpMarkComment の色と完了は Comment.Color / Comment.Done で渡す（ほかの項目は見ない。4.186.0）
    CommentRev uint64  // コメントの 7 つ（4.186.0。それまでは 5 つ）: この指示を作ったときに見ていた一覧の版
}

// EditSession は編集モードの状態（FR-140）。ゼロ値は「編集モードでない」。
type EditSession struct {
    on      bool
    removed bool     // 監視が表示中のファイルの削除を送った。次に読み込めたら偽に戻す
    log     *EditLog // 文書を表示している間は非 nil（IMP-108。4.169.0。それまでは on の間だけだった）
    seq     uint64   // 状態を変えうる呼び出しのたびに増やす（IMP-302 の EditSeq）
    crev    uint64   // コメントの一覧の版（4.169.0）。一覧が変わりうるたびに増やす（IMP-302 の CommentRev）
}

func (s *EditSession) On() bool
func (s *EditSession) Seq() uint64
func (s *EditSession) CommentRev() uint64 // 4.169.0

// CanComment は doc にコメントを書けるかを返す（FR-161。4.169.0）。shown は、コメントペインを出す設定か
// （App.cfg.CommentsVisible）。doc が Markdown で、CanStart が真で、shown が真のとき。
func (s *EditSession) CanComment(doc *Document, showing, shown bool) bool

// CanStart は doc で編集モードを始められるかを返す（DocumentDTO.Editable）。
// showing は、画面が doc を表示していること（状態画面・文書未表示でない。IMP-190 の showing）。
func (s *EditSession) CanStart(doc *Document, showing bool) bool

// Start は CanStart が真なら編集モードを始めて真を返す。偽なら何も変えない。
func (s *EditSession) Start(doc *Document, showing bool) bool

// Stop は編集モードを終え、履歴のうち、末尾に続くコメントの操作だけを残して捨てる（KeepComments。4.169.0）。
func (s *EditSession) Stop()

// Loaded は文書を開く処理（IMP-192）で読み込みに成功したときに呼ぶ。same は SameDocument。
func (s *EditSession) Loaded(doc *Document, same bool)

// Left は状態画面を出したときに呼ぶ（文書の切り替えとして終える。IMP-192）。
func (s *EditSession) Left()

// Removed は監視が表示中のファイルの削除を送ったときに呼ぶ（IMP-195, IMP-320）。
func (s *EditSession) Removed()

// Deleted は削除の印が立っているか（Removed の後、まだ読み込めていないか）を返す（IMP-192）。
func (s *EditSession) Deleted() bool

// Discard は取り消し・やり直しの履歴だけを捨てる。把握している内容（Known）は変えない（IMP-195 の 4）。
func (s *EditSession) Discard()

// Check は、指示がいまの描画に対して有効かを確かめる（IMP-195 の 1, 2）。ファイルを読む前に呼ぶ。
// shown は、コメントペインを出す設定か（4.169.0）。
func (s *EditSession) Check(doc *Document, showing, shown bool, op Op) error

// Plan は読んだ生バイト列 raw に対する Entry（書き換えと、コメントだけの操作か）を作る（IMP-195 の 4, 5）。kind は表示中の文書の種類。
// widened は、手書きの取り消し線を全体で外した（FR-146。IMP-124）。
func (s *EditSession) Plan(r *renderer.Renderer, raw []byte, kind mdfile.Kind, op Op) (e Entry, changed, widened bool, err error)

// Commit は書き込みに成功した後に呼び、履歴を確定する（IMP-195 の 7）。after は書き込んだ内容。
func (s *EditSession) Commit(op Op, e Entry, after []byte)

// CellSource は raw の中の ref のセルのソースを返す（GetCellSource。IMP-195）。
func (s *EditSession) CellSource(r *renderer.Renderer, raw []byte, ref string) (string, error)

// CodeSource は raw の中の ref のコードブロック・図のソースを返す（GetCodeSource。IMP-122, IMP-195）。
func (s *EditSession) CodeSource(r *renderer.Renderer, raw []byte, kind mdfile.Kind, ref string) (string, error)
```

**開始できる条件**（`CanStart`。FR-140 の表）

次のすべてを満たすときだけ真とする。`doc` が nil でない、`showing` が真、`doc.Editable()` が真（画像ファイルでは偽。IMP-100）、`removed` が偽。**`Start` はこの関数だけで判断する**——`DocumentDTO.Editable` とボタンの淡色（UI-021）と、開始の可否を 1 つの式に揃える。

**読み込みの後の扱い**（`Loaded` / `Left`。FR-140, FR-144）

| 呼び出し | 条件 | 編集モード | 取り消し履歴 |
| --- | --- | --- | --- |
| `Loaded` | `on` が偽 | 変えない（始めない） | **`same` が真で `doc.Digest` が `log.Known()` と一致すれば保つ（コメントの操作の分。FR-144）。それ以外は、新しい `Digest` で作り直す**（4.169.0） |
| `Left` | 状態画面を出した（文書の切り替え） | **終える** | 捨てる |
| `Loaded` | `same` が偽（文書の切り替え） | **終える** | 捨てる |
| `Loaded` | `same` が真で、`doc.Editable()` が偽（読み直したら不正なバイト列を含んでいた） | **終える** | 捨てる |
| `Loaded` | `same` が真で、`doc.Digest` が `log.Known()` と一致しない | 保つ | **捨てて、新しい `Digest` で作り直す**（外部で変更された。FR-144） |
| `Loaded` | `same` が真で、一致する | 保つ | 保つ |

- 表は上から順に当てはめる。
- `Loaded` は `removed` を偽に戻す（読み込めた以上、ファイルはある）。`Left` は戻さない。
- `Start` は編集モードを始めるとき、`NewEditLog(doc.Digest)` で履歴を作る（IMP-108）。**すでに同じ内容の履歴（編集モードの前に行ったコメントの操作）があれば、作り直さずに続ける**（4.169.0。FR-144 の「行った順に 1 つずつ」）。
- **`Left` と、文書の切り替えの `Loaded` は、コメントの分も含めて履歴を捨てる**（別のファイルのため。FR-144。4.169.0）。
- **表示を変えない失敗**（`not-found` など。IMP-192 の `target` の表）では、どちらも呼ばない。

**書き込みの判断**（`Check` / `Plan`）

| # | 確かめること | 当てはまらないとき |
| --- | --- | --- |
| 1 | `on` が真、`doc` が nil でない、`showing` が真。**コメントの 7 つ（4.186.0。それまでは 5 つ）は、`on` の代わりに `CanComment` が真で、`Op.CommentRev` が `crev` と一致すること。取り消しとやり直しは、`on` が偽でも `CanComment` が真なら通す**（4.169.0） | `ErrStale` |
| 2 | `OpTask` / `OpCell` / `OpCode` / `OpFormat` なら、`ParseRef` で解け、**`Ref.Key` が `doc.RefKey` と一致し、`Ref.Kind` が `Op.Kind` に合う**（下の表。取り消し・やり直しは鍵を持たないため省く）。**`OpFormat` は、さらに `doc.Kind` が Markdown で、`doc.TextRefs` が真であること**（修飾の目印を付けた描画に対する指示であること。IMP-120） | `ErrStale`——指示を作った描画の後に、文書の切り替えか、自分の書き込み以外による再描画が起きている（FR-143）。**種類が食い違う指示（セルの目印でタスクを書き換える）も拒む** |
| 4 | **`raw` の SHA-256 が `log.Known()` と一致する** | `ErrChanged`（書き込まない。FR-143） |
| 5 | `OpTask` は `PlanTask`、`OpCell` は `PlanCell`、**`OpCode` は `PlanCode`（IMP-122）、`OpFormat` は `PlanFormat`（IMP-124）**、`OpUndo` は `log.Undo()`、`OpRedo` は `log.Redo()`。**コメントの 7 つは `PlanAddComment` / `PlanUpdateComment` / `PlanDeleteComment` と、`PlanMoveComments` / `PlanDeleteAllComments`（後の 2 つは 4.170.0。IMP-139）と、`PlanMarkComment`（4.186.0。完了したものの削除は `PlanDeleteAllComments` の `onlyDone`）。`OpCode` は、**文書の種類が Markdown のときだけ**（図のファイルはコメントを読まない。4.171.0）、`PlanCode` の後に `ShiftComments`（IMP-139）を足す。`on` が偽の取り消しとやり直しは、取り出した `Entry` の `Comment` が真のときだけ使う**（偽なら `changed` を偽にする。4.169.0） | `ErrBadRef` / `ErrRefNotFound` は `ErrStale`。**`ErrNotEditable` / `ErrRejected` / `ErrLocked` / `ErrCannotFormat` / `ErrNoCommentPlace`（4.169.0）はそのまま返す**（IMP-195 と IMP-199 がそれぞれ `edit-failed` / `edit-rejected` / `code-locked` / `format-rejected` / `comment-rejected` で通知する）。**`ErrBadComment` は `ErrStale`**（4.169.0）。変わらない・履歴が空なら `changed` が偽 |

**指示と目印の種類の対応**（2 の「合う」。4.75.0）

| `Op.Kind` | 受け付ける `Ref.Kind` |
| --- | --- |
| `OpTask` | `RefTask` |
| `OpCell` | `RefCell` |
| `OpCode` | `RefCode` / `RefMermaid` / `RefPlantUML` / `RefWaveDrom`（4.131.0） |
| `OpFormat` | `RefText` / `RefCell`（表のセルも修飾できる。FR-146） |

- 番号は IMP-195 の手順の番号と揃えている（3 のファイルの読み込みは IMP-195 が行う）。
- **コメントの 7 つの `Entry` は、`Comment` を真にし、`Reflow` を `Change.Reflows`（IMP-139）で決める**（4.170.0）。取り消しとやり直しでは、記録したときの値をそのまま使う（打ち消しても、行番号が動くかどうかは変わらない）。
- **`Commit` は、`OpTask` / `OpCell` / `OpCode` / `OpFormat` とコメントの 7 つ（4.169.0 / 4.170.0）なら `log.Record`、`OpUndo` なら `log.CommitUndo`、`OpRedo` なら `log.CommitRedo` を、`after` の SHA-256 で呼ぶ。** 書き込みに失敗したときは呼ばない（IMP-108 の「取り出す」と「確定する」を分ける）。
- **5 で `ErrNotEditable` / `ErrRejected` / `ErrLocked` / `ErrCannotFormat` を `ErrStale` にしない。** 確かめで拒んだのは、書き込む内容が構造を変える場合であり、古い指示ではない。黙って戻すと、**確定した入力が通知も無く消える**（FR-142, FR-145, FR-110）。
- **`OpFormat` の見える文字の食い違い（IMP-124 の 2）は `ErrRefNotFound` で返り、`ErrStale` になる**（FR-146 の「古い指示として扱う」。通知しない）。
- `CodeSource` は `CellSource` と同じ確かめ（`ErrChanged`）を行い、`document.CodeSource`（IMP-122）の結果を返す。`ErrBadRef` / `ErrRefNotFound` / `ErrNotEditable` は `ErrStale` とする。**`ErrLocked` はそのまま返す**（IMP-195 が `code-locked` の警告を出す。FR-145）。呼ぶ前に `Check`（`OpCode`）を通す。
- `CellSource` は 4 と同じ確かめを行い（一致しなければ `ErrChanged`）、`document.CellSource` の結果を返す。`ErrBadRef` / `ErrRefNotFound` / `ErrNotEditable` は `ErrStale` とする（編集欄が開かないだけで済み、書き込みではないため通知しない）。呼ぶ前に `Check`（`OpCell`）を通す。
- **`seq` は、`Stop` / `Loaded` / `Left` / `Removed` のたびと、`Start` が編集モードを始めたとき（偽を返した `Start` と、既に編集モードの間の `Start` を除く）に 1 増やす。** フロントエンドは、先に届いた新しい値を後から届いた古い値で上書きしない（IMP-260）。
- **`crev` は、`Left` / `Removed` のたびと、`Loaded` のうち文書の切り替え（`same` が偽）か、読み直した内容が把握している内容と違うとき（`doc.Digest` が `log.Known()` と一致しない）と、コメントの一覧を変える `Commit`（コメントの 7 つ・行番号をずらした `OpCode`・それらの取り消しとやり直し）のたびに 1 増やす**（4.169.0。`Loaded` の条件は 4.171.0）。**自分の書き込みの直後の読み直し・編集モードを始めたときの描き直し・内容の同じ再読み込みでは増やさない**——一覧は変わっておらず（変わったときは `Commit` が増やしている）、増やすと、それより前に開いたコメントの入力欄の指示が、知らせも無くずっと `Stale` になる（FR-143 の「自分の書き込みの直後の再描画では、それより前の描画の指示を有効なまま保つ」。鍵（`RefKey`）を引き継ぐのと同じ）。**文書をまたいで戻さない**——古い文書の一覧で作った指示が、番号だけ合って別のコメントに当たらないようにする。`seq` は、コメントの操作では増やさない（編集モードの状態を変えない）。
- **`Removed` は編集モードを終え、履歴を捨て、削除の印を立てる**（FR-140 の表の「削除された」）。
- **`Discard` は `seq` を増やさない**（編集モードの状態を変えない）。**把握している内容を作り直さない**——作り直すと、読み直しに失敗して描画が古いまま（鍵も古いまま）なのに、次の書き込みが 4 を通ってしまう。次に読み込めたときに `Loaded` が作り直す。
- **既に編集モードの間に `Start` を呼んでも、何も変えずに真を返す**（履歴を保つ。ボタンの二重押しで履歴が消えないようにする）。

### IMP-122: コードブロックと図の書き換え **MUST**

FR-145 を実装する（4.75.0）。配置は `internal/document/editcode.go`（**図のファイルの書き換えは `editdiagram.go`**。400 行の目安（IMP-011）により分けた。4.87.0）。**位置は `renderer` が求め（IMP-121, IMP-126）、ここは生バイト列への対応・`Patch` の組み立て・確かめだけを行う**（IMP-106 と同じ分け方）。

```go
// CodeSource は ref のコードブロック・図の、書き換える範囲のソースを返す（編集欄の初期値。FR-145）。
// 前置き（引用の `> ` やリストの字下げ）は除き、改行は LF にそろえる。前置きが行ごとに違えば ErrLocked。
func CodeSource(r *renderer.Renderer, raw []byte, kind mdfile.Kind, ref Ref) (string, error)

// PlanCode は ref のコードブロック・図の中身を text に置き換える Patch を返す（FR-145）。
func PlanCode(r *renderer.Renderer, raw []byte, kind mdfile.Kind, ref Ref, text string) (p Patch, changed bool, err error)
```

**対象と書き換える範囲**（FR-145 の表）

| 文書の種類（`kind`） | 目印（IMP-120） | 位置を求めるもの | 書き換える範囲 |
| --- | --- | --- | --- |
| Markdown | `code:<n>` / `mermaid:<n>` / `plantuml:<n>` / `wavedrom:<n>`（4.131.0） | `r.Locate` の `Codes` / `Mermaids` / `PlantUMLs` / `WaveDroms`（IMP-121。どれも `FenceLocation`） | 中身の行。**囲いを延ばすときは、開きの囲いの文字の並びから閉じの囲いの文字の並びまで**（下の 5） |
| PlantUML ファイル | `plantuml:<n>` | `renderer.SplitPlantUML`（IMP-126） | `@start…` の行の頭から `@end…` の行の終わり（改行の手前）まで。`@end…` の行が無い図は、ファイルの終わりまで（MD-086 の 4） |
| Mermaid ファイル / WaveDrom ファイル（4.131.0） | `mermaid:0` / `wavedrom:0` | 求めない | ファイル全体（先頭の BOM を除く。末尾の改行を含む） |

**編集欄の値（`CodeSource`）**（4.77.0 で明記した。利用者の判断）

| 文書の種類 | 返す値（LF にそろえる） |
| --- | --- |
| Markdown | **中身の各行（`Lines`。前置きの後ろから改行の手前まで）を LF でつないだもの。最後の行の改行を含めない**（` ```go ` / `a` / `b` / ` ``` ` なら `"a\nb"`）。中身の行が無いブロックと、空の行 1 つだけのブロックは、どちらも空文字になる |
| PlantUML ファイル | 図の `Span` の中身（`@start…` の行から `@end…` の行の改行の手前まで） |
| Mermaid ファイル・WaveDrom ファイル（4.131.0） | ファイル全体（先頭の BOM を除き、末尾の改行を含む） |

- **Markdown の中のブロックでは、書き戻すときに各行の後ろに改行を付ける**（下の 4）。編集欄の値に最後の改行を含めると、何も変えずに確定しただけで最後に空の行が 1 つ増える。**含めないので、そのまま確定すれば 8 で「変わらない」になる。** 利用者が入力の末尾に改行を書けば、最後の空の行として残る（下の 3）。

**Markdown の中のブロック**

1. IMP-106 の 1 と同じく正規化し、位置の対応表を作る。不正なバイト列があれば `ErrNotEditable`。
2. `r.Locate` で、目印の種類と番号に当たる `FenceLocation`（IMP-121）を得る。番号が範囲を超えれば `ErrRefNotFound`。**`Locked` が真なら `ErrLocked`**（前置きが行ごとに違うブロック。下の「前置き」）。
3. **入力を行に分ける。** 改行（`\r\n` / `\r` / `\n`）で区切る。**入力の末尾の改行は、最後の空の行として書いたとおりに残す。**
4. **各行の前にそのブロックの前置きを付け、各行の後ろにそのブロックの改行コードを付ける**（最後の行も。範囲の最後に改行が無かったときは 7。4.77.0 で「つなぐ」から言い換えた）。改行コードは開きの囲いの行の終わりのもの（CRLF / CR / LF）とし、無ければ（文書の最後の行）LF とする（FR-145）。**空の行には、前置きから末尾の半角空白とタブを除いたものを付ける**（引用の中の空の行は `>` だけになる。行の末尾に空白を残さない）。
5. **囲いの延長**（FR-145。利用者の判断）: 入力の各行の先頭の空白を除いた後ろが、囲いと同じ文字（`` ` `` か `~`）で始まる行のうち、**先頭の空白が半角空白 3 つまでの行と、先頭の空白にタブを含む行**について、その文字の並びの長さを数える（**タブを含む行も数えるのは、引用やリストの中では前置きの後ろのタブが 4 桁にならず、囲いを閉じうるためである**。`> ` の後ろのタブは 2 桁。最上位では延ばしすぎになるが害は無い。4.78.0）。**最も長い並びが囲いの長さ以上なら、開きと閉じの囲いをその長さより 1 つ長くする。** 閉じの囲いが無いブロック（文書や引用の終わりで閉じたもの）は、開きの囲いだけを延ばす。**行の途中の並びは囲いを閉じない（CommonMark）ため数えない。**
6. **言語指定（info string）は変えない**（FR-145）。延ばすときも、開きの囲いの文字の並びの後ろ（言語指定と改行）はそのまま残す。
7. **`Patch` は 1 つにする。** 延ばさないときは中身の行の範囲（`Body`。IMP-121）、延ばすときは開きの囲いの文字の並びの頭から閉じの囲いの文字の並びの終わりまで（閉じが無ければ中身の行の終わりまで）。**延ばすときは、閉じの囲いの行の頭から閉じの囲いの文字の並びの手前まで（その行の前置き。`Body` の終わりから `Close` の頭まで）を、元のバイト列のまま書き戻してから延ばした閉じの囲いを書く**——範囲に入るため、書き戻さないと引用やリストの中で閉じの囲いが前置きを失い、9 の確かめで拒まれる（4.76.0）。**範囲の最後のバイトが改行でないとき（閉じの囲いが無く、文書の最後の中身の行に改行が無いとき）は、新しい中身の最後の行にも改行を付けない。** 範囲が空のとき（中身の行が無いブロック）は、最後の行にも改行を付ける（4.77.0 で言い換えた）。**ただし開きの囲いの行に改行が無い（文書が開きの囲いの行で終わる）ときは、書き込む中身の前に LF を 1 つ足し、最後の行には改行を付けない**（4.77.0。利用者の判断）。そのまま差し込むと、中身の 1 行目が言語指定とつながる。**どちらの場合も、最後の行が空なら（入力の末尾に改行があったら）改行を付ける**（付けないと空の行が消え、9 の確かめで拒まれる。4.78.0。利用者の判断。UT-118 のケース 27）。 範囲の外のバイト列には触れない（FR-143）。
8. 新しい中身（LF にそろえたもの）が `CodeSource` の値と同じなら `changed` を偽にする（FR-145 の「内容が変わっていなければ書き込まない」）。
9. **確かめ**（FR-143）: `Patch` を適用した生バイト列を正規化して `r.Locate` で解き直し、次のすべてを確かめる。どれかが違えば `ErrRejected`（書き込まない。IMP-195 が `edit-rejected` で通知する）。
   - **ブロックの並び**（`Locations.Blocks`。構文木の順のブロックの種類）が変わらない
   - タスクの数、表の数と各表の形、コードブロック・Mermaid・PlantUML・WaveDrom のブロックの数、修飾できるブロックの数（`Texts`）、一番外側の注釈の数（`Comments`。`Blocks` に入らないので別に比べる。4.178.0）が変わらない
   - **書き換えたブロックの中身**（前置きを除き、LF にそろえたもの）が入力と一致し、言語指定が変わらない
   - **他のコードブロックと図の中身**が変わらない（位置ではなく中身を比べる。IMP-106 のセルと同じ）

**前置き**（FR-145。IMP-121 が求め、ここで使う）

- **中身の各行について、行の頭から中身の区間の始まりまでのバイト列を、その行の前置きとする。** goldmark の中身の行の区間は、引用の `> ` やリストの字下げの後ろから始まる（実測。実現性検討の付録 A.1）。
- **最初の空でない中身の行の前置きを、そのブロックの前置きとする**（4.78.0。1 行目が空の行だと、その前置きは末尾の空白の無い `>` になり、2 行目と違って `Locked` になっていた）。**中身の行が無いブロックと、空の行だけのブロックは、閉じの囲いの行の頭から囲いの文字の手前までを前置きとする**（開きの囲いの行は、リストの中ではリストの記号 `- ` を含み、前置きにすると項目が 2 つに割れる）。**閉じの囲いも無ければ、開きの囲いの行の頭から囲いの文字の手前までとし、そこに半角空白・タブ・`>` 以外の文字（リストの記号）があれば `Locked` とする**（4.78.0。UT-118 のケース 30・31、UT-222 のケース 17）。
- **次のどれかに当たるブロックは `Locked` とし、編集できないものとする**（FR-145。編集のボタンを淡色にし、ダブルクリックでは `code-locked` の警告を出す。IMP-264）。
  - 前置きがブロックの前置きと違う行がある。**ただし空の行は、前置きから末尾の半角空白とタブを除いたものと一致してもよい**（引用の中の `>` だけの行、リストの中の何も無い行。どちらもよく書かれ、書き込みの規則は上の 4 で決まっている）
  - 中身の行の区間がタブの途中から始まる（goldmark の `Segment.Padding` が 0 でない。番号付きリストの中でタブを使った場合など。実測）
  - **前置きを決められない**: 中身の行も閉じの囲いも無く、開きの囲いの行の頭から囲いの文字の手前までに、半角空白・タブ・`>` 以外の文字（リストの記号）がある（上の 2 つ目の箇条。UT-118 のケース 30。4.78.0 で決め、4.81.0 でこの一覧に書き写した）
- **書き換えの規則を、この 3 つ以上に手で増やさない。** 増やすほどパーサと食い違いうる（IMP-106 のセルの `\` の件と同じ）。食い違いは 9 の確かめが捕まえる。

**PlantUML ファイルの図**（FR-025, MD-086）

- `renderer.SplitPlantUML`（IMP-126）で図に分け、`plantuml:<n>` の図の `Span` を書き換える範囲とする。**`@start…` と `@end…` の行も編集欄に出し、書き換えられる**（図の名前を直せるように。FR-145）。前置きは無い。**`plantuml:` 以外の目印（`code:` / `mermaid:` / `wavedrom:`）と、番号が図の数以上の目印は `ErrRefNotFound`**（IMP-109 が `ErrStale` にする。4.105.0 で書き足した。UT-119 のケース 11）。
- 入力の改行は、ファイルの最初の改行コード（無ければ LF）にそろえる。
- **図の範囲が `@end…` の行の改行の手前で終わるとき（`Closed` が真）は、入力の末尾の改行をすべて除いて書く**（4.77.0。利用者の判断）。図の外に空行を足さず、下の確かめで拒まない。`@end…` の無い図（範囲がファイルの終わりまで）は、入力をそのまま書く。
- **確かめ**: 書き込んだ内容を `SplitPlantUML` で分け直し、**図の数が変わらない**こと（`@enduml` を消して 2 つの図がつながる、などを拒む）、書き換えた図の原文が書いた内容（上で末尾の改行を除いたもの）と一致すること（**比べるときは両方の末尾の改行を除く**——`@end…` を足す・消す書き込みでは、書いた後の図の範囲が改行の手前で終わるかが変わり、最後に `Enter` を押したかどうかで拒まれる。4.78.0。UT-119 のケース 26・27）、他の図の原文が変わらないことを確かめる。違えば `ErrRejected`。

**Mermaid ファイル**（FR-026, MD-087）**と WaveDrom ファイル**（FR-151, MD-091。4.131.0。下の `mermaid:0` を `wavedrom:0` と読み替え、同じ処理を使う。**WaveJSON も解かない**）

- 書き換える範囲はファイル全体（先頭の BOM を除く）であり、位置を求めない。編集欄には先頭の空行も含めて出す（MD-087 の 2。描画のときだけ除く）。**受け付ける目印は `mermaid:0` だけであり、それ以外（`mermaid:1` / `plantuml:` / `wavedrom:` / `code:`）は `ErrRefNotFound`**（IMP-109 が `ErrStale` にする。4.105.0 で書き足した。UT-119 のケース 21）。
- 入力の改行は、ファイルの最初の改行コード（無ければ LF）にそろえる。
- **確かめ**: 入力が空白だけなら `ErrRejected`（図が無くなる。MD-087 の 3）。**Mermaid の構文は解かない**（AR-031）。構文の誤りは描画のときに処理系が示す（FR-023）。

- **図のファイルも、IMP-106 の 1 と同じく正規化して位置の対応表を作り、不正なバイト列があれば `ErrNotEditable` とする**（4.77.0 で明記した。PlantUML ファイルの切り分け（IMP-126）は正規化後のテキストで行い、BOM と CR の分を生バイト列の位置へ戻す）。FR-140 はこの文書で編集モードを始めさせないが、書き込みの直前に読み直した内容で改めて確かめる（Markdown と同じ）。

- **取り消しの記録は、書き換えた範囲の前後の文字列になる**（IMP-108 の `Patch`）。コードブロックと図の書き換えでは、1 回の記録がそのブロックの大きさになり、**Mermaid ファイルと WaveDrom ファイルではファイル全体になる**（FR-144 の例外。NFR-020。上限は設けない）。
- 書き込みの指示は IMP-109 の `Check` と `Plan` を通る（鍵の照合と、把握している内容との一致）。
- **Markdown の中のブロックを書き換えて行数が変わるときは、`Plan` が `ShiftComments`（IMP-139）を続けて呼び、コメントの行番号を同じ書き込みに含める**（FR-145, FR-161。4.169.0）。`PlanCode` 自身はコメントを知らない。

### IMP-124: 修飾の書き込み **MUST**

FR-146 / FR-147 を実装する（4.75.0）。配置は `internal/document/editformat.go`（**差し込み位置の決め方は `editformatpos.go`**。400 行の目安（IMP-011）により分けた。4.87.0。**Patch へのまとめと解き直しての確かめ（下の手順の 8・9）は `editformatpatch.go`**。同じく 400 行の目安により分けた。4.94.0）。**書くのは `<del>` と決めた色の `<span>` を差し込む・取り除くことだけであり、既存の記法を組み立て直さない**（2.14 の IMPORTANT の 4）。見える文字とソースの対応は `renderer` が求める（IMP-123）。

```go
// FormatStyle は修飾の操作。Strike と Color のどちらか一方だけを使う。
type FormatStyle struct {
    Strike bool   // 取り消し線のトグル（FR-146）
    Color  string // 文字色の名前（FR-147。renderer.TextColors の名前か "default"）
}

// FormatOp はフロントエンドから届く修飾の指示（FR-146, FR-147。IMP-316）。
type FormatOp struct {
    Start, End int    // ブロックの見える文字の中の、Unicode の符号位置での位置（半開区間）
    Visible    string // そのブロックの見える文字の全体（照合用。IMP-123, IMP-266）
    Style      FormatStyle
}

// PlanFormat は ref のブロックの選んだ文字に修飾を付ける・外す Patch を返す。
// widened は、手書きの取り消し線を全体で外した（FR-146。IMP-195 が format-widened の警告を出す）。
func PlanFormat(r *renderer.Renderer, raw []byte, ref Ref, op FormatOp) (p Patch, changed, widened bool, err error)
```

**読み取るもの**（選んだ文字が取り消し線か、何色か。FR-146, FR-147）

| 種類 | MarkView の形（一部だけ外す・替えるもできる） | 手書きのもの（全体を外すことだけできる） |
| --- | --- | --- |
| 取り消し線 | `<del>…</del>` | `~~…~~` / `~…~`（goldmark の `Strikethrough`）、`<s>…</s>`、`<strike>…</strike>` |
| 文字色 | `<span style="color: <一覧の値>">…</span>`（`style` が `color` の宣言 1 つだけで、値が `renderer.TextColors` の **Light の値**であるもの。サニタイズが通す揺れ（大文字と小文字・コロンの後の空白の有無・末尾の `;`。`!important` は含めない）を含む。手で書いたものも同じに扱う。判定は IMP-116・IMP-123 と同じ `ColorOfStyle`。FR-147。4.105.0 で IMP-123 にそろえた） | 無い（一覧に無い色・他の `style` はサニタイズで落ちる。色として読まない） |

- **生 HTML のタグの対は、同じブロックの中で開きと閉じがそろっているものだけを読む**（goldmark は生 HTML のタグを入れ子にせず、兄弟の `RawHTML` として並べる。実測）。対の見つけ方は IMP-123 の `Inlines`。

**手順**（順序を固定する）

1. IMP-106 の 1 と同じく正規化し、位置の対応表を作る。不正なバイト列があれば `ErrNotEditable`。
2. `r.Visible`（IMP-123）でブロックの見える文字を求める。**`op.Visible` と 1 文字でも違えば `ErrRefNotFound`**（IMP-109 が `ErrStale` にする。FR-146 の「古い指示として扱う」）。`Start` / `End` が範囲の外、または `Start >= End` なら `ErrRefNotFound`。**`Style` が「`Strike` が真で `Color` が空」か「`Strike` が偽で `Color` が `TextColors` の名前か `default`」のどちらでもなければ `ErrRefNotFound`**（フロントエンドが送るのはこの 2 つの形だけであり、ほかは信じない指示である。通知しない。IMP-300。4.76.0）。
3. **選択を整える**（FR-146）: 両端の空白を除く（除いて空になれば `changed` が偽）。インラインコード・数式・画像・脚注の参照・絵文字・自動リンクの一部だけにかかっていたら、その部品（`Atoms`）の全体まで広げる。**ただし脚注の戻りリンク（ソースに無い 2 文字。IMP-123）にかかっていたら、広げずに選択から外し、改めて両端の空白を除く**（外して空になれば `changed` が偽。4.78.0。利用者の判断。UT-120 のケース 23）。
4. **境界ごとに分ける**: 選択を、太字・斜体・取り消し線・リンク・既存のタグの対など、**インラインの要素の境界**で区切り、同じ要素の中に収まる「区間」の並びにする。差し込みは区間ごとに行うので、タグが既存の要素の境界をまたがない。**区間が太字・斜体・取り消し線・リンクの中身の全体と一致するときは、その要素の外側に差し込む**（`日本語<del>**重要**</del>です`。FR-146。日本語に接した区切り記号の内側にタグを置くと、太字などが効かなくなる）。**この取り消し線には MarkView の形の `<del>` も含め、色の `<span>` は含めない**——`<del>` の中身の全体に色を付けると `<span style="color: …"><del>…</del></span>`、色の `span` の中身の全体に取り消し線を付けても `<span style="color: …"><del>…</del></span>` になり、**入れ子の順が操作の順に関わらず「色が外、取り消し線が内」にそろう**（4.80.0。利用者の判断。UT-120 のケース 24・25）。**境界を作るのは、インラインコードと画像以外の要素である**（部品は 3 で全体まで広げてあり、区間の内側に丸ごと入る。`` <del>`code` と</del>文字 ``。UT-120 のケース 9）。**区間の端が部品のときは、その記号の外側に差し込む**——インラインコードのバッククォートと、**角括弧の自動リンクの `<` と `>`**（IMP-123 は自動リンクの中の文字だけに区間を付ける。内側に差し込むと自動リンクでなくなる。UT-120 のケース 26。4.87.0）。**改行で終わる区間の閉じは、次の行の前置き（引用の `> ` やリストの字下げ）の後ろに置く**——行の頭に置くとその行が前置きを失って遅延継続行になり（`>` が文字になる）、改行の手前に置くと改行が取り消し線の外に出る（UT-120 のケース 28。P24 の独立したレビューの指摘。4.87.0）。
5. **取り消し線**（`Strike`）: **選択（3 で整えたもの）の文字**（空白を除く）が**すべて取り消し線なら外し、そうでなければ付ける**（トグル。FR-146）。**判定は選択の全体で行い、差し込みは区間ごとに行う**（区間ごとに判定すると、一部が取り消し線の選択で、取り消し線の区間を外し、ほかに付けることになる。4.76.0）。
   - **付ける**: 取り消し線でない区間の両端に `<del>` と `</del>` を差し込む。既に取り消し線の区間は何もしない。
   - **外す（MarkView の形）**: 区間が `<del>` の中身の全体ならタグを取り除く。一部なら、区間の前に `</del>`、後ろに `<del>` を差し込んで分ける。**区間が `<del>` の先頭や末尾に接しているときは、空のタグを作らないよう、元のタグを取り除いて区間の反対側に差し込み直す。**
   - **外す（手書き）**: その取り消し線の**全体**の記号・タグを取り除く（記法を書き換えない）。選んだ範囲より広く外れたら `widened` を真にする（FR-146）。
6. **文字色**（`Color`）: 一覧の名前ならその色にし、`default` なら色を外す（FR-147）。
   - **付ける**: 色の無い区間の両端に `<span style="color: #xxxxxx">` と `</span>` を差し込む。**書く形を 1 つに固定する**（コロンの後に半角空白 1 つ、小文字の 16 進。値は一覧の Light の値）。
   - **替える・外す（MarkView の形の `span` の中）**: 区間が中身の全体なら、`style` の値を決めた形で書き直す（**ほかの属性は残す**。書き直すのは名前が `style` の属性であり、`data-style` のような名前や、ほかの属性の値の中の `style=` ではない——属性を頭から順に読む。外すときはタグを取り除く。UT-120 のケース 14・27。4.87.0）。一部なら、取り消し線と同じく閉じタグと開きタグを差し込んで分ける（端に接するときはタグを動かす）。
7. **分けられない場合**: 区間と、外したい（替えたい）タグの間に別の要素がある（`<del>あ**いう**え</del>` の「う」だけを外す。`</del>` を `**` の内側に置くと入れ子が壊れる）とき、**取り消し線と、色を外す操作は `ErrCannotFormat`**（書き込まない）。**色を替えるときだけは、区間を新しい `span` で囲む入れ子で替える**（内側の色が勝つ。FR-147）。**日本語に接した太字などの一部だけを選んだとき**（内側に差し込むと太字が効かなくなる）も、9 の確かめで `ErrCannotFormat` になる。
8. **差し込み・取り除きを 1 つの `Patch` にまとめる**（最初の変更から最後の変更まで）。その間のバイト列は変えない。何も変えない（同じ色を選ぶ・色の無い文字に `default` を選ぶ）なら `changed` を偽にする（FR-143 の「内容が変わらない書き込みはしない」）。
9. **確かめ**（FR-143）: `Patch` を適用した生バイト列を正規化して解き直し、次のすべてを確かめる。どれかが違えば `ErrCannotFormat`（IMP-195 が `format-rejected` で通知する）。
   - ブロックの並び（`Locations.Blocks`）と、タスク・表・コードブロック・図・修飾できるブロック・一番外側の注釈の数が変わらない
   - **そのブロックの見える文字が 1 文字も変わらない**
   - そのブロックの**インラインの要素の並び**（太字・斜体・リンク・コード・画像など。MarkView の形の `<del>` と `<span>` を除く）と、**ハード改行の数**が変わらない——**太字などの記号の組み合わせが変わる**のを捕まえる（`**重要**と**重要**` の `要` に取り消し線を付けると、閉じの `**` の直前が `>` になって対にならず、2 つの太字が 1 つの外側の太字に組み替わる。見える文字は同じままなので、2 番目では捕まらない。UT-121 のケース 14）。**日本語に接した太字の記号が対にならず文字として現れる場合は、見える文字が変わり、2 番目でも捕まる**（UT-121 のケース 11・13。4.87.0 で直した。それまでは「見える文字は同じまま」と書いていたが、実測では `**` が文字として現れる）
   - **選んだ文字の取り消し線と色が意図どおりで、選んでいない文字の取り消し線と色が変わらない**
   - **手書きの取り消し線を全体で外したとき（5）は、外れた範囲の全体を「選んだ文字」とみなし、外した取り消し線（`~~` / `~` / `<s>` / `<strike>`）をインラインの要素の並びの比べから除く**（4.78.0。除かないと、並びが変わり選んでいない文字の取り消し線も変わるため、手書きの取り消し線を一度も外せない。下の例の `~~あいう~~`。FR-143, FR-146）

**例**（`<red>` は `<span style="color: #d1242f">`、`<blue>` は `<span style="color: #0969da">` の略。実現性検討の 7.6 で、MarkView の変換器で解き直して確かめたもの）

| 元のソース | 選んだ文字 | 操作 | 書き込み後 |
| --- | --- | --- | --- |
| `今日は会議です` | 会議 | 取り消し線 | `今日は<del>会議</del>です` |
| `**重要**な点` | 要な | 取り消し線 | `**重<del>要</del>**<del>な</del>点` |
| `<del>あいう</del>` | い | 取り消し線（外す） | `<del>あ</del>い<del>う</del>` |
| `<del>あいう</del>` | あ | 取り消し線（外す） | `あ<del>いう</del>` |
| `~~あいう~~` | い | 取り消し線（外す） | `あいう`（`widened`） |
| `<red>赤い文字</span>` | 文字 | 青 | `<red>赤い</span><blue>文字</span>` |
| `<red>赤い文字</span>` | 赤い | `default` | `赤い<red>文字</span>` |
| `` `code` と文字 `` | de と | 取り消し線 | `` <del>`code` と</del>文字 `` |
| `日本語**重要**です` | 重要 | 取り消し線 | `日本語<del>**重要**</del>です`（外側に差し込む） |
| `<del>項目</del>` | 項目 | 紫 | `<span style="color: #8250df"><del>項目</del></span>`（`<del>` の外側に差し込む。4.80.0。利用者の判断） |
| `<red>赤い</span>` | 赤い | 取り消し線 | `<red><del>赤い</del></span>`（色の `span` の内側に差し込む。4.80.0） |

- **取り消し線を付けた直後に続けて色を付けられるよう、書き込みは見える文字を変えない**（9 の 2 番目）。フロントエンドは再描画の後に同じ目印・同じ位置で選択を当て直す（IMP-265）。
- **目印の番号は変わらない。** 差し込むのはインラインのタグだけで、ブロックの数と種類は変わらない（9 の 1 番目）。自分の書き込みの直後の再描画で、それより前の描画の指示を有効なまま保てる（FR-143）。

### IMP-139: コメントの読み書き **MUST**

FR-160 / FR-161 / FR-162 / MD-093 / AR-031 を実装する（4.169.0。途中にあるコメントとまとめ直しは 4.170.0）。配置は `internal/document` の `commentformat.go`（読み取りと書く形）・`comment.go`（付ける・直す・消す）・`commentmove.go`（取り除き方・まとめ直し・すべて削除。4.170.0）・`commentshift.go`（行番号のずらし）・`commentsession.go`（IMP-109 のコメントの分）と、`internal/renderer/commentblocks.go`（注釈の位置）。**ファイルにも Wails にも触れない**（読み書きは IMP-199）。

```go
// AnchorKind は、コメントが何を手掛かりに位置を決めるか（MD-093 の表）。
type AnchorKind string

const (
    AnchorNone AnchorKind = ""     // 行番号だけ（1 つ目の形）
    AnchorText AnchorKind = "text" // 選んだ文字（2 つ目と 3 つ目の形）
    AnchorLine AnchorKind = "line" // 行の頭の文字（4 つ目の形。行全体へのコメント）
)

// Comment はコメント 1 つ。文字はどれもエスケープを解いたもの、改行は LF。
type Comment struct {
    Line   int        // 書いてある行番号（1 起点）
    Kind   AnchorKind
    Before string     // AnchorText: 見分けるための前の文字（無ければ空）
    Quote  string     // AnchorText: 選んだ文字 / AnchorLine: 行の頭の文字
    After  string     // AnchorText: 見分けるための後の文字（無ければ空）
    Text   string     // コメントの文
    Color  CommentColor // 色（FR-163。4.186.0）。ゼロ値は黄
    Done   bool         // 完了したか（同上）
}

// CommentColor はコメントの色（FR-163, MD-093。4.186.0）。値は、黄のほかはファイルに書く語と同じ。
type CommentColor string

const (
    ColorYellow CommentColor = "" // ゼロ値。ファイルには "yellow" と書く（4.317.0）
    ColorRed    CommentColor = "red"
    ColorBlue   CommentColor = "blue"
    ColorGreen  CommentColor = "green"
    ColorGray   CommentColor = "gray" // FYI（4.317.0）
)

const (
    MaxQuote   = 200 // 控える文字（FR-161）。符号位置の数
    MaxContext = 40  // 前後の文字の、それぞれの上限
)

// ParseComments は、正規化後のテキストと注釈のブロック（renderer の CommentBlocks）から、コメントを読む。
// 形の合わないものは飛ばす（MD-093 の「読み方」の 2。4.170.0）。順はファイルに書かれた順。
// at[i] は、list[i] が blocks.Items の何番目か。
func ParseComments(text []byte, blocks renderer.CommentBlocks) (list []Comment, at []int)

// Encode は c を MD-093 の形の注釈にする。newline は文の改行に使う改行コード。
func (c Comment) Encode(newline string) string

func PlanAddComment(r *renderer.Renderer, raw []byte, c Comment) (Change, error)
func PlanUpdateComment(r *renderer.Renderer, raw []byte, index int, c Comment) (ch Change, changed bool, err error)
func PlanDeleteComment(r *renderer.Renderer, raw []byte, index int) (Change, error)

// PlanMoveComments は、途中のコメントを末尾へ移し、すべての行番号を書き直す（FR-162。4.170.0）。
// lines は一覧の順に、いま●が出ている行の番号（書く前の内容での行）。moved は移した数。
func PlanMoveComments(r *renderer.Renderer, raw []byte, lines []int) (ch Change, moved int, changed bool, err error)

// PlanDeleteAllComments は、すべてのコメントを取り除く（FR-162。4.170.0）。n は消した数。
// onlyDone が真なら、完了したものだけを取り除く（FR-163。4.186.0）。
func PlanDeleteAllComments(r *renderer.Renderer, raw []byte, onlyDone bool) (ch Change, n int, err error)

// PlanMarkComment は、index のコメントの色と完了の印だけを書き換える（FR-163。4.186.0）。
// 印が今と同じなら changed は偽。
func PlanMarkComment(r *renderer.Renderer, raw []byte, index int, color CommentColor, done bool) (ch Change, changed bool, err error)

// Reflows は、ch を当てると本文の行番号が動くか（Entry.Reflow。IMP-108。4.170.0）。
// 行数が変わる Patch の後ろに、本文（空白と、末尾に続けて並ぶ注釈のほかのもの）があれば真。
// 末尾の最後のコメントと一緒に直前の空行を取り除くときは、後ろに本文が無いので偽。
func (ch Change) Reflows(raw []byte, blocks renderer.CommentBlocks) bool

// ShiftComments は、コードブロックの書き換え p（IMP-122）で行数が変わるとき、
// コメントの行番号を直す Patch を足した Change を返す。変わらなければ p だけ。
func ShiftComments(r *renderer.Renderer, raw []byte, p Patch) (Change, error)
```

**注釈の位置**（`renderer` の側。`Result.Comments` と `Locations.Comments`。4.170.0 で、末尾のものだけ（`TailComments`）から全部に改めた）

```go
// CommentBlock は、文書の一番外側に単独で置かれた注釈のブロック 1 つ。形（MD-093）は見ない。
type CommentBlock struct {
    Span      Span // 行の頭から、行末の改行の手前まで
    AfterList bool // 前にある、注釈でない直近のブロックがリストか（取り除き方の 2）
}

// CommentBlocks は、注釈のブロックをファイルに書かれた順に持つ。
// Items[Tail:] は、ファイルの最後まで続けて並ぶもの（形の合わない注釈も含む）。無ければ Tail == len(Items)。
type CommentBlocks struct {
    Items []CommentBlock
    Tail  int
}
```

1. 構文木の文書の子のうち、`HTMLBlock` で、ソースの中身（前後の空白を除く。**空白とみなすのは MD-093 の 5 つだけ**で、全角の空白と NBSP は除かない——どちらも画面に 1 行分の高さで出る。2 の「空白だけ」も同じ。4.178.0）が `<!--` で始まり `-->` で終わり、その間に `-->` を含まないものを、前から順に集める。**`<!-->` と `<!--->` は集めない**——始まりの `<!--` と終わりの `-->` が重なっており、間を切り出すと範囲が逆になる（確かめずに切ると panic し、その 1 行があるだけで文書が開けなくなる。4.172.0）。**一番外側の子だけを見る**ので、リスト・引用・コードブロックの中のものは入らない。
2. `Tail` は後ろから求める。**集めたブロックの間と、最後のブロックの後ろのソースが、空白だけである所まで**を末尾の並びとする。脚注の定義は末尾の一覧へ移され、ソースの末尾にあっても構文木のその場所の並びに現れないため、**構文木の並びではなくソースで確かめる**（リンク参照の定義は、goldmark v1.8.5 では文書の子のノードとして残る。4.172.0 で直した）。
3. 範囲は、正規化後のテキストの上の位置（前処理のずれを足したもの。IMP-121）とする。

- **`Render` と `Locate` は、同じ関数でこれを求める**（IMP-121 の「2 か所に書かない」）。
- **`Locations.Blocks` には、集めたブロックを含めない**——コメントを付ける・消す・移す書き込みの前後で、本文のブロックの並びだけを比べられるようにする。
- **注釈のブロックには、末尾の並びにも途中のものにも、行番号の目印（IMP-129 の `span.line-mark`）を付けない**（途中のものは 4.171.0。IMP-129）。画面に何も出ないブロックであり、付けると、脚注の一覧のある文書で、末尾の注釈の番号が脚注の位置に出る。**このため、末尾のコメントを足しても引いても、`Render` の `HTML` は、ブロックの間の空白を除いて同じになる**（脚注のある文書では、注釈の改行が脚注の一覧の前に 1 つ残る。見え方は変わらない）（本文を描き直さなくてよい根拠。FR-161。単体テストで見る。**TOML の Front Matter がある文書でも成り立つ**——生 HTML の有無で画像の URL が変わらないようにしたため。IMP-118。4.171.0）。途中の注釈を取り除くと後ろの行番号が動くので、描き直す（FR-161）。

**読み取り**

- 注釈 1 つの中身（`<!--` と `-->` の間）を、先頭から `半角空白 1 つ・L・10 進の数・（半角空白 1 つ・[ 印 ]）・（半角空白 1 つ・引用）・:・半角空白 1 つ・文・半角空白 1 つ` の順に読む。**正規表現 1 本で済ませず、引用の中の `\` を 1 文字ずつ読む**——`"` と `[ ]` の区切りかどうかは `\` の有無で決まる。どれかが違えば「形が合わない」。
- 行番号は 1 以上で `int` に収まるものだけを受け付ける。
- **印（`[ ]`。MD-093。4.186.0）は、行番号と半角空白 1 つのすぐ後ろが `[` のときだけ読む。** 最初の `]` までを `,` で分け、それぞれの前後の空白（MD-093 の 5 つ）を除き、ASCII の大文字を小文字にしてから、`red` / `yellow` / `blue` / `green` / `gray`（4.317.0）/ `done` のどれかと比べる。知らない語・空の語・色が 2 つ以上・`done` が 2 つ以上なら「形が合わない」。**`[ ]` の中に改行があるものも同じ**（4.187.0。印だけを変える書き換えで、行数が変わらないようにするため）。`commentmark.go` に置く（読み取りと書く形の両方。`commentformat.go` を 400 行の目安に収めるため）。
- **引用の中の `\` は、`"`・`\`・`[`・`]` の前にあるときだけ印として読む**（ほかの文字の前のものは、書かれたままの文字。4.178.0）。文が空白だけのものも、形が合わないとする。
- 引用の中に、エスケープしていない `[` と `]` が 1 組あれば `AnchorText` で前後を分け、無くて最後が `…` なら `AnchorLine`（`…` を除く）、どちらでもなければ `AnchorText`。**組が崩れているものは形が合わないとする。** 中身が空の引用も同じ。
- `&gt;` / `&amp;` を解くのは、**自分が書いた形（`-->` と `--!>` の `>`、`&gt;` / `&amp;` の `&`）だけ**とする。順は `&gt;` → `>`（直前が `--` か `--!` のときだけ）、`&amp;gt;` → `&gt;`、`&amp;amp;` → `&amp;`。手で書いた `&lt;` などは文字のまま残す。

**書く形**（`Encode`）

- **印はいつも書く**（4.317.0。MD-093。それまでは、黄で未完了なら書かなかった）。色、完了なら `done` の順に、` [yellow]` / ` [red]` / ` [gray, done]` の形で、行番号のすぐ後ろに書く。**黄（空文字）は `yellow` と書く。**
- MD-093 の表のとおり。`AnchorText` で前後が空でも、`Quote` が `…` で終わるときは `"[…]"` の形にする。
- **書いたものを読み直すと同じ `Comment` になる**（往復。単体テストで見る。実現性検討の試作で 8 通りの中身を確かめた）。
- 文の前後の空白と空行を除き、文の中の改行を `newline` に置き換える。除いた後に空になれば `ErrBadComment`（フロントエンドは空では送らない）。

**付ける・直す・消す**

1. `raw` を IMP-106 の 1 と同じく正規化し、位置の対応表を作る。不正なバイト列があれば `ErrNotEditable`。
2. `r.Locate` で `Comments` を得て、`ParseComments` で今の一覧を読む。
3. `Change` を作る。
   - **付ける**: ファイルの最後に足す。最後の改行コード（無ければ LF）を `newline` とし、**ファイルがコメントで終わっていなければ**（末尾の並びが無いか、その最後が形の合わない注釈。4.170.0）、末尾が改行で終わるように改行を足し、空行で終わっていなければさらに改行を 1 つ足してから、注釈と改行を書く。**終わっていれば**、そのコメントの行の次から、注釈と改行を書く（間に空行を置かない。**最後のコメントの後ろに元からあった空行は、足した注釈の後ろにそのまま残す**——書き換える箇所のほかを変えない。FR-143。最後のコメントの行が改行で終わっていなければ、改行を足してから書く。4.171.0 で書き直した）。**空のファイルには、注釈と改行だけを書く**（4.178.0）。**4 の確かめに通らなければ、空行を足さない形でもう一度作り、確かめ直す**（4.189.0。[BUG-132](../bugs/2026-12-26-bug-132-comment-refused-list-code.md)。MD-093 の「置き場所」の 5）——リストの項目の中の閉じていないコードブロックでは、空行がコードの中身になる
   - **直す**: `index` のコメントの範囲だけを置き換える。書く内容が同じなら `changed` を偽にする（文は、前後の空白を除いて比べる。手で書いた余分な空白だけを直しに行かない。4.178.0）
   - **消す**: `index` のコメントを、下の「取り除き方」で取り除く
   - **直す・消すで行数が変わるときは、その下を指しているコメントの行番号を、同じ `Change` で直す**（下の「行番号のずらし」。4.170.0）。**直したコメント自身も、渡された番号（書く前の内容での行）が下を指していれば同じに直す**（FR-161。4.178.0。それまでは「ほかのコメント」だけと書いていた）
   - `index` が一覧の外なら `ErrBadComment`（一覧の版の照合を通った後なので、通常は起きない）
   - 控える文字が `MaxQuote` / `MaxContext` を超える・行番号が 1 より小さいか文書の行数を超えるものは `ErrBadComment`。**種類（`Kind`）と控えた文字が合わないもの（`AnchorText` / `AnchorLine` で `Quote` が空・`AnchorNone` で控えた文字がある・`AnchorLine` に前後の文字がある・知らない種類）も同じ**（4.178.0。書けば、別の形として読まれる）。**直すとき（`PlanUpdateComment`）は、行番号と控えた文字が今のコメントと同じなら、この検査も下の空白の詰め直しもしない**（元の文字が見つからないものは、そのまま残して文だけを直すため。FR-161。4.171.0・4.178.0）。**続く空白は半角空白 1 つに詰めてから書く**（空白とみなすのは MD-093 の 5 つだけ。`unicode.IsSpace` と `strings.Fields` は全角の空白と NBSP も空白とみなすので使わない。4.171.0）
4. **確かめ**（FR-161。FR-143 の確かめのコメント版）: `Change` を当てた内容を `r.Locate` で解き直し、次をすべて満たさなければ **`ErrNoCommentPlace`** とする。
   - **`Digest` が書く前と同じ**（本文のブロックの種類・深さ・中身が変わらない。IMP-121。4.178.0。それまでは種類の並び（`Blocks`）だけで、見落とす形があった）。**比較だけに頼って「取り除き方」の 2 を省かない**——落ちたときの落とし先（すべてを `<!-- -->` に替える）では、要らない所にも残る
   - **読み直した一覧が、書こうとした一覧と同じ**（数・順・中身。**閉じていないコードブロックの中に入ると、一覧に現れない**）
   - **`OpenComment` が真の文書では、`Render` の `HTML` も、空白だけの行を除いて同じ**（4.178.0）。画面では、閉じていない注釈の続きとして後ろの本文が消えており、コメントの `-->` の有無で、消える範囲が変わる。**ほかの文書では描かない**——描くのは解き直すのの 4 倍ほどかかり、1 MB の文書で 1 秒近くになる（NFR-012）。**行番号の目印（IMP-129）を付けて描き、番号の数字だけを除いて比べる**（4.189.0。[BUG-133](../bugs/2026-12-26-bug-133-line-mark-lost-after-comment.md)）——コメントを取り除いた後、次の注釈の `-->` が代わりに閉じると、その前に書いた目印だけが注釈の中に入って消える。見える文字だけの比較では気づけない

**取り除き方**（`commentmove.go`。MD-093 の表。4.170.0）

- 消す・まとめ直す・すべて消すの 3 つが、同じ関数を使う。取り除くものの印（`blocks.Items` ごとの真偽）を受け取り、間が空白だけのものをひとまとまりにして、まとまりごとに MD-093 の表の 1〜3 を上から当てはめる。
  - 1 の「ファイルの末尾」は、まとまりの後ろが空白だけであること。直前の空行は、あれば 1 つだけ取り除く。
  - 2 の「次の行」は、まとまりの後ろの、空行でない最初の行。**空白かタブで始まるか、リストの記号（`-` `*` `+`、または 1〜9 桁の数字と `.` か `)`。後ろが空白か行末）で始まり `AfterList` が真**なら、まとまりを `<!-- -->` の 1 行に替える。まとまりの前に何も無ければ（文書の頭か Front Matter の直後。`Locations.Body` から後ろが空白だけ）、2 は当てはめない。
  - **3 で取り除く空行は、後ろのものとする**（前後がどちらも空行のとき。MD-093。4.172.0）。
  - 3 で空行を残すかどうかは、まとまりの直前の行と直後の行だけで決める。どちらかが残る注釈の行なら、空行を残さない。**文書の頭では、直前が空行のものとして扱う**（4.178.0）。
  - **1 行に替えるとき（`<!-- -->` も、残す空行も）は、行末の改行に触れない**（まとまりの最後の行のものを残す。改行コードを決め直さない。4.178.0）。
  - **取り除いた所の前が CR だけの改行で、後ろが LF なら、どの形でも `<!-- -->` の 1 行に替える**（4.178.0。改行コードの混ざった文書だけで起きる。1 つの CRLF につながると、行が 1 つ減るのに改行の数は変わらず、描き直さない）。
- 取り除いた後の確かめ（上の 4）に通らなければ、**取り除くものをすべて `<!-- -->` に替えて、もう一度確かめる**。中身の無い注釈は、どのブロックの間にあっても見え方を変えない（試作の 2,597 通りで 0 通り）。それでも通らなければ `ErrNoCommentPlace`。

**まとめ直し**（`PlanMoveComments`。FR-162。4.170.0）

1. `lines` の数が一覧と違う・1 より小さい・文書の行数を超えるものがあれば `ErrBadComment`。
2. **ファイルの最後まで、形の合うコメントだけが続いている部分**を、動かさないもの（末尾の並び）とする。それより前のコメントを、動かすものとする。
3. 動かすものが無ければ、行番号が `lines` と違うコメントの数字と、**色の書かれていないコメントの印**（下の「色の書き足し」。4.317.0）だけを直す。どちらも無ければ `changed` を偽にする。
4. あれば、動かすものを「取り除き方」で取り除き、**動かさないものの先頭の直前に、書かれていた順に入れる**。動かさないものが無ければ、ファイルの末尾に「付ける」と同じ決まり（空行を挟み、通らなければ挟まない。4.189.0）で足す。**注釈の原文のバイト列をそのまま移し、替えるのは行番号の数字と、色の書かれていないものの印（4.317.0）だけとする**——組み立て直すと、手で書いたものの中身が変わりうる。**行の頭の空白だけは移さない**（MD-093 の「置き場所」の 4。4.178.0。字下げしたまま移すと、リストで終わる文書でリストの中へ入り、確かめに通らずに `ErrNoCommentPlace` になっていた。実装の途中で、でたらめに組み立てた文書に操作を当てて見つけた）。
5. 書く行番号は、`lines` の値から、その行より上で減った行の数を引いたもの（残した `<!-- -->` と空行は引かない）。**取り除く行そのものを指していれば、その下の最初に残る行**（無ければ、最後に残る行）とする（まとまりを 1 行に替えたときは、まとまりの最初の行が、その残した 1 行に当たる。4.178.0）。
6. 確かめ（上の 4）を行う。一覧は、数・順・文・控えた文字・色・完了が書く前と同じで、行番号だけが 5 のとおりであること（印を書き足しても、読んだ値は変わらない）。**一番外側の閉じていないコードブロックで終わる文書では、ここで `ErrNoCommentPlace` になる**（何も書かない）。**試す順は、空行を挟む形で「取り除き方」の 2 通り（決まりどおり・すべて `<!-- -->`）、次に空行を挟まない形で同じ 2 通りとする**（4.189.0）。

**色の書き足し**（FR-162, MD-093。4.317.0）: まとめ直しでは、**ファイルに色の語が書かれていないコメント**（`[ ]` の無いものと、`[done]` だけのもの）の印を、「書く形」の印（`[yellow]` / `[yellow, done]`）に替える。替える範囲は、下の「色と完了だけを変える」と同じ関数で求める。**書かれているかは、`Comment` の値では分からない**（読むと黄になる）ので、注釈の原文の印の所で見る。色の語があるものの印は、大文字や語の順が違っても触らない。**行番号のずらし（`ShiftComments`）と、ほかのコメントを付ける・直す・消すときには、書き足さない。**

**すべて削除**（`PlanDeleteAllComments`。FR-162。4.170.0）: すべてのコメントを「取り除き方」で取り除く。形の合わない注釈は残す。一覧が空なら `changed` が偽と同じに扱う（`n` が 0）。

**色と完了だけを変える**（`PlanMarkComment`。FR-163。4.186.0）

- `index` のコメントの注釈の中で、**行番号の数字の直後から、引用か `:` の手前まで**を、新しい印（上の「書く形」）に置き換える。**行番号・控えた文字・文のバイト列には触らない**——手で書いた余分な空白を直しに行かず、控えた文字の取り直しもしない（元の文字が見つからないものでも、そのまま印を変えられる）。
- 行数は変わらないので、本文を描き直さない（`Reflows` は偽）。書く前の確かめ（上の 4）は同じに行う。
- 色が知らない値なら `ErrBadComment`。**付けるとき・直すとき（`PlanAddComment` / `PlanUpdateComment`）も同じ**（4.187.0。書けば、MarkView のコメントとして読めないものになる）。

**完了したものをすべて削除**（`PlanDeleteAllComments` の `onlyDone`。FR-163。4.186.0）: 完了したコメントだけに印を付けて「取り除き方」へ渡す。残るコメントの行番号は、「消す」と同じ決まりで直す。確かめの一覧は、残るコメントの数・順・中身が同じであること。

**付ける・直すと、印**（4.186.0）: `PlanAddComment` は渡された色で書き、完了はいつも偽で書く（渡されたものは見ない）。`PlanUpdateComment` は渡された色で書き、**完了は今のコメントのものを保つ**（FR-163）。行番号のずらしは数字だけを書き換えるので、印は変わらない。まとめ直しでは、色の書かれていないものにだけ書き足す（4.317.0）。

**行番号のずらし**（`ShiftComments` と、途中のコメントを直す・消すとき。FR-145, FR-161）

- `p.Old` と `p.New` の行数（LF / CRLF / CR を 1 つと数える）の差を求め、0 なら `p` だけを返す。
- 一覧のコメントのうち、行番号が **`p` の範囲の最後の行より大きいもの**に差を足す。**範囲の中の行を指すもの**は、新しい範囲の最後の行を超えたときだけ、最後の行に直す。**コメントを取り除くとき（消す）は、取り除く行を指すものを、「まとめ直し」の 5 と同じく、その下の最初に残る行（無ければ、最後に残る行）に直す**（新しい範囲に行が残らず、「最後の行」が決まらないため。4.172.0）。どちらも**行番号の数字だけ**を書き換える（控えた文字も文も触らない）。
- **`p` が行の途中から始まるとき（中身の無いコードブロックが改行なしで終わる文書。IMP-122 の 4）は、その行も範囲に数える**（4.178.0。数えないと、動いていない囲いの行を指す番号まで動く）。**足すと `int` に収まらない番号は変えない**（手で書いた極端なもの。あふれると確かめで拒まれ、その文書のコードブロックの行を増やせなくなる。4.178.0）。
- **書かれている行番号が実際の行とずれているコメント**（外部のエディタで動いた後のもの）も、書かれている番号で判断する——どのみち位置は控えた文字で決まる（FR-160）。
- `PlanCode` の確かめ（IMP-122 の 9）は `p` だけを当てた内容で行う。**ずらした後の内容は、一覧の数と文が変わらないことだけを確かめる。**

- **コメントを読むのは Markdown だけである**（FR-160）。図のファイルと画像ファイルでは、`document` の `Comments` を空スライスにし、`renderer` の `CommentBlocks` を求めない。

## 11.3 renderer パッケージ（IMP-110 系）

責務: goldmark パイプラインの構築と実行。Markdown → サニタイズ済み HTML への変換と、見出しの抽出。**図のファイルと画像ファイルの変換**（IMP-126〜IMP-128）と、**編集モードのための位置と見える文字の対応付け**（IMP-121, IMP-123）。

### IMP-110: 型定義 **MUST**

```go
package renderer

type Heading struct {
    Level int    `json:"level"` // 1..6
    Text  string `json:"text"`  // インライン記法を除去したプレーンテキスト
    ID    string `json:"id"`    // 見出しの id 属性の値。user-content- 付き（MD-021, AR-053）
}

type Result struct {
    HTML          string
    Headings      []Heading
    NeedsMermaid  bool
    NeedsWaveDrom bool // 4.131.0
    NeedsKaTeX    bool
    NeedsPlantUML bool // AR-021, MD-085
    NoDiagrams    bool // 図のファイルで、図が 1 つも無い（IMP-126, IMP-127。FR-025, FR-026）
    Comments      CommentBlocks // 文書の一番外側に単独で置かれた注釈（IMP-139。Markdown だけ。4.169.0。末尾だけでなく全部にしたのは 4.170.0）
}

// Options は変換の指定（4.75.0 で位置引数から改めた）。
type Options struct {
    BaseDir  string // 相対パス解決の基準ディレクトリ（表示中ファイルのディレクトリ。AR-042）
    RefKey   string // 目印の鍵（IMP-120）。空文字なら目印を付けない
    TextRefs bool   // 修飾の目印（text:<n>）も付けるか（IMP-120。編集モードの間だけ真）
}

type Renderer struct {
    md       goldmark.Markdown
    policy   *bluemonday.Policy
}

func New() *Renderer

// Render は Markdown を変換する。
func (r *Renderer) Render(source []byte, opts Options) (Result, error)

// 図のファイルと画像ファイルの変換（4.75.0。FR-025〜FR-027）。
func (r *Renderer) RenderPlantUMLFile(source []byte, opts Options) (Result, error) // IMP-126
func (r *Renderer) RenderMermaidFile(source []byte, opts Options) (Result, error)  // IMP-127
func (r *Renderer) RenderWaveDromFile(source []byte, opts Options) (Result, error) // IMP-127（4.131.0）
func (r *Renderer) RenderImageFile(path, version string) (Result, error)          // IMP-128

// Locate は変換を行わずに構文木だけを作り、書き換え位置を返す（IMP-121）。
func (r *Renderer) Locate(source []byte) (Locations, error)

// Visible は修飾するブロックの見える文字と、ソースとの対応を返す（IMP-123）。
func (r *Renderer) Visible(source []byte, target TextTarget) (*TextBlock, error)
```

- `Renderer` は状態を持たず、複数のゴルーチンから同時に `Render` / `Locate` を呼べる（IMP-024）。
- **`Result.Headings` は、見出しが無いときも空スライスとし、nil にしない**（4.105.0 で固定した。UT-203 のケース 5。IMP-127 の「`Headings` は空配列」、IMP-302 の「見出しがないとき空配列を返す」と同じ）。nil のまま JSON にすると `null` になり、フロントエンドの走査が落ちる（IMP-302）。
- **`Options.RefKey` を空にできるのはテストのためである。** ゴールデンテスト（IMP-041）は固定の鍵を渡して目印も含めて比べ、目印を見ないテストは空文字を渡す。**アプリケーションは必ず鍵を渡す**（IMP-102）。鍵を渡さないと、並べ替え（FR-130）とリンクのコピー（FR-063）も働かない。
- **`Render` を呼ぶのは `internal/document`（IMP-102）と、描画スモークテストの `scripts/smoke`（BR-054）である。** 引数を足すときは両方を直す（4.75.0 で `Options` にまとめた）。**描画スモークは、見える文字の照合（BR-054）のために `VisibleTexts`（IMP-123）も呼び、`TextRefs` を真にして描く。** **描画スモークテストも、アプリと同じく実行のたびに作った鍵を渡す**——目印の照合（BR-054）を検査するためである。
- `Render` 内でパニックが発生した場合は `recover` し、エラーとして返す（IMP-022）。
- **4.116.0 で型は変えない。** 行番号の目印（IMP-129）と Front Matter の器（IMP-125）は、`Options.RefKey` が空でなければ `Render` が**常に** `HTML` に含める（行番号と Front Matter の見せ方の切り替えは再描画ではない。FR-028, FR-029）。図のファイル（IMP-126, IMP-127）は行番号の目印だけを付け、画像ファイル（IMP-128）はどちらも付けない。

### IMP-111: goldmark の構成 **MUST**

```go
goldmark.New(
    // 既定の構文解析器のリンクだけを包んだもの（下記。IMP-123）。拡張と構文解析器の設定より前に置く
    // ——後に置くと、それまでに足した設定ごと置き換わる。
    goldmark.WithParser(newParser()),
    goldmark.WithExtensions(
        // GFM の内訳を個別に登録する。表の桁揃えを style 属性ではなく align 属性で
        // 出させ、出力から style を一掃するため（MD-024, MD-072, IMP-116）。
        // 列の数が合わない段落を表にしない（tablecolumns.go。4.276.0。それまでは extension.NewTable）。
        tableExtension{},
        extension.Strikethrough, // 打消し線（MD-024）
        extension.TaskList,      // タスクリスト（MD-022）
        footnoteExtension{},    // 脚注（MD-050）。goldmark の NewFootnote に、戻りリンクの記号と id の接頭辞と、印の付いたクラスを渡す（4.251.0）
        shortcodeExtension{},   // 絵文字のショートコード（MD-051, IMP-147。4.208.0。それまでは goldmark-emoji の拡張）
        // Front Matter（MD-073）は前処理で取り除き、goldmark に渡さない（IMP-125）。
        // 4.116.0 で goldmark-meta を外した（利用者の判断。BUG-042）
        alertExtension{},       // GitHub Alerts（IMP-112）
        mathExtension{},        // 数式の保護（IMP-113）
        mermaidExtension{},     // Mermaid ブロックの取り出し（IMP-115）
        plantUMLExtension{},    // PlantUML ブロックの取り出し（IMP-119）
        waveDromExtension{},    // WaveDrom ブロックの取り出し（IMP-115。4.131.0）
        bareLinkExtension{},    // 裸の URL とメールアドレスの自動リンク（IMP-138, MD-070。4.163.0）
        refExtension{},         // 編集・並べ替え・リンクの目印（IMP-120）と行番号の目印（IMP-129。4.116.0）。変換の優先度は 1000（脚注の 999 より後。BUG-027）
        // ハイライトは数式・Mermaid・PlantUML より後に置く（下記）
        highlighting.NewHighlighting(...), // IMP-114
    ),
    goldmark.WithParserOptions(
        // parser.WithAutoHeadingID() は使用しない（理由は後述）。
        parser.WithASTTransformers(
            util.Prioritized(headingTransformer{}, 100), // 見出し ID と一覧（IMP-117）
            util.Prioritized(imageTransformer{}, 95),    // 画像の記法の URL の書き換え（IMP-118。サニタイズの後の走査へ移さない。生 HTML の画像は走査で書き換える。BUG-033）
            util.Prioritized(rawHTMLTransformer{}, 90),  // 生 HTML の有無（サニタイズの後処理を省いてよいかの判断。IMP-116）と、その中の見出しのタグの有無（IMP-117）と、ショートコードや数式のありそうなブロックの印（IMP-147, IMP-148）
            util.Prioritized(codeAttrTransformer{}, 85), // 言語指定の後ろの属性を読ませない（IMP-114。4.86.0）
        ),
    ),
    goldmark.WithRendererOptions(
        html.WithUnsafe(),      // 生 HTML を通し、後段の bluemonday で除去する
        // インデント形式のコードブロックもラッパで包む（IMP-115）。
        // 既定の描画器（優先度 1000）より小さい値で上書きする
        gmrenderer.WithNodeRenderers( // goldmark の renderer パッケージ
            util.Prioritized(codeBlockRenderer{}, 500),
            util.Prioritized(htmlBlockRenderer{}, 500), // 生 HTML のブロックの前に行番号の目印（IMP-129。4.116.0）
            util.Prioritized(strongRenderer{}, 500),    // 太字のすぐ内側の太字のタグを出さない（4.283.0）
        ),
    ),
)
```

- **ハイライト（IMP-114）は、数式（IMP-113）・Mermaid（IMP-115）・PlantUML（IMP-119）・WaveDrom（IMP-115。4.131.0）の拡張より後に登録する。** これらは先に専用のノードへ差し替わり、chroma に渡らない。先に登録すると、`mermaid` や `plantuml` のフェンスがハイライト済みのコードブロックとして出力される（v1.0.0 の `renderer.go` と同じ並び）。
- **goldmark の `extension.Linkify` は使わない**（4.163.0。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md)）。始まるのが空白と `* _ ~ (` の後ろだけで、終わりは ASCII だけの正規表現に頼る。裸の URL は IMP-138 の拡張で読む（TOML の本文の goldmark（IMP-125）も同じ）。
- **`html.WithUnsafe()` を有効にする。** 生 HTML を goldmark 段階で落とすと、`<details>` 等の許可要素（MD-072）まで失われるため。安全性の担保は後段のサニタイズ（IMP-116）に一元化する。この 2 つは必ず対で実装する。
- **生 HTML（インラインの `RawHTML` と `HTMLBlock`）を書き出すときに、GFM の tagfilter を当てる**（MD-072。4.160.0。[BUG-084](../bugs/2026-12-19-bug-084-raw-html-disallowed-tags.md)）。`title`・`textarea`・`style`・`xmp`・`iframe`・`noembed`・`noframes`・`script`・`plaintext` の開きと閉じのタグの `<` を `&lt;` にする（`<` か `</` の直後に名前（大文字と小文字を区別しない）、その後ろが空白・`>`・`/`）。**cmark-gfm の `tagfilter` は `/>` のときだけ当てるが、`golang.org/x/net/html` のトークナイザは名前を `/` で切る**ため、`/` の後ろに文字が続く形（`<script/x>`）にも当てる（4.161.0。レビューの指摘。当てないと、HTML ブロックの続きの行で後ろの本文を飲み込み、`textarea` などでは Go の出力が鍵ごと文字で出た。MD-072）。**あわせて `noscript` のタグの名前を、許可しない別の名前に読み替える**（名前の前に印 `noscriptMark` を付ける。4.241.0）——`golang.org/x/net/html` のトークナイザは `noscript` の中身も文字として読む（上の 9 つと同じ）ため、サニタイズがタグだけを落としても、中の HTML がタグの文字として見え、閉じが無いと後ろの本文がすべて文字になる。**読み替えるのは、トークナイザがタグとして読む所だけ**——属性の値・注釈（`<!--`…`-->`）・`<!` と `<?` と `</` の後ろが文字でないものから `>` までの中は読み替えない（区切りはトークナイザの `Next` / `readTag` / `readTagAttrVal` / `readComment` に合わせる。tagfilter で文字にするタグは文字として読む。4.161.0）。**印は乱数で作り、サニタイズの後に取り除く**（`sanitizeAfter`。画像の印（IMP-118）と同じ。4.241.0。利用者の指示）——引用符を閉じ忘れた `<p title='` は、後ろのブロックのタグを値として飲み込む。4.240.0 までは決まった名前（`mv-noscript`）に替えたままで、ツールチップにその名前が出た。書き手が書いた綴り（大文字も）に戻る。**`HTMLBlock` は各行と閉じの行をつないだ全体に 1 回だけ当てる**（行をまたぐ属性の値。4.161.0）。`RawHTML` の描画器を差し替え（`htmlBlockRenderer` と同じ優先度 500）、`htmlBlockRenderer` も同じ関数を通す。**構文木は変えない**（`Locate`・`Visible`・行の目印は構文木で数える）。
- **生 HTML のブロックが改行で終わっていなければ（文書が改行なしで終わるとき）、改行を補って書き出す**（4.175.0。[BUG-107](../bugs/2026-12-20-bug-107-unfinished-html-at-end.md)。CommonMark の処理系は、入力の終わりの改行をあるものとして読む）。補わないと、`<script` のような書きかけのタグと、後ろに続けて書く脚注の一覧の `<div class="footnotes">` が 1 つのタグに読まれ、両方が消える（tagfilter も、名前の後ろに区切りが無いので当たらない）。**補うのは当てる前**とする。許しているタグの書きかけ（`<span`）では、補っても脚注の器が属性として読まれて消えるが、そのままにする。
- **閉じていない注釈（`<!-- …`。`<?…`・`<!X…` の形も）で終わる生 HTML のブロックがどこかにあれば、脚注の一覧を書く前に、注釈と、開いたままの要素を閉じる**（`unclosed.go`。4.189.0。[BUG-132](../bugs/2026-12-26-bug-132-comment-refused-list-code.md)。MD-050）。脚注の一覧は本文の後ろに続けて書くので、閉じないと注釈の続きとして読まれて消える。4.175.0〜4.188.0 は、一番外側の最後の生 HTML のブロックだけを閉じていた。
  - goldmark の脚注の一覧（構文木の最後の子）を外して本文を描き、閉じる文字列を書いてから、一覧を描いて元へ戻す。脚注の一覧が無い文書では、何もしない
  - 閉じる文字列は、本文がまだ注釈の途中なら `-->`（か `>`）と、**その時点で開いたままの要素の閉じのタグ**。引用やリストの中の注釈は、goldmark が書いた `</blockquote>` なども飲み込むため、閉じないと脚注の一覧が引用の枠の中に出る。開いたままの要素は、本文の後ろに印の注釈を置いて木に組み、その祖先をたどって求める（木に組めなければ、注釈だけを閉じる）
  - **閉じるかは、本文の終わりがまだ注釈の途中かではなく、そういう生 HTML のブロックがあるかで決める。** 末尾のコメントの `-->` が注釈を閉じた文書でも、`</blockquote>` は飲み込まれたままである。コメントの有無で脚注の出る場所が変わると、FR-161 の確かめが断る
  - 本文の途中では閉じない（注釈の後ろの本文は、書かれたとおり、注釈の続きとして消える）
- **見出し ID は goldmark の `WithAutoHeadingID` を使わない。** GitHub 互換のスラッグ規則（MD-021）と生成結果が異なるため、独自の AST 変換で付与する（IMP-117）。上のコードブロックが `parser.WithASTTransformers` を渡しているのはこのためであり、`WithAutoHeadingID` を併用してはならない（後から付与される ID に上書きされる）。
- **脚注の id には `extension.WithFootnoteIDPrefix("user-content-")` で接頭辞を付ける**（MD-050, AR-053）。goldmark はこの値を `id` 属性とリンクの `href`（`#user-content-fn:1`）の両方に付ける。フロントエンドは接頭辞付きのフラグメントもそのまま探せる（IMP-223）。
- **脚注の戻りリンクは `extension.NewFootnote(extension.WithFootnoteBacklinkHTML("&#x21a9;"))` で指定する。** goldmark の既定は `&#x21a9;&#xfe0e;` で、異体字セレクタにより白黒の記号として描かれる。GitHub はセレクタを付けないため見た目が変わる（MD-050, MD-002）。
- **脚注の体裁のクラス（`footnotes`・`footnote-ref`・`footnote-backref`）には、名前の前に印を付けて出す**（MD-050, IMP-116。4.251.0。[BUG-179](../bugs/2026-12-29-bug-179-author-footnote-class.md)。配置は `internal/renderer/footnoteclass.go`）。書き手は goldmark の出力と同じ綴り（`<div class="footnotes" role="doc-endnotes">`）も書けるので、綴りでは見分けられない。
  - 印は、起動のたびに作る乱数（`noscript` の印と同じ作り方。エスケープされない文字だけでできている）。
  - 参照と戻るリンクのクラスは goldmark の設定（`WithFootnoteLinkClass`・`WithFootnoteBacklinkClass`）で渡す。**一覧の器のクラスは設定で変えられない**ので、器だけの描画器を goldmark の既定（優先度 500）より小さい値で登録し、クラスのほかは同じものを書く。
- **Front Matter は、YAML（`---`）も TOML（`+++`）も、`Render` の前段（前処理 `preprocess`）で文字列として取り除き、goldmark に渡さない**（4.116.0。利用者の判断。[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md)）。区切りの規則は IMP-125 の「区間」（MD-073）。Front Matter とみなすのは、開きの区切りが 1 行目にあり、閉じの区切りがあるとき（YAML は、さらに一番外が対応表か、読めないとき。4.242.0）だけであり、**閉じが無ければ本文として描く**（MD-073, UT-211 のケース 1）。**`v1.2.0-rc.4` までは YAML を goldmark の拡張 `goldmark-meta` が読み飛ばしていた**——goldmark-meta は `-` だけでできた行をすべて区切りとみなし（`----` の 1 行目も、中の `-` だけの行も）、YAML を読めないと行を本文に残した（BUG-042）。前処理は、1 行目が `---` ちょうどで閉じの無いときに先頭へ空行を 1 つ足して goldmark-meta に読ませないようにしていたが、**goldmark-meta を外したので、その処理も要らない**（IMP-125）。前処理と、それによる位置のずれは `Render` と `Locate` と `Visible` が同じ関数を使う（IMP-121, IMP-123。4.105.0 で本項にも書いた。それまでは IMP-121 にだけあった）。**前処理は、Front Matter の種類（YAML / TOML）と区間（区切りの行を含む）も返す**（4.116.0。IMP-125 の器と原文は、この区間の文字から作る。行番号（IMP-129）は、前処理が返すずれを足してからファイルの行に直す）。
- **MarkView が構文木のノードを差し替えるとき（Alerts の IMP-112、数式の IMP-113、Mermaid と WaveDrom の IMP-115、PlantUML の IMP-119）は、元のノードの位置（`SetPos(元のノードの Pos())`）と中身の行（`Lines()`）を写す**（4.116.0。IMP-129）。`v1.2.0-rc.4` までは写しておらず、差し替えたノードは位置を持たなかった（`Pos()` が -1。実現性検討の付録 A.1）。今の機能では使っていなかったため不具合ではないが、行番号（FR-028）には要る。**差し替えのほかに、構文木へノードを差し込まない**（IMP-129。目印は属性で付ける）。
- **目印の変換（`refTransformer`）は、すべての AST 変換の後に走らせる**（優先度 1000。4.75.0。IMP-120, [BUG-027](../bugs/2026-11-08-bug-027-footnote-edit-ref-order.md)）。goldmark は AST 変換を優先度の**小さい**順に走らせ、脚注の変換（999）は定義を文書の末尾へ移し、参照されていない定義を除き、参照の順に並べ替える。**v1.1.0 は目印を 80 で付けており、移す前の木で番号を振っていた。**
- **フェンス付きのコードブロックの開きと閉じの囲いの行の位置を、構文木に残す**（IMP-121。4.75.0）。goldmark の `FencedCodeBlock` は囲いの行の区間を持たない（中身の行と言語指定だけ）。記録する手段は問わない（例: 標準のフェンスの構文解析器を包み、`Open` と `Close` で読んだ行の区間をノードに持たせる）が、**`Render` と `Locate` で同じ構成を使う**。**開きの囲いの位置にも goldmark の `Pos()` を使わない**（4.86.0。独立したレビューの指摘。UT-222 のケース 19）——`Pos()` は行の区間の頭に字下げの桁数を足した値であり、行頭にタブの残り（`Segment.Padding`。`>` の直後のタブなど）があると、その桁数だけ後ろへずれる（引用の記号 `>` の直後のタブで 2 桁）。開きの囲いを読んだ時点で、goldmark が言語指定の位置に使う式（区間の頭 − `Padding` + 行の中の位置）で記録する。ずれると囲いの文字を取り違え、閉じも記録できず、`data-locked` まで誤る。
- **リンクと生 HTML の構文解析器だけを包んだ、既定の構文解析器を使う**（`goldmark.WithParser(newParser())`。4.86.0。IMP-123。生 HTML は 4.218.0）。goldmark はリンクと画像の開きの位置（`[` / `![` の頭）を `Pos()` に置くが、閉じの括弧 `]` と構文の終わり（`)` や参照の `]` の後ろ）を残さない。リンクを作った時点の読み位置を、変換ごとの文脈に記録する。**標準のリンクの構文解析器は置き換えて包む（並べて登録しない）**——`]` で失敗したときに開きの括弧の記録を取り除く副作用があり、並べると同じ `]` を 2 度読んで外側のリンクを壊す（フェンスの構文解析器は `Open` に副作用が無いため並べて登録できる）。配置は `internal/renderer/linkend.go`。
- **文の途中の宣言は、cmark-gfm と同じ決まりで読む**（MD-072。4.218.0。[BUG-157](../bugs/2026-12-27-bug-157-doctype-text.md)。配置は `internal/renderer/rawdecl.go`）。`<!` の後ろに大文字の名前（`[A-Z]+`）があり、その後ろに CommonMark の空白（半角空白・タブ・改行・復帰・垂直タブ・改ページ）が続くものだけを宣言とする。続かなければ構文解析器が `nil` を返し、`<` は文字になって、続きをふつうの Markdown として読む。goldmark は大文字 1 字で宣言と読み、`>` までを生 HTML にする（CommonMark 0.30 で決まりがゆるめられた。cmark-gfm は 0.29 の決まりのまま）。
- **文の途中の注釈・処理命令・CDATA・宣言は、閉じが無いと分かったら、同じブロックの後ろでは同じ種類の閉じを探さない**（4.263.0。[BUG-191](../bugs/2026-12-29-bug-191-unclosed-comment-slow.md)。NFR-011。配置は `internal/renderer/rawunclosed.go` の `unclosedParser`）。goldmark は始まりのたびに段落の終わりまで探すので、`a <!-- b` のような行が並ぶと、時間が行の数の 2 乗に伸びる（2 万行で約 12 秒。直した後は 0.04 秒）。ある所から後ろに閉じが無ければ、それより後ろの同じ種類の始まりにも閉じは無いので、**読んだ結果は変わらない**。
  - 控えるのは、ブロック（段落・見出し・セル）と、種類ごとの**一番手前の位置**。**位置を見て、それより手前のものは今までどおり読む**——数式の後ろを先に読む（IMP-113 の `tailWithoutTags`）ので、`$$x$$ <!-- a --> <!-- b` では、2 つ目に閉じが無いと分かった後で、1 つ目を読む。
  - **始まりの見分け方は goldmark と同じにする**（`<!--`・`<?`・`<![CDATA[`・`<!` と大文字）。`<!-` や `<!b` を始まりに数えると、後ろの本物の注釈が文字で出る。
  - **HTML のブロック（行の頭の宣言）は変えない。** cmark-gfm も空白を見ない。
  - **構文木を作る前に決める**ので、見出しの文字とアンカー（IMP-117）・見える文字（IMP-123）・書き換えの位置（IMP-121）は、手を入れずにそろう。書き出すときに文字へ戻す方法（tagfilter の形）は採らない——それぞれの所で同じ判断が要る。
  - **TOML の本文の goldmark（IMP-125）と、数式を守らない構文解析器（IMP-146）も、同じ `newParser()` を使う。**
- **太字のすぐ内側の太字は、タグを出さない**（MD-025。4.283.0。[BUG-208](../bugs/2026-12-30-bug-208-nested-strong.md)。`internal/renderer/strong.go` の `strongRenderer`）。goldmark の強調の描画器を優先度 500 で上書きし、親が太字の `ast.Emphasis` のときだけ、開きも閉じも書かない。**構文木は変えない**ので、書き換えの位置（IMP-121）と見える文字（IMP-123）はそのままである。本文と、TOML の本文（IMP-125）の両方に登録する。
- **見出しと区切りの列の数が違う段落は、表にしない**（MD-024。4.276.0。[BUG-202](../bugs/2026-12-30-bug-202-table-column-count.md)。`internal/renderer/tablecolumns.go`）。goldmark は、見出しの足りないセルを空で補ってから数を比べるので、見出しのほうが少ないものも表にする。
  - 標準の表の拡張のうち、段落を表に替える所だけを包む（`tableTransformer`）。一番上の区切りの行と、そのすぐ上の行の列の数を `tableColumns` で数え、違えば何もしない。同じなら標準の変換に渡す。構文木の変換と描画器は標準のもので、優先度も同じ。
  - **表を登録する所は、どれも `tableExtension` を使う**——本文・TOML の本文（IMP-125）・数式を守らない構文解析器（IMP-146）。`extension.Table` と `extension.NewTable` を直に使わない。下の `lazytag.go` の「表になるか」も `tableTransformer` を使う。判定が分かれると、表でない段落をタグだけの行が切ったり、GitHub が数式にするかを取り違えたりする。
  - **goldmark を上げるときは、`extension/table.go` を読み直す**（区切りの行の形は `lazytag.go` の `tableDelimiter`。goldmark v1.8.5）。
- **区切りの行が、見出しの行と同じ入れ物に届いていない段落は、表にしない**（MD-024。4.287.0。[BUG-212](../bugs/2026-12-30-bug-212-lazy-table-delimiter.md)。`internal/renderer/lazytable.go`）。goldmark は段落を閉じるときに、行の並びだけを見て表に替えるので、続きの行（CommonMark の lazy continuation line）かが分からない。
  - **届いていない行を、読む所で文脈（`parser.Context`）に控える**（`noteLazyLine`）。開いている段落の親が、`Open` に渡された `parent`（その行が届いた入れ物）と違えば、届いていない。控える場所は、段落の続きの行で必ず `Open` が呼ばれる `tableCodeParser`（下の `endTables`）である。
  - 見るのは 2 か所——表に替える所（`tableTransformer`）と、「表になるか」（下の `becomesTable`）。**片方だけにしない**: 表にならない段落のすぐ次で、字下げの行やタグだけの行の読み方が変わる。
  - 行を比べるときは、**始まりが控えた行の中にあるか**で見る。Setext の見出しを試すときだけ、段落の行の頭の空白が先に除かれ、始まりがずれる。
  - **goldmark を上げるときは、`parser.go` の `openBlocks`（`CanInterruptParagraph` が真の構文解析器を、続きの行でも呼ぶこと）を読み直す**（goldmark v1.8.5）。
- **リストの項目か引用のすぐ次の、タグだけの行は、cmark-gfm と同じ所で切る**（MD-072。4.249.0。[BUG-177](../bugs/2026-12-29-bug-177-tag-line-after-list-or-quote.md)。配置は `internal/renderer/lazytag.go`）。HTML のブロックの 7 つ目の形（1 つの完全なタグだけの行）は段落を切れない。goldmark は「開いている一番内側のブロックが段落か」で、cmark-gfm は「その行が届いた入れ物が段落か」で決めるので、字下げも `>` も無い行で分かれる。
  - 標準の HTML のブロックの構文解析器を包み、**開いている段落の親が、`Open` に渡された `parent`（その行が届いた入れ物）でないときだけ**、開いているブロックが無いと答える文脈を渡す。ほかの判断（タグの形・終わりの決まり・段落を切れる 1〜6 つ目の形）は標準のものに任せる。標準の `Open` が `LastOpenedBlock` を使うのは、段落の続きかを見るためだけである（goldmark v1.8.5）。**goldmark を上げるときは、ここを読み直す。**
  - **表のすぐ次のタグだけの行も、同じ所で切る**（4.268.0。[BUG-195](../bugs/2026-12-29-bug-195-tag-line-after-table.md)）。cmark-gfm は区切りの行を読んだ所で段落を表に替えるが、goldmark は段落を閉じるときに替えるので、それまでは段落の続きとして読む。**開いている段落が表になると分かったときも**、開いているブロックが無いと答える。
    - 表になるかは、一番上の区切りの行と、その上の行で決める（goldmark と同じ）。列の数の数え方と、上から取り除くリンクの定義（`[文字]: URL`）は、本物と同じ 2 つの変換（goldmark の `LinkReferenceParagraphTransformer` と、上の `tableTransformer`）に、写した段落を渡して任せる。文脈（`parser.Context`）は新しいものを渡し、参照とセルの控えを本物に混ぜない。
    - **段落のどこまで見たかを文脈に覚え、行のたびに初めから探さない**（NFR-011）。タグだけの行が何万行も続く段落で、時間が行の数の 2 乗に伸びる。
  - **段落の外の `</script>`・`</style>`・`</pre>` だけの行も、7 つ目の形として始める**（4.269.0。[BUG-196](../bugs/2026-12-29-bug-196-raw-close-tag-line.md)）。CommonMark の決まりの文は、7 つ目の形からこの 3 つの名前を除いていて、goldmark はそのとおりに作られているが、cmark-gfm の実装（`scanners.re` の `html_block_start_7`）は除いていない。標準の `Open` が断った後に、段落の外（上の 2 つで段落が無いとみなしたものを含む）で、この形の行なら自分でブロックを作る。終わりの決まり（空行）は標準の `Continue` に任せる。開きのほうは 1 つ目の形なので、手を入れない。
  - **`<pre/>`・`<script/>`・`<style/>`・`<textarea/>` で始まる行は、標準の `Open` に渡さない**（4.278.0。[BUG-204](../bugs/2026-12-30-bug-204-self-closed-raw-tag.md)）。標準のものは `/>` も 1 つ目の形（閉じのタグまで）に数えるが、cmark-gfm も CommonMark の決まりの文も数えない。タグだけの行で段落の外なら 7 つ目の形として自分で始め、ほかは断る（段落の文字になる）。標準のものは 7 つ目の形からも `script`・`style`・`pre` を除いているので、1 つ目の形から外すだけだと、タグだけの行まで段落になる。
  - **`</ br>` の形の行は標準の `Open` に渡さず、`</br/>` だけの行は、段落が開いていると答える文脈（`openedParagraph`）を渡す**（MD-072。4.290.0。[BUG-215](../bugs/2026-12-30-bug-215-not-a-close-tag-line.md)。`lazytag.go` の `spacedCloseTag`・`slashedCloseTag`）。標準のものは、ブロックの始まりを見るときだけ、斜線の後ろの空白と閉じのタグの `/>` を許す（goldmark v1.8.5 の `html_block.go` の 6 つ目と 7 つ目の形の正規表現）。段落が開いていれば、段落を切れない 7 つ目の形だけが断られ、`</div/>`（6 つ目の形）は始まるので、要素の名前の一覧をこちらに写さずに済む。
  - **表のすぐ次のほかの行も、cmark-gfm と同じに読む**（MD-024。4.277.0。[BUG-203](../bugs/2026-12-30-bug-203-block-after-table.md)。`internal/renderer/tableend.go` の `endTables`）。標準のブロックの構文解析器のうち 3 つを包み、1 つを足す（4.288.0）。どれも上の「表になるか」（`becomesTable`）で決める。
    - **リスト**: 表になる段落が開いていれば、開いているブロックが無いと答える文脈を渡す。段落を切れない 2 つの形（1 以外の番号・中身の無い項目）も始まる。
    - **字下げのコードブロック**: 段落の続きの行でも `Open` を呼ばせ（`CanInterruptParagraph` を真にする）、表にならない段落なら自分で断る。
    - **Setext の見出し**: 表になる段落なら断る。標準のものは、線を読んでから段落を閉じて表に替え、`===` だけの段落を残す。`---` と `-` は、後ろの水平線とリストの構文解析器が読む。
    - **入れ物に届いていない行**（足した 1 つ。`rowOutParser`。4.288.0。[BUG-213](../bugs/2026-12-30-bug-213-row-outside-container.md)）: 表になる段落が開いていて、その親が `Open` に渡された `parent`（その行が届いた入れ物）でなければ、`parent` の中で新しい段落を始める。標準の段落の構文解析器を包み、始めた後の続きと閉じ方は標準のものに任せる。行の頭の文字で選ばれる構文解析器（見出し・項目・タグなど）は、優先度に関わらず先に呼ばれるので、横取りしない。
    - **見出しの行だけの表の後ろの、リストの行間**（`tableloose.go`。MD-022。4.289.0。[BUG-214](../bugs/2026-12-30-bug-214-list-spacing-bare-table.md)）: cmark-gfm は、区切りの行を読み終えた所で「最後の行が空行だった」という印を表に付け、本文の行が続かなければ残す。包んだリストの構文解析器の `Close` で、項目の中のブロックが見出しの行だけの表か、それで終わるリスト（中へたどるのはリストと項目だけ）で、後ろに次の項目か別のブロックがあれば、`IsTight` を偽にしてから標準の `Close` を呼ぶ。段落の包みを外すかは標準の `Close` が決める。
    - 標準の `Open` の判断を変えずに、渡す文脈と、呼ぶかどうかだけを変える（goldmark v1.8.5 の `list.go`・`code_block.go`・`setext_headings.go`）。**goldmark を上げるときは、この 3 つと `parser.go` の `openBlocks` を読み直す。**
  - **標準のものと並べて登録せず、置き換えて包む**（`newParser()`）。TOML の本文（IMP-125）・数式を守らない構文解析器（IMP-146）・書き換えの位置（IMP-121）も同じ `newParser()` を使うので、手を入れずにそろう。

### IMP-112: GitHub Alerts 拡張 **MUST**

MD-040 を実装する。goldmark の `ASTTransformer` として実装する。

```go
type alertKind int

const (
    alertNote alertKind = iota
    alertTip
    alertImportant
    alertWarning
    alertCaution
)

// alertTransformer は Blockquote の最初の Paragraph の先頭テキストが
// "[!NOTE]" 形式であれば、Blockquote を Alert ノードへ差し替える。
type alertTransformer struct{}

func (t *alertTransformer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context)
```

判定規則:

1. **`ast.Blockquote` の親が文書（`*ast.Document`）か、文書の直下のリストの項目（入れ子の項目も）であること**（MD-040。4.75.0。[BUG-025](../bugs/2026-11-08-bug-025-nested-alerts.md)。リストの項目は 4.303.0 で足した。[BUG-224](../bugs/2026-12-30-bug-224-alert-in-list-item-table-cell.md)）。引用・脚注の中の引用は、先頭行が `[!NOTE]` の形でも通常の引用として残す（GitHub と同じ）。リストの項目の中のものは、判定 6 の条件がさらに要る。候補は `eachAlertPlace` が集める。**v1.0.0 から、すべての `Blockquote` を見ていた。**
2. `ast.Blockquote` の最初の子が `ast.Paragraph` であること。
3. その先頭行の**見える文字**が `[!` で始まり `]` で終わること（4.221.0。[BUG-160](../bugs/2026-12-28-bug-160-alert-marker-line-end.md)。配置は `internal/renderer/alertmarker.go`。4.220.0 までは、段落の `Lines()` の 1 行目のバイト列を見ていた）。大文字小文字は区別しない。
   - 段落の頭から続く `ast.Text` を、エスケープと文字参照を解いて（`decodeText`）つなぐ。**1 つのノードでは済まない**——リンクや裸の URL の構文解析器が、`[` や空白の所でノードを分ける。改行の印（`SoftLineBreak`・`HardLineBreak`）のあるノードか、文字でないノードで止める。行の終わりの空白は落とす。**行の途中の空白は、段落を終わらせるタグの前だけ、無いものとみなす**（4.308.0。[BUG-227](../bugs/2026-12-30-bug-227-alert-space-before-block-tag.md)。注釈を間にはさんだものも）。`<br>` の前の空白は落とさない——GitHub でも引用になる。空白と注釈だけの段落（`[!NOTE] <!-- x -->` の後ろに空行と本文）は、実物で確かめていないので、引用のまま変えない。空白とみなすのは `blankChars`（半角空白・タブ・改行の類）だけで、NBSP は含めない。
   - 文字でないノードで止まったら、後ろを順に見る。**注釈**は飛ばす。**`<br>`** と、行を終わらせる空白だけの文字は、そこまでを種別の行とする。**段落を終わらせるタグ**（HTML の決まりで、開きのタグが `<p>` を閉じる要素。サニタイズで消える `article`・`section` なども含め、`search` は含めない——GitHub の実物の結果）は、そのタグからを本文とする。どれでもなければ Alert にしない。
   - 本文があるかは、判定規則 7 で見る（4.248.0。それまでは、`<br>` か注釈だけのものだけを、ここで除いていた）。
4. 括弧内が 5 種のいずれかに一致すること。一致しない場合は変換せず、通常の引用として残す（MD-040）。
5. 一致した場合、種別の行を Blockquote から取り除き、Alert 種別を属性として保持する。
   - 取り除くのは、種別と、改行の役をするもの 1 つまで（4.221.0）。`<br><br>` の 2 つ目や、`<br>` の後ろの `\` は、本文の側の改行として残す。
   - **段落の `Lines()` も同じ所から始める**——本文が種別と同じ行から始まるなら、最初の区間を本文の頭で切る。行番号（IMP-129）と、見える文字の位置を探し始める所（IMP-123）と、段落の全体が数式かの判断（IMP-113）が、これに乗っている。
   - **種別の行を外した後の段落の頭を見て、空の段落を残さない**（`headOf`。4.306.0。[BUG-226](../bugs/2026-12-30-bug-226-alert-empty-paragraph.md)。配置は `internal/renderer/alertbody.go`）。注釈とサニタイズで消えるタグは飛ばし、残るものが何も無ければ段落ごと外す。**段落を終わらせるタグから始まるなら、開きの `<p>` だけを書かない**（`alert.noOpen` と `renderParagraph`）——書くと、そのタグがすぐに閉じて、箱の頭に空の段落ができる。後ろの `</p>` は書く（ブラウザが補う空の段落は、GitHub にもある）。
     - 行番号の目印は、`<p>` の代わりに `span.line-mark` に付ける。段落ごと外したら、後ろのブロックは次の行から始まる（`sameLine` を下ろす）。
     - 書き換えの目印の番号は、段落を 1 つと数えたまま変えない（`Locate` と同じ数え方。IMP-121）。目印そのものは付かないので、この段落は修飾（FR-146）の対象にならない。
   - **Alert の変換（優先度 75）は、数式の変換（80。IMP-113）より先に行う**（4.260.0。[BUG-188](../bugs/2026-12-29-bug-188-display-math-in-alert.md)。4.259.0 までは 90 で、後だった）。種別の行の後ろが `$$…$$` だけかは、取り除いた後でないと分からない。後だと、種別の行が前にある段落として読まれ、独立した行に描くものにならない。
6. **すぐ外の HTML の要素が、`details`・`div`・`li`・`blockquote`・`code`・`h1`〜`h6` でないこと**（MD-040 の表。4.247.0。[BUG-175](../bugs/2026-12-29-bug-175-alert-inside-html-element.md)。配置は `internal/renderer/alertplace.go`）。生 HTML の要素の中に空行をはさんで書いた引用も、構文木では文書の直下にあり、判定 1 を通る。
   - **どの要素の中かは、数式（IMP-146）と同じく、骨組みをブラウザと同じ決まりで木に組んで決める**（`blockSkeleton`・`skeletonTree`）。開いたタグを数えない——閉じ忘れた `<div>` は後ろの引用も包み、閉じ忘れた `<p>` は包まない。
   - 引用の `blockquote` には、変換ごとの乱数の鍵と番号を付ける（書き手の書いた `<blockquote>` と見分ける）。**引用の中身も骨組みに書く**——中の閉じ忘れた `<b>` や、リンクの前で閉じる `<a>` が、後ろの要素の並びに効く。
   - **骨組みには、Markdown のリンクの `<a>` も書く**（4.247.0）。閉じ忘れた生 HTML の `<a>` は、次のリンクの前で閉じる。書かないと、`<details>` の中の引用のすぐ外を `<a>` と取り違える（公開ファイル 2 個で見つけた）。
   - 組み立ての途中の脚注の一覧は、書いた所にある。描くときは文書の終わりへ移るので、骨組みでは飛ばす。
   - `alignTextElements`（IMP-116。GitHub の画面にも残る要素）に無い要素は、`tt` を除いて、飛ばして外側を見る（`section` は 4.270.0 で一覧に入れた。[BUG-197](../bugs/2026-12-30-bug-197-section-tag.md)）。GitHub はサニタイズの後に見分けるためである。
   - **リストの項目の中の引用は、すぐ外の要素が `td` か `th` だと分かったときだけ Alert にする**（4.303.0。[BUG-224](../bugs/2026-12-30-bug-224-alert-in-list-item-table-cell.md)）。ほかの要素の中と、木を組まないとき・木にできないときは、通常の引用のまま残す。通常の引用のままにしたものは、骨組みの上でも種別の行の無い引用と同じに扱う（中で開いたままの表が、後ろの Alert を引用に変えない）。
   - 種別の行を持つ引用か、生 HTML が無ければ、木を組まない。木にできなければ（入れ子が深すぎる文書など）、文書の直下の引用は、4.246.0 までと同じく Alert にする。
7. **種別の行のほかに、画面に残るものがあること**（MD-040 の表。4.248.0。[BUG-176](../bugs/2026-12-29-bug-176-alert-without-body.md)。配置は `internal/renderer/alertbody.go`）。種別の段落の残りと、後ろのブロックを順に見て、1 つでも残るものがあれば Alert とする。
   - **残らないもの**: 空白だけの文字（文字参照を解いた後で見る。全角の空白と NBSP は空白とみなさない）・注釈・リンクの定義・脚注の一覧（後で文書の終わりへ移る）と、`allowedElements` に無い要素のタグ。
   - 生 HTML は、tagfilter（`filterRawHTML`）を当ててからトークナイザで読む。文字として出るタグ（`<script>` など）は残る。`src` のある `<image>` は `<img>` と読む。閉じのタグは、`</p>` と `</br>` だけを残るものとする（HTML の決まりで、開きのタグが補われる）。
   - 段落の途中の、段落を終わらせるタグ（`[!NOTE]<main>`）は、消える要素でも残るものとする。段落が 2 つに分かれ、GitHub では空の段落が残る。
   - 上のどれでもないノード（画像・コード・リスト・表・数式など）は、中身を見ずに、残るものとする。
8. **中の生 HTML の開きと閉じがそろわない Alert があれば、箱を、引用として木に組んでから作る**（MD-040 の表。4.261.0。[BUG-189](../bugs/2026-12-29-bug-189-alert-box-end.md)。配置は `internal/renderer/alertbox.go`）。箱を初めから `<div>` で書くと、中で閉じ忘れた `<div>` に箱の閉じのタグが当たり、後ろの本文がすべて箱の中に入る。
   - **要るかは、骨組みを 2 通り組んで比べる**（`markUnevenAlerts`）。Alert のタグを `<blockquote>` にしたものと `<div>` にしたものを木に組み、箱を `<div>` にそろえて書き出す。同じなら、今までどおり `<div>` で書く。**そろっている文書の出力は 1 バイトも変えない**——作り直すと、書いていない `<tbody>` が付き、属性の順が変わる。Alert の中に生 HTML が無ければ、木を組まない。リストの項目の中の Alert も数える（4.303.0。BUG-224）。
   - 違う文書では、すべての Alert を、変換ごとの乱数の鍵の付いた `<blockquote>` で書き、描いた HTML の全体を木に組んで、鍵の付いた引用を `<div>` に替えて書き出す（`boxAlerts`）。**HTML のブロックの印のタグ（IMP-148）を取り除いた後、サニタイズの前に行う**。Front Matter の器は、まだ足していない。
   - **「Alert の終わりで、開いたままの要素を閉じる」という形にしない**——1 つの表を引用ごとに分けて書いた文書で、GitHub は途中で閉じない。
   - 骨組みの `*alert` は `<blockquote>` とする（数式の置き方（IMP-146）も、同じ箱の終わりで決まる）。**別の、種別の行を持つ引用の中に入ったもの**は、すぐ外が表のセルでも通常の引用のまま残す（判定規則 6 に足した。`insideMarkedQuote`）。
   - 木にできないとき（入れ子が深すぎる文書など）は、今までどおり `<div>` で書く。

出力する HTML の構造は以下に固定する。

```html
<div class="markdown-alert markdown-alert-warning">
  <p class="markdown-alert-title">Warning</p>
  <p>本文…</p>
</div>
```

- 種別は `markdown-alert-<種別小文字>` のクラスで示す（`note` / `tip` / `important` / `warning` / `caution`）。
- ラベル（`Note` 等）は Go 側が出力する。英語表記に固定する（MD-040）。
- **アイコンは Go 側で出力しない。** サニタイズ（MD-072）は `svg` 要素を除去対象としており、Go 側が出力したインライン SVG は必ず落ちる。アイコンはフロントエンドが後処理で付与する（IMP-220 の手順 4 の IMP-225、DSP-260）。
- サニタイズの許可クラスに、Alerts が出す語（`markdown-alert`・`markdown-alert-title` と種別ごとの 5 つ）をすべて挙げる（**接頭辞では許可しない**。IMP-116。4.171.0 で実物と IMP-116 に合わせた）。

- **差し替えるとき、引用の位置を Alert のノードへ写す**（`SetPos(引用の Pos())`。4.116.0。IMP-111）。行番号の目印（IMP-129）は Alert の `div` に付き、番号は `> [!NOTE]` の行として Alert の見出しの位置に出る（FR-028 の表に 4.117.0 で書き足した。利用者の判断）。中の段落はその次の行からの番号になる（IMP-129 は段落の行を `Lines()` の最初の区間から求める。手順 5 で外した後の区間は次の行から始まる）。**本文が種別と同じ行から始まるときは、その段落に目印を付けない**（4.221.0。IMP-129）。
- **行番号の目印を構文木のノードとして差し込まない**（IMP-129）——判定 2 は「引用の最初の子が段落か」を見ており、目印のノードが最初の子になると、すべての Alert が普通の引用になる（実現性検討の試作の発見 14。`testdata/showcase.md` の Alert 5 つが引用で描かれた）。

> [!IMPORTANT]
> 「アイコンは SVG で表示する」（MD-040）と「生 HTML の `svg` は除去する」（MD-072）は、Go 側で SVG を出力しようとすると衝突する。アイコンの付与をフロントエンドに寄せることで、サニタイズの許可リストを緩めずに両立させる。**サニタイズの許可リストに `svg` を追加して解決してはならない。**

### IMP-113: 数式の保護 **MUST**

MD-060 を実装する。KaTeX は**フロントエンドで実行する**（AR-031）ため、Go 側の役割は「数式部分を Markdown の他の記法から保護し、フロントエンドが識別できる形で出力する」ことに限る。

```go
// mathExtension は $...$ / $$...$$ / ```math を検出し、
// 内容をエスケープした上で <span class="math-inline"> /
// <div class="math-block"> として出力する。
type mathExtension struct{}
```

- 数式の中身は Markdown として解釈させない。`_` や `*` が強調として処理されることを防ぐため、インラインパーサの段階でテキストノードとして取り込む。
- `$` の判定は MD-060 の表に従う（`closesMath`）。開始の `$` の直後が空白の場合と、次の `$` の直前が空白の場合、直後が ASCII の英数字か `_`（`\_` も）の場合、次の `$` がエスケープしてある場合（前に並ぶ `\` が奇数個）は、数式としない（4.203.0。[BUG-142](../bugs/2026-12-27-bug-142-dollar-not-math.md)）。
- **見るのは次の `$` だけとし、それで閉じられなければ `nil` を返す**（開始の `$` は文字になり、goldmark は次の `$` でもう一度呼ぶ）。先の `$` まで探さない——`$5 and $x$` が 1 つの数式になるうえ、閉じられない `$` の並んだ長い 1 行で、時間が長さの 2 乗に伸びる（4.202.0 までは、`$a ` を 20 万個並べた行に 35 秒かかった）。
- コードブロック・インラインコードの内部は対象外とする。goldmark のインラインパーサはコードスパンを先に処理するため、優先度を適切に設定すれば自然に満たされる。
- **開きと閉じの `$` の間にタグの切れ目があれば、`$…$` を閉じないものとして `nil` を返す**（`mathtagcut.go` の `hasTagCut`。MD-060。4.291.0。[BUG-216](../bugs/2026-12-30-bug-216-math-across-tags.md)）。`$` は文字になり、間のタグは goldmark がふつうに読む。
  - 切れ目の位置は、ブロック（段落・見出し・セル）ごとに 1 度だけ、間に `<` のある `$…$` に初めて当たった所から終わりまでを読んで求める（`findTagCuts`）。閉じのタグの位置と、それと組になる開きのタグの位置を並べ、間に 1 つでもあるかを二分探索で見る。`$…$` のたびに後ろを探すと、時間が長さの 2 乗に伸びる（NFR-011）。
  - 何をタグと読むかは、goldmark の生 HTML とコードスパンの構文解析器に任せる。エスケープした `<`・コードの中・注釈は、タグに数えない。
  - **`<` やタグの名前だけでは決めない**（MD-060 の `$G/<a>$`）。**同じ名前の閉じのタグが後ろにあるだけでも決めない**——`$G/<a>$ は <a href="…">群</a>` の `</a>` は、後ろの開きと組になる。
- **文の中に HTML のタグで書いた `code`・`pre` の中の `$` では、数式を始めない**（`mathrawcode.go`。MD-060。4.235.0。[BUG-165](../bugs/2026-12-28-bug-165-math-in-raw-code.md)）。goldmark にとって `<code>` はただの生 HTML なので、コードスパンのようには守られない。生 HTML の構文解析器を包み（`rawCodeRecorder`）、読んだタグをブロック（段落・見出し・セル）ごとに数える（IMP-138 の `skipTags`）。goldmark は行を左から読むので、`$` に当たったときには、その前のタグを数え終えている。
  - **構文木ができた後で数式を文字に戻す方式にしない。** 数式として読むと中の `_` や `\` が Markdown として読まれず、閉じの `$` から後ろの組み方も変わる。
  - **開きと閉じの `$` の間に `code`・`pre` のタグがあれば、閉じないものとして `nil` を返す**（`hasCodeTag`）。1 行の `$…$`・行をまたぐもの・`$$…$$`・段落の全体の `$$…$$` のどれでも見る。閉じの `>` の無いもの（`$a <code$`）はタグではない。
  - **前のブロックから続く `code`・`pre` の範囲は、文書の最初の `$` かショートコード（IMP-147）に当たったときに 1 度だけ求める**（`mathopencode.go` の `findOpenCode`。4.236.0。[BUG-166](../bugs/2026-12-29-bug-166-math-in-code-across-blank-line.md)）。どれがタグかは、文の中まで読まないと決まらない（コードスパンや注釈の中の `</code>` は、タグではない）。数式を読んでいる間は、後ろの段落をまだ読んでいないので、数式を守らない構文解析器（IMP-146）で文書をもう一度読む。
  - **どこまで続くかは、ブラウザと同じ決まりで木を組んで決める**（`openCodeSpans`。4.239.0。[BUG-169](../bugs/2026-12-29-bug-169-unclosed-code.md)。4.238.0 までは、同じ名前のタグどうしを組にしていた）。文書を描いた HTML と同じ並びのタグを書き出し（`codeSkeleton`。IMP-146 の `skeletonTags` を使う）、段落・見出し・項目・セルの頭と、文の中のタグのすぐ後ろに、変換ごとの乱数とソースの位置を持つ `wbr` を置く。`html.ParseFragment` で組んだ木で、`wbr` の外側に `code` か `pre` があれば、次の `wbr` までが中である。**見出し（`h1`〜`h6`）に入ったら、外側を忘れる。** 目印は位置の順に並べ直す（脚注の中身は、木では最後にある）。
  - 木にできない文書（入れ子が 512 を超えるもの）では、範囲は無いものとする（中の `$` は数式になる）。
  - **開いたまま終わるように見えるブロックが無い文書では、もう一度は読まない**（NFR-010）。見込みは、行の中の `<code`・`</code>` などを数えるだけで決める。
  - 段落の全体が `$$…$$` のものは、範囲の中なら、数式のブロックへ差し替えない。
- **`$` の直後がバッククォートなら、先に `` $`...`$ `` として読む**（`parseMathCode`。4.205.0。[BUG-144](../bugs/2026-12-27-bug-144-math-in-backticks.md)）。goldmark のコードスパンの解析器をそのまま呼び、返ったのがコードスパンで、すぐ後ろが `$` なら数式とする。GitHub と同じ読み方であり、**バッククォートの数・改行・両端の空白の扱いを自前で書かない。** その形でなければ位置を戻し、`$...$` として読む。`closesMath` の条件は当てない。中身が空白だけなら、開始の `$` を文字にする。
- 数式ノードは、`$` にはさまれた範囲（`segment`。見える文字の区間 IMP-123 が使う）と、バッククォートの中身（`code`。行ごとの位置）を分けて持つ。**KaTeX・アウトラインに渡すのは `tex()` の返す中身**で、改行は空白にする。引用の中で行をまたぐものは、`segment` に引用の記号が入るため、`segment` の文字をそのまま使わない。
- **`$…$` と `$$…$$` の中身は、文字参照だけを解いて渡す**（`decode.go` の `decodeReferences`。MD-060。4.233.0。[BUG-163](../bugs/2026-12-28-bug-163-math-character-reference.md)）。goldmark の文字の書き出しは通らないので、自分で解く。解き方は見える文字（IMP-123）と同じ規則（`decodeReference`）で、`\` のエスケープは解かない。**`` $`…`$ ``（`code`）と ` ```math ` は解かない。** `$$…$$` の両端の空白は、解いた後に落とす。書いたとおりの中身（`written`）と、KaTeX へ渡す中身（`tex`）を分けて持ち、**HTML のブロックの中の数式（IMP-148）と Front Matter の値（IMP-125）は `written` から解く**——`tex` から解くと 2 回解いてしまう。
- **`$$…$$` は、段落の全体が 1 組のものだけを段落の外の `div.math-block` に差し替え、ほかは段落の中の `span.math-inline` として出す**（`mathdouble.go`。MD-060。4.206.0。[BUG-145](../bugs/2026-12-27-bug-145-math-in-paragraph.md)）。**開きの `$$` の位置から次の `$$` までを読み**、その形でなければ `$$` の 2 文字を文字にして送り出す（1 文字だけ送ると、内側が単独の `$` として拾われる）。段落の前後の `$$` だけを見て全体を差し替えない——2 組並べた段落が `a$$ $$b` という 1 つの壊れた数式になる（4.205.0 まで）。
- **独立した行に描くものには、印（`data-display`）を付ける**（4.206.0）。値は、既定の表示でだけ独立した行にするものが `default`、GitHub も独立した行にするものが `block`。文の中に描くものには付けない。**段落の外の `div.math-block` には、GitHub が独立した行にしないものにだけ `default` を付ける**（リストの項目などの中。IMP-146。4.220.0。[BUG-159](../bugs/2026-12-27-bug-159-github-view-nested-display-math.md)。印の無い `div.math-block` は、どちらの表示でも独立した行）。`span` は段落の中に置いたままにする（段落を分けない。行番号・コメント・見える文字の位置が変わらない）。`data-fence` と同じく見た目にしか効かないので、鍵（IMP-120）は付けない。
- **自分の行だけかは、開きの位置が段落の行の頭（goldmark が字下げを落とした後）で、閉じの後ろに、空白と、文字の無いタグ・注釈しか無いことで決める。** 見出しと表のセルでは付けない。**閉じの後ろのタグは `tailWithoutTags` が読む**（下の箇条書き。4.244.0。[BUG-173](../bugs/2026-12-29-bug-173-math-followed-by-tag-on-same-line.md)）。`block` にするのは、段落が `$$` で始まって `$$` で終わり、子が文字と数式と、文字の無いタグだけのとき（`mathsAlone`。途中にコードやリンク・`<a>` などがあれば、GitHub も独立した行にしない。段落の終わりの `$$` の後ろにあるタグも飛ばす（`endsWithDouble`）。タグは 4.244.0）と、**自分の行だけの `$$…$$` と、文字の無いタグだけのとき**（`mathsWithTags`。4.243.0。[BUG-172](../bugs/2026-12-29-bug-172-github-view-math-with-tags.md)）に限る。**外側にリストの項目などがあれば、`default` に直す**（IMP-146。4.220.0）。
- **文字の無いタグは、`leavesNoText` で決める**（`mathdouble.go`。4.243.0。[BUG-172](../bugs/2026-12-29-bug-172-github-view-math-with-tags.md)。MD-060）。注釈と、名前が `br`・`img`・`span` のタグ、許していない要素（`allowedElements` に無いもの）のタグを、無いものとして扱う。開きか閉じかは問わない。tagfilter に当たるもの（`isFilteredTag`）は文字になるので除く。**公開ファイルで見た要素だけに限る**——`a`・`b`・`em`・`code` などは当てない。
  - どの数式の印も、直す前から `default` のもの（既定の表示が独立した行に描くもの）に限る。**既定の表示は変わらない**。
  - **`mathsWithTags` は、Markdown の画像（`ast.Image`）も、文字の無いタグと同じに数える**（4.262.0。[BUG-190](../bugs/2026-12-29-bug-190-github-view-math-with-image.md)）。段落のすぐ下の画像だけで、リンクの中のものは数えない。**`mathsAlone` には足さない**——1 行に並べた `$$…$$` の印が無しから `block` に変わり、既定の表示まで変わる。
- **閉じの `$$` の後ろのタグは、goldmark の生 HTML の解析器で読み飛ばす**（`tailWithoutTags`。4.244.0。[BUG-173](../bugs/2026-12-29-bug-173-math-followed-by-tag-on-same-line.md)。MD-060）。形を自前で見分けない——goldmark がタグと読まないもの（`< y`・閉じていない注釈）は、文字が続くものになる。tagfilter に当たるもの（`isFilteredTag`）も文字なので、除かない。行をまたぐタグと注釈は、終わった行の残りを見る。読む位置は元に戻し、タグのノードは、いつもの順番で作らせる。
  - **行の頭の数式のときだけ読む**（1 行に並べた数の 2 乗の時間にしない）。**閉じの無い注釈などは、本文と同じ解析器（`rawHTMLParser`。IMP-111）で読み、段落ごとに 1 度しか探さない**（4.263.0。[BUG-191](../bugs/2026-12-29-bug-191-unclosed-comment-slow.md)）。4.262.0 までは、ここだけの控え（`unclosedTag`）が始まりを 3 文字で見分けていたため、`<!-a` や `<![a` のような始まりでない文字の次の行で、`$$y$$ <!-- c -->` の注釈を読み落とし、式を文の中に描いていた。
- **行をまたぐ `$…$` は、同じ行に次の `$` が無いときだけ読む**（`readMathLines`。4.206.0）。中身は行ごとの位置で持つ（引用の記号と字下げを入れない）。
- 数式ノードを 1 つ以上出力した場合、`Result.NeedsKaTeX = true` とする。
- **GitHub が文字のまま出すインラインの数式には、その文字を持つ目印（`data-math-github`）を付ける**（IMP-146。4.204.0）。判定（`closesMath`）と、出す中身は変えない。
- **GitHub が書いたとおりには渡さない数式（文の中のものとブロック）には、GitHub が渡す TeX を持つ目印（`data-tex-github`）を付ける**（IMP-146。4.213.0。[BUG-152](../bugs/2026-12-27-bug-152-github-view-math-backslash.md)）。出す中身は変えない。段落をブロックへ差し替えるときに、両端の `$$` も含めたソースの範囲（`outer`）を控えておく。
- **HTML のブロックの中の数式は、変換した HTML から作る**（IMP-148。4.214.0。[BUG-153](../bugs/2026-12-27-bug-153-html-math.md)）。要素の形と属性は、ここの `span.math-inline` と同じにする（`writeMathInline`）。
- **Alert の種別の行の後ろも、同じ決まりで読む**（4.260.0。[BUG-188](../bugs/2026-12-29-bug-188-display-math-in-alert.md)。MD-060）。Alert の変換を先に行い（IMP-112 の判定規則 5）、残った段落を見る。`block` にする場所（`markDisplayAll`）には、文書の一番外側と引用に加えて、Alert の中を数える。
- **数式のブロックへ差し替えるとき、元のノードの位置と中身の行を写す**（4.116.0。IMP-111）。行番号の目印（IMP-129）は `div.math-block` に付け、値は**中身の 1 行目**とする（FR-028。` ```math ` は囲いの次の行、`$$` だけの行で始まるものはその次の行、`$$x$$` の 1 行のものはその行）。
- **` ```math ` のブロック数式には `data-fence="1"` を付ける**（`<div class="math-block" data-fence="1">`。`$$` のものには付けない。4.146.0。利用者の判断）。GitHub は `$$…$$` を段落の中に置いて下に 16px の余白を取り、` ```math ` は段落に包まず余白を取らない（2026-12-16 に公開のページで確かめた）。**`GitHub view`（DSP-024）がこの違いに合わせるための印**であり、既定の表示は見分けない（DSP-271）。見た目の余白にしか効かず、生 HTML で書かれても害が無いため、鍵（IMP-120）は付けない。`$$` と同じ規則でクラスにしないのは、描画スモークがブロック数式を `class="math-block"` の文字列で数えるためである（UT-819 のケース 14）。

### IMP-114: シンタックスハイライト **MUST**

MD-030 を実装する。

```go
highlighting.NewHighlighting(
    highlighting.WithFormatOptions(
        chromahtml.WithClasses(true),   // 重要（後述）
        chromahtml.WithLineNumbers(false), // 行番号なし（MD-032）
    ),
    highlighting.WithWrapperRenderer(codeBlockWrapper), // IMP-115
)
```

- **`WithClasses(true)` を必ず指定し、インラインスタイルを出力させない。** chroma がインラインの `style` 属性で色を書き込むと、テーマ切り替え（FR-070）のたびに Markdown の再変換が必要になり、「ちらつきなく即座に切り替える」（UI-105）が満たせなくなる。クラス名のみを出力し、配色は CSS 側で Light / Dark を切り替える（DSP-250）。
- 配色 CSS は**あらかじめ生成して `frontend/css/chroma.css` に置く**（`go run ./scripts/genchroma`）。ビルド時に作らず、実行時にも chroma のスタイルを走査しない。
- **生成に使うのはクラス名だけとし、色は DSP-013 の表から与える。** chroma 同梱の `github` / `github-dark` は 2015 年ごろの GitHub の配色（キーワードが黒の太字、文字列が `#dd1144`）であり、DSP-013 が定める現在の Primer の配色とは別物である。色までそちらから採ると MD-002 の「GitHub と並べて比較する」が成り立たない。一方でクラス名を手で並べると chroma が型を増やしたときに取りこぼすため、`chroma.StandardTypes` を走査し、系統（`Keyword` / `LiteralString` / `LiteralNumber` / `Comment` など）ごとにまとめて色を与える。DSP-013 の表に無い系統には色を与えない。
- **言語とクラスの組ごとの色（2 組目）も、同じ `chroma.css` に生成する**（4.131.0 に `GitHub view`（FR-072）のために作り、**4.150.0 から既定の表示でも使う**。DSP-013, MD-003。利用者の判断）。言語とクラスの組ごとの割り当て（Light と Dark）を、`scripts/genchroma` に人が書いたデータとして持ち、`#app .markdown-body .code-block:is([data-lang="go" i], …) .nx { … }` の形で後ろに書く。**選択子は `data-lang`（IMP-115）の値で、別名（`golang` / `py` / `js` など）も同じ言語として並べる。大文字と小文字を区別しない**（`i`。`data-lang` は書かれたとおりに出るため、`Go` や `JSON` もある）。割り当てに無い組は書かない（1 組目の色のまま）。**Dark は `#app[data-theme="dark"] .markdown-body …` と書く**（詳細度で Light の行に勝たせる）。4.149.0 までは `#app[data-view="github"] .is-markdown …` と書き、`GitHub view` の間だけ効いた。
- **言語が `yaml` と `toml` の組は、Front Matter の原文にも効かせる**（DSP-013。4.335.0。[BUG-244](../bugs/2027-01-01-bug-244-front-matter-yaml-colors.md)）。同じ規則に、`#app .markdown-body .front-matter[data-format="yaml"] > .front-matter-source .nt` の形の選択子を並べて書く（`data-format` は Go が付ける `yaml` か `toml`。IMP-125）。`toml` は、いまは割り当てが無いので何も出ない。
- **太さ（`font-weight: bold`）は、割り当ての GitHub の系統が `pl-mh`（Markdown の見出し。4.222.0）と `pl-mdr`（diff の範囲の行。4.223.0）の組にだけ書く**（DSP-013）。GitHub の CSS は、色を付ける系統のうちの一部だけを太字にする。系統ごとに決め、言語ごとの例外を `chroma.css` に手で足さない。
- 割り当ての初めの値は、GitHub が色を付けた見本と比べて決める（BR-055）。**`genchroma` はネットワークに出ない**（CI が毎回実行し、生成物との差を見るため。BR-041）。
- **`WithLineNumbers(false)` だけでは足りない。** goldmark-highlighting は info string の属性（```` ```go {linenos=table} ````）から行番号を有効にできる。文書側から MD-032 を破れてしまうため、`WithCodeBlockOptions` で `WithLineNumbers(false)` を返し、属性由来の設定を打ち消す（属性より後に適用される）。
- **言語指定の後ろの属性（```` ```go {nohl=true} ```` など）は、鍵の有無にかかわらず常に読まない**（4.86.0。利用者の判断。UT-206 のケース 6）。GitHub は言語指定の最初の語だけを使う（MD-002）。goldmark-highlighting は、ノードに属性があればそれを使い、無いときだけ言語指定の後ろの `{…}` を読む（v2 の `getAttributes`）。v1.1.0 はノードに属性を置かず `{nohl=true}` でハイライトが消えていたが、v1.2.0 でコードブロックに目印（IMP-120）を置いたことで鍵があるときだけ読まなくなり、**鍵が空のとき（テストだけ）は言語指定の後ろに書いた `data-ref` がそのまま出力されていた**（独立したレビューの指摘。NFR-030）。**すべてのフェンス付きのコードブロックに、出力しないノードの属性を置く**（`codeAttrTransformer`。ラッパ（IMP-115）が書くのは `data-ref` と `data-locked` と、行番号の目印の `data-line`（IMP-129。4.116.0。4.117.0 で書き足した）だけ）。上の `WithCodeBlockOptions` は、これがあっても残す。
- 登録する言語は MD-031 の一覧に限定してよい（AR-033）。限定する場合、`lexers.Get` が nil を返した言語はハイライトなしで出力する。
- **色付けに時間のかかりすぎる YAML は、`fencedCodeRenderer` が、言語指定の無いブロックと同じ形で出す**（4.256.0。[BUG-184](../bugs/2026-12-29-bug-184-long-yaml-line-highlight.md)。MD-030。配置は `highlightcost.go` の `slowToHighlight`）。chroma の YAML の規則（`([^"\n{]*)(:)( )` など）は、字句の始まりごとに行の終わりまで調べ直す。
  - **手間** = 200 字を超える行の字句ごとに、その行の残りの字数（改行を含む）を足したもの。**ブロックで 400 万を超えたら色を付けない**（W1 で約 0.6 秒。遅い形はどれも 100 万あたり約 0.15 秒だった。JSON の形の行は、その 1/10 以下で済むので、早めに色を外すことになる）。
  - 200 字以下の行は数えない（1 行に数ミリ秒しかかからず、普通の文書を何千行並べても色が消えないようにするため）。字は Unicode の符号位置で数える。
  - **どの字からも字句が始まるとした手間**（1 行に n(n+1)/2）が 400 万以下なら、字句を取り出さずに色を付ける。公開文書の YAML のブロック 4,815 個は、どれも手間が 10 万以下だった。
  - 字句は chroma から順に取り出し、超えた所で止める。**時間ではなく数で決める**（同じ文書がいつも同じ HTML になるように。FR-161 の「描いた HTML が同じ」の確かめもこれに乗っている）。
  - 判定は、言語名を `lexers.Get` で引いた結果の名前（`YAML`）で行う（`yml` などの別名と、生 HTML の `<pre lang>` も同じになる）。
  - **対象の言語は `slowLexers` の一覧**: `YAML`・`Makefile`・`Java`・`TypeScript`（`tsx` も chroma ではこの名前）・`PowerShell`（後ろの 4 つは 4.257.0。[BUG-185](../bugs/2026-12-29-bug-185-long-line-highlight-other-languages.md)）。上限は同じ 400 万とする（W1 で、Makefile 約 1.2 秒・Java 約 0.8 秒・TypeScript 0.4〜0.8 秒・PowerShell 約 0.3 秒）。**すべての言語には当てない**——JSON や Go は同じ手間でも一瞬で終わり、1 行の長い JSON から色が消えるため。
  - **言語が `markdown` のコードブロックは、中のブロックを 1 つずつ見て、どれかが遅ければ全体に色を付けない**（同）。chroma の Markdown の規則は、中のブロック（行の頭の ` ``` ` と言語の名前）を、その言語の規則に渡し直すため。見つけ方は chroma と同じ書き方（`markdownFencePattern`）にする。文章の長い行は数えない。
- **色付けの終わらない言語を、chroma の登録簿で差し替える**（4.258.0。[BUG-186](../bugs/2026-12-29-bug-186-endless-highlight.md)。MD-030。`highlightlexers.go` の `replaceEndlessLexers`。`newFencedCodeRenderer` が初めに 1 回だけ呼ぶ）。chroma の規則には、1 文字も進まずに同じ状態を回り続けるものがある。**1 回の呼び出しの中から戻らない**ため、字句を数えて止めることも、外から止めることもできない。
  - **`Jungle` と `SquidConf`**（`uncoloredLexers`）は、すべてを本文の文字として読む規則に差し替える。`fencedCodeRenderer` は、この 2 つを言語指定の無いブロックと同じ形で出す。
  - **`Standard ML`** は、`ename` の状態の先頭に、名前の続かない `exception` を予約語として読み進める規則を 1 つ足す（`smlRules`）。ほかの出力は変えない。
  - **呼ぶ側で言語の名前を見るだけでは足りない。** Markdown や Org Mode の規則は、中に書いたブロックの言語を登録簿から引いて使う。差し替えれば、その中でも回り続けず、外側の色も残る。
  - **chroma を上げるときは、この 3 つを見直す**（2.27.0 でも直っていない）。ほかの 252 言語は、規則の上で回り続けうるものと規則を書き出せなかったもの（合わせて 23 言語）を長めに、残りも短く、でたらめな入力で試した。終わらないものは無かった（無いことの証明ではない）。
- **色付けは `renderHighlighted` の中で行い、パニックはそこで `recover` する**（IMP-022, FR-111。同）。失敗したブロックは、言語指定の無いブロックと同じ形で書く。**途中まで書いた分が残らないように、別の場所に書いてから写す。** 分かっているのは `YANG`（注釈の中の `/*`）と `PSL` である。
- 言語名のエイリアス解決は chroma の機能に委ねる。

### IMP-115: コードブロックのラッパと Mermaid **MUST**

FR-060 / MD-080 を実装する。すべてのコードブロックを共通のラッパで包み、フロントエンドがコピーボタンと Mermaid 描画の対象を識別できるようにする。

出力する構造:

```html
<div class="code-block" data-lang="go" data-ref="0123456789abcdef:code:0">
  <pre class="chroma"><code>…ハイライト済み…</code></pre>
</div>

<div class="code-block" data-lang="mermaid" data-mermaid="1"
     data-ref="0123456789abcdef:mermaid:0"
     data-source="graph TD&#10;  A--&gt;B">
  <pre class="mermaid-source">graph TD
  A--&gt;B</pre>
</div>
```

- **WaveDrom のブロックも Mermaid と同じ形で出す**（FR-150, MD-088。4.131.0）: `data-lang="wavedrom"`・`data-wavedrom="1"`・`data-ref="<鍵>:wavedrom:<n>"`・`data-source`（原文）・`data-line`・中の `pre.wavedrom-source`。対象は言語指定が `wavedrom` のフェンスだけとし、大文字小文字を区別しない。**Go 側は WaveJSON を解かず、正しいかも見ない**（AR-031）。番号の数え方・前置きが行ごとに違うときの `data-locked`・鍵が空なら付けないこと・行の包みは、すべて Mermaid と同じ規則とする。1 つ以上出力したら `Result.NeedsWaveDrom = true` とする。
- **図のブロック（Mermaid・WaveDrom と、PlantUML の IMP-119）にだけ `data-source` 属性を付け、原文を重複して持たせる**（4.105.0 で「Mermaid ブロックにのみ」から直した。上の例の `code:` の目印も同じ版で足した。4.75.0 からフェンス付きのコードブロックにも付く）。Mermaid は描画後に `<pre>` が SVG へ置き換わり、DOM から原文が失われる。これがないと、描画後にコピーボタン（FR-060）がソースを取得できず、テーマ切り替え時の再描画（IMP-231）もできない。
- `data-source` の値は HTML 属性としてエスケープする（改行は `&#10;`）。Base64 等の追加のエンコードは行わない。デバッグ時に目視できる形を保つため。ただし最後段のサニタイズ（IMP-116）が数値文字参照を実体へ戻すため、**最終的な出力では改行がそのまま現れる**。要求は「値として改行が保たれること」であり、表記の形ではない。
- **Mermaid ブロックには目印 `data-ref="<鍵>:mermaid:<n>"` を付ける**（IMP-120, NFR-030）。n は Mermaid ブロックを**描画される順**（脚注の中のものは、脚注が末尾へ移った後の位置。BUG-027）に数えた番号（0 起点。描画に失敗するものも数える。FR-120 の「同じ対象」と同じ数え方）。**フロントエンドは鍵の合うブロックだけを描画し、鍵の合うブロックの `data-source` だけを使う**（IMP-230, IMP-221）。生 HTML で `class="code-block"` と `data-mermaid` と `data-source` を書けば同じ形を作れる（サニタイズは形しか見られない。IMP-116）。**目印で見分けないと、Go 側を経ていない図が描かれ、見えている内容と違う原文がコピーされる**（[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。鍵が空なら付けない（IMP-110）。
- 通常のコードブロックには `data-source` を付けない。原文は `pre code` の `textContent` から取得できる（IMP-221）。**コピーされるのは見えている文字列そのもの**であり、偽装の余地が無い。
- **フェンス付きのコードブロック（図と数式を除く）には、目印 `data-ref="<鍵>:code:<n>"` を付ける**（4.75.0。FR-145）。編集モードで書き換える対象を、生 HTML で装ったものと見分けるためである（NFR-030）。番号は IMP-120 の `walkRefs` が振る。**前置きが行ごとに違うブロック（IMP-121 の `Locked`）には `data-locked="1"` も付ける**（編集のボタンを淡色にする。UI-053, IMP-264）。字下げ形式のコードブロック・` ```math `・生 HTML の `<pre>` には付けない（FR-145 の対象外）。鍵が空なら付けない。
- **Mermaid・PlantUML・WaveDrom のブロックの目印は、書き換え（FR-145）の対象を指す目印にもなる**（IMP-122）。前置きが行ごとに違うものには、同じく `data-locked="1"` を付ける。
- ラッパが出すのは `<div class="code-block">` だけであり、内側の `<pre>` / `<code>` は chroma が出力する。ハイライトできない場合（言語指定なし・未知の言語）は chroma を通らないため、ラッパ側で `<pre><code>` を補う。`chroma` クラスが付くのは `<pre>` であり、ハイライトされたブロックに限る。
- `mermaid` ブロックを 1 つ以上出力した場合、`Result.NeedsMermaid = true` とする。
- `math` 言語のコードブロックは Mermaid ではなく数式として扱う（IMP-113）。
- `plantuml` / `puml` 言語のコードブロックは PlantUML として扱う（IMP-119）。ラッパの形は同じであり、属性だけが違う。
- **Mermaid のブロックへ差し替えるとき、フェンスのノードの位置と中身の行を写す**（4.116.0。IMP-111, IMP-129）。

**行の包みと行番号の目印**（FR-028。4.116.0）

```html
<div class="code-block" data-ref="0123456789abcdef:code:0" data-line="0123456789abcdef:12">
  <pre><code><span class="line"><span class="cl">first line
</span></span><span class="line"><span class="cl">second line
</span></span></code></pre>
</div>
```

- **言語指定の無いフェンス付きのコードブロック・chroma が知らない言語のもの・字下げ形式のコードブロックと、図の原文（`pre.mermaid-source` / `pre.plantuml-source` / `pre.wavedrom-source`）も、1 行ずつ chroma と同じ形で包む**（`<span class="line"><span class="cl">…</span></span>`。行の終わりの改行は `cl` の中に入れる。**中身の空行も 1 行として包む**（FR-028 の「コードブロックの中の空行は番号を出す」。4.116.0）。**利用者の判断**）。行番号（IMP-129, IMP-267）が各行の位置を要素から読むためである——ブロックの高さを行の数で割る方法は、日本語の代替フォントで行の高さが揺れるとずれる（実現性検討の 3.3）。**ハイライトしたブロックは chroma が既にこの形で出す**（chroma v2.14.0 の `formatters/html`）。
  - **ハイライトしていない印（`<pre>` に `chroma` クラスを付けない）は変えない。**
  - 包んでも `textContent` は変わらないため、**コピー（IMP-221）と検索（IMP-241）と編集欄に出す中身（IMP-264）で得る文字は変わらない**。図の描画は `data-source` を使う（IMP-230）。
  - goldmark-highlighting（v2.0.0-20230729083705）は、ハイライトしないブロックの行をラッパの関数（`codeBlockWrapper`）の 2 回の呼び出しの間にそのまま書き、ラッパからは包めない。**包む手立ては実装で選ぶ**（例: フェンス付きのコードブロックの描画器を包み、chroma で言語を引けないときは自前で書く。言語指定の後ろの属性は読ませない（IMP-114）ため、引けるかどうかは言語名だけで決まる）。
  - 中身の行が無いブロックは `span.line` を出さない。
  - **出力の HTML が変わるため、ゴールデン（UT-214）は差分を読んでから更新する**（UT-039）。差分の種類（行番号の目印・行を包むこと・Front Matter の器）は UT-214 に書いた（4.118.0）。
- **器の `div.code-block` に行番号の目印 `data-line` を付ける**（値は中身の 1 行目。IMP-129）。図の器も同じ（IMP-119）。目印を付けるのは `refTransformer`（IMP-120）がノードに置いた属性を、ラッパが書く形とする（`data-ref` と同じ。`codeBlockWrapper` が書く属性の一覧に `data-line` を足す）。

**生 HTML の `<pre lang="…">`**（MD-030。4.160.0。[BUG-088](../bugs/2026-12-19-bug-088-raw-html-pre-lang.md)）: 本文の goldmark の出力（Front Matter の器を足す前）を、生 HTML があるときだけサニタイズの前に走査し、`lang` の付いた `pre`（値の前後の空白を除いて空でないもの）を、同じ言語のフェンス付きのコードブロックへ置き換える。

1. 中の文字を集める——タグを落とし、文字参照を解き、開きのタグの直後の改行 1 つを落とす（HTML の読み方と同じ）。閉じの `</pre>` が無ければ置き換えない（入れ子の `pre` は数えて対を取る）
2. 言語名を小文字にし、`^[a-z0-9_+#.-]+$` に合えばその名前を言語指定に、合わなければ言語指定の無い囲いにする。囲いは中の文字の最も長い `` ` `` の並びより 1 つ長く（3 以上）し、中の文字の末尾に改行が無ければ足す
3. **本文と同じ goldmark で、同じ鍵（`refKey`）を渡して変換し直す**（`TextRefs` と行の目印は付けない）。色付け・図のブロック・数式・PlantUML の取り込み指令の検査・`Needs…` の旗がフェンス付きと同じになる
4. 出力の目印 `<鍵>:<種類>:0`（種類は `code` / `mermaid` / `plantuml` / `wavedrom`）を `<鍵>:<種類>:h<n>` に書き換える。n は種類ごとに、文書の中で何番目の `<pre lang>` から作ったものか（0 起点）。**`h` の付いた目印は書き換え（FR-145）の対象にしない**——`walkRefs` の番号（IMP-120）とは別に数え、`document.ParseRef` は拒む（UT-108）。フロントエンドは描画・コピー・図のボタンにだけ使う（IMP-260）
5. 置き換えた結果も、本文と一緒にサニタイズ（IMP-116）を通る（迂回経路を作らない。AR-031）

### IMP-116: サニタイズ **MUST**

MD-072 を実装する。変換パイプラインの最後段に固定で置き、迂回経路を作らない（AR-031）。

```go
// Policy は MD-072 の許可リストを実装した bluemonday ポリシーを返す。
func Policy() *bluemonday.Policy
```

ポリシーの要点:

- 許可要素は MD-072 の一覧をハードコードする。設定で緩められるようにしない。**4.74.0 で `strike` が加わった**（MD-072。手書きの取り消し線として読む。IMP-124）。
- `img` には `src` / `alt` / `width` / `height` を許可する（`width` / `height` の値の形は下の「表の外の属性」の表。4.170.0 までは数字だけ）。`a` には `href` を許可する。**`title`・`dir`・`lang`・`id` は、許すすべての要素に許可する**（4.160.0。下の「表の外の属性」と `id` の項。MD-072）。
- **URL の属性（`img` の `src` と `a` の `href`）は同じ規則で通す**: `http` / `https` / `mailto` の URL、相対パス（`#` アンカーと、内部アセットサーバのパス `/__local/` を含む）、`data:` の画像（下の `data:` の項。**`img` と `a` の両方で通す**）。`javascript:` / `vbscript:` などは除去する（MD-072）。**4.105.0 で実物に合わせた**——それまでは `img` の `src` を「`http`・`https`・`/__local/` のみ」、`a` の `href` に `data:` を含めない形で書いていた（方針 A）。`mailto` の `img` は表示されないだけで害は無い。
- **生 HTML の `img` の `src` も、画像の記法と同じ規則（IMP-118）で `/__local/<パス>?v=<版>` へ書き換える**（4.105.0。[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)。UT-210 のケース 12〜16）。相対パスと絶対パスを書き換え、`http` / `https` / `data:` はそのまま。**書き手が書いた `/__local/x.png` も絶対パスとして 1 回だけ書き換える**（`/__local/%2F__local%2Fx.png`。画像の記法の `![](/__local/x.png)` と同じ。「`/__local/` で始まれば飛ばす」とすると、書き手の値を Go が出した内部の URL として素通しする。UT-210 のケース 15）。**書き換えないと、WebView のページの URL を基準に解かれ、壊れた画像になる**（v1.0.0 から。`![](img/x.png)` は表示されるのに `<img src="img/x.png">` は表示されなかった）。
  - **どの画像も 1 回だけ書き換える。** 書き換えはサニタイズの後の走査（下の `id` と `input` と同じ 1 回の走査）で生 HTML の `img` に当てる。**この走査では、Go が書き換えた画像の記法の URL と、書き手が生 HTML に書いた URL を、形で見分けられない**——画像の記法の URL をもう一度書き換えると二重になる（UT-210 のケース 16。生 HTML と画像の記法を並べても同じ `?v=` になる）。**二重に書き換えない手立ては実装で選ぶ**（例: 画像の記法の書き換え（IMP-118 の `imageTransformer`）も同じ走査へ移し、すべての `img` を 1 か所で書き換える。**rc.3 の実装が選んだ手立ては IMP-118 に書いた**。4.111.0）。**ただし、画像の記法でいま表示できる画像を表示できなくしてはならない**——画像の記法の書き換えを単純にサニタイズの後へ移すと、下の制限の 2 つ（ドライブ文字で始まる絶対パス・空白を含むパス）が画像の記法でもサニタイズで先に落ちる。
  - **制限**: 生 HTML の `img` で、**ドライブ文字で始まる絶対パス**（`C:/img/a.png`。`c:` のスキームと読まれ、許可したスキームに無い）は、**サニタイズが先に `src` を落とすため書き換えられず、表示しない**（4.105.0。BUG-033 の範囲の外として受け入れた。利用者の判断。GitHub も表示しない）。画像の記法（`![](C:/img/a.png)`）なら書き換えの後にサニタイズを通るため表示される。**空白を含むパスは、4.160.0 からサニタイズの前の走査で空白を `%20` に置き換えるため、表示する**（下の `style` の走査の項。[BUG-087](../bugs/2026-12-19-bug-087-raw-html-url-space.md)。4.159.0 までは、bluemonday が空白を含む URL を通さず、表示しなかった）。
- `title` は許すすべての要素に許可する（4.160.0。それまでは `a`・`img`・`abbr` だけ。`abbr` は `title` がなければ許可要素として意味を持たない）。
- `class` 属性は `a` / `p` / `div` / `span` / `pre` / `code` / `ol` / `li` / `sup` に許可する。**値は、次の語を空白で区切って並べたものだけを通す**（語の完全一致。接頭辞で許可しない）。**「など」で濁さず、自前で出力するものをすべて列挙する。** 任意のクラス名を通さない。
  - `code-block` / `mermaid-source` / `plantuml-source` / `wavedrom-source`（IMP-115, IMP-119。最後の 1 つは 4.131.0）
  - `markdown-alert` / `markdown-alert-title` / `markdown-alert-note` / `markdown-alert-tip` / `markdown-alert-important` / `markdown-alert-warning` / `markdown-alert-caution`（IMP-112）
  - `math-inline` / `math-block`（IMP-113）
  - `footnotes` / `footnote-ref` / `footnote-backref`（脚注。MD-050）。**印の付いた名前（`<印>footnotes` など。IMP-111）だけを通し、書き手が書いた印の無い名前は落とす**（4.251.0。[BUG-179](../bugs/2026-12-29-bug-179-author-footnote-class.md)。`class` にほかの語が並んでいても、値ごと落ちる）。印は、サニタイズの後に出力のすべての場所から取り除く（生 HTML が無くて走査を省く文書でも）
  - `image-file`（画像ファイルの表示。IMP-128。4.75.0）
  - `line-mark`（生 HTML のブロックの前に置く行番号の目印。`span`。IMP-129。4.116.0）
  - `front-matter` / `front-matter-table` / `front-matter-source`（Front Matter の器。`div`。IMP-125。4.116.0）/ `front-matter-body`（TOML の原文を本文として描いたもの。`div`。IMP-125。4.160.0。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）
  - chroma のクラス（`chroma` とトークンクラス。下記）。**行を包む `line` / `cl` も chroma のクラスとして通る**（`chroma.StandardTypes` の `Line` / `CodeLine`）。言語の無いコードブロックと図の原文を包むのにも同じ語を使う（IMP-115。4.116.0）
  - **文字色のクラス（`md-color-red` など）は入れない**（下の `style` の後処理だけが付ける）
- `div` の `data-lang` / `data-mermaid` / **`data-plantuml`** / **`data-puml-error`** / `data-wavedrom`（4.131.0） / `data-source` / `data-ref`（コードブロックと図のブロックの目印。下記）/ **`data-locked`**（値は `1` だけ。IMP-115）/ **`data-fence`**（` ```math ` のブロック数式の印。値は `1` だけ。IMP-113。4.146.0）を許可する。**4.116.0 で、Front Matter の器（IMP-125）の `data-format`（値は `^(?:yaml|toml)$`）と `data-error`（値は `^[0-9]*$`。空文字を含む）を足した。****4.160.0 で、別名を使った YAML の印 `data-alias`（値は `1` だけ。IMP-125。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）を足した。****4.259.0 で、GitHub がエラーに書く位置 `data-escape`（値は `^[1-9][0-9]*:[1-9][0-9]*$`。IMP-125。[BUG-187](../bugs/2026-12-29-bug-187-yaml-quote-escape.md)）を足した。****4.273.0 で、原文の後ろの空行の数 `data-tail`（値は `^[1-9][0-9]{0,3}$`。IMP-125。[BUG-199](../bugs/2026-12-30-bug-199-front-matter-error-blank-lines.md)）を足した。****4.282.0 で、読めない YAML の原因の語 `data-problem`（値は `^[A-Za-z][ -~]{0,99}$`。IMP-125。[BUG-207](../bugs/2026-12-30-bug-207-front-matter-yaml-error-look.md)）を足した。****PlantUML の 2 つを落とすと、描画対象と拒んだブロックがフロントエンドから見えなくなる**（IMP-119, IMP-233）。
- **`id`（値は `^\S+$`）は許すすべての要素に、`name`（同じ形）は `a` に許可する**（4.160.0。[BUG-086](../bugs/2026-12-19-bug-086-raw-html-id-anchor.md)。4.159.0 までは `id` を `h1`〜`h6` / `li` / `sup` / `div` だけに許し、`<a name="x">` と `<span id="x">` は残らなかった）。どちらもサニタイズの後の走査で `user-content-` を付ける（下の `id` の項）。**許可する要素を変えるときは、MD-072 と本項を同時に直す。**
- **許さない要素のうち、bluemonday が中身ごと飛ばす要素（v1.0.27 の `addDefaultSkipElementContent`）は、`frame`・`frameset`・`noscript`・`nostyle`・`object` について中身を残す**（`AllowElementsContent`。MD-072。4.160.0。[BUG-084](../bugs/2026-12-19-bug-084-raw-html-disallowed-tags.md)）。残りの 6 つ（`iframe`・`noembed`・`noframes`・`script`・`style`・`title`）は tagfilter（IMP-111）でタグにならず届かないが、飛ばす扱いを残す（万一届いても中身を出さない）。**4.159.0 までは 11 個とも中身ごと飛ばし、閉じのタグが無いと文書の終わりまで飛ばしていた。**
- **`open` は `details` に限って許可する**（MD-026, MD-072。4.157.0。[BUG-081](../bugs/2026-12-18-bug-081-details-open.md)）。値は縛らない（HTML では書いてあれば開く。GitHub も見ない）。イベントの属性（`ontoggle` ほか）はどの要素にも許可していないので、`open` を許しても落ちる（UT-209 のケース 60）。
- **表の属性**（MD-072 の表。4.131.0）。値はどれも正規表現で縛る。

  | 属性 | 要素 | 正規表現 |
  | --- | --- | --- |
  | `colspan` | `th` `td` | `^(?:1000\|[1-9][0-9]{0,2})$` |
  | `rowspan` | `th` `td` | `^[0-9]{1,5}$` |
  | `valign` | `th` `td` `tr` `thead` `tbody` `tfoot` | `(?i)^(?:top\|middle\|bottom\|baseline)$` |
  | `width` / `height` | `table` `th` `td` | `sizePattern(4)`（下の「大きさの値」。4.210.0。[BUG-149](../bugs/2026-12-27-bug-149-table-cell-size.md)） |

  **GFM の表には付かない**（Go が出すのは `align` だけ）ため、並べ替え（FR-130）とセルの編集（FR-142）の「1 つのセルは 1 行 1 列」の前提は崩れない。生 HTML の表は目印（IMP-120）を持たず、どちらの対象にもならない。
- **表の外の属性**（MD-072 の表。4.160.0。[BUG-085](../bugs/2026-12-19-bug-085-raw-html-attributes.md)）。値はどれも正規表現で縛る（`title` を除く）。`caption` は許可要素から外す（タグが落ち、中の文字はブラウザが表の前へ出す）。

  | 属性 | 要素 | 正規表現 |
  | --- | --- | --- |
  | `start` | `ol` | `^-?[0-9]{1,9}$` |
  | `value` | `li` | `^-?[0-9]{1,9}$` |
  | `type` | `ol` | `^[1aAiI]$` |
  | `type` | `ul` | `(?i)^(?:disc\|circle\|square)$` |
  | `dir` | 許すすべての要素 | `(?i)^(?:ltr\|rtl\|auto)$` |
  | `lang` | 許すすべての要素 | `^[A-Za-z]{1,8}(?:-[A-Za-z0-9]{1,8})*$` |
  | `title` | 許すすべての要素 | 縛らない |
  | `width` / `height` | `img` | `sizePattern(5)`（下の「大きさの値」。4.209.0。[BUG-148](../bugs/2026-12-27-bug-148-image-size-trailing-text.md)） |
  | `media` | `source` | `^[A-Za-z0-9 ():,.\-/<>=]{1,200}$`（4.171.0） |
  | `type` | `source` | `(?i)^image/[a-z0-9.+\-]{1,40}$`（4.171.0） |
  | `srcset` | `source` | 縛らない。**サニタイズの後の走査で、候補を 1 つずつ組み立て直す**（下の「`source` の `srcset`」。4.171.0） |
  | `hspace` | `img` | `^[0-9]{1,2}$` |
  | `width` | `hr` | `^(?:[0-9]{1,3}\|(?:100\|[0-9]{1,2})%)$` |
  | `clear` | `br` | `(?i)^(?:left\|right\|all\|both\|none)$` |
  | `nowrap` | `th` `td` | 縛らない |
  | `frame` | `table` | `(?i)^(?:void\|above\|below\|hsides\|lhs\|rhs\|vsides\|box\|border)$` |
  | `rules` | `table` | `(?i)^(?:none\|groups\|rows\|cols\|all)$` |
- **大きさの値**（`img` と、`table`・`th`・`td` の `width` / `height`。MD-072。4.210.0。[BUG-149](../bugs/2026-12-27-bug-149-table-cell-size.md)）: `sizePattern(桁)` が `(?s)^[\t\n\f\r ]*[0-9]{1,桁}(?:\.[0-9]*)?(?:[^0-9.*].*)?$` を返す。**頭の数の桁だけを縛り、続きは縛らない**——ブラウザは HTML の属性の読み方で頭の数だけを読み（数のすぐ後ろの `%` は割合。ほかの文字は読み飛ばす）、GitHub は値をそのまま残す。**画像と表で別々に書かない**: 形を 2 か所に書いていたため、BUG-100 と BUG-148 で画像の値を広げても、表のセルの `14.28%` は落ちたままだった。桁の上限（画像 5・表 4）は Claude の案。

- **`align` は値を `(?i)^(?:left|center|right)$` に限って、`th` / `td` / `p` / `div` / `h1`〜`h6` / `img` / `table` と、`tr` / `thead` / `tbody` / `tfoot`（後の 4 つは 4.131.0）に許可する**（**大文字と小文字を区別しない**。`v1.2.0-rc.5` までは小文字だけで、`align="CENTER"` が落ちていた。MD-072）（4.105.0。[BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md)。rc.3 で直した——rc.2 までは `th` / `td` だけで、GitHub の README でよく使う `<p align="center">` の中央寄せが効かなかった）。表の桁揃えは、goldmark に align 属性で出力させることで、`style` 属性を許可せずに MD-024 を満たす（IMP-111）。**`style` を許すのと違い、値を 3 つの語に絞るため、配置や大きさを変えて画面の要素に重ねる（チェックボックスやセルのクリックを横取りする。MD-072）ことには使えない。****4.160.0 で値を足した**（MD-072。[BUG-085](../bugs/2026-12-19-bug-085-raw-html-attributes.md)）: `p`・`div`・`h1`〜`h6`・`th`・`td`・`tr`・`thead`・`tbody`・`tfoot` は `(?i)^(?:left|center|right|justify)$`、`img` は `(?i)^(?:left|center|right|top|middle|bottom|baseline|texttop|absmiddle|abscenter|absbottom)$`、`table` は今どおり 3 つ。
  - **4.212.0 で、文字を持つほかの要素と、値の `middle` を足した**（MD-072。[BUG-151](../bugs/2026-12-27-bug-151-align-elements.md)）: 要素の一覧は `sanitize.go` の `alignTextElements`、値は `alignTextPattern`（`(?i)^(?:left|center|middle|right|justify)$`）。1 つの要素に規則を 2 つ書かない（どちらかに合えば通るため、値の縛りが緩む）。
  - **4.270.0 で、`section` を `allowedElements` と `alignTextElements` の両方に足した**（MD-072。[BUG-197](../bugs/2026-12-30-bug-197-section-tag.md)）。**片方だけに足さない**——bluemonday は、属性を許した要素を、要素の一覧に無くても通す。一覧（`allowedElements`）は Alert の本文（IMP-112）と数式（IMP-146）の見分けも読むので、通る要素と食い違う。
  - **4.279.0 で、`tt` も両方に足した**（[BUG-205](../bugs/2026-12-30-bug-205-tt-tag.md)）。Alert の見分けにあった `tt` だけの例外は、要らなくなったので外した。中の文字の扱いは IMP-138・IMP-147。
  - **すぐ中が `<code>` の `<pre>` の `align` は、サニタイズの前の走査で落とす**（`colorstyle.go` の `preAlign`。上の `style` と同じ走査）。`<pre>` を読んだ時点では中が分からないので、出力の上の区間を控えておき、空白だけをはさんで `<code>` の開始タグが来たら、`align` を除いた綴りに書き直す。
- **`style` 属性は、`span` の `color` だけを、値が文字色の一覧（`TextColors`。FR-147）の Light の値であるときに限って通す**（MD-072。4.75.0）。値の大文字と小文字、コロンの後の空白の有無の違いは許す（bluemonday は `color:#D1242F` を `color: #D1242F` に整える。実現性検討の付録 A.3）。一覧に無い値・`color` 以外の指定・`span` 以外の要素の `style` は落とす。
  - **`color` 以外の指定を含む `style` は、`color` の指定も含めて落とす**（4.77.0。利用者の判断。MD-072）。**bluemonday は宣言ごとに絞り、許可した宣言だけを残す**（v1.0.27 の `sanitizeStyles`）ため、そのままでは `color: #d1242f; font-weight: bold` が赤で描かれ、Go が色と読むもの（IMP-123 と IMP-124 の「MarkView の形」）と食い違う——画面は赤いのに、`Default` を選んでも色が外れない。**生 HTML がある文書では、サニタイズの前に 1 回走査し、`style` が「一覧の色の `color` の宣言 1 つだけ」でない `span` の `style` を取り除く。** 末尾の `;` は許し、`!important` は含めない。**判定は IMP-123 と同じ関数で行う。**
  - **サニタイズの後の走査（下の `id` と `input` と同じ 1 回の走査）で、残った `style` を外し、`class` に `md-color-<名前>` を足す**（`md-color-red` など。既に `class` があれば語を足す）。色は CSS が与える——Light は一覧の Light の値、Dark は一覧の Dark の値で描く（FR-147, DSP-010, DSP-121）。**インラインの `style` のままでは、Dark で別の色に描けない**（CSS より `style` が勝つ）。
  - **`md-color-*` を `class` の許可リストに入れない。** 生 HTML で直接書いた `class="md-color-red"` は落ちる。色が付くのは許可した `style` を書いた `span` だけになり、**画面で色が付くものと、Go が色として読むもの（IMP-124）が一致する。** 入れると、書き手が色だけ付いて Go が色と読まない `span` を作れ、`Default` を選んでも色が外れない。
  - **生 HTML が無い文書では、この後処理も要らない**（`style` は生 HTML からしか来ない）。下の「走査を省いてよい」はそのまま成り立つ。
- **サニタイズの前の同じ走査（上の `style` の走査）で、`img` の `src` と `a` の `href` の値の前後の空白を除き、中の半角の空白を `%20` に置き換える**（MD-072。4.160.0。[BUG-087](../bugs/2026-12-19-bug-087-raw-html-url-space.md)）。bluemonday v1.0.27 は `RequireParseableURLs` の下で空白を含む URL を落とす。Go が出した URL（画像の記法とリンクの記法）は空白を含まないため、変わらない。**置き換えるのは空白だけで、スキームの検査はサニタイズが今どおり行う**（`java script:` も `javascript:` も落ちる。UT-209）。
- **同じ走査で、`src` のある `<image>` の開始タグ（自己終了を含む）の名前を `img` に替える**（MD-072。4.211.0。[BUG-150](../bugs/2026-12-27-bug-150-image-alias.md)。`colorstyle.go` の `readImageAlias`）。許可リストに `image` を足す形にしない——出力に `image` のタグが残り、後ろの走査（相対パスの書き換えと、段落で包むこと）が画像と見ない。`src` の無いものと、終了タグ `</image>` は替えない（サニタイズが落とす）。**見える文字の数え方（IMP-123）も同じ関数で見分ける**: 画像にならない `<image>` を 1 文字と数えると、画面と食い違い、その段落の修飾（FR-146）がすべて断られる。
- **行き先が空か `#` だけのリンクの `href` は、サニタイズの前に印（`#mv-link-<乱数>-…`。変換ごとの乱数）に替え、後で戻す**（MD-070。4.175.0。[BUG-106](../bugs/2026-12-20-bug-106-empty-link-destination.md)。`emptylink.go` の `emptyLinks`）。bluemonday v1.0.27 は `RequireParseableURLs` の下で URL を組み立て直し、**結果が空になるもの（`#` も）を `href` の属性ごと落とす**。許可は広げない。生 HTML のある文書では上の前の走査の中で、無い文書では goldmark の出力の `<a href=""` と `<a href="#"` の形だけを置き換える（この形のバイト列はタグにしか現れない）。**印を出力のどこにも残さない**（UT-209 のケース 92）。値の無い `<a href>` は空と同じに扱う。
- **`source` の `srcset`**（`<picture>` の出し分け。MD-072, FR-022。4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）: bluemonday v1.0.27 は `srcset` の URL を見ない（`src` だけを見る）ため、許可したうえで、サニタイズの後の走査（下の `id` と同じ 1 回の走査）で必ず組み立て直す。
  1. HTML の決まりで候補に分ける——空白と `,` を飛ばし、空白までを場所とする。**場所が `,` で終わっていれば、末尾の `,` をすべて除き、そこで候補を終える（添え書き無し）。そうでなければ、続く `,` までを添え書きとする**（`a.png, b.png 2x` は 2 つの候補）。場所を百分率エンコードで書き足さない（空白を含む場所は書けない）
  2. 添え書きは、無し・`^[0-9]{1,5}w$`・`^[0-9]{1,3}(?:\.[0-9]{1,3})?x$` だけを通す。それ以外の候補は落とす
  3. 場所が `data:` で始まるもの、ドライブ文字で始まるもの（`img` の `src` の制限と同じ）は落とす。`http://` / `https://` はそのまま、ほかは `rewriteImageURL`（IMP-118）で書き換える。**`file:` や `javascript:` などのスキームは、ローカルのパスとして書き換わり、配信されない**（画像の記法と同じ扱い）
  4. **ローカルの候補で、拡張子が画像の配信できるもの（`mdfile` の画像の表。IMP-105, IMP-161）でなければ落とす**——選ばれてから配信を拒まれると、`img` の画像へは戻らず、壊れた画像になる
  5. 候補が 1 つも残らなければ、`source` のタグごと取り除く。属性を増やさない（AR-031）
  6. **`media` か `type` が書いてあって、形（下の表）に合わない `source` は、要素ごと落とす。** 属性だけが落ちると条件の無い `source` になり、いつも選ばれてしまう。書いてあったかはサニタイズの後では分からないので、サニタイズの前の走査（上の `style` と同じ走査）で見て、その `source` の `srcset` を消しておく
- **一番外側に直にある生 HTML の `img` を、1 枚ずつ `<p>` で包む**（MD-071。4.181.0。[BUG-113](../bugs/2026-12-20-bug-113-image-only-line.md)。`rootimage.go` の `wrapRootImages`）。サニタイズの後の走査がすべて終わった出力に対して行う（走査を省く文書では行わない——生 HTML が無ければ、画像は必ず段落などの中にある）。
- **題から始まらない `details` の開始タグのすぐ後ろに、`<summary class="details-title">Details</summary>` を足す**（MD-026。4.274.0。[BUG-200](../bugs/2026-12-30-bug-200-details-without-summary.md)。`detailstitle.go` の `addDetailsTitles`）。上の画像の包みのすぐ後に行う。`wrapRootImages` と同じ骨組み（`numberedSkeleton`）を木に組んで、初めの子の要素と、題を足した `details` の中かを見る。**行の目印（`span.line-mark`。IMP-129）は書き手の要素に数えない**（空行の後ろに書いた題の前に入る）。木にできなければ足さない。クラスは画面の側が見分けるためのもので、書き手が書いた同じクラスはサニタイズで落ちている
  - **一番外側かは、`golang.org/x/net/html` の `ParseFragment`（器は `div`）で木を組み、根に直にあるかで決める。** 開いたタグを数えるだけの実装にしない——閉じ忘れた `<p>` は次の段落の始まりで閉じ、閉じ忘れた `<b>` は段落を出ても続くので、数えると取り違える（UT-209 のケース 99）
  - 木にするのは、タグの名前だけを写した骨組みである（文字と属性は写さない。`img` には通し番号を付ける）。出力には `<p>` と `</p>` を差し込むだけで、ほかのバイトは変えない
  - **`src` が `https://github.com/user-attachments/assets/` で始まる `img` は包まない**（先頭の一致で見る）
  - 木を組めないとき（入れ子が深すぎる文書）は、どれも包まない。見た目の余白のために文書を開けなくしない
  - 行番号の目印（`span.line-mark`。IMP-129）は包みの外（前）に残る。包んだ `<p>` に目印は付けない——書き手が書いた `<p>` と同じ扱いで、編集モードの対象にならない（FR-146）
- タスクリスト（MD-022）のため `input` の `type="checkbox"` / `checked` / `disabled` を許可する。MD-072 の許可要素に `input` はないが、これがないとタスクリストが描画されない。**bluemonday では属性を許可した要素が許可要素になる**ため、要素の一覧には足さない。**`disabled` は編集モードでも出力し続ける。** 外すのはフロントエンドであり、目印（IMP-120）の鍵が合う要素に限る（IMP-261）。
- **生 HTML の `id` 属性と、`a` の `name` 属性は、サニタイズの後に `user-content-` を前に付けた値へ書き換える**（MD-072, AR-053。`name` は 4.160.0。[BUG-086](../bugs/2026-12-19-bug-086-raw-html-id-anchor.md)）。既に `user-content-` で始まる値には付けない。**書き換えは下の `input` の後処理と同じ 1 回の走査で行い**、`id` 属性を持つ**開始タグと自己終了タグ（`StartTagToken` / `SelfClosingTagToken`）**だけを組み立て直す（トークンの種類、つまり末尾の `/>` の有無は保つ）。それ以外のトークンは `Raw()` のバイト列をそのまま書く（**例外は、画像の書き換え（IMP-118）が二重の書き換えを避けるために出力へ足したものを取り除くことだけ**——文字のトークンにも残さない。UT-210 のケース 18。4.108.0。4.160.0 の tagfilter の後は、中身を文字として読む要素が出力に残らず、変換を通しては来ないが、守りとして残す。4.161.0）。**bluemonday は `<div id="x"/>` を自己終了タグのまま出力し、ブラウザはこれを開始タグとして扱う**（bluemonday v1.0.27 の `sanitize.go`）。開始タグだけを見ると、接頭辞の無い `id` が本文に残る。**見出しと脚注の id は、出力の時点で接頭辞が付いている**（IMP-117, IMP-111）ため、この走査では変わらない。**同じ走査で、`src` を持つ `img` の開始タグと自己終了タグも組み立て直す**（上の画像の書き換え。BUG-033。4.105.0）。
  - **文書に生 HTML が 1 つも無く（構文木に `HTMLBlock` / `RawHTML` が無く）、TOML の Front Matter も無いなら、この走査を省いてよい**（NFR-011）。生 HTML が無ければ、出力の `id` と `input` はすべて自分で出したものである。**TOML の Front Matter があれば、生 HTML があるものとして、サニタイズの前と後の走査を行う**——本文の部分（IMP-125 の `front-matter-body`）を別の goldmark で描くため、構文木からは、その中に生 HTML があるかが分からない（4.171.0。[BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md)）。**画像の記法の書き換えは変換の中（IMP-118）に残し、この走査へ移さない**（rc.3 で決めた。`![](C:/img/a.png)` が `c:` のスキームとして先に落ちる）ため、生 HTML が無い文書の画像はこの走査を要らない（4.105.0 の条件文を、4.117.0 で決まった形に直した）。
- **`type="checkbox"` を持たない `input` を残さない。** bluemonday は、許可した属性が 1 つでも残れば要素を残す。**`<input disabled>` や `<input data-ref="…">` と書くと、`type` が落ちて文字の入力欄として本文に出る**（`type` の既定は `text`。bluemonday v1.0.27 で確認）。**属性指定だけでは例外を閉じ込められない。** サニタイズの後に `golang.org/x/net/html` のトークナイザで `input` の開始タグと自己終了タグ（`<input disabled/>`）を調べ、`type="checkbox"` を持たないものを取り除く。**それ以外のトークンは `Raw()` のバイト列をそのまま書き、出力を変えない**（ゴールデンテストに差分を出さない）。
  - **生 HTML がある場合は、数を数えて走査を省いてはならない。** **生 HTML の `<pre lang>` の置き換え（IMP-115）は、開きと閉じの間に Go が出したタスクと見出しを飲み込む**（中の文字だけが残る）。段落の中の `<pre lang="go">` と `</pre>` の間に Markdown の見出しを置くと Go が出した `id` が 1 つ消え、同じ数だけ生 HTML の `id="statusbar"` を足せば数が一致する（4.160.0 までは、bluemonday が `object` などを中身ごと捨てることで同じことができた。4.160.0 で中身を残すようにしたため、UT-209 のケース 24 と UT-219 のケース 12 の入力を 4.161.0 で替えた）。**`id` の数も `<input` の数も、書き手が合わせられる**（AR-053 の [BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md) の再発、`<input disabled>` が入力欄として残る）。
  - **組み立て直すタグの属性値は、HTML の属性値としてエスケープし直す。**
  - **「既に `user-content-` で始まる値には付けない」はこの走査に必須の規則である**——見出しと脚注の id は出力の時点で接頭辞が付いており、付け直すと二重になる。
- **目印の属性（IMP-120）を、値の形を正規表現で縛って許可する。** `data-ref` は `input` / `table` / `th` / `td` に限り `^[0-9a-f]{16}:(task:[0-9]+|table:[0-9]+|cell:[0-9]+:[0-9]+:[0-9]+)$`、`div` に限り `^[0-9a-f]{16}:(?:(?:code|mermaid|plantuml|wavedrom):h?[0-9]+|frontmatter)$`（`wavedrom` は 4.131.0）（`frontmatter` は 4.116.0。IMP-125）（**番号の前の `h` は、生 HTML の `<pre lang>` から作ったブロック。IMP-115。4.160.0。[BUG-088](../bugs/2026-12-19-bug-088-raw-html-pre-lang.md)**）、**`p` / `h1`〜`h6` / `li` に限り `^[0-9a-f]{16}:text:[0-9]+$`**（4.75.0）、`data-link` は `a` に限り `^[0-9a-f]{16}:` で始まる値だけを通す。**形を縛っても偽装は防げない**（書き手は同じ形を書ける）。**防ぐのは鍵である**——鍵は変換のたびに作られ、書き手は知りようがない（IMP-120）。形を縛るのは、それ以外の用途で属性を通さないためである。
- **`data-link-github` と `data-math-only-github`（IMP-125。4.219.0）は `span` にだけ、`data-math-github`（IMP-146。4.204.0）は `span` と `div` にだけ（`div` は 4.220.0）、値の頭が鍵の形（`^[0-9a-f]{16}:`）のものを許す**（IMP-138。4.163.0）。書き手も同じ形を書けるが、鍵が合わなければフロントエンドが触らない（IMP-260）。
- **`data-tex-github`（IMP-146。4.213.0）は `span` と `div` に、同じ形の値だけを許す。**
- **`data-no-link-github`（IMP-120。4.250.0）は `a` にだけ、`data-link` と同じ形の値だけを許す。**
- **`data-display`（IMP-113。4.206.0）は `span` と `div` にだけ（`div` は 4.220.0）、値が `block` か `default` のものを許す。**
- **行番号の目印 `data-line`（IMP-129。4.116.0）は、`p` / `h1`〜`h6` / `li` / `hr` / `thead` / `tr` / `div` / `span` に限り、値が `^[0-9a-f]{16}:[1-9][0-9]*$` のものだけを通す。** 偽装を防ぐのは鍵であり、形を縛る理由は `data-ref` と同じである。
- **`hidden` 属性は許可リストに足さない**（4.116.0）。Front Matter の表と原文を隠すのはフロントエンドであり（IMP-268）、Go の出力には付けない（IMP-125）。許すと、書き手が生 HTML で本文の一部を隠せるようになる（検索に当たるのに見えない文字を作れる）。
- 脚注の `role`（`doc-*`）を許可する。
- **chroma のトークンクラス（`k` `s2` `nf` など）は接頭辞を持たない。** 値を書き写すと chroma の更新で取りこぼし、コードが無色になる。`chroma.StandardTypes` から許可リストを組み立て、一覧の維持を不要にする。
- **`data:` の判定に bluemonday の `AllowDataURIImages` を使わない。** あれは `image/svg+xml` を許可する（MD-072 参照）。許可する種別を自前で `gif` / `jpeg` / `png` / `webp` に限る。**この判定は `img` の `src` と `a` の `href` の両方に当てる**（4.105.0 で実物に合わせた）。
- サニタイズ後に、想定したクラスや属性が失われていないことをユニットテストで確認する（IMP-040）。

- **図のファイル・画像ファイルの変換（IMP-126〜IMP-128）の出力も、このサニタイズを最後に通す**（4.75.0）。Go が組み立てた HTML でも迂回経路を作らない（AR-031）。

> [!IMPORTANT]
> `html.WithUnsafe()`（IMP-111）とこのサニタイズは対で意味を持つ。片方だけを変更してはならない。

### IMP-117: 見出しアンカーの生成 **MUST**

MD-021 を実装する。

```go
type slugger struct {
    used map[string]int
}

// Slug は GitHub 互換のアンカー文字列を返す。同一 slugger 内で
// 重複した場合、2 つ目以降に "-1", "-2" … を付加する。
func (s *slugger) Slug(text string) string
```

処理順序:

1. 見出しの AST からインライン記法を除いたプレーンテキストを組み立てる。**生 HTML のタグ（`RawHTML`）は除いて中の文字だけを残し、エスケープと文字参照は解く**（MD-021 の 1。`## A &amp; B` は `a--b`、`Heading.Text` は `A & B`。4.78.0 で明記した。UT-202 のケース 14・15）。**インラインコード（`CodeSpan`）の中の文字は、文字参照を解かずにそのまま使う**（`` ## `&amp;` `` の `Heading.Text` は `&amp;`、スラッグは `amp`。本文で文字どおりに表示される文字と同じにする。4.84.0。利用者の判断。UT-202 のケース 16）。ただし**行の改行は半角空白 1 つにする**（本文の `code` の中と同じ。CommonMark のコードスパン。4.86.0。UT-203 のケース 9）。**数値の文字参照は描画（goldmark の Writer）と同じ規則で解く**——10 進は 1〜7 桁を基数 10、16 進は 1〜6 桁で読み、0 と符号位置にならない値は U+FFFD とする（4.86.0。独立したレビューの指摘。UT-203 のケース 9）。goldmark の `util.ResolveNumericReferences` は 10 進を基数 0 で読み（`&#065;` が 8 進の `5`）、16 進の桁数の上限も無いため使わない。**goldmark の文字のノードは、エスケープ（`\*`）も文字参照（`&amp;`）も書かれたとおりの綴りで持ち、描画のときに解く**（goldmark v1.8.5 で実測。IMP-123 の表と同じ）。**両方をここで、1 回の走査で解く**（2 段に分けると `\&amp;` を取り違える。見える文字の対応付け（IMP-123）と同じ解き方にする）。`## a\*b` の `Heading.Text` は `a*b`（UT-203 のケース 8）。
   - **スラッグの元にする文字と `Heading.Text` は、1 回の走査で別々に組み立てる**（`headingText`。4.199.0。[BUG-138](../bugs/2026-12-27-bug-138-heading-anchor-rules.md)）。違うのは次の 4 つだけ（4.201.0 で改めた。[BUG-140](../bugs/2026-12-27-bug-140-outline-emoji-math.md)）:

     | 見出しの中のもの | `Heading.Text` | スラッグの元 |
     | --- | --- | --- |
     | 画像の代替テキスト（`ast.Image` と、`RawHTML` の `<img>`・`src` のある `<image>` の `alt`。後の 2 つは 4.215.0。[BUG-154](../bugs/2026-12-27-bug-154-outline-image-alt.md)） | **ほかに文字が無いときだけ入る** | 入らない |
     | 絵文字のショートコード | 絵文字の字 | 名前（どちらも `shortcode` のノードが持つ。IMP-147） |
     | 脚注の番号（`FootnoteLink.Index`） | 入らない | 入る |
     | 行の改行（`ast.Text` の `SoftLineBreak` / `HardLineBreak` と、`RawHTML` の `<br>`） | 半角空白 1 つ | 入らない |

     **文字で出すタグ（`RawHTML` のうち `isFilteredTag` のもの。tagfilter の 9 種。IMP-111）は、画面に出る文字を両方に入れる**（`filteredTagText`。4.299.0。[BUG-222](../bugs/2026-12-30-bug-222-heading-filtered-tag-text.md)。画像の代替テキストの中を除く）。書き出す綴り（`filterRawHTML` を当てたもの）を HTML として読み、文字だけをつなぐ——属性の値の中に書いたタグ（`<title x="<b>">`）は、本文では要素になるため。生 HTML の見出し（下の「生 HTML の見出し」）は出来上がった HTML から文字を集めるので、初めから入っており、**同じ中身なら、`##` で書いても `<h2>` で書いても同じ文字とアンカーになる**。

     数式の中身（KaTeX へ渡すもの。IMP-113 の `tex()`。前後の `$` は含まない。文字参照は解き、`\` は残す。4.233.0）は、両方に入る。
   - **`Heading.Text` は、Markdown の見出しも生 HTML の見出しも `outlineText(words, all)` で決める**（FR-040。4.215.0。[BUG-154](../bugs/2026-12-27-bug-154-outline-image-alt.md)）。`words` は代替テキストを除いた文字、`all` は入れた文字で、`words` が空白だけ（`strings.TrimSpace` で空）なら `all` を使い、続く ASCII の空白を 1 つに詰めて前後を落とす。`RawHTML` のタグが画像かは、サニタイズの前の走査と同じ `readImageAlias` を通して見る（`<image>` は `src` のあるものだけ。注釈・閉じのタグ・`span` の `alt` は読まない）。
   - **画像の代替テキストの中の数式と生 HTML のタグは、どちらにも入れない**——goldmark は、`alt` 属性にもそれを書かない（実測）。**絵文字のショートコードは文字のまま残る**（ノードにしない。MD-051。4.208.0。それまでは `alt` からも見出しの文字からも抜けていた）。
   - **脚注の番号は、この時点で決まっている**——goldmark は、参照を読んだ順に番号を付ける（脚注を末尾へ並べる変換より前）。
2. 1 文字ずつ小文字にする（`unicode.ToLower`）。**その前に `İ`（U+0130）を `i` と U+0307 の 2 文字に置き換える**——Go の小文字化は 1 文字の `i` にする（MD-021 の 2。4.199.0）。
3. **半角空白（U+0020）1 つにつき `-` を 1 つ書く。** **連続をまとめず、前後も落とさない**（MD-021 の 3）。まとめると、記号を除いた跡に並んだ空白が 1 つのハイフンになり、GitHub と食い違う。**`unicode.IsSpace` で見ない**（全角空白・タブなどは 4 で除去する。4.199.0）。
4. **`-` と、`unicode.IsLetter`・`unicode.IsDigit`・`unicode.In(r, unicode.M, unicode.Nl, unicode.Pc, unicode.Other_Alphabetic, unicode.Join_Control)` に当たる文字だけを残す。** それ以外は除去する（MD-021 の 4。`unicode.In` の分は 4.199.0）。**「非 ASCII なら残す」と書かない。** 全角の括弧・中黒・矢印まで残り、GitHub と違うアンカーになる。**`unicode.IsNumber` も使わない**（`①`・`²` まで残る）。
5. 重複時に連番を付与する。**スラッグが空なら連番を付けない**（空の見出しが 2 つあっても、どちらも空。6。4.78.0 で明記した）。
6. **`id` 属性の値は、スラッグの前に `user-content-` を付けたものとする**（MD-021, AR-053）。`Heading.ID` も同じ値にする（アウトラインが本文の要素を探すため。IMP-224）。重複の判定と連番はスラッグで行う（`test` / `test-1`）。
   - **スラッグが `user-content-` で始まっていても、必ず付ける**（`## user-content-foo` の id は `user-content-user-content-foo`）。「二重に付けない」は生 HTML の `id` だけの規則である（IMP-116）。
   - **スラッグが空なら、`id` 属性も `Heading.ID` も空とする**（接頭辞だけの `user-content-` を出さない。空の見出しがいくつあっても同じ id が並ばない）。

図のファイル（IMP-127）の図の見出しも、図の名前を `Slug` に渡す。

**生 HTML の見出し**（4.200.0。[BUG-139](../bugs/2026-12-27-bug-139-raw-html-heading-anchor.md)。`rawheading.go`）:

```go
// numberHeadings は、サニタイズとその後の走査が済んだ body の見出しのすべてに、文書の順でアンカーを付け、一覧を作り直す。
func numberHeadings(body []byte, headings []Heading, m *headingMarks) ([]byte, []Heading)
```

- **生 HTML の見出しがある文書だけで行う。** `rawHTMLTransformer`（優先度 90）が、生 HTML の中に見出しのタグがあるかを調べる。無ければ、見出しの変換（優先度 100）が今までどおりその場で番号を付け、出力は変わらない。
- あれば、見出しの変換は番号を付けず、**Markdown の見出しの `id` に仮の印（変換ごとの乱数）を入れる**。サニタイズの後の走査（IMP-116）と画像の包み（`wrapRootImages`）が済んだ HTML を、`wrapRootImages` と同じ形の骨組みにして `html.ParseFragment` に通し、文書の順に番号を付ける。**見出しの範囲を、タグの数で決めない**——`<h3>…</h2>` も閉じ、`<h2>` の閉じ忘れは次の見出しの始まりで閉じ、空行をはさんだ中身は Markdown として変換されている。
- **Markdown の見出しのスラッグの元は、構文木から作った文字（上の 1）を使う。** HTML からは、絵文字のショートコードの名前が分からない（HTML のブロックの文字だけは、名前を控えてある。IMP-147）。ただし、中に生 HTML の見出しがあるもの（`## <h2>A</h2>`）は、ブラウザが外側をそこで閉じるので、どちらも HTML から読む。
- **書き手の `id` がスラッグと違えば、見出しの中の先頭に `<span id="…"></span>` として残し、見出しの `id` はスラッグにする**——アウトラインは見出しだけを `id` で探す（`findHeading`。IMP-223）。スラッグが空なら、書き手の `id` を見出しに残し、`Heading.ID` もその値にする。
- **見出しの中の見出しの文字は、内側にだけ入れる。** 両方に入れると、何重にも入れ子にした入力で、文字の量が掛け算で増える（NFR-020）。
- 一覧（`Heading.Text`）の文字は、上の 1 の `outlineText` で決める（`<br>` は半角空白 1 つ）。文字の無い生 HTML の見出しは一覧に入れない（FR-040）。
- **印を出力に残さない。** 閉じていない引用符の属性（`<p title='`）は後ろの見出しを HTML ごと値として飲み込むので、最後に、残った印を取り除く。残すと、描くたびに違う HTML になり、コメントの書き込みの確かめ（IMP-139）も狂う。
- 木にできなければ（入れ子が深すぎる文書など）、生 HTML の見出しには付けず、Markdown の見出しだけに番号を付ける。
- `front-matter-body` の中（IMP-125）の見出しには付けない。

> [!IMPORTANT]
> **接頭辞を `Slug` の中で付けない。** `Slug` は MD-021 の 1〜5 を実装する関数であり、UT-202 はスラッグそのものを見る。接頭辞は `id` 属性へ書くときに 1 か所で付ける。**2 か所で付けると、`user-content-user-content-` が生まれる。**

### IMP-118: 画像 URL の書き換え **MUST**

FR-022 / FR-027 / AR-040 / AR-042 を実装する。

```go
// rewriteImageURL は画像の src（画像記法と生 HTML の img）を、WebView から取得できる形へ変換する。
//   http:// https://        → そのまま（MD-071）
//   data:image/…            → そのまま
//   絶対パス・相対パス       → /__local/<エスケープ済み絶対パス>?v=<版>（AR-040。版は下記）
func rewriteImageURL(src, baseDir string) string
```

- **対象は画像の記法（`![](…)`。構文木の `ast.Image`）と生 HTML の `img`（`<img src="…">`。`<p align="center">` などの中も）の両方で、同じ規則（この関数）で書き換える**（4.105.0。[BUG-033](../bugs/2026-11-30-bug-033-raw-html-img-relative.md)。UT-210 のケース 12〜16）。生 HTML の `img` は、サニタイズの後の走査（IMP-116。`id` の接頭辞・`input`・`style` の後処理と同じ 1 回の走査）で書き換える。
  - **どの画像も 1 回だけ書き換える。** 書き手が生 HTML に書いた `/__local/x.png` は、画像の記法の `![](/__local/x.png)` と同じく絶対パスとして書き換える（`/__local/%2F__local%2Fx.png`。UT-210 のケース 15）。**Go が書き換えた画像の記法の URL（`/__local/…?v=`）を、もう一度書き換えない**（UT-210 のケース 16）。サニタイズの後の走査では両者を形で見分けられないため、**二重に書き換えない手立ては実装で選ぶ**（例: 画像の記法の書き換えも `imageTransformer` から同じ走査へ移し、1 か所で行う。IMP-116）。**rc.3 の実装が選んだ手立て**（4.111.0 で書いた）: 画像の記法の書き換えは `imageTransformer`（サニタイズの前）のまま残し、**サニタイズの後の走査を行うときだけ**（文書に生 HTML があるか、TOML の Front Matter があるとき。IMP-116）、書き換えたローカルの URL（`/__local/` で始まるもの）の末尾に**変換ごとの乱数の印**（`mv-img-` と `crypto/rand.Text()`。**URL でも HTML でもエスケープされない英数字と `-` だけで作る**。4.216.0。[BUG-155](../bugs/2026-12-27-bug-155-image-mark-in-attribute.md)。4.215.0 までは `#` で始まり、`img` の `src` に飲み込まれると `%23` になって取り除けなかった）を付ける。サニタイズの後の走査では、`img` の `src` が印で終われば触らず、**印の無い `src` だけを書き手のものとして `rewriteImageURL` に通す**——書き手は印を知りようがない（生 HTML と GFM を変換ごとの乱数の鍵で見分ける IMP-120 と同じ考え方。属性の有無や形では見分けない）。走査を省くときは印を付けない。**印を付けるかと走査するかは、必ず同じ条件で決める**（4.171.0。[BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md)——走査だけを行うと、印の無い画像の記法の URL をもう一度書き換えて二重になり、画像が壊れる。`v1.2.0-rc.6` の実装は、TOML の Front Matter があって生 HTML の無い文書でこうなっていた）。図と画像のファイルの描画は書き換えない（生 HTML を持たない）。**手立てが出力に足すもの（印など）は、出力のどこにも残さない**（4.108.0。**走査の最後に、出力の全体から 1 回で取り除く**。4.216.0。[BUG-155](../bugs/2026-12-27-bug-155-image-mark-in-attribute.md)）——引用符を閉じ忘れたタグ（`<p title='`）は、後ろの画像の記法を HTML ごと属性の値として飲み込むので、`src` と文字の中だけを見ると残る（UT-210 のケース 33・34）。`textarea` / `xmp` のように中身を文字として読む要素の中の画像の記法は `img` にならず、書き換えた URL ごと本文の文字として出る（v1.0.0 から同じ。画像にはならない）。その文字にも、変換ごとに変わる値を持ち込まない（UT-210 のケース 18。rc.3 の実装の独立したレビューで、画像の記法の URL に付けた変換ごとの乱数の印が本文に出ることを見つけた）。
  - **生 HTML の `img` のうち、ドライブ文字で始まる絶対パス（`C:/img/a.png`）は、サニタイズが先に `src` を落とすため書き換えられず、表示しない**（制限。IMP-116。4.105.0。利用者の判断）。画像の記法では表示される。**空白を含むパスは、4.160.0 からサニタイズの前に空白を `%20` に置き換えて表示する**（IMP-116。[BUG-087](../bugs/2026-12-19-bug-087-raw-html-url-space.md)）。
  - v1.0.0 から 4.104.0 までは画像の記法だけを書き換えており、**生 HTML の相対パスの画像は、WebView のページの URL を基準に解かれて壊れた画像になっていた**（`v1.2.0-rc.2` の W1 で確かめた）。GitHub は生 HTML の画像も文書の場所から解く（MD-002, FR-022）。

- 相対パスは `baseDir` を基準に `filepath.Join` して絶対化する。先頭が `/` のパスは、OS を問わず絶対パスとして扱う（Markdown の URL は POSIX 形式で書かれるが、Windows の `filepath.IsAbs` はドライブレターを要求するため）。
- **Windows では、参照に書かれたドライブ文字を大文字にする**（`renderer.ResolveRef`。4.141.0。[BUG-074](../bugs/2026-12-14-bug-074-drive-letter-link.md)）。**相対パスでは、基準のディレクトリのドライブ文字を変えない**（4.142.0）——`ResolveRef` は、基準（表示中の文書のディレクトリ）の綴りに手を加えない。綴りを実物にそろえるのは、パスが外から入る所の仕事である（IMP-192。4.144.0。BUG-075）。リンクの経路（IMP-312）では `net/url` がドライブ文字を小文字にし、ツリーの行のパスと一致せずに強調されない（DSP-330）。画像の URL が指すファイルは変わらない。
- URL の組み立ては `internal/localurl` の `Encode` を使う（IMP-012）。**接頭辞とエスケープ規則を `renderer` 側に書かない。**解く側（IMP-161）と規則が食い違えば、ローカル画像がすべて 404 になる。
- 宛先は URL であるため、`%20` のような百分率エンコードを解いてからパスとして解決する。
- リンク（`a href`）は、**画像のように配信の URL へは書き換えない**。クリック時にフロントエンドが捕捉して Go 側へ渡すため（AR-060）、書かれた値を保持する。**例外は 2 つだけである**（4.171.0 で書いた）: Markdown のリンクのドライブ文字で始まる宛先の頭に付ける `/`（IMP-120。開くときに戻す。IMP-312）と、生 HTML の `href` の空白を `%20` にすること（IMP-116）。書かれたとおりの値は `data-link` にある（IMP-120）。
- **`<source>` の `srcset` の候補も、この関数で書き換える**（IMP-116 の「`source` の `srcset`」。4.171.0）。
- **ローカルの画像の URL には、ファイルの版をクエリで付ける**（`?v=<版>`。4.75.0。FR-022, FR-027。[BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md)）。版は `localurl.Version`（更新時刻と大きさ。IMP-160）で作り、`os.Stat` に失敗したら付けない（404 になるだけである）。
  - **WebView2 も WebKitGTK も、ページの中で一度読んだ画像を、`Cache-Control: no-store`（IMP-162）でも使い回す**（実測。BUG-026 は W1 / L1 の実機で確かめた）。MarkView はページを遷移しない（AR-060）ため、URL がパスだけで決まると、画像を書き換えて `F5` を押してもウィンドウを閉じるまで古い画像が出続ける。**版が変われば URL が変わり、取り直される。** 変わらなければ URL も同じなので、再描画のたびに取り直さない（ちらつかない）。
  - 配信側（IMP-161）はクエリを見ない（`localurl.Decode` は `EscapedPath` を受け取る）。版は取り直させるためだけのものであり、検査には使わない。
  - 変換のたびに、ローカルの画像ごとに `os.Stat` を 1 回呼ぶ（生 HTML の `img` も同じ）。`Locate` と `Visible` では呼ばず、書き換えもしない（URL を出さない）。

### IMP-119: PlantUML ブロックの取り出し **MUST**

FR-024 / MD-083 / MD-084 を実装する。IMP-115 のラッパの上に乗り、Mermaid と同じ形で出力する。

```html
<div class="code-block" data-lang="plantuml" data-plantuml="1"
     data-ref="0123456789abcdef:plantuml:0"
     data-source="@startuml&#10;Alice -&gt; Bob&#10;@enduml">
  <pre class="plantuml-source">@startuml
Alice -&gt; Bob
@enduml</pre>
</div>
```

- 対象は言語指定が `plantuml` または `puml` のフェンス。**大文字小文字を区別しない**（chroma の言語名解決と揃える）。**`uml` は対象としない**（MD-083）。
- **`data-source` を付ける**。描画後に `<pre>` が SVG へ置き換わり原文が失われるためであり、理由は IMP-115 と同じである（コピーボタンとテーマ切り替え時の再描画）。
- **目印 `data-ref="<鍵>:plantuml:<n>"` を、描画するブロックにも、下の検査で拒んだブロック（`data-puml-error`）にも付ける**（IMP-120）。n は PlantUML ブロックを**描画される順**（脚注の中のものは末尾。BUG-027）に数えた番号（0 起点。拒んだものも数える。FR-120 の「同じ対象」と同じ数え方。番号は IMP-120 の `walkRefs` が振る）。**フロントエンドは鍵の合うブロックだけを描画と理由の表示の対象にし、資産を読むかどうかも鍵の合うブロックの有無で決める**（IMP-233, NFR-013）。**目印が無いと、生 HTML で `data-plantuml` と `data-source` を書いたブロックが、下の検査を経ずに描画へ回る**（MD-084, NFR-032。[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。鍵が空なら付けない（IMP-110）。
- **`data-plantuml` を付けたブロック**を 1 つ以上出力した場合、`Result.NeedsPlantUML = true` とする（下記の検査で拒んだブロックは数えない）。

**取り込み指令の検査**（MD-084, NFR-032）

```go
// hasIncludeDirective は PlantUML ソースが外部を取り込む指令を含むかを返す。
func hasIncludeDirective(source string) bool
```

| 規則 | 内容 |
| --- | --- |
| 対象の指令 | `!include` / `!includeurl` / `!includesub` / `!import` と、**`from` を伴う `!theme`** |
| 位置 | **行頭**（前に空白があってもよい）にあるものだけを見る。PlantUML のプリプロセッサは行頭でしか効かない |
| 大文字小文字 | 区別しない |
| `!includesub` の前方一致 | **`!include` の検出で巻き込めない。** `!includesub` は `!include` で始まるが、`!includeurl` とともに別の指令である。どれも拒むため結果は同じだが、**将来 `!include` だけを許すことになったときに壊れる** |
| `!theme` | **`from` を伴わない `!theme plain` は拒まない**（組み込みテーマ。MD-083 で使えると定めている） |
| コメント | `'` で始まる行は検査の対象外とする |

- 検査に引っかかったブロックは、`data-plantuml` を**付けず**、`data-puml-error="include"` を付けて出力する。フロントエンドはこれを見て理由を表示し（FR-110）、**描画を試みない**。
- **引っかかったブロックは `NeedsPlantUML` を立てない。** 全部のブロックが拒まれた文書で PlantUML の資産（`plantuml.js` と `viz-global.js`。大きさは MD-085）を読むのは無駄である（NFR-013。4.105.0 で「5 MiB」の値を外した——版ごとに変わる）。

- **差し替えるとき、フェンスのノードの位置と中身の行を写す**（4.116.0。IMP-111）。器に行番号の目印（中身の 1 行目。IMP-129）を付け、原文の `pre.plantuml-source` は 1 行ずつ包む（IMP-115）。検査で拒んだブロックも同じ。

> [!IMPORTANT]
> **判定を Go 側に置くのは、描画処理系の振る舞いに依存しないためである**（MD-084, AR-031）。資産は BR-043 で自動更新されるため、上流がリモート取得を有効化してもこちらは気づかない。
>
> **フロント側で `XMLHttpRequest` を一時的に潰す方式は採らない。** 描画中だけ差し替える実装は副作用が読みにくく、描画が非同期（IMP-233）であるため元に戻す契機も定まらない。

### IMP-120: 編集・並べ替え・リンクの目印 **MUST**

FR-061 / FR-063 / FR-130 / FR-141 / FR-142 / FR-145〜FR-147 / **FR-029** / MD-084 / NFR-030 を実装する（FR-029 の Front Matter の器は 4.116.0。**行番号の目印（FR-028）は IMP-129 で定める**）。配置は `internal/renderer/editref.go`（**フェンス付きのコードブロックの囲いの行の記録と `FenceLocation` の組み立ては `fence.go`**。4.85.0。コードブロックと図のブロックの目印は IMP-115 / IMP-119 の描画器が出す）。

**GFM の構文に由来する要素にだけ、変換時に目印の属性を付ける。** フロントエンドは目印を見て、編集できる要素・並べ替えられる表・書かれたとおりのリンク先・**描画してよい図と、コピーに使ってよい原文（`data-source`）**を知る。**生 HTML で書かれた要素には付かない。**

| 対象（goldmark のノード） | 出力する属性 | 値 |
| --- | --- | --- |
| `TaskCheckBox`（タスクリストの項目） | `input` の `data-ref` | `<鍵>:task:<n>`。n は文書の中で何番目のタスクか |
| `Table`（GFM の表） | `table` の `data-ref` | `<鍵>:table:<t>`。t は文書の中で何番目の GFM の表か |
| `TableCell`（**ソース上に存在するセル**） | `th` / `td` の `data-ref` | `<鍵>:cell:<t>:<r>:<c>`。r は 0 が見出し行、c は列 |
| `Link` / `AutoLink` / `bareLink`（IMP-138） | `a` の `data-link` | `<鍵>:<書かれたとおりのリンク先>` |
| GitHub が文字だけで出すリンク（MD-070。4.250.0。[BUG-178](../bugs/2026-12-29-bug-178-colon-in-link-target.md)） | `a` の `data-no-link-github` | `<鍵>:1` |
| GitHub のほうが広い、裸の URL の範囲（IMP-138 の `linkRange`。4.163.0） | `span` の `data-link-github` | `<鍵>:<GitHub のリンクの文字>` |
| GitHub が文字のまま出す数式（IMP-146。4.204.0。ブロックは 4.220.0） | `span.math-inline` / `div.math-block` の `data-math-github` | `<鍵>:<GitHub が出す文字>`（両端の `$` を含む） |
| GitHub が書いたとおりには渡さない数式（IMP-146。4.213.0） | `span.math-inline` / `div.math-block` の `data-tex-github` | `<鍵>:<GitHub が渡す TeX>`（両端の `$` を含まない。改行はそのまま） |
| `GitHub view` の間だけ数式にする文字（Front Matter の表と TOML の本文の部分。IMP-125。4.219.0） | `span` の `data-math-only-github` | `<鍵>:<TeX>`（両端の `$` を含まない） |
| Mermaid のブロック（IMP-115） | `div.code-block` の `data-ref` | `<鍵>:mermaid:<n>`。n は文書の中で何番目の Mermaid ブロックか。**Mermaid ファイルでは `mermaid:0`**（IMP-127） |
| PlantUML のブロック（IMP-119。検査で拒んだものを含む） | `div.code-block` の `data-ref` | `<鍵>:plantuml:<n>`。n は文書の中で何番目の PlantUML ブロックか。**PlantUML ファイルでは何番目の図か**（IMP-126） |
| WaveDrom のブロック（IMP-115。4.131.0） | `div.code-block` の `data-ref` | `<鍵>:wavedrom:<n>`。n は文書の中で何番目の WaveDrom ブロックか。**WaveDrom ファイルでは `wavedrom:0`**（IMP-127） |
| **フェンス付きのコードブロック**（図と数式を除く。IMP-115。4.75.0） | `div.code-block` の `data-ref` | `<鍵>:code:<n>`。n は文書の中で何番目のコードブロックか。前置きが行ごとに違うものには `data-locked="1"` も付ける（FR-145） |
| **生 HTML の `<pre lang>` から作ったブロック**（IMP-115。4.160.0。[BUG-088](../bugs/2026-12-19-bug-088-raw-html-pre-lang.md)） | `div.code-block` の `data-ref` | `<鍵>:<種類>:h<n>`（種類は `code` / `mermaid` / `plantuml` / `wavedrom`）。n は種類ごとに数え、上の行の番号と重ならない。**書き換えの対象にしない** |
| **修飾できるブロック**（`Paragraph`・`Heading`・リストの項目の `TextBlock`。**`Options.TextRefs` が真のときだけ**。4.75.0） | `p` / `h1`〜`h6` / `li` の `data-ref` | `<鍵>:text:<n>`。n は文書の中で何番目の修飾できるブロックか（FR-146, FR-147） |
| **Front Matter の器**（IMP-125。4.116.0） | `div.front-matter` の `data-ref` | `<鍵>:frontmatter`（文書に 1 つまで。番号を持たない）。**鍵の合う器だけをフロントエンドが切り替える**（生 HTML で装った器を切り替えの対象にしない。FR-029, IMP-260） |

- **Markdown のリンクの宛先が「ドライブ文字・`:`・`/` か `\`」で始まるときは、`data-link` を付けた後で、宛先の先頭に `/` を付ける**（`href` が `/C:/docs/a.md` になる。4.141.0。[BUG-074](../bugs/2026-12-14-bug-074-drive-letter-link.md)）。サニタイズ（IMP-116）は `C:/docs/a.md` を `c:` というスキームの URL と読んで落とすが、この形は相対の URL として通る。**許可するスキームは増やさない**——1 文字のスキームを通すと、生 HTML の画像の制限（MD-072）まで変わる。**戻すのは `renderer.WrittenHref(href)` とし、付ける処理と同じファイル（`drivelink.go`）に置く**（形を 2 か所に書かない。IMP-312 が呼ぶ）。`C:foo.md`（ドライブの中の相対パス）と生 HTML の `<a>` は対象にしない。`data-link` は書かれたとおりのまま残す（FR-063）。
- **鍵（`refKey`）は変換のたびに作る乱数である**（IMP-102）。文書の書き手は変換より前に文書を書くため、**鍵を知りようがなく、生 HTML で目印を偽装できない**（FR-141, FR-063, NFR-030）。サニタイズ（IMP-116）が属性の形を通しても、鍵の合わない目印はフロントエンドが無視し（IMP-260）、Go 側も拒む（IMP-195）。
- 番号は 0 起点で、**描画される順**（脚注の変換の後の木の順。脚注の中のものは末尾。BUG-027）とする。数え方は IMP-121 の `Locate` と**同じ関数で**決める（`walkRefs`）。**2 か所に書くと、描画で付けた番号と書き込みで探す番号が食い違い、別のセルを書き換える。**
- **番号は、すべての AST 変換を終えた後の木の順で振る**（4.75.0。[BUG-027](../bugs/2026-11-08-bug-027-footnote-edit-ref-order.md)）。目印の変換（`refTransformer`）の優先度を 1000 とし、goldmark の脚注の変換（999）より後に走らせる（IMP-111）。**脚注の変換は、定義を文書の末尾へ移し、参照されていない定義を除き、参照の順に並べ替える。** v1.1.0 は目印を移す前の木（優先度 80）で振り、`Locate` は移した後の木で数えていた——**脚注の定義の中にタスクや表があると、押したものと別のチェックボックスやセルを書き換えた**（定義が本文より前・参照されていない定義・定義と参照の順の違い、の 3 つの形。BUG-027 の 1.1）。`Locate` も同じ構成で構文解析するため、同じ木で数える。
  - **図のブロックの番号も `walkRefs` で振る**（4.75.0）。v1.1.0 は図の変換器（`mermaidTransformer` / `plantUMLTransformer`）が番号を振り、`walkRefs` と共有しなかった——図が書き換えの対象でなかったためである。**図も書き換えの対象になった（FR-145）ため、描画で付けた番号と書き込みで探す番号を同じ関数で決める。** 図の変換器はノードを差し替えるだけとし、番号と目印の値は `refTransformer` がノードに持たせ、描画器（IMP-115, IMP-119）はそれを書く（描画器は複数の変換で共有されゴルーチンをまたぐため、変換ごとの状態を持てない。4.67.0 の理由はそのまま）。描画に失敗するブロック・拒んだブロックも数える（FR-120 の「同じ対象」）。
- **補われたセルには `data-ref` を付けない。** 行のセル数が見出し行より少ないとき、goldmark は空の `TableCell` を補う（ソース上の位置を持たない。`Lines().Len() == 0`）。付けないことで、フロントエンドは編集できないセルとして扱う（FR-142）。
- **`TaskCheckBox` は描画器を差し替える。** goldmark 標準の描画器は属性を出力しない。**差し替えた描画器は、標準の描画器と同じ文字列（属性の順と、末尾の半角空白 `> ` を含む）に `data-ref` を足しただけにする。** 違えると、ゴールデンテスト（IMP-041）の差分が目印以外にも出る。`Table` / `TableCell` / `Link` / `AutoLink` は、AST 変換で属性を与えれば標準の描画器が `data-` 属性として出力する（`html.RenderAttributes` は `data-` で始まる属性をフィルタに関わらず出す。goldmark v1.8.5 で確認）。
- **リンク先の「書かれたとおり」は `Link.Destination` の値とする**（FR-063）。goldmark は参照リンクを解決した後の宛先（定義に書かれた形）を `Destination` に持ち、`href` へ出すときにエスケープと実体参照を解いて百分率エンコードする。**`Destination` は原文そのものではない。** 山括弧で囲んだ宛先（`<./a b.md>`）は括弧が外れ（`./a b.md`）、バックスラッシュのエスケープと実体参照は解かれずに残る（`./a\_b.md` はそのまま）。**これを「書かれたとおり」とする。**
- **`AutoLink` は `Label(source)` の値とする。** `URL(source)` は `www.` で始まる裸の URL（MD-070）に `http://` を足すため、書かれた形ではない（`www.example.com/p` が `http://www.example.com/p` になる）。メールアドレスの `mailto:` は `href` にだけ付き、どちらにも入らない。
- **裸の URL とメールアドレス（IMP-138 の `bareLink`）の `data-link` は、リンクの見える文字とする**（4.163.0）。`www.` に足した `http://` と、メールアドレスの `mailto:` は入らない（`mailto:` を書いたものは入る）。
- **GitHub のほうが広い範囲をリンクにする所は、その範囲を `span` で囲み、`data-link-github` に `<鍵>:<GitHub のリンクの文字>` を書く**（IMP-138, IMP-269。4.163.0）。既定の表示のリンクは、その中の `a` である。**入れ子にしない。** 鍵が空なら囲まない。
- **GitHub が文字だけで出すリンク（行き先の最初の `/` より前に `:` があるもの。MD-070）には、`a` に `data-no-link-github` を付ける**（`nolink.go`。IMP-269。4.250.0）。`href` は変えない。
  - Markdown のリンクには構文木で、生 HTML の `<a>` にはサニタイズの前の走査（IMP-116 の `beforeSanitize`）で付ける。Markdown のリンクの行き先は、書かれたとおりの値と、文字参照と `\` を解いた値の両方で見る（`C:\docs\a.md` は解く前、`#a&#58;b` は解いた後の形で分かる）。
  - **付けるのは、既定の表示でリンクになるものだけである**——`:` の前に `#` か `?` があるものと、ドライブ文字（IMP-118）。知らないスキームは、サニタイズが `href` ごと落とす。
  - **脚注のリンクには付けない。** 行き先（`#user-content-fn:1`）に `:` を含むので、生 HTML の走査では `role`（`doc-noteref`・`doc-backlink`）で見分ける。**フロントエンドが行き先の形から見分けないのも、このためである。**
  - 書き手が書いた印は取り除いて付け直す。鍵が空なら付けない。
- **生 HTML の `<a>` には付かないため、フロントエンドは `href` を使う**（FR-063）。
- 属性値は HTML 属性としてエスケープする（IMP-115 の `data-source` と同じ扱い）。
- **行番号の目印（`data-line`）は IMP-129 で定める**（4.116.0）。属性を `data-ref` と分けるのは、1 つの要素が両方を持つためである（コードブロックの器は `code:<n>` と行の両方を持つ）。鍵は同じ `refKey` を使い、**鍵を読むのは `refs.js` だけとする**（IMP-260）。行の目印は番号を持たず、**`walkRefs` の数え方を変えない**。

**修飾の目印**（`text:<n>`。FR-146, FR-147。4.75.0）

- **`Options.TextRefs` が真のときだけ付ける**（編集モードの間だけ。利用者の判断）。全ブロックに付けると、HTML が 3〜5 割、変換の時間が 4〜12 % 増えた（実現性検討の付録 A.12）。**付けないときも、番号は同じに数える**（`Locate` と `Visible` は付けるかどうかを知らない）。
- **対象のブロック**: `Paragraph`（引用・Alerts・脚注・広いリストの項目・`<details>` の中で Markdown として解かれたものを含む）、`Heading`（ATX と Setext 見出し）、詰まったリストの項目の `TextBlock`（**`ListItem` の最初の子であるものだけ**。`TextBlock` は要素を出さないため、目印は親の `li` に付ける。対象は `li` の中の最初のブロック要素の手前まで。**2 つ目以降の `TextBlock`**（字下げしたフェンスの後ろに続く文字など）**と、最初の子が `TextBlock` でない項目は数えない**——`li` には属性を 1 つしか書けない。4.78.0。IMP-123）。
- **対象にしないもの**: Alerts の見出し（`p.markdown-alert-title`。MarkView が出す文字。IMP-112）、表のセル（`cell:` の目印を使う）、コードブロック・数式・図・生 HTML のブロック（FR-146 の対象外）。
- 修飾は見える文字もブロックの数も変えない（IMP-124 の 9）ため、**自分の書き込みの後も番号は変わらない**（FR-143）。

**コードブロックの目印**（`code:<n>`。FR-145。4.75.0）

- **常に付ける**（編集モードでなくても）。数は文書のコードブロックの数だけであり、重さは問題にならない。タスクとセルの目印と同じ扱いである。
- 前置きが行ごとに違うブロック（IMP-121 の `Locked`）には `data-locked="1"` も付ける。値の形は IMP-116 が縛る。偽装しても、鍵の合わない要素はフロントエンドが無視する（IMP-260）。

> [!IMPORTANT]
> **目印を「生 HTML か GFM か」を区別する唯一の手段にする。** サニタイズを通った後の HTML では、GFM のタスクリストのチェックボックスと、生 HTML で書かれた `<input type="checkbox" disabled>` は**区別がつかない**（MD-072 の NOTE）。属性の有無や形で判断すると、書き手が同じ属性を書くだけで偽装できる。**鍵が合うかどうかだけで判断する。**
>
> **図のブロックも同じである。** `data-mermaid` / `data-plantuml` / `data-source` の有無で判断すると、生 HTML で書いたブロックが Go 側の検査（IMP-119）を経ずに描画され、見えている内容と違う原文がコピーされる（[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)。v1.0.0 から残っていた）。

### IMP-121: 書き換え位置の特定 **MUST**

FR-141 / FR-142 / FR-145 / AR-031 を実装する。配置は `internal/renderer/locate.go`（数え方の `walkRefs` は IMP-120 の `editref.go`。4.85.0 で 400 行の目安（IMP-011）により分けた）。

```go
// Span はソース上の半開区間 [Start, Stop)。
type Span struct{ Start, Stop int }

// CellSpan は 1 つのセルの位置。
type CellSpan struct {
    Content Span // 前後の空白を除いた内容（空のセルでは Start == Stop）
    Between Span // 前後の区切り（|）の間。空白を含む
}

type TableLocation struct {
    Cells [][]*CellSpan // [行][列]。0 行目が見出し行。nil はソース上に存在しないセル
}

// FenceLocation はフェンス付きのコードブロック・図のブロックの位置（IMP-122。4.75.0）。
type FenceLocation struct {
    Open   Span   // 開きの囲いの文字の並び（「```」の部分）
    Close  Span   // 閉じの囲いの文字の並び（Closed が偽なら中身の終わりの位置で、長さ 0）
    Closed bool   // 閉じの囲いがあるか（文書や引用の終わりで閉じたものは偽）
    Body   Span   // 中身の行の全体（開きの囲いの行の次の行の頭から、閉じの囲いの行の頭まで。
                  // 閉じが無ければ最後の中身の行の終わりまで。開きの囲いの行に改行が無ければ、文書の終わりで長さ 0）
    Lines  []Span // 中身の各行の区間（前置きの後ろから、改行の手前まで）
    Info   string // 言語指定（確かめに使う）
    Prefix string // ブロックの前置き（IMP-122）
    Locked bool   // 前置きが行ごとに違う・タブの途中から始まる・前置きを決められない（FR-145。IMP-122 の「前置き」の 3 つ）
}

type Locations struct {
    Tasks     []Span          // 各タスクの括弧の中の 1 文字
    Tables    []TableLocation // GFM の表
    Codes     []FenceLocation // code:<n>（4.75.0）
    Mermaids  []FenceLocation // mermaid:<n>
    PlantUMLs []FenceLocation // plantuml:<n>
    WaveDroms []FenceLocation // wavedrom:<n>（4.131.0）
    Texts     int             // 修飾できるブロックの数（text:<n>。位置は IMP-123 が求める）
    Blocks    []string        // 構文木の順のブロックの種類（ノードの Kind の名前）。書き込みの確かめに使う（IMP-122, IMP-124, IMP-139）
    Comments  CommentBlocks   // 文書の一番外側に単独で置かれた注釈（IMP-139。Blocks には含めない。4.169.0。全部にしたのは 4.170.0）
    Body      int             // 本文の始まり（Front Matter の長さ。無ければ 0）。注釈の前に本文があるかを見る（IMP-139 の「取り除き方」の 2。4.178.0）
    Digest    [sha256.Size]byte // 本文のブロック（Blocks と同じく Comments を除く）の種類・深さ・中身の文字の指紋（IMP-139 の「確かめ」。4.178.0）
    OpenComment bool          // 生 HTML のブロックのどれかが、閉じていない注釈で終わっているか（同じく。4.178.0）
}
```

- **`Render` と同じ goldmark の構成で構文木だけを作り、HTML を出力しない。** サニタイズも通さない。位置を求めるのに要らない。
- **前処理も `Render` と同じにする。** 前処理（Front Matter の扱い。IMP-111）は位置をずらすため、ずれた分を位置から戻す。**前処理とずれの量は 1 つの関数が返し、`Render` と `Locate` の 2 か所に書かない。**
  - **Front Matter（YAML の `---` も TOML の `+++` も）を文字列として除いた場合: 除いた長さを足す**（4.116.0。利用者の判断。BUG-042）。
  - Front Matter が無い・閉じの区切りが無い場合: ずれは 0。
  - **`v1.2.0-rc.4` までは 3 通りだった**——閉じた YAML は `meta.Meta` がパーサの中で読み飛ばしてずれが 0、1 行目が `---` で閉じの無い YAML は前処理が先頭に改行を 1 バイト足して 1 を引いていた。4.116.0 で goldmark-meta を外し、YAML も TOML と同じに除くため、この 2 つは無くなった（IMP-125）。**UT-211 のケース 1 と UT-218 のケース 7 の説明を 4.118.0 で直した**（前処理は空行を足さない。期待の位置は変わらない）。
- 番号付けは IMP-120 と共有する `walkRefs` で行う。**すべての AST 変換を終えた後の木で数える**（IMP-120。BUG-027）。
- **タスクの位置**は、`TaskCheckBox` の親（`TextBlock` または `Paragraph`）の先頭行の開始位置から、GFM のタスクリストの正規表現（`^\[([\sxX])\]\s*`）で括弧の中の 1 文字を求める。
- **セルの位置**は `TableCell.Lines().At(0)` の区間とする。goldmark は前後の空白を除いた区間を持つ。`Between` は、その区間を区切りの `|` の直後・直前まで広げたものとする。**引用やリストの中の表**でも、区間はソース上の実際の位置を指す（行頭の `> ` などは区間の外にある）。
  - **空のセル（`|  |`）の区間は `Start == Stop` で、位置は閉じる `|` の位置（空白の後ろ）にある。** `Between` は前の `|` の直後からその位置までとなる。
  - **行頭に `|` が無い行の最初のセル**の `Between` は、行の内容の先頭（引用の `> ` などの後ろ）から始まる。
  - **`Between` へ広げるときに越えるのは、半角空白とタブだけ**とし、改行は越えない。**左は行の内容の先頭（行のノードの位置）、右は行末（改行の手前）で止まる**——行末に `|` が無い行の最後のセルは、行の終わりまでとなる（4.67.0。UT-218 のケース 8・9 の期待はこの規則による）。
  - **エスケープした `\|` を含むセルの区間は `\` を含む。** `CellSource` はそれをそのまま返す（編集欄には書かれたとおりに出る）。
  - **見出し行より多いセルは、goldmark が構文木から捨てる。** 描画されず、目印も位置も持たない。
- **コードブロックと図の位置**（`FenceLocation`。4.75.0）は、IMP-111 で構文木に残した囲いの行の区間と、goldmark の中身の行の区間（`Lines()`）から求める。`Prefix` と `Locked` の決め方は IMP-122 の「前置き」に従い、**描画（IMP-115 の `data-locked`）と書き込み（IMP-122）が同じ値を使う。** 字下げ形式のコードブロックと ` ```math ` は数えない（IMP-120）。
- **`Blocks` は、ブロックのノードの種類を、構文木の順（深さ優先の行きがけ順）に並べたもの**とする。**ただし、文書の一番外側に単独で置かれた注釈（`Comments` に集めたもの。形も、末尾か途中かも問わない）は含めない**（IMP-139。4.169.0・4.170.0）。**コードブロックと修飾の確かめ（IMP-122 の 9、IMP-124 の 9）は、注釈の数も別に比べる**（4.178.0。含めなくなった分、確かめを弱めない）。書き込みの前後で比べ、ブロックの数と種類が変わらないことを確かめる（2.14 の IMPORTANT。IMP-122, IMP-124）。
- **`Digest` は、コメントを書く前後で比べる**（4.178.0。独立したレビューと、でたらめに組み立てた文書の検査で、`Blocks` の比較だけでは気づけない形が 3 つ見つかった: リストの項目の中の閉じていないコードブロックに、コメントの前に置く空行が入る・表がリストの項目の中へ入る・`+++` の段落が Front Matter になる。どれも種類の並びは変わらない）。**深さと、見出しの段と、中身の行の数と文字**を入れる。図と数式は、末尾の改行を除いた原文で見る（描かれる図が変わらない）。**最後の改行 1 つは見ない**——改行で終わらない文書の末尾に足すと、最後のブロックの最後の行に改行が付くだけで、見え方は変わらない。
- **`OpenComment`** は、一番外側の注釈のほかの生 HTML のブロックについて、tagfilter（IMP-111）を当てた後の中身が、閉じていない注釈で終わるかを見る（IMP-111 の「脚注の一覧を書く前に閉じる」と同じ関数。4.189.0）。goldmark は空行で生 HTML のブロックを終えるため、`</div>` の次の行の、空行を含む注釈などで起きる。
- 変換と同じく、パニックは `recover` してエラーとして返す（IMP-022）。

> [!NOTE]
> **位置は「正規化後のテキスト」の上の値である。** 生バイト列の上の位置へ移すのは `document` の役目である（IMP-106）。`renderer` は BOM や改行コードの正規化を知らない（IMP-103 は `document` にある）。

### IMP-123: 見える文字の対応付け **MUST**

FR-146 / FR-147 / BR-054 を実装する（4.75.0）。配置は `internal/renderer/visible.go`（**走査は `visiblebuild.go`、記法の記号の区間は `visiblemarks.go`、生 HTML のタグの対は `visibletags.go`、エスケープと文字参照の解き方は `decode.go`（IMP-117 と共有）、色の判定 `ColorOfStyle` は `colorstyle.go`**（IMP-116 / IMP-124 と共有）、リンクの閉じの位置の記録は `linkend.go`（IMP-111）。4.85.0 と 4.86.0 で 400 行の目安（IMP-011）により分けた）。**画面の選択をソースの位置に対応付けるのは Go 側である**（AR-031, FR-146）。フロントエンドは見える文字を数えて送るだけにし（IMP-266）、Go 側は構文木から同じ数え方で見える文字を組み立てて照合する（IMP-124 の 2）。

```go
// TextTarget は修飾するブロックの指定（document の Ref から作る）。
type TextTarget struct {
    Cell            bool // 表のセルなら真（Table / Row / Col を使う）
    Index           int  // text:<n> の n
    Table, Row, Col int
}

// TextBlock は 1 つのブロックの見える文字と、ソースとの対応。
type TextBlock struct {
    Visible    []rune       // 見える文字（下の表の数え方）
    Source     []Span       // 見える文字 1 つずつの、ソース上の区間（正規化後のテキストの上）
    Atoms      []Span       // 丸ごとにしか囲めない部品の、見える文字の上の区間（下の表）
    Inlines    []InlineSpan // インラインの要素（入れ子の外側から順）
    HardBreaks int          // ハード改行の数（IMP-124 の 9）
}

// InlineSpan はインラインの要素 1 つ。
type InlineSpan struct {
    Kind  string // "strong" / "emphasis" / "strike"（記号）/ "link" / "code" / "image" /
                 // "del" / "s" / "strike-tag" / "color"（生 HTML のタグの対）/ "html"（その他のタグの対）
    Text  Span   // 見える文字の上の区間（中身）
    Open  Span   // ソース上の開きの記号・タグの区間（link は `[`、image は `![`、code は開きのバッククォートの並び）
    Close Span   // ソース上の閉じの記号・タグの区間（link と image は `]` から構文の終わりまで（`](…)` / `][…]` / `]`）、
                 // code は開きと同じ長さの閉じの並び。4.86.0）
    Color string // Kind が "color" のときの色の名前（TextColors）
}

// TextColors は文字色の一覧（FR-147）。名前・ファイルに書く値（Light）・Dark で描く値の順。
var TextColors = []struct{ Name, Light, Dark string }{
    {"red", "#d1242f", "#f85149"}, {"orange", "#bc4c00", "#db6d28"},
    {"yellow", "#9a6700", "#d29922"}, {"green", "#1a7f37", "#3fb950"},
    {"blue", "#0969da", "#4493f8"}, {"purple", "#8250df", "#ab7df8"},
    {"gray", "#59636e", "#9198a1"},
}

func (r *Renderer) Visible(source []byte, target TextTarget) (*TextBlock, error)

// VisibleTexts は、修飾できるすべてのブロック（text と cell）の見える文字を、目印から鍵を除いた値
// （"text:3" / "cell:0:1:2"）ごとに返す（描画スモークの照合。BR-054）。
func (r *Renderer) VisibleTexts(source []byte) (map[string]string, error)
```

**数え方**（フロントエンドの IMP-266 と同じにする。実現性検討の 7.4 と付録 A.11）

| 本文の中のもの | 数え方 |
| --- | --- |
| 文字 | `Text` の区間の文字を（インラインコードの中を除く）、**エスケープ（`\*` → `*`）と文字参照（`&amp;` → `&`）を解いたもの**として 1 符号位置ずつ数える。1 文字ごとにソースの区間を持つ（エスケープと文字参照は 1 つの `Text` の区間の中に生のまま入っている。実測）。**数値の文字参照は描画と同じ規則で解く**（IMP-117 の 1。4.86.0）。**NUL は U+FFFD**（描画の Writer が置き換える）、**`&#13;`（CR）は LF**（ブラウザが HTML を読むときにそろえる）。ただし **CR の直後に LF が来る形（行末の `&#13;`、`&#13;&#10;`）は、ブラウザが 2 つを LF 1 つにまとめるため一致しない**（そのブロックの修飾は古い指示として断られる。IMP-124 の 2） |
| 改行（ソフト・ハード） | `\n` 1 つ（ハード改行の印は、その行の最後の `Text` に付く。行末がインラインの要素（`**a**` の後ろに半角空白 2 つ など）のときだけ、区間が空の `Text` に付く。実測。4.78.0 で直した） |
| インラインコード | 中の文字。**変換器が `code` の中に書く文字と同じにする**——エスケープも文字参照も解かず（`\*` は 2 文字、`&amp;` は 5 文字）、行の改行は半角空白 1 つ（CommonMark のコードスパン。子の `Text` は `IsRaw()` が真。実測。4.78.0）。**部品**（丸ごとにだけ囲める。中にタグを入れても文字として出るだけのため） |
| 数式（IMP-113） | **1 文字（U+FFFC）**。部品。`Source` は前後の `$`（`$$…$$` では 2 つずつ。4.206.0）を含む（`` $`...`$ `` ではバッククォートも。UT-220 のケース 31。4.205.0。続けて書いた数式（`$x$$y$`）の区間を重ねない。4.86.0。UT-220 のケース 30） |
| 画像（生 HTML の `<img>` と `src` のある `<image>`（4.211.0）と、読み込みに失敗した画像を含む） | **1 文字（U+FFFC）**。部品 |
| 脚注の参照 | 1 文字（U+FFFC）。部品 |
| 脚注の戻りリンク | **2 文字（U+00A0 と `↩`（U+21A9））**（変換器が前に `&#160;` を 1 つ書く。構文木には無い）。**部品**とし、`Source` はどちらも長さ 0（段落の終わり）。**選択にかかったら選択から外す**（IMP-124 の 3。4.78.0。利用者の判断） |
| 絵文字のショートコード（`shortcode`） | 絵文字の符号位置。部品。ソースの位置は、エスケープの記号を含めた綴りの全体（`:partly\_sunny:`。4.208.0） |
| 自動リンク（`<https://…>`、`www.…` などの裸の URL） | 中の文字。部品（中にタグを入れるとリンクの範囲が変わる）。**裸の URL の中は、文字参照もエスケープも解かない**（GitHub と同じに綴りのまま見える。2 段目で見つけたものは解く。IMP-138。4.163.0）。GitHub だけが飲み込む後ろの日本語は、部品に入れない |
| 生 HTML のタグ | 0（中の文字は数える）。変換器が折りたたみに足した題（IMP-116。[BUG-200](../bugs/2026-12-30-bug-200-details-without-summary.md)）は、構文木に無いので数えない |
| タスクのチェックボックス | 0 |
| 入れ子のブロックを持つリストの項目 | 文字の後ろの改行を数えない（変換器が書く。構文木には無い） |

- **1 文字と数える部品は、U+FFFC（オブジェクト置換文字）で表す**（4.77.0。利用者の判断。実現性検討の試作と同じ）。見える文字は文字列として 1 文字ずつ照合する（IMP-124 の 2、BR-054）ため、**数だけでなく文字も画面側（IMP-266）と同じにする。** 脚注の戻りリンクは、画面に出ている文字（U+00A0 と `↩`）そのものとする（変換器の `WithFootnoteBacklinkHTML("&#x21a9;")`。IMP-111）。本文に U+FFFC そのものを書いた場合も同じ文字になるが、位置の対応（`Source`）には影響しない。
- **対象のブロック**は IMP-120 の修飾できるブロックと、表のセルである。リストの項目は、**最初の子の `TextBlock`** の中だけを数える（入れ子のリストやコードブロックと、2 つ目以降の `TextBlock` を含まない。IMP-120。4.78.0）。
- 生 HTML のタグの対（`<del>…</del>`・`<span style="color: …">…</span>` など）は、**同じブロックの中で開きと閉じがそろっているものだけ**を `Inlines` に入れる。そろわないタグは対として扱わない（0 文字のまま）。`color` は、`style` が `color` だけで、値が `TextColors` の Light の値（大文字と小文字・コロンの後の空白の揺れを許す）であるものに限る（IMP-116 が通すものと同じ。IMP-124）。**末尾の `;` は許し、`!important` は含めない。判定は IMP-116 のサニタイズの前の走査と同じ関数で行う**（4.77.0。そろわないと、画面で色が付くものと Go が色と読むものが食い違う）。
- **画面と数え方が食い違うブロックは、食い違いとして検出され、修飾できないだけで済む**（IMP-124 の 2。FR-146）。**数え方を合わせるために、サニタイズの結果を解き直さない。**（4.159.0 までは `<script>…</script>` がこれに当たった。4.160.0 からはタグごと文字として出るので、見える文字として数える。下の最後の項。4.171.0 で書き直した）
- **生 HTML で、画面側の数え方の対象と同じ形を作ったもの**（行の中の `<input type="checkbox">` など。`a.footnote-ref` を含む `sup` は、4.251.0 から、書き手のものに `class` が残らないので食い違わない）も、Go 側はタグを 0 文字・中身と後ろの文字をそのまま数えるため、画面側（IMP-266）と食い違う（`visible.js` は鍵を照合しない）。**設計どおりの食い違い**であり、そのブロックが修飾できないだけで済む（4.78.0。UT-220 のケース 18）。
- **`Inlines` の `Open` / `Close` は、子の要素のソース上の範囲から下から順に求める**（4.86.0。独立したレビューの指摘。UT-220 のケース 15・26・27）。強調と取り消し線の記号は、中身の範囲（子の要素の記号・タグを含む）のすぐ外に並ぶ（goldmark は開きの記号の並びの**後ろ**と、閉じの並びの**前**を使う）。記号の数は、強調なら段、取り消し線なら前後に並ぶ `~` の数（どちらも 2 つ以上なら 2、そうでなければ 1）。リンクと画像の開きは goldmark の `Pos()`、閉じは IMP-111 の記録（`]` から構文の終わりまで）、インラインコードは開きのバッククォートの並びと、その後ろで最初に現れる同じ長さの並びとする。**中身の最初の文字の直前の記号を数える方法では、中身の端がリンク・コード・生 HTML のタグ・別の強調のときに別の記号を指す**（`~~**a**~~` の取り消し線が `**` を指し、手書きの取り消し線を外すと太字の記号が消える。IMP-124 の 4・5 がこの区間を使う）。**`Inlines` は入れ子の外側から並べ、中身が同じなら、記号・タグがソースで先に出る方を外側とする**（`***a***` の斜体は太字の外、`<del>**a**</del>` の `del` は太字の外）。
- **閉じの記号の残りの文字は、使われた記号の後ろに置く**（4.86.0。UT-220 のケース 28）。goldmark は閉じの記号の並び（`*a**` の `**`）の前を強調に使い、残りを文字のノードにするが、その区間を並びの頭に置いたままにする（開きの残りは正しい）。そのままでは残りの文字の `Source` が強調の閉じの記号と重なり、そこへの差し込みが記号を壊す。
- **前処理（Front Matter の扱い）は `Render` と `Locate` と同じ関数を使い、`Source` はずれを戻したソース上の位置とする**（IMP-121。4.78.0 で明記した。UT-220 のケース 24）。違えると、Front Matter（YAML も TOML も。4.116.0 から同じに除く）のある文書で `text:` の番号か位置がずれ、修飾が働かない。
- **描画スモーク（BR-054）が、全ブロックについて画面側の数え方（IMP-266）と `VisibleTexts` が一致することを確かめる**（Chromium だけ。WebKitGTK との差は手動テスト）。実現性検討の試作では、`testdata/showcase.md` ほか 3 文書の 348 ブロックのうち 347 で一致し、残る 1 つは `<script>` を含む段落だった（設計どおりの食い違い）。
- `TextColors` は `renderer` に置く。サニタイズ（IMP-116）と書き込み（IMP-124）の両方が使い、`document` → `renderer` の向きでしか参照できない（IMP-012）。**フロントエンドの色の一覧（IMP-265 の `COLORS`）には同じ名前を同じ順で書き、値は CSS のトークン（DSP-010）にだけ書く**——名前と値は FR-147 の表が正である。**フロントエンドには値を書かない**（IMP-265。ファイルへ書く値は Go 側、画面の色は CSS が決める。4.105.0 で IMP-265 にそろえた。それまでは「フロントエンドにも同じ値を書く」と書いていた）。
- 変換と同じく、パニックは `recover` してエラーとして返す（IMP-022）。

- **tagfilter（IMP-111）で文字にしたインラインの生 HTML のタグは、見える文字として数える**（4.160.0。[BUG-084](../bugs/2026-12-19-bug-084-raw-html-disallowed-tags.md)）。綴りの文字参照だけを解き（バックスラッシュのエスケープは解かない。生 HTML の中だから）、対を組むタグには入れない。**4.159.0 までは 0 文字とし、`<script>` の中身だけを数えていた**（UT-220 のケース 18）。属性の値の中に `<` を書いた形など、画面と数え方が食い違うものは、書き込みの前の確かめで拒まれて修飾できないだけで済む（FR-143）。

### IMP-125: Front Matter の表と原文 **MUST**

FR-029 / MD-073 / UI-057 / AR-031 / AR-032 / NFR-030 を実装する（4.116.0。[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md) の直しを含む）。配置は `internal/renderer/frontmatter.go`（区間・器・原文）・`frontmatteryaml.go`（YAML の表と値の書き直し。`yaml.v3`）・`frontmattertoml.go`（TOML の表とキーの行。go-toml/v2 の `unstable`）。

```go
// frontMatter は前処理（IMP-111 の preprocess）が見つけた Front Matter（MD-073）。
type frontMatter struct {
    Format string // "yaml" | "toml"
    Text   []byte // 開きの区切りの行から閉じの区切りの行まで（区切りの行を含む）。原文に出す
    Body   []byte // 区切りの間。表を作るために解釈する

    // YAML だけが持つ、Body を読んだ結果（4.242.0）
    root    *yaml.Node // 一番外の対応表。読めなければ nil
    yamlErr error      // 読めない理由
}

// renderFrontMatter は Front Matter の器の HTML を返す（サニタイズの前）。fm が nil なら空。
func renderFrontMatter(fm *frontMatter, refKey string) []byte
```

**出し方**（FR-029 の「切り替えは文書の切り替えでも、同じ文書の再描画でもない」）

- **Go は表と原文の両方を出し、フロントエンドが `hidden` で 1 つだけ見せる**（IMP-268）。**Go の出力には `hidden` を付けない**（IMP-116 は `hidden` を許さない）。非表示の状態でも器は出す（切り替えで変換し直さない）。
- **器は構文木に入れず、`Render` が goldmark の出力の前に置いてから、まとめてサニタイズ（IMP-116）に通す**（迂回経路を作らない。AR-031）。構文木の子の並びを変えないため、目印の番号（`walkRefs`。IMP-120）・`Locate`（IMP-121）・`Visible`（IMP-123）に影響しない。
- 対象は Markdown ファイルの `Render` だけである。**Mermaid ファイル（IMP-127）の Front Matter は図の設定であり、器を作らない**（今どおり処理系に渡す。MD-087）。PlantUML ファイル・WaveDrom ファイル（4.131.0）・画像ファイルには Front Matter が無い。
- **鍵が空なら器を出さない**（テストだけ。目印と同じ。IMP-120）。

```html
<div class="front-matter" data-ref="0123456789abcdef:frontmatter" data-format="yaml"
     data-line="0123456789abcdef:1">
  <div class="front-matter-table">
    <table><tbody>
      <tr data-line="0123456789abcdef:2"><th>title</th><td>設計メモ</td></tr>
      <tr data-line="0123456789abcdef:3"><th>tags</th><td><table><tbody><tr><td>a</td><td>b</td></tr></tbody></table></td></tr>
    </tbody></table>
  </div>
  <div class="front-matter-source"><pre class="chroma"><code><span class="line"><span class="cl">---
</span></span>…</code></pre></div>
</div>
```

- **読めないとき**（下の「解釈」で誤りになったとき）は、器に `data-error="<行>"` を付け、`front-matter-table` を出さない。行はファイルの行（1 起点）とし、分からなければ空文字とする。**理由の文言は Go が書かない**——フロントエンドが `data-format` と `data-error` から `strings.js` の文言を作り、表の状態で原文の上に出す（IMP-268, IMP-290。UI 文言を Go 側に書かない。`DocumentDTO.Warnings` が文言ではなく種類を運ぶのと同じ考え方。Claude の案）。
- **中身が無いとき**（TOML の区切りの間が空白と注釈だけのもの。YAML では空の対応表 `{}` だけ。4.242.0）は、`front-matter-table` を出さない（表の状態で何も出さない。MD-073）。**原文は書かれたとおりに出す**（`+++` の直後に `+++` なら区切りの 2 行。区切りの間に注釈の行があれば、その行も。UT-227 のケース 10。4.120.0 で「区切りの 2 行」から直した）。
- **原文**は `Text` を chroma の `yaml` / `toml` の字句解析器で色付けする（IMP-114 と同じ `WithClasses(true)`・行番号なし）。各行は chroma が `span.line` で包む（IMP-129 が各行の番号に使う）。**`div.code-block` で包まない**——文書の中のコードブロックではなく（FR-029, FR-060）、コピーのボタン（IMP-221）・編集のボタン（IMP-264）・コードブロックの目印（`code:<n>`）の対象にしない（UI-057）。
  - 色付けに時間のかかりすぎる YAML（IMP-114 の `slowToHighlight`）は、同じ形で色を付けずに書く（4.256.0。[BUG-184](../bugs/2026-12-29-bug-184-long-yaml-line-highlight.md)）。表は変わらない。
- 値とキーはすべて**文字として**書き出す（HTML としてエスケープする）。値の中の Markdown と HTML を描かない（MD-073）。表は GFM の表ではないため、`table` / `cell` の目印を付けない（並べ替え（FR-130）と編集（FR-142）の対象にしない。FR-029）。
- **行番号の目印**（IMP-129）: 器に開きの区切りの行（常に 1。BOM は数えない）、一番外の縦の表の各行（`tr`）にそのキーの行。入れ子の表には付けない。読めないときと中身が無いときは、器の目印と原文の各行だけになる（FR-028 の「表の状態で読めずに原文を出した Front Matter は各行」）。

**区間**（MD-073 の区切りの規則。4.116.0。利用者の判断。[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md)）

- **区間は前処理（IMP-111 の `preprocess`）が決め、YAML も TOML も本文から取り除いて goldmark に渡さない。** goldmark の拡張 `goldmark-meta` は使わない（4.116.0 で外した。05 章 AR-030 の注記・AR-032）。
- **開きの区切りは 1 行目の `---`（YAML）か `+++`（TOML）だけの行、閉じはその後で最初の、開きと同じ区切りだけの行とする**（MD-073）。**区切りの行の後ろの空白とタブは許す**（Claude の案。`v1.2.0-rc.4` は開きの行の後ろの空白を goldmark-meta が許し、閉じの行の後ろの空白は前処理が許さず、そろっていなかった。BUG-042 の (d)）。行頭の空白・区切りの文字の数の違い（`----` / `++++`）・`...` は区切りとしない。
- **閉じの区切りが無ければ Front Matter とせず、本文として描く**（今どおり。MD-073）。**goldmark-meta を外したので、`v1.2.0-rc.4` までの「1 行目が `---` で閉じの無いとき、先頭に空行を 1 つ足して Front Matter と認識させない」処理も要らなくなる**（ずれは 0。IMP-111, IMP-121。足しても描画は変わらないが、要らない処理を残さない。Claude の案）。
- **YAML は、`preprocess` が中身を読み（`readYAML`）、一番外が対応表でなければ、Front Matter とせず、本文として描く**（ずれは 0。4.242.0。[BUG-171](../bugs/2026-12-29-bug-171-leading-rule-not-front-matter.md)。MD-073）。`Render`・`Locate`・`Visible` が同じ関数を使うので、表示・書き換えの位置・見える文字・行の目印がそろう。**読んだ結果は `frontMatter` に持たせ、別名の判定と表の組み立てにも使う**（4.241.0 までは 2 回読んでいた）。読む間のパニックは、読めないとして返す（FR-111）。
- 区間を本文から除くので、**Front Matter の行は、どの状態でも本文に出ない**（読めない YAML も。BUG-042 の (a)）。表と原文は器（上）にだけ出る。
- 除いた長さを、前処理が返すずれ（`shift`）とする（TOML と同じ。`Render`・`Locate`・`Visible` が同じ関数を使う。IMP-111, IMP-121, IMP-123）。

> [!IMPORTANT]
> **4.116.0 で、`v1.2.0-rc.4` までの Front Matter の区切りの見分け方が MD-073 と食い違っていることを見つけ、[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md) として起票した**（v1.0.0 から。作業用の小さなテストで確かめた。リポジトリは書き換えていない）。goldmark-meta（v1.1.0）は、**`-` だけでできた行をすべて区切りとみなし**（`isSeparator`）、**YAML を読めないと Front Matter の行を構文木から外さなかった**（`Close`）。そのため、(a) 読めない YAML の行が本文の先頭に文字のまま出た、(b) 1 行目が `----` でも Front Matter として読み、閉じが無いと続く本文が文字のまま出た、(c) 中の `-` だけの行（空のリストの項目）で Front Matter が閉じ、残りの行と閉じの `---` が本文に出た、(d) 区切りの行の後ろの空白の扱いが開きと閉じで違った。**利用者の判断で、前処理が YAML も除き、goldmark-meta を外して直す**（上の「区間」。直すのは v1.2.0 の次の rc の実装）。**v1.2.0 の追加要望の実装（P40）で直した**（4.129.0 で書き足した）。

**解釈**

YAML（`frontmatteryaml.go`）:

- **一番外は、いつも対応表である**（ほかは、区間を決める所で本文にしている。4.242.0。4.241.0 までは、リストと文字だけのものも表にしていた）。
- **`go.yaml.in/yaml/v3` の `yaml.Unmarshal(Body, &node)`（`yaml.Node`）だけで読む**（AR-032。モジュールは 4.122.0 で `gopkg.in/yaml.v3` から、保守の移ったフォークへ替えた。API は同じ）。値の型・引用符の有無（MD-073 の値の書き方に要る）・キーの行が分かる。**v3 で読めなければ読めないとする。** 4.116.0 で goldmark-meta（`yaml.v2`）を外したため、YAML を 2 つの解釈器で読み、食い違いを扱うことは無くなった（実現性検討の 4.3 の「2 つの解釈器が食い違ったとき」は要らない。利用者の判断。BUG-042）。
- **終わりの印（`...`）より後ろは、`yaml.v3` に渡さない**（4.255.0。[BUG-183](../bugs/2026-12-29-bug-183-yaml-end-marker.md)。MD-073）。`readYAML` が、`(?m)^\.\.\.(?:[ \t]|$)` に初めて当たる所で切ってから読む。v3 は 1 つ目の文書だけを返すが、印の先まで読み進めて、そこでの誤りを返す。印の後ろは YAML とは限らない。**見分け方は v3 と同じ**で、切る前に読めていたものの結果は変わらない（でたらめに組み立てた 20 万件で確かめた）。`Text`（原文）は切らない。
- 読めないときの行は、v3 の誤りの `line <n>`（区切りの間の 1 起点）に、開きの区切りの 1 行を足したファイルの行とする。**v3 は崩れた行の手前を報告することがある**（実現性検討の試作の発見 3。v2 も同じだった）ため、フロントエンドは YAML の行に `near` を付けて出す（UI-057）。行が取れなければ空文字。
- **yaml.v3 の行（キーの `Node.Line` と、誤りの `line <n>`）は、LF のほかに U+0085（NEL）・U+2028（LS）・U+2029（PS）も改行と数える**（4.123.0 で確かめた。P40 の独立したレビュー）。IMP-129 の行は LF だけを数えるため、**yaml.v3 の行の頭の位置を区切りの間の文字から求め、そこを LF の行に直してから**、開きの区切りの 1 行を足す（直さないと、値の中に LS などがあるとき、後ろのキーの行番号と読めないときの行が 1 つずつずれる。UT-228 のケース 18）。
- 表の形は MD-073 の表のとおりとする。

| ノード | 表 |
| --- | --- |
| 一番外の対応表 | **縦の表**。`<table><tbody>` に 1 キー 1 行（`<tr><th>キー</th><td>値</td></tr>`）。キーの順はファイルに書かれた順 |
| 入れ子の対応表 | **横の表**。`<thead><tr>` にキーを並べ、`<tbody><tr>` に値を並べる |
| リスト | **見出しの無い 1 行の表**（`<tbody><tr>` に項目を `<td>` で並べる） |
| リストの中の対応表 | 1 行の表のセルの中に、入れ子の横の表 |
| 別名（`*name`。`AliasNode`） | 別名の先のノードで描く |
| 別名の合成（`<<: *base`。キーの `Tag` が `!!merge`） | 先の対応表（列なら先頭から順に）のキーのうち、その対応表に無いものを、**`<<` の位置に**足す（YAML 1.1 の合成の意味。位置は Claude の案）。合成で足したキーの行番号は `<<` のキーの行 |

- **値の規則は MD-073 の「値の書き方」の表のとおりとする。** 引用符の無い値（`Style` が 0 の `ScalarNode`）のうち、次の 3 つだけを書き直し、それ以外（時差の無い日時・日付だけ・数・文字）は `Value` のまま（書かれたまま）出す。
  1. **時差の付いた日時**: Psych（Ruby の YAML）の日時の正規表現 `^-?\d{4}-\d{1,2}-\d{1,2}(?:[Tt]|\s+)\d{1,2}:\d\d:\d\d(?:\.\d*)?(?:\s*(?:Z|[-+]\d{1,2}:?(?:\d\d)?))?$` に合い、`Z` か時差を持つものを、`Z` なら `YYYY-MM-DD HH:MM:SS UTC`、時差なら `YYYY-MM-DD HH:MM:SS ±HHMM`（**書かれた時差のまま。時刻を UTC に直さない**）に書き直す。秒より細かい部分は落とし、月・日・時と時差の時と分は 2 桁にそろえる（`+9` は `+0900`）。**`yaml.v3` の `Tag`（`!!timestamp`）では見分けない**——時差の前に空白のある形（`2021-06-03 00:00:00 +09:00`）を v3 は `!!str` と読むが、GitHub は日時として直す（実現性検討の 4.2）。
  2. **真偽値**: `true` / `yes` / `on` は `true`、`false` / `no` / `off` は `false`（大文字小文字を問わない）。v3 は YAML 1.2 の読み方で `yes` / `no` を文字と読むため、`Tag` では見分けない。
  3. **空**: `null` / `~`（大文字小文字を問わない）と、値の無いもの（空の `ScalarNode`）は空のセル。
- **引用符の付いた値（`Style` が `DoubleQuotedStyle` / `SingleQuotedStyle`）は、いつも `Value` のまま**（引用符を外した中身。GitHub と同じ）。複数行の値（`|` / `>`）も `Value` のまま出す（改行は文字のまま書き、画面では空白に見える。MD-073）。
- **入れ子の深さが 32 を超えたとき、または表のセルの数が 10,000 を超えたときは、表を作らず読めないとする**（行は空文字。MD-073 の「解釈できない」に 4.117.0 で書き足した。利用者の判断）。**数え方**（4.118.0。Claude の案。UT-228 のケース 14・15、UT-229 のケース 11・12）: 深さは一番外のノードを 1 と数え、対応表かリストに入るたびに 1 足す（文字のノードは数えない。**別名は、別名の位置に先のノードを置いたものとして、その位置から数える**——自分を指す別名は、広げるたびに深くなる）。セルは表に出す `th` と `td` の数とし、入れ子の表を持つ `td` も 1 つ、入れ子の表の中のセルもそれぞれ数える。**上限を超えた時点で組み立てを打ち切る**（別名を広げきってから数えない）。別名が自分を指す入力と、別名を何重にも広げて巨大な表を作る入力で止まらないため（NFR-012, FR-111）。`Node` を自分で辿るので、`yaml.v3` の `Unmarshal` が持つ別名の抑えは効かない。
- 対応表のキーが文字でないもの（リストや対応表をキーにしたもの）は、キーの `Value`（無ければ空文字）を出す（Claude の案）。

TOML（`frontmattertoml.go`）:

- **`github.com/pelletier/go-toml/v2` の `unstable` パッケージの構文解析器（`unstable.Parser`）で読む**（AR-032。4.116.0 で `BurntSushi/toml` から替えた。利用者の判断）。`NextExpression` / `Expression` で式（キーと値・`[table]`・`[[table]]`）をファイルの順に受け取り、一番外のキーの順と入れ子の形を自分で組み立てる（点で区切ったキー（`a.b = 1`）は入れ子の対応表、インラインの表は入れ子の対応表、配列はリスト、表の配列は対応表のリスト。MD-073）。`BurntSushi/toml` は値の書かれた形も位置も返さず、MD-073 の「値は書かれたまま」を守れなかった（v1.5.0 の `MetaData` は `Keys` / `Type` / `IsDefined` / `Undecoded` だけ）。
- **値は書かれた形で出す**（MD-073）: 整数・小数・真偽値・日時は、値のノードの `Data`（入力の生のバイト列）をそのまま出す（`0x1F`・`1_000`・`1e3`・`1979-05-27 07:32:00` は書いたとおり）。**文字列は、引用符を外してエスケープを解いた中身（文字列のノードの `Data`）を出す**——YAML の引用符の付いた値を引用符の無い中身で出す（GitHub と同じ。MD-073）のにそろえた（Claude の案）。複数行の文字列（`"""` / `'''`）も中身を出す（改行は画面で空白に見える）。
- **先に `unstable.Parser` で組み立てて表にしてみて、入れ子の深さ 32 かセル 10,000 の上限を超えたら、`toml.Unmarshal` を呼ばずに読めないとする**（行は空文字。構文の誤りで途中までしか組み立てられなかったときも、そこまでで上限を超えていれば同じ）。**上限の内なら、同じモジュールの `toml.Unmarshal(Body, &map[string]any{})` で読めるかを確かめ、読めたときだけ組み立てた表を出す**（Claude の案。**順は 4.123.0 で改めた**。利用者の判断。4.120.0〜4.122.0 は先に `toml.Unmarshal` で確かめていた——go-toml v2.4.3 の `toml.Unmarshal` はキーの数のおよそ 2 乗の時間がかかり（5,000 個で 45 ms、20,000 個で 0.55 秒、50,000 個で 4.2 秒）、キーの多い Front Matter で止まった。自前の組み立ては 50,000 個で 25 ms。P40 の確かめ。UT-229 のケース 14。**上限を超え、かつ意味の誤りもある入力は、行が空文字になる**）。`unstable` の構文解析器は構文しか見ず、同じキーを 2 度書く・表を 2 度定義するなどの TOML として正しくないものを誤りにしない（意味の検査は go-toml の復号器が行う）。**読めないときの行は、`toml.Unmarshal` が返した `*toml.DecodeError` の `Position()` の行**（区切りの間の 1 起点）に、開きの区切りの 1 行を足したファイルの行とする（**`unstable` の構文解析器の誤り（`*unstable.ParserError`）からは取らない**——構文の誤りも `toml.Unmarshal` は `DecodeError` に包んで返す。固定する版で実装の初めに確かめる。UT-227 のケース 9、UT-229 のケース 13。4.120.0）。**誤りが `*toml.DecodeError` でなければ、行は空文字とする**（独立したレビューが読んだ v2.4.3 では、重複キーの誤りに `DecodeError` になる経路と、そのまま `return err` する経路がある）。TOML は崩れた行を報告するため、`near` を付けない（UI-057）。
- **キーの行**（行番号。IMP-129）: 一番外の各キーについて、そのキーが最初に現れた式の**キーのノードの `Raw`**（入力の範囲）の頭（`Raw.Offset`。区切りの間の位置）を、区切りの間の文字の行の索引（IMP-129 の `lineIndex`）で行に直し、開きの区切りの 1 行を足す。**`Parser.Shape` は使わない**——go-toml v2.4.3 の `Shape` は呼ぶたびに入力の先頭から改行を数え直し、キーごとに呼ぶとキーの数 × 大きさの時間がかかる（キー 20,000 個・209 KB で 4.6 秒、50,000 個で 28 秒。4.123.0。P40 の独立したレビュー。UT-229 のケース 14。4.116.0〜4.122.0 は `Shape` に渡すと書いていた）。行を求めるのは一番外のキーだけとする。**`Parser.Range(Data)` は使わない**——`Range` は入力の部分スライスでないものを渡すと panic し、エスケープを含む引用符付きのキーの `Data` は新しく確保されて入力を指さない。キーのノードの `Raw` はいつも入力を指す。`[table]` / `[[table]]` の式のノード（`Table` / `ArrayTable`）は `Raw` を持たないため、その中のキーのノードの `Raw` を使う（独立したレビューが v2.4.3 のソースで確かめた。4.116.0）。**行を数えながら構文を読む処理は持たない**（BurntSushi/toml では要った。実現性検討の試作。位置は `Raw` から取り、行は索引で引くだけにする）。固定する版が v2.4.3 と違えば、実装の初めに同じことを読んで確かめる。
- **入れ子の深さ 32・表のセル 10,000 の上限（YAML と同じ）を TOML の組み立てにも当てる**（超えたら表を作らず読めないとし、行は空文字。go-toml は点で区切ったキー（`a.b.c…`）や `[a.b.c…]` の深さを抑えない。NFR-012, FR-111。MD-073。4.117.0。利用者の判断）。
- **`unstable` パッケージは互換を約束しない**（パッケージの名前と go-toml の文書のとおり）。**`go.mod` で版を固定し（`require` に版を書く。自動で上げない）、上げたら組み立てと単体テストで食い違いに気づくようにする**（AR-032, IMP-010）。**版は実装の初めに決める**（その時点の最新の安定版。`govulncheck` と `licenses/THIRD_PARTY.md` も確かめる。BR-040, NFR-034）。

- **Front Matter の組み立て（表の組み立てと、原文の色付け）の中で起きたパニックは、そこで `recover` し、読めないとして器を出す**（Claude の案。原文の色付けで起きたら、色を付けない行の包み（IMP-115 と同じ形）で原文を出す。原文の色付けも含めることは 4.123.0 で明記した。P40 の独立したレビュー）。Front Matter が壊れているだけで、本文まで状態画面（`render-error`）にしない（FR-111）。

**`GitHub view` のためのもの**（MD-073。4.160.0。利用者の判断。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）。どちらも器の中に置き、**見せるかはフロントエンドが決める**（IMP-268, IMP-269。切り替えで文書を読み直さない）。

- **二重引用符の中に `\'` のある YAML**（4.259.0。[BUG-187](../bugs/2026-12-29-bug-187-yaml-quote-escape.md)。`internal/renderer/frontmatterescape.go` の `yamlQuoteEscape`）: 器に `data-escape="<行>:<桁>"` を付ける。`go.yaml.in/yaml/v3` は `\'` を `'` と読むので、読めた木からは分からない——木を書かれた順にたどり、二重引用符の値とキーごとに、もとの文字を見る（カーソルは前へだけ動かす。初めの 1 つで止まる）
  - **位置は GitHub がエラーに書くものと同じ**: 開きの引用符の位置で、行は区切りの間の 1 起点、桁は 1 起点の文字数。`Node` の位置は錨（`&name`）や型（`!!str`）の頭なので、そこから引用符まで飛ばす。**行は LF の行に直さない**（`yamlLines` を通さない。GitHub の読み手も U+0085・U+2028・U+2029 を改行と数える）
  - 確かめ: GitHub が使う読み手（libyaml 0.2.5）と、でたらめに組み立てた 4 万件で突き合わせた。`\'` で断られた 14,604 件の位置がすべて同じで、付けすぎも見落としも無かった（2026-12-29）
  - 別名もあれば `data-alias` と両方付く。YAML として読めないもの（`data-error`）には付けない（次の `data-problem` を付ける）
- **YAML として読めないもの**（4.282.0。[BUG-207](../bugs/2026-12-30-bug-207-front-matter-yaml-error-look.md)。`internal/renderer/frontmatterproblem.go` の `yamlProblem`）: `data-error` と並べて、器に `data-problem="<原因の語>"` を付ける。値は `go.yaml.in/yaml/v3` の誤りの文から頭（`yaml: ` と、あれば `line N: `）を除いたもので、GitHub が使う読み手（libyaml）の原因の語と同じである（yaml.v3 は libyaml を移したもの）
  - `unknown anchor …`（錨の無い別名）は libyaml の誤りではないので、`data-problem` ではなく `data-alias="1"` を付ける
  - `exceeded max depth …`（yaml.v3 だけの上限）と、MarkView の上限（`errFMLimit`）・パニック・TOML には付けない
  - **誤りが 2 つ以上あると、GitHub と違う語になりうる**（yaml.v3 は 1 つ先まで読む）。確かめ: libyaml 0.2.5 と、変わった所を 1 つだけ入れた対応表 4 万件で突き合わせ、違ったのは 1,273 件。950 件は錨の無い別名と `\'`（どちらも別に扱う）、残る 323 件（0.8 %）は、後ろの行にも引っかかる所がある形など（2026-12-30）
- **原文の後ろの空行**（4.273.0。[BUG-199](../bugs/2026-12-30-bug-199-front-matter-error-blank-lines.md)。`frontmattergh.go` の `tailLines`）: GitHub がエラーと原文で出す YAML（`data-alias`・`data-escape`・`data-error` のどれかがある）で、閉じの区切りのすぐ後ろに空行（空白とタブだけの行を含む）が 2 行以上続けば、器に `data-tail="<空行の数>"` を付ける。数えるのは前処理（`cutFrontMatter`）で、**原文（`Text`）と本文のずれ（`shift`）は変えない**——行番号・書き換えの位置・既定の表示の原文は今までどおりである。1,000 を超えたら 1,000 とする（空行だけが続く文書で箱を際限なく伸ばさない）。TOML には付けない（`GitHub view` では本文の文字として出す）
- **別名を使った YAML**（読めた YAML の木に別名のノード（`*name`。`<<: *name` を含む）が 1 つでもある）: 器に `data-alias="1"` を付ける。**表を組めない（上限を超えて `data-error` が付く）ものにも付ける**（4.161.0。レビューの指摘。GitHub は最初の別名で拒むので、表を組めるかに関わらず別名のエラーになる。木は別名の先を広げずに読むので、上限を超える入力でも止まらない）。錨（`&name`）だけで別名が無いものには付けない（GitHub が拒むのは別名を読むとき）。エラーの文言は Go が書かない（IMP-290）
- **TOML**: 区切りの行を含めた原文を、**GFM の拡張だけを入れた別の goldmark**（表・取り消し線・タスクリスト・自動リンク（IMP-138 の拡張。4.163.0）・絵文字のショートコード（IMP-147 の拡張。4.208.0）。生 HTML は本文と同じ描画器で tagfilter を当てる。IMP-111）で描き、器の末尾に `div.front-matter-body` として置く。**見出しに `id` を付けず、目印（IMP-120）と行の目印（IMP-129）を付けず、図と数式のブロックを作らない**——アウトライン（`Headings`）にも入れない（文書を読み直さずに見せ方だけを替えるため。本文の見出しの `id` と重ならない）。読めない TOML でも描く（GitHub は TOML を読まない）。器ごと本文と一緒にサニタイズを通り、画像は生 HTML の画像と同じ規則で書き換える（IMP-118）。**このため、TOML の Front Matter があれば、本文に生 HTML が無くても走査し、本文の画像の記法の URL に印を付ける**（IMP-116, IMP-118。4.171.0。[BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md)）。**裸の URL は、はじめから GitHub の範囲（IMP-138 の表の `GitHub view` の側。空白か `<` まで）で 1 つのリンクにする**（4.171.0。[BUG-099](../bugs/2026-12-20-bug-099-toml-body-url-range.md)）——この部分は `GitHub view` の間しか見せないので、既定の表示の範囲に分けて `span` で囲む必要が無い。目印（`data-link` も）は付けない。**描いた結果は、開きと閉じをこの部分の中でそろえてから器に入れる**（`golang.org/x/net/html` で断片を木に組み直して書き出す `closeTags`。4.175.0。[BUG-111](../bugs/2026-12-20-bug-111-toml-body-unclosed-html.md)）——書き手の生 HTML を含むので、そろわないまま本文の前に置くと、閉じていない注釈が本文を飲み込み、閉じていない `div` が本文を隠れた器の中に入れる。組み直せなければ（入れ子が深すぎる）この部分を出さない
- **表の値の裸の URL はリンクにする**（MD-073。4.163.0。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md)）。器を組み立てた後、サニタイズの前に、IMP-138 の `linkHTMLText` に通す。原文は `pre` の中なので変わらない。
- **表と TOML の本文の部分の、GitHub が数式にする所を、`span[data-math-only-github]` で包む**（MD-073。4.219.0。[BUG-158](../bugs/2026-12-27-bug-158-front-matter-math.md)。配置は `internal/renderer/frontmattermath.go` の `markGitHubOnlyMath`）。
  - **どこを数式にするかと TeX は、HTML の中の数式と同じ関数で決める**（IMP-148 の `findHTMLMathRuns` に、印の無い断片の全体を見させる）。GitHub が文字のまま出すもの（`isGitHubText`）は包まない——既定の表示でも文字なので、目印が要らない。
  - **中の文字は変えず、`math-inline` のクラスも `NeedsKaTeX` も付けない。** 既定の表示は書かれたとおりの文字であり、KaTeX を読まない（NFR-013）。画面が `GitHub view` の間だけ数式に替える（IMP-269）。
  - 表では、裸の URL をリンクにした後に行う（リンクの中を数式にしない。GitHub も `a` の中は数式にしない）。段落の全体が `$$…$$` のもの（TOML だけで起きる）には `data-display="block"` を付け、行の終わりの `\\` を 1 つ増やす（IMP-146 の 5 と同じ）。
  - **YAML の表（別名の無いもの）と、TOML の `front-matter-body` にだけ付ける。** TOML の表・GitHub が断る YAML（別名と `\'`）の表・原文は、`GitHub view` で見せない。
  - 表の組み立てと同じ `recover` の中で行う（FR-111）。

### IMP-126: PlantUML ファイルの変換 **MUST**

FR-025 / MD-086 を実装する（4.75.0）。配置は `internal/renderer/plantumlfile.go`。

```go
// Diagram は PlantUML ファイルの中の図 1 つ（MD-086）。
type Diagram struct {
    Name   string // 見出し（MD-086 の 3）
    Span   Span   // @start の行の頭から、@end の行の終わり（改行の手前）まで。@end が無ければファイルの終わりまで
    Closed bool   // @end の行があったか
}

// SplitPlantUML はファイルの中身（正規化後）を図に切り分ける（MD-086）。
func SplitPlantUML(text []byte) []Diagram

func (r *Renderer) RenderPlantUMLFile(source []byte, opts Options) (Result, error)
```

**切り分け**（MD-086）

1. 行頭の空白・タブを除いた後ろが `@start<種類>` で始まる行で図が始まる（大文字小文字を区別しない。`<種類>` は英字と数字の並び）。同じ `<種類>` の `@end<種類>` で始まる行で終わる。**図の中に別の `@start…` があっても、その図の `@end…` まで図とする。**
2. 図の外の行は無視する。
3. `@end…` が無いまま終わった図は、ファイルの終わりまでを 1 つの図とする（`Closed` が偽。MD-086 の 4。図になるかどうかは処理系の版で変わる。MD-083, BR-054）。
4. **見出し**: `@start…` の後ろの名前（`@startuml name` の空白の後ろ、`@startuml(id=name)` の `id` の値。前後の空白を除く）→ 図の中の最初の `title <文字>` の行（行頭の空白を除き、大文字小文字を区別しない。複数行の `title` … `end title` の形は使わない）→ `Diagram <n>`（n は 1 起点の図の番号）。

**出力**（図ごとに、見出しと図のブロックを上から並べる）

```html
<h2 id="user-content-sequence">sequence</h2>
<div class="code-block" data-lang="plantuml" data-plantuml="1"
     data-ref="0123456789abcdef:plantuml:0"
     data-source="@startuml sequence&#10;Alice -&gt; Bob&#10;@enduml">
  <pre class="plantuml-source">@startuml sequence
Alice -&gt; Bob
@enduml</pre>
</div>
```

- **図のブロックの形は、Markdown の中の PlantUML のブロック（IMP-119）と同じにする。** フロントエンドの描画・コピー・原寸表示・拡大画面・テーマへの追従・目印の照合（IMP-260）が、そのまま働く（FR-025）。
- **`data-source` は図の `Span` の中身**（`@start…` と `@end…` の行を含む）とする。**処理系へは図ごとに渡す**——処理系は 1 回の描画で先頭の図しか描かず、先頭に空行があるだけで描けない図になる（MD-086。実測）。
- **取り込み指令は図ごとに検査する**（`hasIncludeDirective`。IMP-119）。拒んだ図は `data-plantuml` を付けず `data-puml-error="include"` を付ける（見出しは付ける）。`NeedsPlantUML` は、`data-plantuml` を付けた図が 1 つ以上あるときだけ立てる（IMP-119 と同じ）。
- 目印は `<鍵>:plantuml:<n>`（n は図の番号。0 起点）。**拒んだ図も数える**（IMP-119 と同じ）。PlantUML ファイルの図の書き換え（IMP-122）が同じ番号で引く。
- **見出し**は `h2` とし、`Heading{Level: 2}` をアウトライン（FR-040）へ返す。アンカーは IMP-117 の `slugger` で作る（同じ名前の図には `-1` … を付け、`user-content-` を付ける。AR-053）。見出しの文字は HTML としてエスケープする（**Markdown として解かない**）。
- **図が 1 つも無いファイル**は、ソースの全体を等幅のコードブロック（`<div class="code-block" data-lang="plantuml"><pre><code>…</code></pre></div>`。`data-ref` の目印と `data-plantuml` は付けない。**行番号の目印 `data-line` は付ける**（IMP-129。4.116.0））として出し、`Result.NoDiagrams` を真にする（FR-025）。**`No diagrams found.` の文言はフロントエンドが出す**（IMP-220, IMP-290。UI 文言を Go 側に書かない）。
- 修飾の目印（`text:<n>`）は付けない（FR-146 の対象外）。`Options.TextRefs` は無視する。
- 出力は IMP-116 のサニタイズを通す（迂回経路を作らない。AR-031）。パニックは `recover` してエラーとして返す（IMP-022）。
- **行番号の目印**（IMP-129。4.116.0）: 各図の器に `@start…` の行を付け、原文の `pre.plantuml-source` は 1 行ずつ包む（IMP-115）。図が 1 つも無いファイルのソースのコードブロックも、器に 1 行目を付けて各行を包む（FR-028）。

### IMP-127: Mermaid ファイルと WaveDrom ファイルの変換 **MUST**

FR-026 / MD-087 と、FR-151 / MD-091 を実装する（4.75.0。WaveDrom ファイルは 4.131.0）。配置は `internal/renderer/mermaidfile.go`。

```go
func (r *Renderer) RenderMermaidFile(source []byte, opts Options) (Result, error)
func (r *Renderer) RenderWaveDromFile(source []byte, opts Options) (Result, error) // 4.131.0
```

- **WaveDrom ファイルは、下の規則の `mermaid` を `wavedrom` と読み替えた同じ処理とする**（種類を引数に取る内部の関数 1 つを両方から呼ぶ）。`data-wavedrom="1"`・`data-ref="<鍵>:wavedrom:0"` を出し、`NeedsWaveDrom` を立てる。**WaveJSON も解かない**（AR-031）。

- **ファイル全体を 1 つの図とし**、Markdown の中の Mermaid のブロック（IMP-115）と同じ形の `div.code-block` を 1 つだけ出す（`data-lang="mermaid"`・`data-mermaid="1"`・`data-ref="<鍵>:mermaid:0"`・`data-source`）。`NeedsMermaid` を立てる。
- **`data-source` は、先頭の空行（空白とタブだけの行）を除いたもの**とする（MD-087 の 2）。除くのは表示のときだけで、ファイルは変えない。書き換え（IMP-122）の編集欄にはファイル全体を出す。
- **中身が空白だけのファイル**は、図を出さず（`HTML` は空）、`Result.NoDiagrams` を真にする（MD-087 の 3）。
- 見出しは付けない（`Headings` は空配列。MD-087 の 4）。修飾の目印は付けない。
- **Go 側は Mermaid の構文を解かない**（AR-031）。図が 2 つある・MultiMarkdown の文書である、などは処理系が構文エラーとして示す（FR-023, FR-026）。
- 出力は IMP-116 のサニタイズを通す。パニックは `recover` してエラーとして返す（IMP-022）。
- **行番号の目印**（IMP-129。4.116.0）: 器に、先頭の空行を除いた最初の行を付け、原文の `pre.mermaid-source` は 1 行ずつ包む（IMP-115）。**Front Matter の器（IMP-125）は作らない**——Mermaid ファイルの Front Matter は図の設定である（MD-087, FR-029）。

### IMP-128: 画像ファイルの変換 **MUST**

FR-027 を実装する（4.75.0）。配置は `internal/renderer/imagefile.go`。

```go
// RenderImageFile は画像ファイルを 1 枚だけ表示する HTML を返す。
// version は localurl.Version で作ったファイルの版（IMP-118）。
func (r *Renderer) RenderImageFile(path, version string) (Result, error)
```

```html
<div class="image-file"><img src="/__local/<エスケープ済み絶対パス>?v=<版>" alt="<ファイル名>"></div>
```

- URL は `localurl.Encode`（IMP-118 と同じ）で組み立て、**版をクエリで付ける**（IMP-118）。外部で画像を書き換えたら、監視の再描画（FR-014）で版の変わった URL が出て、WebView が取り直す（FR-027, BUG-026）。
- **`alt` はファイル名（ベース名）**とし、HTML の属性値としてエスケープする。読み込みに失敗したら、埋め込み画像と同じ壊れた画像の表示に代替テキストとして出る（IMP-226, DSP-123）。
- 中身は読まない（IMP-102）。寸法も求めない（フロントエンドの `naturalWidth` / `naturalHeight`。IMP-228）。
- **画像ファイルかどうかの判断は `DocumentDTO.kind` で行い、`class="image-file"` の有無では行わない**（IMP-228）。生 HTML でも同じ `class` を書ける（IMP-116 が通す）。害はボタンが出るだけだが、目印と同じ規則（IMP-260）を崩さない。
- 出力は IMP-116 のサニタイズを通す（`/__local/` の `src` は許可されている）。見出し・目印は持たない。
- **行番号の目印（IMP-129）と Front Matter の器（IMP-125）を付けない**（FR-028, FR-029。4.116.0）。

### IMP-129: 行番号の目印 **MUST**

FR-028 / UI-056 / NFR-030 / AR-031 を実装する（4.116.0）。配置は `internal/renderer/lines.go`（行の数え方と、付ける要素の決め方）。目印の属性をノードに置くのは `refTransformer`（IMP-120。優先度 1000。脚注の変換の後の木）で、生 HTML のブロックの前の目印を書くのは `htmlBlockRenderer`（IMP-111）である。

```go
// lineIndex は、正規化後のテキスト（前処理の前）の各行の頭のバイト位置。
type lineIndex []int

func newLineIndex(text []byte) lineIndex

// Line は、前処理の前のテキストの位置 pos が何行目か（1 起点）を返す（二分探索）。
func (ix lineIndex) Line(pos int) int
```

- **属性は `data-line="<鍵>:<行>"`**（鍵は IMP-120 の `refKey`。行は 1 起点）。**行はファイルの物理行であり、IMP-104 の行数と同じ数え方で数える**（BOM を数えず、CRLF / LF / CR を 1 つと数える。正規化後のテキストの LF を数える）。構文木の位置は前処理の後の本文の位置なので、**前処理が返すずれ（`shift`。IMP-111）を足してから**行に直す（Front Matter を除いた分。4.116.0 から YAML も TOML も前処理が除く。IMP-125）。**Front Matter の行も数える**（本文の番号は Front Matter の後の行から始まる。FR-028）。
- **常に付ける**（行番号を出していないときも。行番号の切り替えは文書の切り替えでも再描画でもない。FR-028）。**鍵が空なら付けない**（テストだけ。IMP-120 と同じ）。修飾の目印（`Options.TextRefs`）と違い、編集モードに関わらない。
- **構文木の子の並びを変えない。目印のノードを差し込まず、属性で付ける。** 実現性検討の試作で、各ブロックの前に目印のノードを差し込むと、Alerts の判定（引用の最初の子が段落か。IMP-112）が外れて `testdata/showcase.md` の Alert 5 つがすべて普通の引用になり、脚注の一覧に差し込むと goldmark が落ちた（発見 14）。**目印を付けても付けなくても、`data-line` の属性と `span.line-mark` を除けば同じ HTML になる（Alerts・タスクリスト・脚注を含む）ことを単体テストで見る**（UT-230 のケース 19。`testdata/showcase.md` の鍵ありと鍵なしの変換を、目印と Front Matter の器を除いて比べる。4.118.0。Claude の案）。

付ける要素と値（FR-028 の表を要素に写したもの）:

| 対象（goldmark のノード） | 付ける要素 | 行 |
| --- | --- | --- |
| `Paragraph`（引用・Alerts・リスト・脚注・`<details>` の中で Markdown として解かれたものを含む） | `p` | 段落の先頭の行。**`Lines()` の最初の区間の頭から求める**——Alert の中の最初の段落は、IMP-112 の手順 5 が `[!NOTE]` の行を `Lines()` から外すため、次の行の番号になる（FR-028 の「中の段落はその次の行から」。4.117.0 で書き足した）。**goldmark v1.8.5 の `Paragraph.Pos()` も `Lines()` の最初の区間の頭を返す**（`ast/block.go`。4.123.0 で確かめた。4.117.0〜4.122.0 は「`[!NOTE]` の行を外しても `Pos()` は `[!NOTE]` の行のまま残る」と書いていたが誤りだった。P40 の確かめで見つけた）。それでも `Lines()` から求めると書くのは、`Pos()` の意味がノードの種類で違う（見出し・リストの項目は構文解析器が開いた位置）ためであり、段落の行の求め方を構文木の行の区間にそろえる。区間が無ければ付けない。**Alert の種別と同じ行から始まる段落（IMP-112）にも付けない**（4.221.0。同じ番号が、見出しと本文の 2 か所に並ぶ。種別と同じ行から始まる数式のブロックも同じ。4.260.0） |
| `Heading`（ATX・Setext 見出し） | `h1`〜`h6` | 見出しの文字の行（Setext 見出しは文字の行。下線の行ではない）。**文字の無い見出し（`#` だけ）は `Lines()` に区間が無いため、`Pos()` の行**（goldmark v1.8.5 で確かめた。UT-230 のケース 21。4.120.0。Claude の案） |
| `ListItem` | `li` | 項目の先頭の行（詰まったリストの項目の文字は `li` の中に直接描かれる） |
| `ThematicBreak` | `hr` | その行 |
| `TableHeader` | **`thead`** | 見出しの行。**goldmark（v1.8.5 の `renderTableHeader`）は見出しの行の `tr` に属性を書かず、`thead` に書く**ため、見出しの行の目印は `thead` に付ける（4.116.0 で読んで確かめた） |
| `TableRow` | `tr` | その行（区切りの行には付かない）。**表を並べ替えると `tr` ごと動き、番号も一緒に動く**（FR-130） |
| `FencedCodeBlock` / `CodeBlock`（字下げ形式）（図と数式を除く） | 器の `div.code-block` | **中身の 1 行目**（`Lines()` の最初の区間の頭）。中の `span.line`（IMP-115）に、上から順に 1 ずつ足した行が当たる。**中身の空行も `span.line` で包まれ、番号が出る**（FR-028。4.116.0。利用者の判断）。中身の行が無ければ付けない |
| Mermaid・PlantUML・WaveDrom の図のブロック（IMP-115, IMP-119） | 器の `div.code-block` | **中身の 1 行目**（囲いの次の行。FR-028）。描く前と描けなかった間と、`GitHub view` でコードのまま見せている間に見えている原文（`pre.mermaid-source` / `pre.plantuml-source` / `pre.wavedrom-source`）の `span.line` に、上から順に当たる |
| 数式のブロック（IMP-113） | `div.math-block` | **中身の 1 行目**。Alert の種別と同じ行に中身があるもの（`> [!NOTE]<br>$$x$$`）には付けない（4.260.0。[BUG-188](../bugs/2026-12-29-bug-188-display-math-in-alert.md)） |
| Alert（IMP-112） | `div.markdown-alert` | 引用の最初の行（`> [!NOTE]` の行。Alert の見出しの位置に出る。FR-028 の表に 4.117.0 で書き足した。利用者の判断） |
| `HTMLBlock`（生 HTML のブロック） | **直前に置く `<span class="line-mark" data-line="…"></span>`** | ブロックの最初の行 |
| Front Matter（IMP-125） | 器の `div.front-matter`・一番外の縦の表の `tr` | 開きの区切りの行（1）・キーの行。原文は chroma の `span.line` に 1 から順に当たる |

- **引用（`Blockquote`）そのものには付けない**（中の段落に付く）。**脚注の定義**（`FootnoteDefinition` の `li`）には付けず、その中の段落に付く（段落の先頭は定義の 1 行目と同じ行）。脚注は文書の末尾に描かれるため、末尾の番号は小さく戻る（FR-028。正しい）。
- **生 HTML のブロックの目印は、書き手の要素に属性を足さず、直前に中身の無い `span` を置く**（書き手の HTML を組み立て直さない）。goldmark の既定の `HTMLBlock` の描画器と同じ出力の前に、目印を書く（`html.WithUnsafe()` の扱いは変えない。IMP-111）。目印は中身を持たず、高さを持たない。
  - **目印は、書き手の要素の最後の子にもなる**（`<td>`・空行・段落・空行・`</td>` の、`</td>` のブロックの前の目印）。画面の側で「最後の子」を選ぶ規則は、目印を飛ばして選ぶ（DSP-121, DSP-122。4.226.0。[BUG-161](../bugs/2026-12-28-bug-161-table-cell-tail-margin.md)）
  - **目印は、書き手の兄弟の要素の間にも入る**（`<li>…</li>`・空行・`<li>…</li>`）。画面の側で隣り合う要素（`+`）を選ぶ規則は、間の目印を飛ばして選ぶ（DSP-121。4.229.0。[BUG-162](../bugs/2026-12-28-bug-162-list-item-gap.md)。いまは項目の間の余白だけ。表の行の間の目印は、ブラウザが表の前へ移すので当たらない）
  - **番号をどこに置くかは画面が決める**（IMP-267。Claude の案）: 目印の後ろの最初のノード（空白だけの文字と、**ほかの `span.line-mark` を除く**）が要素なら、その要素の位置に置く。**ただしその要素が鍵の合う自分の行の目印を持つなら、生 HTML の目印の番号は出さない**——閉じのタグだけのブロックのように画面に何も出ないものだと、後ろの段落の位置に生 HTML の行の番号が重なる（同じ高さなら小さいほうを出す規則（UI-056）で、段落の番号が隠れる）。後ろのノードが文字なら（サニタイズが要素だけを外して文字を残した）、目印そのものの位置に置く。後ろに何も無ければ出さない（生 HTML の閉じのタグだけのブロックなど）。
  - **生 HTML の表の目印は、ブラウザが表の前へ移す**（4.116.0 の独立したレビュー）。`<table>` / 空行 / `<tr>…</tr>` のように空行で分かれた生 HTML の表では、2 つ目以降の HTML のブロックの前の `span.line-mark` が表の中に置けない要素となり、HTML の構文解析器（foster parenting）が `<table>` の直前へ移す。**後ろの最初のノードを探すときにほかの `span.line-mark` を飛ばす**ので、移された目印はどれも表の位置に番号を置き、同じ高さなら小さいほうを出す規則（UI-056）で表の先頭の行の番号が出る（12 章の IMP-267 も同じ規則にする）。**Go の出力（HTML のブロックごとに目印が 1 つ）は単体テスト（UT-230 のケース 11）で、番号が表の先頭の行に 1 つだけ出ることは W1 / L1 の手動テストで見る**（4.118.0。利用者の判断。番号を置く先を決める処理は画面の内部にあり、描画スモークからは呼ばない）。
- **中身が注釈だけの生 HTML のブロックには、文書のどこにあっても付けない**（末尾の並びは 4.169.0、途中のものと、リスト・引用の中のものは 4.171.0。[BUG-098](../bugs/2026-12-20-bug-098-comment-line-number.md)。FR-028）。見分けるのは中身だけとし、**注釈と空白だけでできているもの**とする（1 行に 2 つ以上書いたものも、一番外側でないものも、HTML では中身の無い注釈になる `<!-->` と `<!--->`（4.172.0）も含む。**空白は ASCII のものだけ**——全角の空白と改行しない空白は、画面に 1 行分の高さで出る。4.174.0。コメントとして読む条件（IMP-139 の「注釈の位置」）とは分ける）。理由は 2 つある。
  - **画面に何も出ないので、付けると番号が後ろのブロックへ移る。** 後ろが段落と見出しなら、その要素が自分の目印を持つので消えるが、**表・リスト・引用は目印が中の要素（`tr`・`li`・中の段落）に付くため消えず、先頭の行の番号が、注釈の行の番号に替わる**（同じ高さなら小さいほうを出す。UI-056）。コメントペイン（IMP-280）も同じ位置を使うので、そこを押すと、注釈の行へのコメントになる
  - 末尾のコメントを書いても、本文を描き直さずに済むようにする（IMP-139）
- **差し替えるノード（Alert・数式・Mermaid・PlantUML・WaveDrom）は、元のノードの位置と中身の行を写す**（IMP-111）。写さないと位置が無く（`Pos()` が -1）、番号を出せない。
- **行の目印は番号を持たず、`walkRefs` の数え方（IMP-120）に入らない。** `Locate`（IMP-121）と `Visible`（IMP-123）は行の目印を知らない。
- **図のファイル**: PlantUML ファイル（IMP-126）は、各図の器に `@start…` の行（`Diagram.Span` の頭の行。原文の `span.line` は同じ行から順に当たる）。**Go が作る各図の見出し（`h2`。MD-086）には付けない**（図の器と同じ行の番号を 2 度出さない。UT-230 のケース 14。4.120.0。Claude の案）。図が 1 つも無いファイルのソースのコードブロックは、器に 1 行目を付け、各行を包む（FR-028 の「図が 1 つも無い PlantUML ファイルのソースはコードブロックとして各行」）。Mermaid ファイルと WaveDrom ファイル（IMP-127）は、器に先頭の空行を除いた最初の行（`data-source` と原文の 1 行目）。中身が空白だけのファイル（図を出さない）には付けない。**画像ファイル（IMP-128）には付けない**（FR-028）。
- **生 HTML で `data-line` を書いても、鍵が合わなければ画面は使わない**（NFR-030。鍵を読むのは IMP-260 の `refs.js` だけ）。サニタイズは値の形だけを縛る（IMP-116）。偽装されて起きるのは「違う番号が見える」ことだけだが、目印の扱いを 1 つの規則にそろえる（FR-028）。

> [!IMPORTANT]
> **HTML が大きくなる。** 修飾の目印（`text:<n>`）は、全ブロックに付けると HTML が 3〜5 割、変換の時間が 4〜12 % 増えた（実現性検討の付録 A.12）ため、編集モードの間だけにした（IMP-120）。**行の目印はそれより多くの要素に常に付け、言語の無いコードブロックの各行も包む**（IMP-115）。**実装の初めに、1 MB の生成文書（`scripts/gentestdata`）を W1 で開き、目印を付けた変換と本文の挿入の時間が、大規模文書の表示の目標（NFR-011。2.0 秒）に収まることを測る**（目印を付けない変換との差も記録する）。**収まらなければ実装を止めて利用者に伺う**（FR-028 の「切り替えは再描画ではない」を改めることになるため。Claude の案）。

### IMP-138: 裸の URL の自動リンク **MUST**

MD-070 / MD-003 / MD-073 / FR-063 / FR-146 / NFR-011 を実装する（4.163.0。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md)）。配置は `internal/renderer` の 4 つに分ける。

| ファイル | 持つもの |
| --- | --- |
| `barelinkscan.go` | 始まりと終わりの決まり。**文字の並びだけを見る**（構文木にも HTML にも依存しない） |
| `barelink.go` | 構文木のノード・行内の構文解析器・描画器（`bareLinkExtension`。IMP-111） |
| `barelinktree.go` | 読み終えた構文木の AST 変換 |
| `barelinkhtml.go` | 変換した HTML の側（`linkHTMLText`）。生 HTML と Front Matter の表 |

**GitHub のファイルの表示は、2 段でリンクにする**（公開ファイルと、Markdown API の 2 つのモードの食い違いから分かった。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md) の 3 章）。**決まりが違うので、2 つとも持つ。**

| | 1 段目（Markdown を読むとき。cmark-gfm の autolink） | 2 段目（変換した HTML の文字。Rinku） |
| --- | --- | --- |
| 見る所 | Markdown の文字。**閉じていない `[` の後ろは見ない** | 1 段目で残った文字のすべて。`a`・`pre`・`code`・`kbd` の中は見ない（`samp` と `tt` は見る。`tt` は公開ファイル 60 個の 195 か所で確かめた） |
| `http://` / `https://` | `:` の前に並ぶ英字の全体が `http` / `https`（大文字も）。ホストの 1 文字目は空白でも約物でもない文字 | 同じ。ホストの 1 文字目は ASCII の英数字で、**点が要る** |
| `www.` | 小文字だけ。行の頭・空白・`* _ ~ (` の後ろ | 大文字も。文字のノードの頭・空白・約物（全角を含む）の後ろ |
| メールアドレス | `@` の前後の並び（読み終えた文字に対して探す） | **見ない** |
| ホストの `_` | 最後の 2 つの区切りにあれば、リンクにしない | 同じ |
| 終わり | ASCII の空白か `<` | 空白（**全角の空白・改行しない空白を含む**） |
| 落とす後ろの文字 | `? ! . , : * _ ~ ' "` と `;`・文字参照、対の無い `)` | `? ! . , : ; & < > " '` と、対の無い閉じの括弧（`) ] } ） 」 』 】 》 〉`）。**`* _ ~` は落とさない** |
| 文字参照とエスケープ | 解かない（リンクの文字は綴りのまま）。**表のセルの中の、`\` を付けた縦棒だけは、`\` を除く**（GitHub はセルを切り分けるときに除く） | 解いた文字を見る（`http\://` もリンクになる） |

**既定の表示の終わり**（`shortEnd`。MD-003 の 1 つ目の表）

- **GitHub の範囲の中に ASCII でない文字があれば、その手前までの文字に同じ決まりを当てる**（`（https://example.com/a。）` は `/a` まで）。切った後ろに開きの括弧が残れば、それも落とす（`/a(日本語)` の `(`）。ホストまで切れて何も残らなければ、既定の表示ではリンクにしない（`https://日本語.jp`）。
- **ホストの中の `\` の手前でも切る**（`https://example.com\n`）。開けない URL であり、サニタイズ（IMP-116）がリンクごと落とす。

**構文木の側**

- 構文解析器は `:`（`://` の頭）と、空白・`* _ ~ (`（`www.` の前）で呼ばれる。`:` では、もう親に付いている文字のノードの後ろの英字を戻って、リンクの側へ移す。**読みながらリンクにするのは、URL の中の `_` や `*` を書式と取り違えないためである**（`https://example.com/__init__.py`）。リンクの文字の中（`pc.IsInLinkLabel()`）では読まない。優先度は 998。
- リンクは `bareLink`（子は文字のノードだけ。見える文字もソース上の位置もそこにある）。**見える文字の対応付け（IMP-123）では部品とし**、修飾（FR-146）は一部だけの選択を全体まで広げる。見出しの文字（IMP-117）は綴りのまま数える。
- **GitHub の範囲が広ければ、その範囲を `linkRange` で囲む**（IMP-120 の `data-link-github`）。`GitHub view` の切り替えは文書を読み直さない（IMP-269）ため、1 つの HTML に両方の範囲を書く。囲みは、既定の表示の見え方も、見える文字も変えない。
  - 範囲は、後ろの兄弟のノードのうち丸ごと入るものまでとする。途中から始まって外で終わる書式（太字など）の手前で止める（MD-003 の 2 つ目の表）。
  - **入れ子にしない。** 範囲の中の URL（`…/aとhttps://…`）は、既定の表示のためのリンクだけを作る。
  - **目印の鍵が無いとき（IMP-121, IMP-123 の解き直し）も、`linkRange` を作る**（4.208.0。`span` は書き出さない）。絵文字のショートコードを替えるかは続いた文字ごとに決まる（IMP-147）ので、鍵の有無で文字の区切りが変わると、修飾の位置が画面と食い違う。
  - **TOML の Front Matter の本文（IMP-125）では、既定の表示の終わりを当てず、GitHub の範囲だけを 1 つのリンクにする**（`GitHub view` でしか見せないため。4.171.0）。**1 段目（`https://`・`www.`）にも、2 段目（角括弧の中と、生 HTML の中）にも当てる**（4.174.0 で書き足した）——生 HTML の中は、器を本文とまとめて `linkHTMLText` に通す前に、この部分だけを先に済ませる（後からは `a` の中として読み飛ばされる）。
- AST 変換（優先度 88。Alerts（75）と、数式と図の差し替え（80〜87）の後、見出し（100）の前）は、構文木を 1 回だけ辿り、範囲を囲み、続けて並ぶ文字のノードの中からメールアドレスと 2 段目のリンクを探す。行の中の生 HTML の `a`・`pre`・`code`・`kbd` の中では 2 段目を行わない（注釈の中身は、タグの名前として読まない。`<!--code-->`。4.208.0）。

**HTML の側**（`linkHTMLText`）

- **サニタイズの前に行う**（足した `a` も同じ検査を通す。AR-031）。生 HTML のある文書の本文（`<pre lang>` の置き換え（IMP-115）の後）と、Front Matter の器に当てる。構文木の側で済んだ文字は `a` の中か、リンクにならない文字なので、もう一度当てても変わらない。
- 数式の器（`math-inline` / `math-block`）の中は見ない。リンクの無い文字のトークンは、バイト列をそのまま書く。

**時間**: **空白の無い長い 1 行で、URL ごとに行の終わりまで見直さない**（NFR-011）。範囲の中では既定の表示の終わりだけを求め、範囲を囲むのも木を 1 回辿る間に行う。1 MB の細工した行 23 種類で、どれも 1 秒以内だった（2026-12-19）。UT-235 のケース 37 が見張る。

**しないこと**: `ftp://` はリンクにしない（GitHub と同じ）。`xmpp:` の付いたアドレスは、GitHub はリンクにするが、文字のままにする（開く種類に入れない。FR-050）。

### IMP-145: 大きく出す絵文字の包み **MUST**

MD-051 を実装する（4.186.0。[BUG-115](../bugs/2026-12-26-bug-115-text-emoji-size.md)）。配置は `internal/renderer/emojisize.go`。

- **`Render` の最後（サニタイズと、その後の走査（IMP-116）がすべて済んだ HTML）に、1 度だけ当てる。** 文字のトークンの中で、MD-051 の 26 種の字のすぐ後ろに U+FE0F が続く所を、`<span class="emoji-lg">…</span>` で包む。包むのは字と U+FE0F の 2 つだけとし、ほかのトークンは元のバイト列のまま書き出す。生 HTML の中の文字（`<td>⚠️</td>` など）も、同じ 1 か所で済む。
- **HTML に U+FE0F が無ければ何もしない**（NFR-011）。
- **IMP-116 の走査には混ぜない。** そちらの走査をするかどうかは、画像の記法の URL に印を付けるかと一緒に、描く前に決める（`walksAround`。[BUG-097](../bugs/2026-12-20-bug-097-toml-front-matter-image.md)）。U+FE0F があるかは描いた後でないと分からない（ショートコードが絵文字に替わる）ため、条件に足すと、印の無い画像の URL を 2 度書き換えることになる。
- `pre`・`code`・`kbd`・`samp`・`tt`・数式の器（`math-inline` / `math-block`）の中は包まない（`tt` は 4.279.0。公開ファイルに例が無く、ショートコードと同じ扱いとした。**未確認**）。**Front Matter の表の中も包まない**（GitHub の実物で確かめていない。確かめたら決める）。
- **「中か」は、ブラウザと同じ決まりで木を組んで確かめる**（4.196.0。`wrapRootImages`（IMP-116）と同じ形の骨組みを `html.ParseFragment` に通す）。開きと閉じのタグを数えるだけだと、閉じ忘れた `<kbd>`（段落の終わりで閉じる）の後ろを、文書の終わりまでコードの中とみなし、絵文字が小さいままになる。閉じ忘れた `<code>` のように、ブラウザが次の段落へ引き継ぐものは、引き継いだ先も中とみなす。**木にできない文書（入れ子が深すぎるなど）では、どれも包まない**（大きさのために、文書を開けなくしない）。970 KB の文書に絵文字が 42,000 個あるとき、0.13 秒かかった（変換の全体は 1.2 秒）。
- `class="emoji-lg"` はサニタイズの許可リストに足さない（書き手が同じクラスを書いて、文字を大きくできないようにする。NFR-030）。
- 見えている文字は変わらないので、`VisibleTexts`（IMP-123）と `visible.js`（IMP-266）の数え方、修飾の書き換えの確かめ（IMP-124。ソースから作る並びを比べる）は変えない。
- 見出しのアウトライン（`Heading.Text`）・スラッグ（IMP-117）は、包む前の文字から作るので変わらない。
- 両方の表示（既定と `GitHub view`）で同じ HTML を使う。

### IMP-146: GitHub が文字のまま出す数式の目印 **MUST**

MD-060 / MD-003 / FR-072 を実装する（4.204.0。[BUG-143](../bugs/2026-12-27-bug-143-github-view-math-text.md)）。配置は `internal/renderer/mathgithub.go`。

`GitHub view` の切り替えは文書を読み直さない（IMP-269）ため、Go は 1 つの HTML に両方を書く——数式の要素（IMP-113）に、GitHub が出す文字を `data-math-github` で持たせ、どちらを見せるかはフロントエンドが決める。

- **同じソースを、数式を守らない構文解析器でもう一度読み、できた文字のノードの並びで判断する**（`Renderer.unguarded`）。GitHub は先に Markdown として読み、残った文字の中から `$…$` を探すためである。前後の文字だけを見る決まりでは、`_` や `*` が数式をまたぐ形（公開ファイルで約 1,300 か所）を取りこぼした。
- この解析器には、文字の切れ方に関わる拡張だけを本文と同じに登録する（表・取り消し線・タスク・脚注）。裸の URL と絵文字のショートコードは、公開ファイルに例が無いので入れない。
- 数式の範囲（両端の `$` を含むソースの位置）が、次のどれかに当たれば目印を付ける。
  1. 範囲が、続いた文字のノードだけでは埋まらない（`_`・`*`・`~~`・タグ・コードが中で切っている）
  2. 斜体（`Emphasis` の 1 段）・リンク・脚注と、生 HTML のタグで開いた `em`・`b`・`a` の中にある（生 HTML は 4.234.0。下）
  3. 開きの `$` の前に続く文字があり、それが半角の空白・タブ・`(` のどれでもない。**前の文字のノードとソースで続いていなければ、並びの頭とみなす**（要素の始まり・要素のすぐ後ろ・行の頭）
  4. 閉じの `$` の直前と、続く文字が、同じ ASCII の記号。**要素の終わりの先は見ない**（`**$p^*$**` の後ろの `*` は太字の終わり）
  5. 中身に `\begin{` がある
- **生 HTML のタグで開いた `em`・`b`・`a` は、同じ段落・見出し・セルの中で、名前ごとに数える**（`mathplace.go` の `keptTags`。4.234.0。[BUG-164](../bugs/2026-12-28-bug-164-github-view-math-in-raw-tags.md)）。IMP-148 のように木を組まないのは、組まなくても同じになるためである——ブラウザは、行の中で開いたこれらの要素を、間でほかの要素が閉じても、同じ名前の閉じのタグまで開いたままにする（`*a <b>c* $x$</b>` の `$x$` は `b` の中）。
  - タグは HTML のトークナイザで読む（大文字と小文字を区別しない。`<b/>` は開きのタグ。注釈と、属性の値の中のタグは数えない）。`a` は、IMP-148 と同じ `isGitHubLink` に当たるものだけを数え、次の `a` と、Markdown のリンクの所で閉じる（リンクの中にリンクは置けない）。
  - **ブロックが変わったら、数え直す。** 閉じ忘れたタグが後ろの段落まで続くかは、確かめていない（MD-060）。
  - 付くのは `GitHub view` でだけ使う属性で、既定の表示は変わらない。公開ファイル 1,624 個（`$` と、これらのタグのあるもの）で、変わったのは 31 個の 211 個の数式の目印だけだった。GitHub の描画のある 210 個は、どれも GitHub で文字だった。
- **`` $`…`$ `` の形（IMP-113 の `code` を持つもの）には、付けない。** GitHub でもいつも数式になる（公開ファイルの 2,977 か所とも。4.205.0）。1 の「コードで切れている」に当たるように見えるので、判定に回す前に外す。
- 値は、範囲にかかる文字のノードをつなぎ、エスケープと文字参照を解いたもの（コードの中は解かない）。
- **数式の無い文書と、鍵の無い変換では、2 回目を読まない**（NFR-010）。数式を 4 万個並べた 1 行（200〜350 KB）で 0.03〜0.2 秒、公開ファイルの大きいもの（約 320 KB）で 0.01〜0.04 秒増えた（2026-12-27）。
- **`$$…$$` も同じ関数で決める**（4.206.0。[BUG-145](../bugs/2026-12-27-bug-145-math-in-paragraph.md)）。違いは 3 つ——4 を見ない・中に（エスケープしていない）`$` があるものと、開きの直後が空白のものは文字とする・印が `block` の段落は、段落の全体が **`_`・`*`・`~~` の組と強制改行のほか（タグ・リンク・コード）で切れていなければ**（文字の無いタグと一緒のものは、段落ではなく、その数式だけの範囲で見る。強制改行とともに 4.243.0。[BUG-172](../bugs/2026-12-29-bug-172-github-view-math-with-tags.md)）目印を付けず、切れていれば印を `default` に直してから 1 つずつ決める。同じ段落に数式が並んでいても、段落の全体は 1 回だけ見る（並べた数の 2 乗の時間になる）。
- **行をまたぐ数式の文字は、改行を空白 1 つにする。** 間が改行 1 つだけのところは、文字が続いているとみなす（強制改行は切れたとみなす）。
- 突き合わせ: GitHub の公開ファイル 1,433 個で比べられた 36,849 か所のうち、36,841 か所が一致した（4.204.0）。`$$…$$` は 1,818 個で、段落の外の 2,943 か所と段落の中の 2,023 か所が MD-060 の表のとおりだった。違ったのは、リストや折りたたみの中の 249 か所（4.220.0 で合わせた。下）と、比べる道具が位置を取り違えたものとエスケープの扱いの 16 か所である（4.206.0）。
- **外側に、GitHub が数式を探す要素（リストの項目・脚注・`details`・表のセル・見出しなど。MD-060）がある段落の `$$…$$` は、独立した行のものとして扱わない**（4.220.0。[BUG-159](../bugs/2026-12-27-bug-159-github-view-nested-display-math.md)。配置は `internal/renderer/mathplace.go` の `nestedMaths` と、`mathgithub.go` の `markInText`）。
  - 対象は、`div.math-block` に差し替えた段落と、印が `block` の段落（`$$…$$` を並べたもの）。` ```math ` は除く。
  - 当たったものは、段落の途中の「自分の行だけ」のものと同じに決める: 印は `default`、文字のまま出すかと TeX は文の中の決まり（上の 1〜5。下の 5 は行わない）。`$$` だけの行で囲んだものは、開きの直後が空白（改行）なので文字になる。
  - **生 HTML の無い文書では、Markdown のリストの項目か脚注の中かを、構文木の親をたどって決める。** 生 HTML の `<details>` や `<td>` は構文木の親にならず（空行をはさんだ Markdown は、別のブロックになる）、Markdown の項目も、中に書いた生の `</li>` で閉じる。**生 HTML のある文書では、描いた HTML と同じ並びのタグだけを書き出した骨組みを木に組み、IMP-148 と同じ関数（`readPlaces`）で外側を読む。** 開いたタグを数えると、閉じ忘れた `<details>` や、見出しの中で閉じられるタグの後ろで取り違える。生 HTML は、書き出すとき（IMP-111 の tagfilter）と同じ形にしてから入れる。木に組めなければ（入れ子が深すぎる文書）、構文木だけで決める。
  - **骨組みは、並びを描いた HTML にそろえる**（番号付きのリストは `<ol>`、Alert は `<blockquote>`（4.261.0。IMP-112 の判定規則 8。それまでは `<div>`）、脚注の一覧は `<div>` で包む、ブロックの間の改行と、文字の代わりの 1 字）。閉じ忘れた `<b>` や `<a>` は、次の文字か改行の前で開き直され、続きの置かれ方を変える。
  - 骨組みの中の段落の場所は、変換ごとの鍵を付けた空の要素で示す。書き手が同じ要素を書いても使わない（NFR-030）。
  - **許していないタグ（`<center>` など）も骨組みに入れる。** その中で開いた要素が `</center>` で閉じる書き方では、タグを落とした後の画面と、印が食い違うことがある。GitHub も落とす前の木で読むと見立てている（**未確認**。例が無い）。
  - 既定の表示の見た目は変わらない——付くのは `GitHub view` でだけ使う属性である。公開ファイル 656 個（`$$` のあるもの）で、変わったのは 26 個の 309 個の数式の属性だけで、GitHub と合わないのは、折りたたみの入れ子が壊れた文書の 3 つだけになった。
  - 時間: 数式の段落を 2 万個並べても、2,000 段の入れ子や、閉じ忘れた `<details>` 400 個の後ろに置いても、2 乗には伸びない（UT-205 のケース 74）。
- **GitHub が数式にするもののうち、書いたとおりには渡さないものには、GitHub が渡す TeX を持たせる**（`mathtex.go` の `gitHubTeX`・`markGitHubTeX`。4.213.0。[BUG-152](../bugs/2026-12-27-bug-152-github-view-math-backslash.md)。MD-060 の表）。上と同じ 2 回目の構文解析の結果から作る。
  1. 範囲にかかる文字のノードをつなぎ、エスケープと文字参照を解く（上の「値」と同じ）。ただし**改行は空白にせず残す**
  2. ノードの間が空いている所には、消えた記号を戻す: 1 つの `*` と `_` は `_`、`~~` は無し、`**` と `__` は書いたとおり（`gitHubMarks`）。間が強制改行だけの所には何も足さない
  3. 行の終わりの `\` が奇数個のとき、最後の 1 つは強制改行なので落とす（goldmark は `\\\` の 3 つ目を文字にする。`endsWithBreak`）
  4. 両端の `$` を外す。`$$` なら空白も落とす
  5. **独立した行に描くもの**（`div.math-block` と、印が `block` のもの）は、改行の前の `\` を 1 つ増やし（`addBreaks`）、最後に `\` が 1 つ残っていれば落とす
  - ` ```math ` は 5 の前半だけを行う。`` $`…`$ `` には付けない。
  - **タグ・リンク・コードで切れているものと、既定の表示で KaTeX へ渡す TeX（文字参照を解いたもの。4.233.0）と空白のほかで違わないものには、付けない**（ほとんどの数式に付かない。公開ファイル 1,817 個で 183 ファイルの 3,048 個）。
  - 文字のまま出す目印（`data-math-github`）とは、どちらか 1 つだけが付く。
  - 目印を除いた HTML は、1,817 個のどれも 4.212.0 と 1 文字も違わない。変換の時間も変わらない（数式が 1,000 個ある文書で 34 ミリ秒）。

### IMP-147: 絵文字のショートコード **MUST**

MD-051 を実装する。配置は `internal/renderer` の `shortcode.go`（決まりと Markdown の文字。4.208.0。[BUG-147](../bugs/2026-12-27-bug-147-markdown-shortcode-rule.md)）と `emojihtml.go`（HTML のブロックの文字。4.207.0。[BUG-146](../bugs/2026-12-27-bug-146-html-emoji-shortcode.md)）。

**決まりは `findShortcodes` の 1 か所に置き、両方が使う。** 1 つの続いた文字を解いたもの（エスケープと文字参照を文字に戻したもの）を渡すと、替えるショートコードの位置を返す。**2 つ目からの前の文字を見る実装にしない**——決まりは不自然に見えるが、GitHub の公開ファイルで確かめたものである。名前の表は `goldmark-emoji` の `definition`（GitHub の一覧）を使い、**その構文解析器と描画器は使わない**（4.208.0）。

**Markdown の文字**（`shortcodeTransformer`。4.208.0）

- **読みながら替えない。** `:` を見つけたその場で替える構文解析器では、前の文字も、後から決まる要素の区切りも見られず、エスケープを含む名前も読めない。木ができてから、続けて並ぶ文字のノードをつないで決め、替える所を `shortcode` のノードにする。文字のつなぎ方と分け方は、裸の URL（IMP-138）の `textRun` と同じものを使う。
- AST 変換の優先度は 92 とする。裸の URL（88。リンクの前後で文字が分かれる）と Alerts（75。4.259.0 までは 90。印の行が除かれ、題が別の要素になる）の後、見出し（100。IMP-117）の前である。
- 続いた文字は、文字でないノード・行の中の生 HTML（タグと注釈）・強制改行で分ける。**文字で出すタグ（tagfilter の 9 種。`isFilteredTag`）では分けず、そのタグの文字も続いた文字に入れる**（4.292.0。[BUG-217](../bugs/2026-12-30-bug-217-shortcode-in-escaped-tag.md)。MD-051）——どれを替えるかは全体で決め、替えるのは文字のノードの中だけとする（`:名前:` は `<` を含まないので、タグをまたがない）。改行 1 つ（`SoftLineBreak`）は `\n` として中に残す。画像・コード・裸の URL の中へは入らない。行の中の生 HTML の `<code>`・`<pre>` の中かは、IMP-138 と同じ `skipTags` で数え、**ブロックごとに数え直す**（前のブロックから続くものは、次の項で決める）。
- **前のブロックから続く `code`・`pre` の中は替えない**（`inOpenCode`。4.238.0。[BUG-168](../bugs/2026-12-29-bug-168-shortcode-in-code-across-blank-line.md)）。範囲は、数式と同じ所（IMP-113 の `findOpenCode`）で求めたものを使い、替えるショートコードが初めて見つかったときに、まだ求めていなければ求める（4.239.0。[BUG-169](../bugs/2026-12-29-bug-169-unclosed-code.md)）。TOML の Front Matter の本文（IMP-125）でも同じ。
- **`tt` の中も替えない**（4.279.0。[BUG-205](../bugs/2026-12-30-bug-205-tt-tag.md)。MD-051）。**`code` と 1 つにまとめない**——数式（IMP-113, IMP-148）と裸の URL（IMP-138）は、`tt` の中でも普通の文字と同じに扱う。`skipTags` の `keepsShortcode`、`htmlPlace` の `tt`、`openCode` の `tt` の 3 か所で分けて持ち、読むのは絵文字だけとする。見出しに入ると外側を忘れるのは、`code` と同じ。
- `shortcode` は、名前（アンカー。IMP-117）・絵文字（本文と見出しの文字）・ソースの範囲（IMP-123）を持つ。

**HTML のブロックの文字**（`expandHTMLShortcodes`。4.207.0）

HTML のブロックの中には、構文木に文字のノードが無い。変換した HTML を走査して替える。

- **替えるのは、HTML のブロックから来た文字だけとする。** Markdown の文字は木の上で決め終えており、見出しの名前（IMP-117）と見える文字の位置（IMP-123）もそこから作ってある。`rawHTMLTransformer`（IMP-116）が、知っている名前のショートコードがあるブロック（4.214.0 からは、`$` が 2 つ以上あるブロックにも。IMP-148）に印を持たせ、描画器がブロックの前後に**変換ごとの乱数の名前のタグ**を書く。走査はその間だけを見て、終わりに印をすべて取り除く（閉じていない引用符や注釈が飲み込んだものも）。注釈の形の印は使わない——閉じていない注釈を、そこで閉じてしまう。
- 印の無い文書では何もしない。替えない所は、元のバイト列のまま書き出す。
- **サニタイズの前、裸の URL をリンクにした後（IMP-138）に行う。** 先に行うと、`https://example.com/a:tada:b` の途中を絵文字に替えて、行き先を壊す。リンクの文字は別の続いた文字になる。
- 知っている名前があるかの下調べも、文字参照を文字に戻してから行う（`<div>&#58;tada:</div>`。4.208.0）。
- **コードの中かは、木を組んで決める**（`findHTMLTexts`。IMP-148 と同じ関数。4.240.0。[BUG-170](../bugs/2026-12-29-bug-170-html-text-after-unclosed-pre.md)。4.239.0 までは、開きと閉じのタグを数えていた）。`code` か `pre` が外側にあれば中とし、見出しに入ったら、外側を忘れる（IMP-113 の範囲と同じ `htmlPlace.code`）。**木に無かった文字だけは、タグの数で決める**（入れ子が 512 を超える文書など）——替えずに残すと、深い文書で絵文字が 1 つも出なくなる。数式の器（置き換えた `<pre lang="math">`。IMP-115。HTML の中の数式。IMP-148）の中も替えない——KaTeX が読む原文である。
- **裸の URL（IMP-138）は、タグの数のままとする。** GitHub は、閉じ忘れた `<pre>` の後ろの URL を、`</details>` で外へ出た後も、文字のまま出していた（公開ファイル 1 個の 2 か所。2026-12-29）。
- **生 HTML の見出しがある文書では、絵文字に名前を添えて書いておく**（`headingMarks.emoji`。変換ごとの乱数の印を頭に付ける）。アンカーは名前で（`rocket-foo`）、アウトラインの文字は絵文字で作り（IMP-117）、最後の `clean` が絵文字だけに戻す。
- 大きく出す絵文字の包み（IMP-145）は、この後に当たるので、`<td>:warning:</td>` も包まれる。
- TOML の Front Matter の本文（IMP-125）の中の HTML には当てない（印を付けない別の goldmark で描く）。

### IMP-148: HTML の中の数式 **MUST**

MD-060 / MD-003 を実装する（4.214.0。[BUG-153](../bugs/2026-12-27-bug-153-html-math.md)）。配置は `internal/renderer/mathhtml.go`（`mathHTML`）。

HTML のブロックの中には構文木に文字のノードが無いので、変換した HTML を走査して、数式の要素（IMP-113 と同じ `span.math-inline`）に置き換える。**見るのは、HTML のブロックから来た文字だけとする**（印は IMP-147 と同じもの。`$` が 2 つ以上あるブロックに付ける）。印の無い文書では何もせず、置き換えない所は元のバイト列のまま書き出す。

- **`<pre lang>` の置き換え（IMP-115）の後、裸の URL（IMP-138）の前に行う。** URL を先にリンクにすると、`$x$` の途中でタグが入る。数式の中の `www.` をリンクにしないのも、このためである。
- **どの要素の中かは、木を組んで決める。** タグだけを並べた骨組みを作り、`golang.org/x/net/html` に組ませる。開いたタグを数えると、閉じ忘れた `<p>`・`<b>`・`<td>` の後ろで取り違える（IMP-116 の `wrapRootImages` と同じ理由）。骨組みの文字の所には番号を持つ空の要素を置き、組み上がった木で、その前後と外側を読む（`mathplace.go` の `readPlaces`。4.220.0 から、IMP-146 も使う）。Markdown の部分のタグも骨組みに入れる——`<details>` の中に空行をはさんで書いた文書では、外側の要素が別のブロックにある。
- **`code` か `pre` の中かも、同じ木で決める**（`htmlPlace.code`。4.240.0。[BUG-170](../bugs/2026-12-29-bug-170-html-text-after-unclosed-pre.md)。4.239.0 までは、タグの数で決めていた）。木に無かった文字は、替えない。
- **数式の範囲は、Markdown の文字と同じ構文解析器（IMP-113）に読ませて決める**（`findMath`）。決まりを 2 か所に書くと、片方だけが直る。`` $`…`$ `` も同じに読む（GitHub でも数式になるかは**未確認**。Markdown API で見当を付けた）。ここで決めるのは、構文解析器の外にあるもの——エスケープした `\$`（開きとしない）と、まわりの要素で決まる置き場所——だけである。文字参照で書いた `$`（`&#36;`）は、書き手が文字と決めたものなので、区切りとしない。
- TeX は、書いたとおりの文字列の文字参照を解いたものとする。`\` は解かない。**行をまたぐもの**は、各行の頭の字下げを除いて渡す（描いた結果は変わらない）。
- 置く場所（`data-display`）: 中身のすべてが `$$…$$` の `p` は `block`（**外側に、GitHub が数式を探す要素がもう 1 つあるもの**と、`em`・`b`・`a` の中は除く。4.219.0 までは `details` の中だけを除いていた）、`p`・`li`・`details`・`div`・`blockquote` などの中で自分の行だけのものは `default`、ほかは付けない。「中身のすべて」と「前後」は、`span` などの行の中の要素を飛ばして、すぐ外のブロックの要素について見る（`<p><span>$$…$$</span></p>` は `block`）。
- GitHub が文字のまま出すものには `data-math-github`、行の終わりの `\\` が変わるものには `data-tex-github` を付ける（IMP-146 と同じ属性と鍵。IMP-120）。どちらも、数式を守らない 2 回目の構文解析は要らない——HTML の中では、GitHub も Markdown として読まない。**鍵の無い変換では付けない。**
- `a` は、GitHub でもリンクか目印として残るもの（`name` か、`http`・`https`・`mailto`・相対の `href` を持つもの）だけを「`a` の中」とする。行き先を落とされるもの（`javascript:` など）は、GitHub では `a` ごと無くなり、中が数式になる（公開ファイル 1 個で見た）。
- **`script`・`style` など、タグごと文字で出すもの（MD-072）の中は見ない。** Go が文字にした後なので、開きの文字から閉じの文字までを飛ばす（`inProgram`）。
- 数式が 1 つでもあれば `NeedsKaTeX`（IMP-110）を真にする。
- 見出しの名前とアウトラインの文字（IMP-117）は、置き換えた後の HTML から作る。Markdown の見出しと同じく、数式は中身で数える（`<h2>式 $x_1$</h2>` は `式-x_1`）。
- 時間は、HTML の数式のある文書だけで 1〜2 割増える（115 個の公開ファイルで、1 個あたり 6.4 ミリ秒から 7.6 ミリ秒。2026-12-27）。`$x$` を 1 つの要素に 4 万個並べても、入れ子の要素に並べても、2 乗には伸びない（UT-205 のケース 66）。
- TOML の Front Matter の本文（IMP-125）の中の HTML には当てない（IMP-147 と同じ）。**`GitHub view` の間だけの数式は、同じ関数で IMP-125 が目印を付ける**（4.219.0）。

## 11.4 filetree パッケージ（IMP-130 系）

### IMP-130: 型定義 **MUST**

```go
package filetree

type Node struct {
    Name     string `json:"name"`
    Path     string `json:"path"`     // 絶対パス
    IsDir    bool   `json:"isDir"`
    Kind     mdfile.Kind `json:"kind"` // ファイルの種類（IMP-135 の Classify）。ディレクトリは空（4.75.0。UI-030 のアイコン）
    Children []Node `json:"children"` // 未読込のディレクトリでは nil
    Loaded   bool   `json:"loaded"`   // 子を読み込み済みか
    Omitted  int    `json:"omitted"`  // 件数上限で除かれた数。0 なら全件（FR-032）
    Created  int64  `json:"created"`  // 作成日時（Unix ミリ秒）。0 は取れなかった（FR-038。IMP-136。4.116.0）
    Modified int64  `json:"modified"` // 更新日時（Unix ミリ秒）。0 は取れなかった（同上）
}
```

- `Omitted` は、**その要素が属する一覧から件数上限で除かれた数**である。切り詰めが起きた場合、`ReadDir` は返すすべての要素に同じ値を入れる。
  一覧に対する値を要素側に持たせているのは、`ReadDir` が返すのが子の並びだけで、親を表す値を返さないためである。すべてに入れるので、並べ替えても値が失われない。フロントエンドは先頭の要素を見て、一覧の末尾に `… and N more` を表示する（FR-032, DSP-112）。
  真偽値ではなく件数を持つのは、表示に N が要るためである。切り詰めの有無だけを返すと、フロントエンドは省略された件数を組み立てられない。
- **`Created` / `Modified` は、ツリーの並び順（IMP-137）と項目のツールチップ（UI-034）に使う**（4.116.0。FR-038）。シンボリックリンクはリンク先の日時、ディレクトリはディレクトリ自身の日時とする（IMP-136）。**ツリーを読み直した時点の値**であり、書き込みや外部の更新では変わらない（FR-038）。時刻の書き方（ローカルの時刻）はフロントエンドが決める（UI-034, IMP-247）。**0 の値は `Created:  not available` / `Modified: not available` と出す**（UI-034, FR-038。更新日時の `not available` は 4.116.0。利用者の判断）。

### IMP-131: 読み込み **MUST**

```go
const MaxEntriesPerDir = 1000 // FR-032

// ReadDir は dir の直下のみを読み込む。再帰しない（FR-032）。
// show の種類だけを並べる（FR-037。IMP-134）。件数の上限は絞り込み後の件数に対して適用する。
// sort の並び順で並べ（IMP-137）、並べた後に件数の上限で切る（FR-032, FR-038。4.116.0）。
func ReadDir(dir string, show Show, sort Sort) ([]Node, error)

// PathTo は root から target に至る経路上のディレクトリを順に返す。
// 表示中ファイルまでの自動展開（FR-032）に用いる。target 自身は含めない。
// target がツリー外にある場合は ErrOutsideRoot を返す。
var ErrOutsideRoot = errors.New("target is outside the tree root")

func PathTo(root, target string) ([]string, error)

// CanRead は dir をツリールートにできるかを確かめる（FR-039。4.131.0）。
// ディレクトリであり、開いて項目を 1 件読めれば nil（空のディレクトリも nil）。全部は読まない。
// 無ければ fs.ErrNotExist、権限が無ければ fs.ErrPermission をラップして返し、ディレクトリでなければ ErrNotDir を返す。
// ほかの失敗（入出力の誤りなど）も、元のエラーをラップして返す。
var ErrNotDir = errors.New("not a directory")

func CanRead(dir string) error
```

- `PathTo` はファイルシステムに触れない。与えられたパスを絶対パスとみなし、`filepath.Clean` だけを行う。存在しないパスでも経路を計算できるほうが、呼び出し側で扱いやすい。
- **要素の種類（ディレクトリか、どの種類のファイルか）は `Classify`（IMP-135）で決める**（4.75.0）。ツリーの操作の検査と同じ判定を使い、**ツリーに出ているものは開ける・展開できる**ようにする（FR-036）。**`Classify` が失敗した項目（宛先の無いシンボリックリンク、リンク先を調べる権限が無いもの）はツリーに出さず、ディレクトリの他の項目は返す**（リンク 1 つでディレクトリ全体を失敗にしない。v1.1.0 は名前だけで出していた。4.78.0。利用者の判断。UT-301 のケース 12）。
- **出す項目ごとに作成日時と更新日時を取る**（IMP-136。4.116.0）。並べ替えに日時を使わないときも、項目のツールチップ（UI-034）のために取る（FR-038）。取れなくても項目は出し、日時を 0 とする。
- **並べてから件数の上限で切る**（FR-032, FR-038。4.116.0）。更新日時の降順なら新しい 1000 件が残る。`Omitted` の決め方は変えない。並べ方は IMP-137。

### IMP-132: フィルタ規則 **MUST**

FR-031 を実装する。

```go
var excludedDirs = map[string]bool{
    "node_modules": true, "vendor": true, ".git": true,
    "target": true, "dist": true, "build": true,
}

// include は名前の規則でエントリを表示対象とするか判定する（種類は見ない）。
func include(name string, isDir bool) bool
```

- 名前が `.` で始まるものを除外する。
- `excludedDirs` に一致するディレクトリを除外する。
- ファイルは、**種類（`Classify`。IMP-135）を `Show`（IMP-134）が含むもののみ**含める（4.75.0。FR-031, FR-037）。v1.1.0 は `mdfile.IsMarkdown` が真のものだけだった。
- **同じ規則をツリーの操作の検査（IMP-135 の 3）でも使う。** 2 か所に書くと、ツリーに出ているのに開けないもの、出ていないのに開けるものが生まれる。
- **並び順は IMP-137 で定める**（4.116.0。FR-031 の並び順の規則を FR-038 へ移した。`v1.2.0-rc.4` までは、ディレクトリを先にして、名前の昇順（大文字小文字を区別しない、バイト列の比較）だけだった）。

### IMP-133: 空ディレクトリの判定 **SHOULD**

FR-031 の「表示している種類のファイルを 1 つも含まないディレクトリは表示しない」を、FR-032 の遅延展開と両立させる。

```go
// hasShownWithin は dir 直下と、その 1 階層下までを調べ、
// show の種類のファイルが存在する可能性があるかを返す（4.75.0。v1.1.0 の hasMarkdownWithin）。
// 全階層は走査しない（FR-032 の NOTE）。
func hasShownWithin(dir string, show Show) bool
```

- **先読みの判定は、ファイルを並べる判定（IMP-132）と同じ `Show` で行う**（FR-037）。画像を表示していないときに、画像しか無いディレクトリを出さない。**先読みの深さ（1 階層下まで）は変えない。**
- **先読みは日時を取らず、並べない**（4.116.0。IMP-136, IMP-137）。並べるのは、展開して読む `ReadDir` だけである。

判定できなかった深い階層のディレクトリは表示し、展開したときに空であることが分かる状態を許容する。

### IMP-134: 表示する種類 **MUST**

FR-037 を実装する（4.75.0）。

```go
// Show はツリーに表示する種類（FR-037）。Markdown は常に表示する（外せない）。
type Show struct {
    Diagrams bool // 図のファイル（PlantUML・Mermaid・WaveDrom）
    Images   bool // 画像ファイル
}

// Includes は種類 k のファイルを表示するかを返す。KindNone は常に偽、KindMarkdown は常に真。
func (s Show) Includes(k mdfile.Kind) bool
```

- **絞り込みは Go 側で行い、フロントエンドでは行わない。** 理由は 3 つある。
  1. ディレクトリを出すかの先読み（IMP-133）が種類に依存する。フロントエンドは、読み込んでいないディレクトリの中身を知らない。
  2. 1000 件の上限（FR-032）は、絞り込んだ後の件数で数えなければならない（画像を隠しているのに、画像の数で上限に掛からないように）。
  3. ツリーの操作の検査（IMP-135）が「ツリーに出しているものだけを受け付ける」ためには、検査する Go がフィルターを知っている必要がある。
- **`desktop` は `App.cfg` の値から `Show` を作って渡す**（IMP-196）。フロントエンドから種類を受け取らない。フィルターの切り替えは設定（`UpdateConfig`。IMP-303）として届き、その後の `ReadDir` から効く。
- 既定は `Diagrams` が真、`Images` が偽（UI-110。IMP-151 の `Default()`）。

### IMP-135: ツリーの操作の検査 **MUST**

FR-032 / FR-033 / FR-036 を実装する（4.75.0）。**ツリーからパスを受け取る操作は、すべてこの関数を通す**（開く・展開・エディタで開く・ファイルマネージャで開く・親ディレクトリを開く・ツリールートにする・絶対パスと相対パスのコピー。IMP-196）。フロントエンドが渡す値は、形が正しくても信じない（NFR-030, NFR-035）。

```go
// Want は操作が求める種類（FR-036）。
type Want int

const (
    WantOpenable Want = iota // 開く（FR-033、メニューの Open）。開けるファイル
    WantText                 // Open in editor...。文字のファイル（画像を含めない）
    WantDir                  // 展開・Open in file manager・Set as tree root。ディレクトリ
    WantAny                  // Copy absolute path / Copy relative path。表示しているファイルかディレクトリ（Open containing folder はファイルなので WantOpenable）
)

var (
    ErrNotInTree = errors.New("path is not shown in the tree") // 何もしない（通知しない。ReadDir も空の一覧と nil を返す。IMP-196）
    ErrMissing   = errors.New("path no longer exists")          // not-found を出す（FR-036）
)

// Check は path がいまのツリーに出ているもので、want の種類であるかを確かめ、
// filepath.Clean したパスを返す。allowRoot が真なら、ツリールートそのものも受け付ける。
func Check(root, path string, show Show, want Want, allowRoot bool) (string, error)

// Classify は path の種類を、ツリーの表示（IMP-131）と同じ規則で決める。
func Classify(path string) (isDir bool, kind mdfile.Kind, err error)
```

**検査の順序**（FR-036。どこで落ちても何も起動しない）

| # | 確かめること | 落ちたとき |
| --- | --- | --- |
| 1 | `root` が空でなく、`path` が絶対パスである | `ErrNotInTree` |
| 2 | **ツリー上のパス**（`filepath.Clean` だけ。シンボリックリンクを解決しない）が `root` の中にある（`filepath.Rel` が `..` で始まらない）。`root` そのものは `allowRoot` が真のときだけ受け付ける | `ErrNotInTree` |
| 3 | **`root` からの相対パスの各部分が、ツリーに表示する規則（IMP-132 の `include`）に当てはまる**——名前が `.` で始まらない、既定で隠すディレクトリでない。**`root` 自身の名前と、`root` より上には当てはめない**。**最後の部分も、ディレクトリとして当てはめる**（`include(name, true)`。ここではファイルシステムに触れず、ディレクトリかどうかを知らない。既定で隠すディレクトリと同じ名前のファイルは拡張子が無く開けないため、結果は変わらない。4.78.0。UT-308 のケース 24） | `ErrNotInTree` |
| 4 | `Classify(path)` で種類を決める。存在しない（`fs.ErrNotExist`）/ それ以外の失敗（権限が無い等。4.76.0） | `ErrMissing` / その `err` を包んで返す（IMP-196 が `permission` にする） |
| 5 | 種類が `want` に合い（下の表）、ファイルならその種類を `show` が含む（IMP-134。フィルターで隠した種類を受け付けない）。**ディレクトリかファイルかはリンク先の実体で見る** | `ErrNotInTree` |

| `want` | 合う種類 |
| --- | --- |
| `WantOpenable` | ファイルで、種類が `KindNone` でない |
| `WantText` | ファイルで、種類が Markdown か図（`mdfile.IsText`。画像は合わない。FR-027, FR-090） |
| `WantDir` | ディレクトリ |
| `WantAny` | ディレクトリか、種類が `KindNone` でないファイル |

**`Classify` の規則**（ツリーの表示とツリーの操作で同じ判定を使う。4.74.0 の利用者の判断）

- ディレクトリかファイルかは、**`os.Stat`（シンボリックリンクを解決した実体）**で決める。**名前付きパイプ・デバイス・ソケットは種類なしとする**（IMP-102 の読み込みの判定と同じ。**ディレクトリでないものに `mdfile.NotFile`（IMP-105）を当てて決め、この関数に別の判定を書かない**（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)。v1.2.0-rc.2 までの実装は `filetree` の中に同じ判定を別に持っていた）。**`Mode().IsRegular()` では判定しない**——Go 1.23 から、Windows の再解析ポイント（シンボリックリンクと重複除去以外。OneDrive のファイルは rc.2 の W1 では通常のファイルとして見えた。IMP-105）は `ModeIrregular` になり、v1.1.0 でツリーに出ていたファイルが消える。4.88.0 で 4.87.0 の利用者の判断にそろえた。それまでは「通常のファイルでもディレクトリでもないもの（デバイスなど）」と書いていた）。**ファイルマネージャへはディレクトリだけを渡す**——ここでディレクトリと分かったもの（`Open in file manager`）か、ここで確かめたファイルの親（`Open containing folder`。IMP-196）であり、`opener.OpenDir`（IMP-173）が起動の直前にもう一度ディレクトリであることを確かめる（NFR-035。ファイルを渡すと、実行ファイルなら実行される。4.117.0 で書き方を直した）。
- ファイルの種類は、ツリー上の名前の拡張子（`mdfile.KindOf`）とする。**ただしシンボリックリンクなら、実体（`filepath.EvalSymlinks`）の拡張子の種類が同じであるときに限る**（違えば種類なし）。名前と実体の種類が食い違うリンクを、開ける種類として扱わない。
- **ツリールートの外を指すシンボリックリンクも、ツリーに出ているものなら受け付ける**（2 と 3 はツリー上のパスで見る。4.74.0 の利用者の判断）。実体のパスで見ると、v1.1.0 まで開けていたリンクが開けなくなる。

- **ファイルが既に無い（`ErrMissing`）ときは、何もしないのではなく `not-found` を出す**（FR-036, FR-110）。ツリーは自動では更新されないため（FR-035）、消したファイルが並んでいることがある。`ErrNotInTree` は何もしない（通知しない）。
- 検査してから使うまでの間に、ディレクトリがファイルへすり替わる余地は残る。利用者自身のディスク上の操作であり、許容する（NFR-030 が想定するのは文書の書き手である）。ファイルマネージャで開く経路は、起動の直前にもう一度ディレクトリであることを確かめる（IMP-173）。
- **ファイルシステムに触れるのは 4 だけ**とし、1〜3 はパスの文字列だけで決める（単体テストで、パスの規則と種類の規則を分けて確かめられる）。

### IMP-136: ツリーの日時の取得 **MUST**

FR-038 / UI-034 / NFR-012 を実装する（4.116.0）。配置は `internal/filetree/times_windows.go` / `times_linux.go` / `times_other.go`（IMP-031 の例外の 3 つ）。

```go
// entryTimes は dir の中の項目 e の作成日時と更新日時を Unix ミリ秒で返す。
// 作成日時を取れなければ created は 0。シンボリックリンク（と Windows の再解析ポイント）はリンク先の日時。
// fi は種類を決めるときに os.Stat で得た FileInfo（ReadDir の中で種類を決める内部の関数 classifyEntry が
// Classify（IMP-135）のために得たもの。IMP-131。得ていなければ nil）。
// Windows ではあればそれを使い、もう一度 os.Stat を呼ばない（4.117.0 で引数を足した）。
func entryTimes(dir string, e fs.DirEntry, fi fs.FileInfo) (created, modified int64, err error)
```

| OS | 更新日時 | 作成日時 |
| --- | --- | --- |
| Windows（`times_windows.go`） | `e.Info()` の `ModTime()`。**ディレクトリの列挙（`FindNextFile`）で得た情報であり、ファイルごとの問い合わせをしない** | `e.Info().Sys().(*syscall.Win32FileAttributeData).CreationTime`（同じく列挙の情報）。どのファイルでも取れる |
| Linux（`times_linux.go`） | **`unix.Statx(unix.AT_FDCWD, パス, 0, unix.STATX_BTIME\|unix.STATX_MTIME, &stx)`**（`golang.org/x/sys/unix`。ファイルごとに 1 回。`AT_SYMLINK_NOFOLLOW` を付けないのでリンク先を見る）の `Mtime` | 同じ `statx` の `Btime`。**返った `Mask` に `STATX_BTIME` が無ければ 0**（カーネル 4.11 より前・作成日時を持たないファイルシステム） |
| その他（`times_other.go`） | `os.Stat` の `ModTime()` | 0 |

- **Windows で `os.Stat` をファイルごとに呼ばない。** 実現性検討の試作（1 ディレクトリ 5,033 件）で、`e.Info()` は列挙だけと変わらず（P: で 2.7 ms）、ファイルごとの `os.Stat` は 178〜420 ms（20〜50 倍）だった。**シンボリックリンクと再解析ポイント（`e.Type()` が `ModeSymlink` か `ModeIrregular`）は、種類を決めるとき（`classifyEntry` が `Classify` を呼ぶとき。IMP-135）に `os.Stat` で得た `FileInfo` を日時にも使い回し、もう一度 `os.Stat` を呼ばない**（4.116.0 の独立したレビュー。内部の関数が `FileInfo` も返す形にし、`Classify` の公開の形は変えない）。作成日時はその `FileInfo` の `Sys()`（`*syscall.Win32FileAttributeData`）から取る。**`os.Stat` がリンク先を辿るのは名前の代理（シンボリックリンク・ジャンクション）だけで、ほかの再解析ポイント（Go 1.26 では `ModeIrregular`）はそれ自身の日時を返す。** OneDrive のファイルは `v1.2.0-rc.2` の W1 では通常のファイルとして見えた（IMP-105。4.112.0。4.117.0 で食い違っていた例を外した）。 ツリーはリンク先の種類で並べ、開くのもリンク先である（IMP-131, FR-038）。
- **Linux で `e.Info()` を呼ばない**（`lstat` が 1 回増える）。`statx` の 1 回で更新日時と作成日時の両方を得る（シンボリックリンクは、種類を決める `os.Stat` と合わせて 2 回。数は少ない。`os.Stat` は作成日時を返さない）（試作で ext4 の 1 件あたり約 2 µs。CI のランナーと実機の Linux で 5,033 件すべての作成日時が取れた）。
- **`syscall.Stat_t` の `Ctim` を作成日時に使わない。** 「状態の変更日時」であり、権限を変えただけで新しくなる（取り違えると、権限を変えたファイルが「新しく作られた」ことになる）。
- ディレクトリは、ディレクトリ自身の日時とする（FR-038）。
- 取れなかったとき（`statx` の失敗・リンク先の無いリンクなど）は `err` を返し、呼び出し側（`ReadDir`。IMP-131）は 2 つとも 0 にして項目を出す（ツールチップは `Created:  not available` / `Modified: not available`。UI-034）。**`Classify`（IMP-135）で出すと決めた項目を、日時のために落とさない**（Claude の案）。
- **先読み（IMP-133）は日時を取らない。**
- **ネットワークのドライブと WSL の Windows のドライブ（`/mnt/c`）は測っていない**（実現性検討の 6.4）。WSL の `/mnt/c` で作成日時が返らなくても、作成日時の並びが更新日時の並びになるだけで不具合ではない（FR-038）。**W1 のネットワークのドライブ・W1 の OneDrive のフォルダ（クラウドのファイルを含む）・L1 の `/mnt/c` で 5,000 件のディレクトリを開く時間は、測らない**（4.122.0。利用者の判断。4.116.0〜4.121.0 は実装の初めに測るとしていた）。遅いと分かったら、ツールチップの日時を行にマウスを置いたときに問い合わせる形を利用者に伺う（NFR-012。並べ替えに使う日時は `ReadDir` で取る。Claude の案）。

### IMP-137: ツリーの並び順 **MUST**

FR-031 / FR-032 / FR-038 / BR-054 を実装する（4.116.0）。配置は `internal/filetree/sort.go`。

```go
// Sort はツリーの並び順（FR-038）。desktop が App.cfg から作る（IMP-196）。
type Sort struct {
    Key  string // SortName | SortCreated | SortModified
    Desc bool
}

const (
    SortName     = "name"
    SortCreated  = "created"
    SortModified = "modified"
)

// sortNodes は nodes を s の並び順で並べる（ReadDir が件数の上限で切る前に呼ぶ）。
func sortNodes(nodes []Node, s Sort)
```

規則（FR-038）:

1. **ディレクトリを先、ファイルを後**にまとめる（向きに関わらない）。それぞれを同じ基準・同じ向きで並べる。
2. **名前**は `golang.org/x/text/collate` の `collate.New(language.Und, collate.Loose, collate.Numeric)` で比べる——大文字と小文字・全角と半角・アクセントを区別せず（`Loose`）、名前の中の数字の並びを数として比べる（`Numeric`。`chapter2.md` が `chapter10.md` より前）。かなは読みの順になる。**表の並べ替え（FR-130。`Intl.Collator(undefined, { numeric: true, sensitivity: "base" })`）と同じ規則で比べる**（AR-032）。
   - 比べて同じなら、`Loose` を付けない照合（`collate.New(language.Und, collate.Numeric)`）で比べ、それでも同じならバイト列で比べる（区別して比べた順。並びを決まった順にする。FR-038）。
   - **照合の言語は `language.Und`（root）とする**（Claude の案）。画面の `Intl.Collator` は OS の言語で照合するため、**漢字などでは並びが表の並べ替えと違いうる**（利用者の判断で受け入れた。FR-038）。同じ例（漢字を入れない）を、Go の単体テスト（UT-302 の「名前の例」）と描画スモーク（BR-054, UT-814 のケース 19・20）で確かめて突き合わせる（例と期待の順は人が書いたリテラルとして両方に持ち、31 章の UT-302 の表を正とする。4.118.0。利用者の判断）。
3. **作成日時・更新日時**は Unix ミリ秒（IMP-130）で比べる。**作成日時が 0（取れない）項目は、更新日時で代える**（FR-038）。日時が同じなら**名前の昇順**（2 の比べ方）で並べる（向きに関わらない）。日時が取れなかった項目（0）は最も古いものとして並ぶ（昇順では先頭、降順では末尾。FR-038 に 4.117.0 で書き足した。利用者の判断）。
4. **降順**は、2 と 3 の基準の比べを逆にする（名前の降順ならディレクトリも名前の逆順。FR-038）。3 の「同じなら名前の昇順」は逆にしない。

- **`collate.Collator` は複数のゴルーチンから同時に使えない**ため、`sortNodes` を呼ぶたび（`ReadDir` ごと）に作り、パッケージ変数で共有しない（IMP-024）。照合の表は実行ファイルに入る（大きさは NFR-021 で確かめる。IMP-010）。
- 知らない `Key` は `SortName` として扱う（設定の正規化（IMP-153）を通った値しか来ないが、境界の値を信じない）。
- **並べるのは `ReadDir`（IMP-131）だけ**であり、並べ直すのは並び順を変えたときとツリーを読み直すとき（FR-035）だけである（FR-038）。編集モードの書き込みや外部の更新では並べ直さない（ツリーはディレクトリを監視しない）。先読み（IMP-133）は並べない。
- `v1.2.0-rc.4` までの `compareNodes`（小文字にしてバイト列で比べる）は置き換える。**既定の名前の昇順の並びも変わる**（`10.md` が `2.md` の後になる。FR-038。UT-302 のケース 3 を 4.118.0 で逆にした）。

## 11.5 watcher パッケージ（IMP-140 系）

### IMP-140: 型定義とライフサイクル **MUST**

FR-014 / AR-070 を実装する。

```go
package watcher

type EventKind int

const (
    Modified EventKind = iota
    Removed
)

type Event struct {
    Path string
    Kind EventKind
}

type Watcher struct { ... }

// New は監視を開始する。ctx のキャンセルで内部ゴルーチンを終了する（IMP-024）。
func New(ctx context.Context) (*Watcher, error)

// Watch は監視対象を path 1 つに切り替える。以前の対象は必ず解除する。
// 監視対象は常に 1 つ以下であること（NFR-020）。
func (w *Watcher) Watch(path string) error

// Unwatch は監視を解除する。
func (w *Watcher) Unwatch()

// Events は通知チャネルを返す。デバウンス後のイベントのみが流れる。
// バッファは 1 とし、受け手が取り出す前に次のイベントが出たら、新しい値で置き換える。
func (w *Watcher) Events() <-chan Event

func (w *Watcher) Close() error
```

- **送信で止まらない。** 通知を受ける側（IMP-192 の読み直し、IMP-195 の削除）は `ioMu` を待つため、取り出しが秒単位で遅れうる。送信で止まると、監視のゴルーチンが、デバウンスも終了の合図も受けられなくなる。**4.192.0 までは、同じゴルーチンが fsnotify のイベントも読んでいた**——fsnotify v1.10.1 の Windows 実装は、イベントの送信が詰まっている間、`Add` / `Remove` の要求も処理しない（同じゴルーチンで処理する）。その間に文書を開く処理が `ioMu` を持ったまま `Watch` を呼ぶと止まり、`ioMu` を取るバインドメソッド（文書を開く・再読み込み・戻る・進む・編集モードの切り替えと書き込み）がすべて止まる（FR-111。4.105.0 で直した。それまでは「`mu` を取るバインドメソッド」と書いていたが、`Watch` は `mu` の外で呼ぶ。この項の最後の箇条）。**v1.0.0 はバッファの無いチャネルで送っていた**（読み込みと変換が `ioMu` の外にあり、窓が狭かった）。
- 置き換えてよいのは、監視対象が常に 1 つで（NFR-020）、受け手が必要とするのは「いまファイルがあるか」の最新の状態だけだからである。`Modified` の後の `Removed` も、その逆も、後の値だけで正しく扱える。
- `Watch` / `Unwatch` は `App.mu` の外で呼ぶ（IMP-192）。
- **`Watch` / `Unwatch` は、監視のゴルーチンが取る錠（イベントの照合（IMP-141）と送出で取る `mu`）を持ったまま、fsnotify の `Add` / `Remove` を呼ばない**（4.154.0。[BUG-077](../bugs/2026-12-17-bug-077-watcher-switch-deadlock.md)）。fsnotify v1.10.1 の Windows 実装は、`Add` / `Remove` を読み取りのゴルーチンに頼み、返事が来るまで戻らない。読み取りのゴルーチンは、先に届いたイベントとエラーを送り終えるまで頼みを処理しない。錠を持ったまま待つと、監視のゴルーチンがイベントの照合で錠を待って読むのをやめ、読み取りのゴルーチンが送信（イベントのバッファ 50 件が埋まったときと、バッファの無いエラー）で止まり、3 つが互いを待つ——**親ディレクトリを監視しているため、対象以外のファイルのイベントも照合で錠を取る**（IMP-141）。止まると、`Watch` を `ioMu` の内側で呼ぶ文書を開く処理（IMP-192）が戻らず、`ioMu` を取るバインドメソッドがすべて止まる（FR-111。上の箇条と同じ）。**`v1.0.0` からこの錠の持ち方だった。**
  - `Watch` / `Unwatch` どうしは別の錠で 1 つずつ行う。監視中のディレクトリはその錠で守る。
  - 監視対象（`Watch` に渡したパスと、その実体のパス）は、**fsnotify を呼ぶ前に** `mu` の中で差し替える。前のディレクトリのイベントは新しい実体の名前と合わずに捨てられ、新しいディレクトリの最初のイベントも落とさない。`Unwatch` も、外す前に監視対象を空にする。
  - `Add` に失敗したら、監視対象を空にしてエラーを返す（今までどおり。監視しない状態になる）。
- **監視の作り直し**（4.193.0。[BUG-134](../bugs/2026-12-27-bug-134-watcher-double-close.md)）: **監視を外すときに fsnotify の `Remove` を使わず、fsnotify の監視ごと閉じ、次は新しく作る。** fsnotify の監視 1 つにつき、`Add` は 1 回だけである。fsnotify v1.10.1 の Windows 実装の `Remove` は、ハンドルを閉じた後に、それより前に済んでいた読み取りの知らせが届くと、同じハンドルをもう一度閉じる。番号が別のものに使い回されていれば、それを閉じてしまい、Go のランタイムごと落ちうる（FR-111）。**OS で分けない**（Linux にこの筋は無いが、作りを 1 つにする）。
  - 外したら、**閉じ終わるのを 0.5 秒まで待ち、過ぎたら待たずに進む。** 待たないと、Linux で、閉じきる前に次を作ることが重なり、inotify の数の上限（利用者ごとに 128）に達して監視を作れなくなる。上限が無いと、`Watch` が戻らないことがある——同じ Windows 実装の `Close` は、閉じる合図をエラーの送信に取られると戻らない。普段は 20 ミリ秒もかからない（W1 の実測で最長 17 ミリ秒）。戻らなかったときは、ゴルーチンとハンドルが 1 組、プログラムが終わるまで残る（受け入れる。ほかの動きには影響しない）。
  - fsnotify のイベントとエラーを読むゴルーチンは、fsnotify の監視ごとに 1 本とし、**外した監視も閉じ終わるまで読む。** 対象のイベントだけを、止まらない送信（バッファ 1。たまっていれば足さない）で監視のゴルーチンへ知らせる。デバウンス（IMP-142）と送出は、今までどおり監視のゴルーチン 1 本が行う。
  - 作り直すことにしたため、上の「錠を持ったまま `Add` を呼ばない」を破っても、新しい監視の `Add` はほかのイベントを待たず、BUG-077 の止まり方は起きにくい。**それでも守る**（fsnotify の中の作りに頼らない）。
  - 監視の終了（`Close`・`ctx` のキャンセル）の後の `Watch` は、エラーを返す。
- **監視の付け直し**（FR-014, AR-070。4.194.0。[BUG-135](../bugs/2026-12-27-bug-135-watch-lost-on-recreated-dir.md)）: `Watch` に渡されたファイルのディレクトリが前と同じでも、**監視が終わっていれば作り直す。** 続いていれば、監視対象を差し替えるだけにする——文書を描き直すたびに呼ばれるので、毎回作り直すと、外してから付けるまでの間の変更を取りこぼす。次のどれかなら、終わったとみなす。
  - **fsnotify の監視の一覧（`WatchList`）が空。** ディレクトリが消えると、fsnotify が自分で一覧から外す。
  - **ディレクトリが、見張り始めたものとは別のもの**（`os.SameFile`）。Windows では、名前を変えたディレクトリの監視が続き、古いほうの変更を元の名前で知らせてくる。**これだけでは足りない**——Linux は、消したディレクトリの番号を使い回す（L1 の ext4 で 200 回のうち 199 回）。控えるのは `Add` の**前**とし、`os.Stat` の結果を**自分自身と `os.SameFile` で比べて、その場で番号を読ませる**（Windows の `os.Stat` は番号を読まず、初めて比べるときに、そのときのパスから読む）。番号を取れないディレクトリでは、この項目を見ない。
  - **fsnotify がエラーを返した**（知らせのあふれ（`ErrEventOverflow`）は除く）。fsnotify v1.10.1 の Windows 実装は、共有フォルダが切れたときなどに、エラーを返しただけで読み取りを頼み直さず、一覧に残す。

### IMP-141: 監視方式 **MUST**

- fsnotify では**対象ファイルの親ディレクトリを監視し**、イベントのファイル名が対象と一致するものだけを拾う。ファイル単体の監視は、エディタの「一時ファイル作成 → リネーム」保存で監視ハンドルが外れるため採用しない（FR-014）。
- 親ディレクトリの監視で拾ったイベントのうち、対象ファイル以外のものは破棄する。ツリーの更新契機には使わない（FR-035）。**編集モードの一時ファイル（`.<名前>.markview-*.tmp`。IMP-107）もここで捨てられる。**
- **監視するのは、シンボリックリンクを解決した実体のあるディレクトリとする**（AR-070）。`Watch` は受け取ったパスを `filepath.EvalSymlinks` で解決してから親ディレクトリを求め、イベントのファイル名も実体の名前と比べる。リンクの置き場所を監視すると、実体への書き込み（外部のエディタ、IMP-107）を拾えない。解決に失敗した場合は、受け取ったパスのまま監視する。**v1.0.0 の実装は解決していない**（4.41.0 で足した規則）。
- **`Event.Path` は `Watch` に渡したパスとする**（リンクを開いていればリンクのパス）。実体のパスを載せると、`openFromReload` で開き直したときに画面の対象（`target`）とウィンドウタイトルがリンクのパスから実体のパスへ変わる（IMP-190）。

### IMP-142: デバウンス **MUST**

```go
const debounceInterval = 150 * time.Millisecond // FR-014
```

- 対象のファイル名のイベントを受けるたびに、**種類を問わず**タイマをリセットする。
- 最後のイベントから 150 ms 追加のイベントがなければ、**その時点で対象ファイルの存在を確かめ**、存在すれば `Modified`、存在しなければ `Removed` を 1 件送出する。これにより、リネーム型の保存（`Remove` / `Rename` の後に `Create`）を削除と誤認しない。

## 11.6 config パッケージ（IMP-150 系）

### IMP-150: 型定義 **MUST**

UI-110 を実装する。

```go
package config

type Config struct {
    Theme           string `json:"theme"`           // "light" | "dark"
    OutlineVisible  bool   `json:"outlineVisible"`
    FileTreeVisible bool   `json:"fileTreeVisible"`
    OutlineWidth    int    `json:"outlineWidth"`
    FileTreeWidth   int    `json:"fileTreeWidth"`
    WindowWidth     int    `json:"windowWidth"`
    WindowHeight    int    `json:"windowHeight"`
    Editor          string `json:"editor"`          // 実行ファイルの絶対パス（UI-116）

    // ツリーのフィルター（FR-037。4.75.0）。Markdown は常に表示するため項目を持たない
    TreeShowDiagrams bool `json:"treeShowDiagrams"` // 既定 true
    TreeShowImages   bool `json:"treeShowImages"`   // 既定 false

    // 行番号と Front Matter の見せ方（FR-028, FR-029。4.116.0）
    LineNumbers bool   `json:"lineNumbers"` // 既定 false
    FrontMatter string `json:"frontMatter"` // "hidden" | "table" | "source"。既定 "hidden"

    // GitHub と同じ見た目（FR-072。4.131.0）。FrontMatter は、この値で変えない
    GitHubView bool `json:"gitHubView"` // 既定 false

    // 図の PNG 保存（FR-123。4.116.0）。色（Light / Dark）・保存した場所・ファイル名は持たない
    PNGScale       int  `json:"pngScale"`       // 1〜4。既定 2
    PNGTransparent bool `json:"pngTransparent"` // 既定 false（Fill）

    // ツリーの並び順（FR-038。4.116.0）。ツリールートごとに持たない
    TreeSortKey  string `json:"treeSortKey"`  // "name" | "created" | "modified"。既定 "name"
    TreeSortDesc bool   `json:"treeSortDesc"` // 既定 false（昇順）

    // 図の見た目（FR-073。4.169.0）。色は、見た目が "default" のときだけ使う（ほかでも値は残す）
    MermaidTheme  string `json:"mermaidTheme"`  // "default" | "mono" | "classic" | "github"。既定 "default"
    MermaidColor  string `json:"mermaidColor"`  // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"。既定 ""
    PlantUMLTheme string `json:"plantumlTheme"` // "default" | "mono" | "classic"。既定 "default"
    PlantUMLColor string `json:"plantumlColor"` // MermaidColor と同じ値。既定 ""
    WaveDromTheme string `json:"wavedromTheme"` // "default" | "mono"。既定 "default"

    // コメントペインを出すか（FR-160。4.169.0）。コメントの内容は持たない（文書の中にある）
    CommentsVisible bool `json:"commentsVisible"` // 既定 false

    // v1.2.0-rc.9 の追加要望（FR-163。4.317.0）
    CommentGrayDone bool `json:"commentGrayDone"` // コメントを Done にしたら灰に変えるか。既定 true

    // 本文に重ねるボタンを出すか（FR-127。4.318.0）
    OverlayButtons bool `json:"overlayButtons"` // 既定 true
}
```

`Editor` だけ性格が異なる。**他の項目は「表示の快適性に関わる値」だが、これは「起動されるプログラム」である**（NFR-035）。絶対パス以外を保持しないことを `Normalize` で保証する（IMP-153）。

**次のフィールドを定義しない。** 構造体に存在しなければ、保存も復元も起こり得ない（UI-111）。

| 定義しないもの | 根拠 |
| --- | --- |
| ウィンドウ位置（`X`, `Y`） | UI-111。起動時は常にプライマリモニタの中央 |
| 表示倍率（`Zoom`） | UI-111, UI-115。セッション内の値であり、フロントエンドだけが持つ（IMP-242） |
| 最大化状態（`WindowMaximized`） | UI-111, UI-115。起動時は常に通常状態 |
| 編集モードの状態（`EditMode`） | UI-111, FR-140。起動時は常に編集モードでない。多重起動で後勝ちになる値にしない |
| 取り消し履歴・表の並べ替え・原寸表示・拡大画面の状態 | UI-111, NFR-042。取り消し履歴は文書の断片を含む。いずれも Go 側（IMP-108）かフロントエンドのメモリ上だけに持つ |
| ツリールート・ツリーの展開の状態 | FR-030, NFR-042。**ツリーについて保存するのは、ペインの表示と幅と、フィルターの 2 つ（種類ごとの表示・非表示）と、並び順の 2 つ（基準と向き。4.116.0）だけ**である（4.75.0）。パスでも閲覧の痕跡でもない |
| **ツリールートごとの並び順**（4.116.0） | FR-038, NFR-042。並び順は 1 つだけ持ち、パスを鍵にした値を持たない |
| **図の PNG 保存の色・保存したディレクトリ・ファイル名**（4.116.0） | FR-123, UI-111, NFR-042。色は枚を開くたびに表示中のテーマから決める。**保存先のディレクトリを覚えない**（初めのディレクトリはいつも表示中の文書のディレクトリ。IMP-197） |

倍率と最大化状態は「保存しないだけ」であり、セッション内では機能する。**保存しないことを構造で保証する**という点で、ウィンドウ位置と同じ扱いにする。

### IMP-151: 読み書き **MUST**

```go
// Default は UI-110 の既定値を返す。Theme は空文字とし、
// OS のテーマ設定に追従させる判断は呼び出し側が行う（FR-071）。
// TreeShowDiagrams は true、TreeShowImages は false（FR-037）。
// LineNumbers は false、FrontMatter は "hidden"、PNGScale は 2、PNGTransparent は false、
// TreeSortKey は "name"、TreeSortDesc は false（FR-028, FR-029, FR-123, FR-038。4.116.0）。
// GitHubView は false（FR-072。4.131.0）。
// MermaidTheme・PlantUMLTheme・WaveDromTheme は "default"、色の 2 つは空文字、CommentsVisible は false（FR-073, FR-160。4.169.0）。
// CommentGrayDone は true（FR-163。4.317.0）。OverlayButtons は true（FR-127。4.318.0）。
func Default() Config

// Load は設定を読み込む。**エラーを返さない。**
// ファイルがない・壊れている・読めない場合は Default() を返す（UI-113）。
func Load() Config

// Save は設定を保存する。失敗しても動作は継続させるため、
// 呼び出し側はエラーを無視してよい（UI-113）。
func Save(c Config) error

// Normalize は範囲外の値を既定値へ丸める（UI-113）。
func (c *Config) Normalize()

// Read は設定ファイルを読む（4.97.0）。読み方は Load と同じだが、
// ファイルが無い・読めない・壊れているときはエラーを返す（UI-115）。
func Read() (Config, error)

// Merge は、disk（保存の直前に読み直したファイルの値）に、base（このインスタンスが
// 前回ファイルとそろえた値）から cur（いまの値）で変わった項目だけを写した設定を返す（UI-115。4.97.0）。
func Merge(disk, base, cur Config) Config

// SaveChanges は Read → Merge → Save を行う。読めなければ cur をそのまま書く（UI-113, UI-115。4.97.0）。
func SaveChanges(base, cur Config) error

// ThemeFromPatch は UpdateConfig で受け取ったテーマを current へ当てた結果を返す。
// light / dark だけを受け取り、それ以外（空文字）なら current を返す（FR-071, IMP-303。4.97.0）。
func ThemeFromPatch(current, patch string) string
```

- `Save` は同一ディレクトリの一時ファイルへ書き出し、`os.Rename` で置き換える（UI-112）。
- `Load` は JSON の部分的な欠落を許容する。`Default()` を初期値とした構造体へ `json.Unmarshal` することで、未指定項目に既定値が残る。**v1.1.0 までの設定ファイルにはツリーのフィルターの項目が無く、既定値（図は表示、画像は非表示）で始まる**（UI-113。4.75.0）。**`v1.2.0-rc.4` までの設定ファイルには 4.116.0 の 6 項目（行番号・Front Matter の見せ方・PNG の倍率と背景・ツリーの並び順の基準と向き）が、`v1.2.0-rc.5` までの設定ファイルには `gitHubView`（4.131.0）が、`v1.2.0-rc.6` までの設定ファイルには 4.169.0 の 6 項目（図の見た目の 5 つと `commentsVisible`）が、`v1.2.0-rc.8` までの設定ファイルには `commentGrayDone`（4.317.0）と `overlayButtons`（4.318.0）が無く、既定値で始まる**（UI-113）。**この 2 つの既定は真なので、ここでゼロ値になると、黙って無効になる・ボタンが黙って消える**（真偽値は `Normalize` では直せない）。
- **保存は `SaveChanges` で行う**（UI-115。4.97.0）。保存の直前に `Read` でファイルを読み直し、**このインスタンスが変えた項目だけを書き、変えていない項目は他のインスタンスが書いた値を残す。** 呼び出し側（`App.persistConfig`。IMP-194）は、成功したら `base`（`App.savedCfg`。IMP-190）を `cur` に置き換え、失敗したら残して次の保存で書き直す。**読み直した値を `App.cfg` へ反映しない**（実行中に他のインスタンスへ追従しない。UI-115）。`v1.2.0-rc.1` までは `Save(App.cfg)` で構造体全体を書いており、テーマに触れていないインスタンスが起動時のテーマを書き戻した（[BUG-031](../bugs/2026-11-12-bug-031-theme-reset.md)）。
- **`Read` は、土台にできないときにエラーを返す。** `Load` のように既定値を返すと、ファイルが消えていたときに、このインスタンスが変えていない項目を既定値で書き潰す。エラーなら `SaveChanges` は `cur` をそのまま書く（それまでの `Save` と同じ）。
- **`Merge` は項目をリフレクションで並べる**（`Config` の項目はすべて比較できる型。4.116.0 と 4.169.0 の 6 項目ずつも同じ）。`Config` に項目を足したときに、書き足しを忘れて「その項目だけ保存されない」状態を作らないためである。UT-507 が項目の数を固定する。
- **`SaveChanges` は錠を持たない。** 読み直してから書くまでの間（数ミリ秒）に他のインスタンスが書くと、その書き込みは失われる。保存は変更から 1 秒後と終了時にしか起きず（UI-114）、失われても設定は壊れない（UI-112）。
- **`ThemeFromPatch` が空文字で保存値を変えないのは、フロントエンドが「このウィンドウでテーマを切り替えたか」しか知らないためである**（IMP-303, IMP-210）。起動時に保存値を当てても `state.themeExplicit` は立たず、テーマ以外の設定を変えると空文字が届く。設定が無い初回起動では空文字のまま残り、OS 設定への追従を保つ（FR-071）。

### IMP-152: 保存先の解決 **MUST**

UI-112 を実装する。OS 差異はファイル名サフィックスで分ける（IMP-031）。

```go
// Dir は設定ディレクトリの絶対パスを返す。
//   Windows: %TEMP%\MarkView
//   Linux:   $TMPDIR/MarkView-<uid>  （TMPDIR 未設定時は /tmp/MarkView-<uid>）
func Dir() (string, error)

func Path() (string, error) // Dir() + "/config.json"
```

- Linux では `os.Getuid()` をディレクトリ名に含め、ディレクトリを `0700`、ファイルを `0600` で作成する。
- ディレクトリの作成に失敗した場合、`Dir` はエラーを返す。`Load` はそれを握り潰して `Default()` を返す。

### IMP-153: 値の範囲 **MUST**

```go
const (
    MinPaneWidth = 160  // UI-030, UI-040
    MinWindowW   = 640  // UI-011
    MinWindowH   = 480
)
```

**倍率の範囲（50〜300、10 刻み）は `config` に置かない。** 倍率は保存されず（UI-111）、`Normalize` の対象にならない。範囲と刻みは操作の上限・下限としてフロントエンドだけが持つ（IMP-242, FR-081）。

**`WindowWidth` / `WindowHeight` だけは、1 以上で最小より小さい値を、最小の値に合わせる**（4.186.0。UI-113。[BUG-119](../bugs/2026-12-26-bug-119-min-window-width-gtk.md)。GTK が影とタイトルバーまで最小の大きさに数えるため、Linux で最小まで縮めて閉じると 588 × 391 が保存される。壊れた値ではない）。幅と高さを別々に見る。0 以下は既定値にする。

ほかの項目では、`Normalize` は、範囲外・ゼロ値・負値をすべて `Default()` の対応する値へ置き換える。**最小値・最大値へ切り詰めない。** 範囲外の値が保存されているのはファイルが壊れた場合であり、その値を元に復元するより既定値から始めるほうが確実である。

`Editor` は、**絶対パスでなければ空にする**（UI-116, NFR-035）。相対パスやコマンド名を残すと、`$PATH` や作業ディレクトリの内容によって起動されるプログラムが変わる。存在するかどうかはここでは見ない。設定を当てるために読むのは起動時の 1 回だけであり（UI-115）、その後にアンインストールされうるためである。**存在の確認は起動の直前に行う**（IMP-171）。

**4.116.0 の項目**: `FrontMatter` は `hidden` / `table` / `source` 以外なら `hidden`、`TreeSortKey` は `name` / `created` / `modified` 以外なら `name`、`PNGScale` は 1〜4 の外なら 2 にする（上の「範囲外・ゼロ値・負値を既定値へ置き換える」のとおり。UI-110, UI-113）。`LineNumbers` / `PNGTransparent` / `TreeSortDesc` と `GitHubView`（4.131.0）・`CommentsVisible`（4.169.0）は真偽値であり対象にしない。

**4.169.0 の項目**: `MermaidTheme` / `PlantUMLTheme` / `WaveDromTheme` は、IMP-150 に書いた値以外なら `default`、`MermaidColor` / `PlantUMLColor` は 5 色と空文字以外なら空文字にする。**種類ごとに許す値が違う**（`github` は Mermaid だけ、`classic` は WaveDrom に無い）ため、値の表は種類ごとに 1 つずつ持つ。**見た目が `default` でないときも、色の値は消さない**（FR-073）。

対象は数値と文字列に限る。**真偽値は対象としない**（ツリーのフィルターの 2 つも同じ。4.75.0）。 真偽値にはゼロ値と「利用者が false を選んだ状態」の区別がなく、ゼロ値を既定値へ戻すと、閉じたペインが毎回開くことになる（UI-113 の「一部の項目のみが存在する場合、欠けている項目は既定値を用いる」は、`Default()` を初期値として `json.Unmarshal` することで満たす。IMP-151）。ペイン幅の上限（ウィンドウ幅の 40 %）は実行時のウィンドウ幅に依存するため、フロントエンド側で制限する（IMP-240）。

## 11.7 assetsrv パッケージ（IMP-160 系）

### IMP-160: ハンドラ **MUST**

AR-040 / AR-041 を実装する。

```go
package assetsrv

const (
    LocalPrefix = "/__local/"
    AppIconPath = "/appicon.png" // アプリケーションアイコン（IMP-032）
)

type Handler struct {
    embedded fs.FS
    appIcon  []byte
}

func New(embedded fs.FS, appIcon []byte) *Handler

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request)

// URL の組み立てと解読は internal/localurl が持つ（IMP-012）。
//   localurl.Prefix                  = "/__local/"
//   localurl.Encode(absPath) string  // IMP-118 が使用
//   localurl.Decode(urlPath) (string, bool)  // 本パッケージが使用
//   localurl.Version(fi fs.FileInfo) string  // 画像の URL に付ける版（IMP-118, IMP-128。4.75.0）
//     更新時刻（UnixNano）と大きさを小文字の 16 進で "-" でつないだもの（"1000-a" など。4.77.0 で小文字と明記した）。配信の検査には使わない
```

配信するパスは以下の 3 系統に限る。

| パス | 配信内容 |
| --- | --- |
| `/appicon.png` | `go:embed` したアプリケーションアイコン（UI-025）。情報ダイアログが参照する |
| `/__local/<絶対パス>` | ローカルの画像ファイル（IMP-161 の検査を通す）。埋め込み画像（FR-022）と画像ファイルの表示（FR-027）が同じ経路を使う。クエリ（`?v=<版>`）は見ない |
| それ以外の `/` 配下 | 埋め込みのアプリ資産（HTML / CSS / JS / vendor） |

### IMP-161: ローカル配信の検査順序 **MUST**

`/__local/` へのリクエストは、以下の順で検査する。1 つでも失敗したら 404 を返し、理由を本文に含めない。

1. `localurl.Decode` でパスを取り出す（`r.URL.Path` ではなく `r.URL.EscapedPath()` を渡す）。失敗したら 404。
2. `filepath.Clean` と `filepath.Abs` で正規化する。
3. `filepath.EvalSymlinks` でシンボリックリンクを解決する。
4. **解決後のパス**の拡張子が画像のものかを `mdfile.ImageContentType`（IMP-105）で検査する。
5. `os.Stat` の結果を **`mdfile.NotFile`（IMP-105）で検査し、ディレクトリ・名前付きパイプ・デバイス・ソケットを拒否する。** 判定は文書を開くとき（IMP-102）・ツリー（IMP-135 の `Classify`）・書き込み（IMP-107）・エディタに渡す文書の検査（IMP-171 の 4）と同じ 1 つの関数とする。

- **5 を `Mode().IsRegular()` で判定しない**（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。Go 1.23 から、Windows の再解析ポイント（シンボリックリンクと重複除去以外。OneDrive のファイルは rc.2 の W1 では通常のファイルとして見えた。IMP-105）は `ModeIrregular` になり、**ツリーに出て画像ファイルとしても開ける画像が、本文と画像ファイルの表示では 404（壊れた画像）になる**（4.87.0 / 4.88.0 の利用者の判断と同じ理由）。v1.2.0-rc.2 までの実装は `IsRegular` で判定していた（OneDrive のファイルでは症状は起きなかった。IMP-105）。**新たに配信するのは、画像の拡張子を持つ再解析ポイントのファイルだけである**——拡張子の検査（4）は解決後のパスで行い、画像以外は今までどおり配信しない。
- **拡張子と Content-Type の表は `mdfile.ImageTypes` に置く**（4.75.0。v1.1.0 は本パッケージの `allowedImageExt` が持っていた）。画像ファイルの表示（FR-027）で、配信する拡張子と開ける拡張子が同じ一覧になったためである（IMP-105）。**配信する範囲は広がらない**——拡張子は FR-022 の 9 つのまま、SVG も `<img>` からだけ参照するので中のスクリプトは動かない（AR-041）。

### IMP-162: 応答ヘッダ **MUST**

| ヘッダ | 値 | 根拠 |
| --- | --- | --- |
| `Content-Type` | 拡張子から決定（`mdfile.ImageTypes`。IMP-105。4.75.0 で `assetsrv` から移した） | AR-041 |
| `X-Content-Type-Options` | `nosniff` | AR-041 |
| `Content-Security-Policy` | `sandbox` | AR-041（SVG 対策） |
| `Cache-Control` | `no-store` | ローカルの画像を WebView のディスクのキャッシュに残さない。**古い画像が出続けるのを防ぐのは、URL の版である**（IMP-118。下の NOTE） |

埋め込み資産（`/` 配下）には `Cache-Control: public, max-age=31536000` を付けてよい。内容は実行ファイルに固定されているため。

- 埋め込み資産の `Content-Type` は**拡張子から自前の表で決める**。`mime.TypeByExtension` に任せない。Windows では拡張子と種別の対応をレジストリから引くため、`.js` が `text/plain` になる環境がある。CSS と JS の種別を誤ると画面が成り立たない。**`.mjs` も `text/javascript` とする**（Mermaid 13。`import()` は、JavaScript の種別でないと読み込みを拒む。AR-021。4.168.0）。
- 埋め込み資産の配信に `http.FileServer` を使わない。`/index.html` を `/` へ 301 で書き換え、ディレクトリ一覧も返すためである。パスから直接ファイルを引き、見つからなければ 404 とする。

> [!NOTE]
> **v1.1.0 までは、`no-store` の根拠を「更新した画像が古いまま表示されるのを防ぐ」としていた。この前提は成り立たなかった**（[BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md)。4.75.0）。WebView2 も WebKitGTK も、ページの中で一度読んだ画像を、`no-store` でも同じ URL なら使い回す（ヘッドレスの Edge で測り、W1 / L1 の実機でも起きた）。MarkView はページを遷移しないため、画像を書き換えて `F5` を押しても、ウィンドウを閉じるまで古い画像が出続けた。**URL にファイルの版を付けて直す**（IMP-118, IMP-128）。`no-store` は外さない。

## 11.8 opener パッケージ（IMP-170 系）

### IMP-170: 外部委譲 **MUST**

FR-050 / FR-036 を実装する。Wails に依存しない（IMP-012）。**利用者が選んだエディタの起動（FR-090）と、ディレクトリをファイルマネージャで開くこと（FR-036）も本パッケージに置く**（IMP-171, IMP-173）。プロセス起動の実装を 1 か所に保つためである。`internal/` 同士の依存は 2 系統に限られており（IMP-012）、別パッケージからは呼べない。

```go
package opener

// 番兵エラー（IMP-021）。
var (
    ErrUnsupportedScheme = errors.New("unsupported URL scheme") // http / https / mailto 以外（NFR-030）
    ErrNotFound          = errors.New("file not found")          // 開く対象、またはエディタの実行ファイルが無い
)

// OpenURL は既定ブラウザで URL を開く。http/https/mailto のみ受け付ける。
func OpenURL(rawurl string) error

// OpenFile は既定のアプリケーションでファイルを開く（FR-050 の「その他のファイル」と「ディレクトリ」。後者ではファイルマネージャが開く）。
func OpenFile(path string) error
```

**外部プログラムを起動する経路は、この 5 つに限る**（NFR-035。4.73.0 で 4 つ、4.186.0 で 5 つになった）。**OS の設定の問い合わせ（Linux の `gsettings`。IMP-175）はこの数に入れない**——コマンドも引数も固定であり、NFR-035 が例外として認めている（4.81.0）。

| 経路 | 関数 | 契機 |
| --- | --- | --- |
| 既定のブラウザ | `OpenURL` | 本文中と情報ウィンドウ（UI-102）の `http` / `https` / `mailto` のリンク（FR-050） |
| 既定のアプリケーション | `OpenFile` | 本文中の、**開けないファイル**へのリンク（FR-050。`.iuml` を含む）。**画像へのリンクは 4.73.0 から MarkView で開き、ここを通らない**（FR-053）。**ディレクトリへのリンクを含む**（既定のファイルマネージャが開く。v1.0.0 からの振る舞いを 4.132.0 で書いた） |
| 既定のファイルマネージャ | `OpenDir`（IMP-173） | ファイルツリーの右クリックメニュー（FR-036）。**ディレクトリだけ** |
| 利用者が選んだエディタ | `OpenWith`（IMP-171） | エディタで開く（FR-090, FR-036） |
| MarkView 自身 | `OpenNewWindow`（IMP-174。4.186.0） | 新しいウィンドウで開く（FR-054） |

| OS | 実装 |
| --- | --- |
| Windows | `rundll32.exe url.dll,FileProtocolHandler <target>` を `exec.Command` で起動する。`cmd /c start` はクォート処理の差異で誤動作しうるため用いない |
| Linux | `xdg-open <target>` を起動する。存在しない場合はエラーを返し、呼び出し側がステータス表示する |

- 引数は必ず `exec.Command` の可変長引数として渡し、シェルを経由しない。文字列連結でコマンドを組み立てない。
- URL は事前にスキームを検査し、`http` / `https` / `mailto` 以外を `ErrUnsupportedScheme` で拒否する。
- **失敗（`ErrUnsupportedScheme`・`ErrNotFound`・プロセスを起動できない）は、リンクの経路とファイルマネージャの経路では `open-failed` として伝える**（IMP-312, IMP-315, IMP-196）。**文書の変換の失敗（`render-error`）と同じ種別にしない**——フロントエンドは `render-error` を状態画面として出し、本文が消える（[BUG-013](../bugs/2026-09-14-bug-013-link-open-failure-state-screen.md)。FR-050 と FR-110 はステータス表示を求める）。

### IMP-171: エディタの起動 **MUST**

FR-090 と [NFR-035](07-nonfunctional.md) を実装する。

```go
// 番兵エラー（IMP-021）。ErrNotFound は IMP-170 のものを使う。
var (
    ErrNotAbsolute = errors.New("editor path must be absolute")
    ErrSelf        = errors.New("MarkView cannot be used as an editor")
)

// OpenWith は指定した実行ファイルでファイルを開く（FR-090）。
//
// editor / path はいずれも絶対パスであること。渡す引数は path 1 つだけとする。
func OpenWith(editor, path string) error
```

検査の順序は次のとおり。**どれかで落ちたら起動しない。**

| # | 検査 | 返すエラー | 根拠 |
| --- | --- | --- | --- |
| 1 | `editor` が絶対パスである | `ErrNotAbsolute` | NFR-035 の 5 |
| 2 | `editor` が存在する | `ErrNotFound` | UI-116 |
| 3 | `editor` が MarkView 自身でない | `ErrSelf` | NFR-035 の 6 |
| 4 | `path` が絶対パスで、存在し、**`mdfile.NotFile`（IMP-105）が偽である**（ディレクトリ・名前付きパイプ・デバイス・ソケットでない。4.105.0） | `ErrNotFound` | — |
| 5 | `exec.Command(editor, path).Start()` が成功する | 起動時のエラー | — |

- **4 を `Mode().IsRegular()` で判定しない**（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。Go 1.23 から Windows の再解析ポイント（OneDrive のファイルは rc.2 の W1 では通常のファイルとして見えた。IMP-105）は `ModeIrregular` になり、**MarkView で開けている文書をエディタで開けなくなる**（文書を開くとき（IMP-102）と同じ判定にそろえる。v1.2.0-rc.2 までの実装は `IsRegular` で判定していた）。`opener` → `mdfile` は葉への依存であり、IMP-012 が許す。**2（エディタの実行ファイル）は `IsRegular` のままとする**——起動するプログラムの検査であり、通常のファイルでないものを実行ファイルとして扱わない（NFR-035）。

`path` は **エディタ選択ウィンドウを開いた時点で `App` が控えた対象**（`editorTarget`。IMP-190。ツールバーからなら画面の対象 `target`、ファイルツリーからなら IMP-135 で確かめたファイル。4.75.0）であり、**`OpenInEditor` の呼び出しでフロントエンドから受け取らない**（NFR-035 の 2 と 3）。**相対パスは、実在していても拒む。**

- **3 の比較は `filepath.EvalSymlinks` で両者を解決してから行う。** シンボリックリンクやジャンクション経由の指定を素通しさせない。`os.Executable()` を基準とする。
- 大文字小文字の扱いは IMP-025 に従う（Windows では区別しない）。ただし **`session.SamePath` は使えない。** `internal/` 同士の依存は 2 系統に限られており（IMP-012）、`opener` から `session` を呼べないためである。**同じ規則を `opener` の非公開関数として持つ。** 判定の内容が食い違わないよう、変更するときは両方を見る。
- 起動後は待たない。`OpenURL` / `OpenFile` と同じく、別のゴルーチンで `Wait` を呼んでゾンビを回収する（NFR-020）。
- **`OpenFile`（FR-050）と統合しない。** あちらは OS の既定アプリケーションへ委譲するもので、何が起動されるかを MarkView が知らない。検査すべき対象も内容も異なる。

### IMP-172: プリセットの検出 **MUST**

[UI-103](03-ui.md) の一覧を作る。

```go
// Editor は既知のエディタ 1 件。
type Editor struct {
    ID   string // "vscode" 等。**設定には保存しない**（UI-116）
    Name string // 画面に出す表示名。英語（UI-024）
    Path string // 見つかった絶対パス。見つからなければ空
}

// Editors は既知のエディタを定義順に返す。
// **見つからなかったものも Path が空の状態で含める**（UI-103）。
func Editors() []Editor
```

- **順序を定義順に固定する。** 見つかったものを前へ並べ替えない（UI-103）。並びが環境や起動のたびに変わると、位置で覚えられなくなる。
- **検出は `os.Stat`（Windows）と `exec.LookPath`（Linux）だけで行う。レジストリを読まない。** 既知のパスで足りるため、読む経路を増やさない。**NFR-033 が禁じるのはレジストリへの書き込みであり、読むことではない**（OS のテーマの取得は読む。IMP-175。4.81.0 で理由を改めた。4.80.0 までは「レジストリに触らない（NFR-033）」としていた）。
- **`ID` に `custom` を使わない。** フロントエンドとの間で「任意指定」を表す予約語である（IMP-309）。
- **探索処理は変数として差し替えられるようにする**（`runCommand` と同じ流儀。UT-705）。実際にエディタがインストールされているかどうかに依存するテストを書かないためである（UT-035）。

#### Windows（`presets_windows.go`）

| ID | 表示名 | 探す場所（先に見つかったものを採る） |
| --- | --- | --- |
| `notepad` | Notepad | `%WINDIR%\system32\notepad.exe` |
| `vscode` | Visual Studio Code | `%LOCALAPPDATA%\Programs\Microsoft VS Code\Code.exe`、`%PROGRAMFILES%\Microsoft VS Code\Code.exe` |
| `notepadpp` | Notepad++ | `%PROGRAMFILES%\Notepad++\notepad++.exe`、`%PROGRAMFILES(X86)%\Notepad++\notepad++.exe` |
| `hidemaru` | Hidemaru | `%PROGRAMFILES%\Hidemaru\Hidemaru.exe`、`%PROGRAMFILES(X86)%\Hidemaru\Hidemaru.exe` |
| `sakura` | sakura editor | `%PROGRAMFILES(X86)%\sakura\sakura.exe`、`%PROGRAMFILES%\sakura\sakura.exe` |

**環境変数が空の環境では、その候補ごと落とす。** そのまま連結すると相対パスになり、作業ディレクトリに置かれた実行ファイルを起動しうる（NFR-035 の 5）。`PROGRAMFILES(X86)` が存在しない構成はありうる。

#### Linux（`presets_other.go`）

`exec.LookPath` で `$PATH` から探す。返る絶対パスをそのまま `Path` とする。**絶対パスで返らなかった候補は採らない。** `$PATH` に相対パスの項目が含まれていると `exec.LookPath` は相対パスを返し、作業ディレクトリの内容で起動対象が変わる（NFR-035 の 5）。

| ID | 表示名 | コマンド |
| --- | --- | --- |
| `gnome-text-editor` | GNOME Text Editor | `gnome-text-editor` |
| `gedit` | gedit | `gedit` |
| `kate` | Kate | `kate` |
| `mousepad` | Mousepad | `mousepad` |
| `vscode` | Visual Studio Code | `code` |
| `gvim` | gVim | `gvim` |

> [!IMPORTANT]
> **端末エディタ（`vim` / `nano` / `emacs -nw`）をプリセットに入れない。** `exec.Command("vim", path)` は端末を持たないため、GUI から起動しても何も起きないまま終わる。**利用者からは「押しても無反応」に見える。** 引数を渡さない設計（NFR-035 の 2）のため `Other...` でラッパを指定することもできず、**この用途には対応しない。**

> [!NOTE]
> **「OS の既定アプリケーション」をプリセットに入れない。** 利用者が `.md` を MarkView に関連付けている場合（`docs/usage.md` がその手順を案内している）、押すたびに新しい MarkView が開く。NFR-035 の 6 が拒めるのは実行ファイルの直接指定だけであり、既定アプリ経由はその検査をすり抜ける。

### IMP-173: ディレクトリをファイルマネージャで開く **MUST**

FR-036 と [NFR-035](07-nonfunctional.md) を実装する（4.75.0）。

```go
// ErrNotDir は、ディレクトリでないものをファイルマネージャで開こうとしたことを表す（NFR-035）。
var ErrNotDir = errors.New("not a directory")

// OpenDir は OS の既定のファイルマネージャでディレクトリを開く（FR-036）。
// dir は絶対パスで、ディレクトリであること。
func OpenDir(dir string) error
```

| # | 検査・処理 | 返すエラー |
| --- | --- | --- |
| 1 | `dir` が絶対パスである | `ErrNotFound` |
| 2 | **`os.Stat`（リンク先の実体）でディレクトリである** | 無ければ `ErrNotFound`、ディレクトリでなければ `ErrNotDir` |
| 3 | `OpenFile` と同じコマンドに `dir` を渡して起動する（Windows は `rundll32.exe url.dll,FileProtocolHandler <dir>`、Linux は `xdg-open <dir>`） | 起動時のエラー |

- **ディレクトリだけを OS へ渡す。** 既定のアプリケーションの経路にファイルを渡すと、**実行ファイルなら実行される**（Windows の `FileProtocolHandler` も Linux の `xdg-open` も、対象の種類で動きを変える。NFR-035）。呼び出し側（IMP-196）はツリーの操作の検査（IMP-135）でディレクトリと確かめてから呼ぶが、**ここでも起動の直前にもう一度確かめる**（検査と起動の間のすり替わりを狭める）。
- **Windows で `explorer.exe` を使わない。** `explorer.exe` は引数の `,` を区切りとして読むなど解釈が特殊である。**v1.2.0 の実現性検討で、W1 / L1 の実機で、名前に空白・`,`・`&`・`.exe` の終わり・日本語・`%20`・`;`・`'`・`^`・括弧を含む 11 個のディレクトリがすべて正しく開き、W1 では UNC パス（`\\localhost\C$\…`）も開くことを確かめた**（付録 A.17）。
- **ファイルを選んだ状態では開かない**（FR-036 の `Open containing folder` は親ディレクトリを開くだけ）。`explorer.exe /select,` のような OS ごとの手段を持たない。
- **Linux では `xdg-open` が `inode/directory` の既定のアプリケーションを起動する。** エディタが既定になっている環境ではエディタが開く——利用者の環境の設定であり、MarkView 側では扱わない。`xdg-open` が無い・起動できないときは、呼び出し側が `open-failed` でステータスに出す（FR-110）。
- 起動後は待たない。別のゴルーチンで `Wait` を呼んでゾンビを回収する（IMP-170 と同じ）。
- 引数は `exec.Command` の可変長引数として渡し、シェルを経由しない（IMP-170 と同じ）。

### IMP-174: 新しいウィンドウの起動 **MUST**

FR-054 と [NFR-035](07-nonfunctional.md) の 5 つ目を実装する（4.186.0）。配置は `internal/opener/newwindow.go`。

```go
// NewWindow は、いま動いている MarkView をもう 1 つ起動するときに渡すもの（FR-054）。
type NewWindow struct {
    Path     string // 開くファイルの絶対パス。呼び出し側が確かめたもの
    TreeRoot string // ツリールートの絶対パス。空なら渡さない
    Anchor   string // 見出し（# を除く）。空なら渡さない
    Cascade  int    // 中央からずらす段数（UI-011）。0 なら渡さない
}

// OpenNewWindow は、いま動いている MarkView の実行ファイルを、もう 1 つ起動する。
func OpenNewWindow(w NewWindow) error
```

| # | 検査・処理 | 返すエラー |
| --- | --- | --- |
| 1 | `Path` が絶対パスで、`os.Stat` で在ると確かめられる（検査と起動の間に消えることがある） | `ErrNotFound` |
| 2 | 起動するものは `os.Executable()` の値とする。**引数・設定・環境変数から受け取らない** | そのエラー |
| 3 | 引数を `--tree-root=…`・`--anchor=…`・`--cascade=…`・パスの順に組み立て、IMP-170 の `start` で起動する | 起動時のエラー |

- **`NewWindow` に、ほかの引数を足す項目を作らない**（NFR-035）。
- パスは絶対パスなので `-` で始まらず、オプションと取り違えられない。オプションの値は `=` でつないだ 1 つの引数にするので、空白や `-` を含んでもよい。
- `os.Executable()` のシンボリックリンクは解決しない（起動したときの名前のまま起動する）。
- 起動後は待たない。別のゴルーチンで `Wait` を呼ぶ（IMP-170 と同じ）。**Windows では、元のウィンドウを閉じても新しいウィンドウは残る**（試作で確かめた）。
- **エディタとして MarkView を起動しない検査（IMP-171 の `ErrSelf`）は、この関数には掛けない。** 2 つを 1 つの関数にまとめない——まとめると、エディタの経路の守りを外す引数ができる。
- テストは `runCommand`（IMP-170）を差し替えて、組み立てた引数までを見る（UT-035）。

## 11.9 ostheme パッケージ（IMP-175 系）

### IMP-175: OS のテーマ設定の取得 **MUST**

FR-071 を実装する。Wails に依存しない（IMP-012）。

```go
package ostheme

const (
    Light   = "light"
    Dark    = "dark"
    Unknown = ""       // 判定できなかった
)

// Detect は OS のテーマ設定を返す。判定できない場合は Unknown を返す。
func Detect() string
```

**Wails v2 のランタイムには OS のテーマを取得する API がない**（`WindowSetDarkTheme` などの設定側のみ）。FR-071 の追従を実現するには、OS ごとの設定を直接読むほかない。

| OS | 実装 |
| --- | --- |
| Windows | レジストリ `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` の `AppsUseLightTheme`（`REG_DWORD`）を読む。**0 がダーク、1 がライト**。`golang.org/x/sys/windows/registry` を用いる |
| Linux | `gsettings get org.gnome.desktop.interface color-scheme` を実行し、`'prefer-dark'` / `'prefer-light'` を解釈する。`'default'` または取得に失敗した場合は `gtk-theme` を読み、名前が `-dark` で終わるものだけをダークとみなす |

- `AppsUseLightTheme` は真偽の `REG_DWORD` として読み、**0 ならダーク、0 以外ならライト**とする（UT-703 のケース 1〜3）。**判定できないのは、キーや値が無い・読めない・型が違うとき、`gsettings` が使えないときと、`color-scheme` / `gtk-theme` から決められないとき**である（4.81.0 で書き分けた）。
- **判定できない場合に Light を返さない。** 「OS がライトである」ことと「OS の設定を読めなかった」ことは別であり、呼び出し側が区別できる必要がある。FR-071 の「判定できない場合は Light テーマとする」の適用は呼び出し側（`resolvedTheme`）の責務とする。
- `SystemUsesLightTheme`（タスクバー等の配色）ではなく `AppsUseLightTheme` を見る。アプリケーションの配色に対応するのは後者である。
- Linux では外部コマンドを起動するため、応答を待つ上限を 500 ms とする。GNOME が入っていない環境では実行そのものが失敗し、待ち時間は発生しない。引数は `exec.Command` の可変長引数として渡し、シェルを経由しない（IMP-170 と同じ理由）。
- **OS へ実際に問い合わせる部分と、値を解釈する部分を分ける。** 解釈（`fromAppsUseLightTheme` / `fromColorScheme` / `fromGTKTheme`）はプラットフォームに依存しないファイルへ置き、ビルドタグ付きのテストを書かずに済むようにする（UT-035, UT-703）。
- **呼び出しは設定にテーマが記録されていないときだけとする**（IMP-303）。通常は初回起動の 1 回に限られるため、結果を保持する仕組みは持たない。

## 11.10 buildinfo パッケージ（IMP-180 系）

### IMP-180: バージョン情報 **MUST**

BR-030 を実装する。

```go
package buildinfo

// ldflags -X で上書きする。既定値は開発ビルド用。
var (
    Version   = "dev"
    Commit    = "unknown"
    BuildTime = "unknown"
)
```

Windows の実行ファイルのプロパティの版は、ここではなく `wails.json` の `info` と `build/windows/info.json` から Wails が作る（BR-030。4.312.0）。Go のコードは関わらない。

### IMP-181: 同梱資産の情報 **MUST**

BR-042 / UI-100 の `Bundled` 行を実装する。

```go
type VendorEntry struct {
    Name      string `json:"name"`
    Version   string `json:"version"`             // 分からない場合は空（BR-042）
    SPDX      string `json:"spdx"`                // ライセンス種別。NFR-051 の判定に使う
    License   string `json:"license"`             // 全文の位置。frontend/vendor/ からの相対パス
    Source    string `json:"source"`
    Fetched   string `json:"fetched"`
    BundledIn string `json:"bundledIn,omitempty"` // 同梱元の資産名。最上位なら空

    // RemovedThemes は、取り込むときにライセンスの理由で除いたテーマの名前（PlantUML の行だけ。BR-042。4.169.0）。
    // 実行時には使わない。vendorupdate が書き、次の取り込みで比べる
    RemovedThemes []string `json:"removedThemes,omitempty"`
}

// SetVendorJSON は埋め込んだ vendor.json を登録する。main.go が起動時に
// 1 度だけ呼ぶ。go:embed はパッケージのディレクトリより上を参照できず、
// frontend/vendor/vendor.json をこのパッケージから直接は読めないため。
func SetVendorJSON(data []byte)

// Vendors は登録された vendor.json を解析して返す。**常に非 nil を返す。**
// 記録をそのまま返し、絞り込まない。
func Vendors() []VendorEntry

// Bundled は Bundled 行（UI-100）に出す資産だけを返す。BundledIn が空のもの。
func Bundled() []VendorEntry

// Environment は "windows/amd64  Go 1.26.11  WebView2 120.x" 形式の文字列を返す。
// WebView のバージョンは呼び出し側（desktop）が渡す。**取得に失敗した
// ときだけ空文字を渡し**、その場合は区画ごと省く。
func Environment(webviewVersion string) string
```

`webviewVersion` の取得は `desktop` パッケージに置く（`desktop/webview_windows.go` / `webview_other.go`）。**OS ごとにビルドタグで分ける**（ルートの `console_windows.go` / `console_other.go` と同じ形）。

```go
// webview_windows.go   //go:build windows
func webviewVersion() string   // go-webview2 の webviewloader から取る
// webview_other.go     //go:build !windows
func webviewVersion() string   // WebKitGTK の版を取る
```

- `vendor.json` の形式は `VendorEntry` の配列とする（BR-042）。**全エントリが同じ形を持つ。** 同梱物の中に含まれるもの（Viz.js / Graphviz / Expat と、Mermaid（4.168.0）・WaveDrom・JSON5 の中のもの（4.131.0）、PlantUML のテーマ（4.169.0）。BR-042）だけを別の形にしない。**`WaveDrom` と `JSON5` は最上位の資産（`BundledIn` が空）とする**（`Bundled` 行に出る。UI-100）。
- **`SPDX` と `License` はアプリケーションの実行時には使わない。** 全文は `THIRD_PARTY.md` へ取り込み済みであり（FR-101）、この 2 つを読むのは `genlicenses`（BR-040）と `vendorupdate`（BR-043）である。**それでも同じ構造体に持たせるのは、`vendor.json` の形を 1 つに保つためである。**
- **`Bundled` の絞り込みをここ 1 か所に置く。** フロントエンドで絞ると、絞り方が 2 つに分かれる（IMP-306）。
- `Vendors` は解析に失敗しても**空スライスを返し、エラーにしない**（FR-111）。情報表示が欠けるだけで、文書の閲覧は続けられる。JSON の `null` は解析に成功したうえで nil を書き込むため、そこも空スライスへ揃える。
- `Environment` の WebView 名は OS で異なる（Windows: `WebView2`、Linux: `WebKitGTK`）。バージョンが空のときに「`WebView2 `」とだけ書かれた区画は情報として役に立たないため、区画ごと省く。
- **`Environment` に空文字を渡してよいのは、取得に失敗したときだけである。** UI-100 は `Environment` 行に WebView の版を出すことを **MUST** で定めており、**常に空を渡す実装はこの要求を満たさない。**
- **WebView の版は取得できる。** Wails v2 の公開ランタイム（`pkg/runtime`）は返さないが、それは「取得できない」という意味ではない。
  - **Windows**: `github.com/wailsapp/go-webview2/webviewloader` の `GetAvailableCoreWebView2BrowserVersionString("")` を使う。**Wails 自身が内部で使っているのと同じパッケージ**であり、`go-webview2` は既に依存関係に入っている（新しいモジュールは増えない）。
  - **Linux**: WebKitGTK の `webkit_get_major_version()` / `_minor_` / `_micro_` を cgo で呼ぶ。Linux ビルドは既に cgo と WebKitGTK にリンクしている（AR-003, BR-010 の `-tags webkit2_41`）。
- **取得は `internal/` に置かない**（IMP-012）。`internal/` を Wails 非依存・OS 非依存に保つ規約であり、ここへ入れると単体テストに OS 依存が持ち込まれる（UT-002）。
- 取得に失敗しても**起動を止めず、エラーも出さない**（FR-111）。区画が 1 つ減るだけである。

> [!IMPORTANT]
> **「Wails から取得できないことがある」を、実装しない理由に使わない。** 省略の規定は**異常系のための救済**であり、常に通る経路にしてはならない。
>
> **Linux こそ表示する価値が大きい。** `docs/troubleshooting.md` の最初の項目は「WebKitGTK 4.1 が入っていません」であり、`README.md` も 4.0 系との取り違えに繰り返し触れている。**利用者に「あなたの環境の WebKitGTK は何版か」を示せるのは、この情報ウィンドウだけである**（[調査報告](../bugs/2026-09-04-bug-005-about-webview-version.md)）。

## 11.11 pngsave パッケージ（IMP-185 系）

責務: 図の PNG 保存（FR-123。4.116.0）のうち、**Wails に依存せず判断を伴うもの**——受け取った画像の確かめと、保存の名前の規則と、書き込み方の判断（`Plan`）。パッケージを分けたのは利用者の判断で、`Plan` は 4.116.0 の独立したレビューで `desktop` から移した。`desktop`（IMP-197）からだけ使い、標準ライブラリだけを使う（IMP-012）。**ファイルを書かない**（書き込みは `document` の `Replace` / `Create`。IMP-107）。**保存ダイアログを出さない**（Wails。IMP-197）。

### IMP-185: PNG の確かめ **MUST**

FR-123 / NFR-020 / NFR-030 / NFR-031 を実装する。配置は `internal/pngsave/pngsave.go`。

```go
// MaxSide は一辺の上限（px）。WebView が作れる画像の一辺
// （実現性検討の試作で、W1 も WebKitGTK も 65,535 × 100 を作れた）。
const MaxSide = 65535

// MaxPixels は面積の上限（画素）。メモリの目標（NFR-020）に収まる大きさとする（FR-123）。
// 値は W1 と CI のランナー（Linux）で測って決めた（4.126.0。90.6.5 の PNG の上限の行。利用者の判断）。
const MaxPixels int64 = 1 << 26 // 67,108,864 画素（画素だけで約 256 MB）

// MaxPNGBytes は受け取る PNG の大きさの上限（バイト）。無圧縮の RGBA（1 画素 4 バイト）に、
// 圧縮の区切りとチャンクの分の余裕（1/64）と、行ごとのフィルタの 1 バイト（最大 MaxSide 行）と 1 MiB を足したもの。
const MaxPNGBytes = MaxPixels*4 + MaxPixels*4/64 + MaxSide + 1<<20 // 273,743,871 バイト（約 261 MB）

// MaxBase64Len は MaxPNGBytes を base64 にした長さ。desktop は復号の前に data の長さをこれと比べる（IMP-197）。
const MaxBase64Len = (MaxPNGBytes + 2) / 3 * 4 // 364,991,828 バイト（約 348 MB）

var (
    ErrInvalid  = errors.New("not a valid PNG")
    ErrTooLarge = errors.New("image too large")
)

// Check は data が PNG であり、上限を超えないことを確かめ、幅と高さを返す。
func Check(data []byte) (width, height int, err error)
```

- 確かめる順: (1) 先頭 8 バイトが PNG の署名（`\x89PNG\r\n\x1a\n`）、(2) `image.DecodeConfig`（`image/png` を登録して）で `IHDR` を読み、形式が `png` であること、(3) 幅と高さが `MaxSide` 以下（**幅か高さが 0 の `IHDR` は `image/png` が (2) で誤りにする**ため、ここへは来ない。UT-821 のケース 10。4.120.0）、(4) 幅 × 高さが `MaxPixels` 以下。(1)(2) の失敗は `ErrInvalid`、(3)(4) は `ErrTooLarge`。**画素は復号しない**（`DecodeConfig` は `IHDR` だけを読む。大きな画像で Go 側のメモリを使わない。NFR-020）。
- **上限の値の正は Go 側の定数とする。** フロントエンドは `InitialStateDTO` で受け取って枚の淡色を決め（IMP-303, IMP-254）、自分では値を持たない。**Go 側でもう一度確かめるのは、境界で受け取った値を信じないため**（IMP-300）——フロントエンドの計算をすり抜けた画像（倍率の丸め・SVG の大きさの読み違い）を書かない。
- base64 の復号は `desktop` が行い（IMP-197）、`Check` はバイト列だけを受け取る。**`desktop` は復号の前に、文字列の長さを `MaxBase64Len` と比べて超えたら復号しない**（復号に使うメモリを縛る。NFR-020。4.116.0 の独立したレビュー）。`MaxPNGBytes` は、上限の画素数の図を無圧縮で書いても収まる大きさ（PNG はこれより小さくなる）とした（Claude の案）。`MaxPixels` を測って変えたら、2 つの上限も式のとおりに変わる。
- **4.126.0 で測った結果、`MaxPixels` は 2^26 のまま**（W1 のローカルのビルドで 6,209 万画素の図を保存でき、CI のランナーで 2^27 まで作れた。90.6.5 の PNG の上限の行。利用者の判断）。**値を変えるときは、FR-123 と、この定数と、手動テストの確認内容と、単体テストの境界の値（UT-821 のケース 6・7・9。4.118.0）を同じ変更で直す**（NFR-071）。測り方（Claude の案）: W1 と CI のランナー（Linux。**4.122.0 で実機の Linux（メモリ 3.7 GB）から改めた**——実装の間は実機の Linux PC を使わない。利用者の判断。**ランナーはメモリが実機の Linux PC より多く、落ちにくく出る**ため、メモリの使用量も記録し、L1 は rc の手動テスト（E2E-423 の確認内容 2・3）で見る）で、縦に長い PlantUML の図を倍率を上げて保存し、WebView のプロセスが落ちずに保存できること、そのときの MarkView 全体のメモリが NFR-020 の目標に収まることを見る（PNG 保存の準備は NFR-020 の例外の範囲で）。

### IMP-186: 保存の名前と書き込み方 **MUST**

FR-123 を実装する。配置は `internal/pngsave/name.go`。

```go
// ValidKind は図の種類が保存できるもの（"mermaid" / "plantuml" / "wavedrom"。最後は 4.131.0）かを返す。
func ValidKind(kind string) bool

// DefaultName は保存ダイアログの初めのファイル名を返す。
// docName は表示中の文書のファイル名（ベース名）。number は目印の番号（0 起点）。
// singleDiagram は表示中の文書が 1 ファイル 1 図のファイル（Mermaid ファイル FR-026・WaveDrom ファイル FR-151）か
// （4.131.0 で mermaidFile から改めた）。
func DefaultName(docName, kind string, number int, singleDiagram bool) string

// EnsureExt は path が .png（大文字小文字を問わない）で終わらなければ .png を足し、足したかを返す。
func EnsureExt(path string) (string, bool)

// Action は書き込み方（4.116.0 の独立したレビューで、desktop から移した判断）。
type Action int

const (
    ActionCreate  Action = iota + 1 // 新しいファイルを作る（document.Create。IMP-107）
    ActionReplace                   // 既にあるファイルを置き換える（document.Replace。IMP-107）
)

var ErrExists = errors.New("file already exists") // png-exists（IMP-315）

// Plan は、保存ダイアログで選んだ名前に EnsureExt が .png を足したか（added）と、
// 足した後の名前に既に何かあるか（exists。desktop が os.Lstat で調べる）から、書き込み方を決める。
func Plan(added, exists bool) (Action, error)
```

- `DefaultName` は **`<文書名>-<kind>-<number+1>.png`** を返す（文書名は拡張子を除いたファイル名。`design.md` の 2 つ目の Mermaid 図は `design-mermaid-2.png`。番号は 1 起点で、FR-120 の「同じ対象」の数え方で何番目か）。**Mermaid ファイルと WaveDrom ファイルでは `<文書名>.png`**（`flow.mmd` は `flow.png`、`bus.wavedrom` は `bus.png`。FR-123）。拡張子として除くのは最後の `.` から後ろだけとし（`a.b.md` は `a.b`）、`.` で始まり他に `.` の無い名前（`.notes`）は除かない（Claude の案）。
- 文書名はファイルシステムに実在する名前であり、ファイル名に使えない文字を含まないため、置き換えない。
- `EnsureExt` は**パスの最後の要素だけ**を見る。`notes.md` は `notes.md.png`、`a.PNG` はそのまま（足さない）。**足したかを返すのは、足した名前のファイルが既にあれば保存しないため**である（保存ダイアログの上書きの確認を通っていない。FR-123。下の `Plan`）。
- **`Plan` の規則**（FR-123）: 何も無ければ `ActionCreate`。あって、`.png` を足していなければ `ActionReplace`（保存ダイアログの上書きの確認を通っている）。**あって、`.png` を足していれば `ErrExists`**（足した名前は確認を通っていない。Linux の GTK は拡張子を足さない）。**判断を `desktop` に置かず、ここに置く**——`desktop` のテストは Wails を引き込み、単体テストの対象にならない（IMP-012, UT-002）。`desktop` はファイルシステムに問い合わせた結果（`os.Lstat` の成否）を渡して呼ぶだけにする（IMP-197）。
- **`kind` を名前に入れる前に、必ず `ValidKind` で確かめる**（境界で受け取った文字列をそのままファイル名に入れない。IMP-300）。偽なら `desktop` が `png-invalid` にする（IMP-197）。

## 11.12 App と session（IMP-190 系）

`App`（`desktop/app.go`）は Wails にバインドされる唯一の型であり、**`main.go` と `desktop` パッケージ（IMP-011）が Wails に依存する。** **判断を伴うロジックは `internal/session` / `internal/document` に置き、`desktop` からは呼ぶだけにする**（IMP-012）。

**`App` の公開メソッドはすべてフロントエンドから呼べる**（Wails の `Bind`）。**公開メソッドは IMP-310 の一覧に限る。** ライフサイクルの関数（`onStartup` / `onBeforeClose` / `onShutdown`）は非公開のまま `desktop.LifecycleOf` で取り出し、`main.go` が起動オプションへ渡す。Wails は起動オプションに渡された関数だけを関数名で照合してバインドから外すため、**公開メソッドにすると、`main.go` で包んで渡しただけで JavaScript から呼べるメソッドになる**（IMP-300。4.60.0 で `wails generate module` により確かめた）。この分離により、履歴・起動解決・パス算出・同じファイルの判定・ウィンドウの大きさを画面に収める計算を Wails なしでテストできる（UT-803〜UT-805, UT-809, UT-820）。

| 責務 | 置き場所 |
| --- | --- |
| Wails のバインドメソッド | `desktop/` の `bind.go` / `clipboard.go` / `editor.go` / `editmode.go` / **`tree.go`** / **`history.go`** / **`png.go`** / **`comment.go`**（4.169.0）（IMP-011, IMP-022。4.117.0 で `png.go` を足し、`link.go` を外した——`link.go` はリンク遷移の判定で、`FollowLink` の入口は `bind.go`） |
| リンク遷移の判定（IMP-312） | `desktop/link.go` |
| **図の PNG 保存**（保存ダイアログ・確かめと書き込みの呼び出し。IMP-197。4.116.0） | `desktop/png.go`（画像の確かめと名前と書き込み方の判断は `internal/pngsave`。IMP-185, IMP-186。書き込みは `internal/document` の `Replace` / `Create`。IMP-107） |
| イベント送出、ウィンドウ操作、ライフサイクル | `desktop/app.go`（ライフサイクルの関数は `lifecycle.go`、その取り出しは `desktop.go`。**戻る・進む（IMP-191 の手順）と `history:changed` の送出は `history.go`**。IMP-323） |
| ファイルツリーの操作（錠・検査の呼び出し・起動・ツリールートの変更。IMP-196） | `desktop/tree.go`（検査の判断は `internal/filetree`。IMP-135） |
| アプリケーション状態の保持と排他制御 | `desktop/app.go` |
| 文書を開く共通処理（IMP-192） | `desktop/open.go` / `open_route.go` / `open_commit.go`（開いた結果の状態への反映） |
| 監視のイベントの受け取り（IMP-192）、ドロップ（IMP-313）、パニックの回復（IMP-022） | `desktop/watch.go` / `drop.go` / `recover.go` |
| 表示履歴の操作（IMP-191） | `internal/session` |
| 起動時の対象解決（IMP-193） | `internal/session` |
| **起動時のウィンドウの大きさを画面に収める計算**（`FitWindow`。IMP-193。4.105.0。[BUG-035](../bugs/2026-11-30-bug-035-window-fit-screen.md)） | `internal/session`（画面の大きさの取得と `WindowSetSize` は `desktop/lifecycle.go` の `onStartup`） |
| 表示用パスの算出、パスの比較、**同じファイルの判定**、**実物の綴りに直すこと**（`ActualPath`。4.144.0）（IMP-025, IMP-191）、**ダイアログの初めのディレクトリ**（`DialogDir`。IMP-198） | `internal/session` |
| 書き換え位置の対応・書き込み・取り消し履歴・**編集モードの状態と判断**（IMP-106〜IMP-109） | `internal/document` |
| 編集モードのバインドメソッド（IMP-195） | `desktop/editmode.go` |
| 表示中のファイルへの書き込みの手順（錠・ファイルの読み書きの呼び出し・イベント送出。IMP-195, IMP-199。4.178.0） | `desktop/editwrite.go` |
| **コメントのバインドメソッド（IMP-199。4.169.0）** | `desktop/comment.go`（読み取り・書く形・取り除き方は `internal/document`。IMP-139。判断は IMP-109） |
| **ツリーの操作の検査（IMP-135）と、表示する種類の絞り込み（IMP-134）** | `internal/filetree` |
| **ツリーの操作のバインドメソッド**（開く・展開・エディタ・ファイルマネージャ・ツリールート・パスのコピー。IMP-196） | `desktop/tree.go` |

### IMP-190: 保持する状態 **MUST**

```go
type App struct {
    ctx      context.Context
    mu       sync.Mutex

    renderer *renderer.Renderer
    watcher  *watcher.Watcher
    cfg      config.Config

    // savedCfg は、このインスタンスが前回設定ファイルとそろえた値（起動時に読んだ値か、前回保存した値）。
    // 保存では cfg がこれと違う項目だけを書き、成功したら cfg に置き換える（UI-115, IMP-151, IMP-194。4.97.0）。
    savedCfg config.Config

    treeRoot string      // ツリールートの絶対パス（FR-030）
    current  *document.Document   // 表示中の文書。未表示なら nil
    history  *session.History     // 表示履歴（IMP-191）

    // target は画面がいま対象にしているファイルの絶対パス。
    // 本文を表示していればその文書、状態画面を出していればその対象。
    // 文書未表示（welcome）なら空。再読み込みと、エディタ選択ウィンドウを開いた時点の控え（editorTarget）が使う（FR-090, FR-015）。
    target string

    // showing は、画面が current を表示しているか（状態画面・文書未表示なら偽。IMP-192）。
    // target と current.Path を比べて代わりにしない（同じファイルの状態画面がありうる）。
    showing bool

    // currentConfirmed は、current を確認画面の Open anyway で開いたか、
    // その同意を引き継いで読み直したか（FR-016）。同じファイルの読み直しで
    // LoadOptions.Confirmed を渡すために持つ（IMP-192）。
    currentConfirmed bool

    // 確認画面を表示中のファイル（FR-016）。OpenConfirmed が受け付ける
    // 対象をこの 1 つに限定するために保持する（IMP-314）。
    pendingConfirm string

    // pendingScroll は、確認画面を出した操作が求めていた位置（FR-016。4.132.0）。アンカー付きのリンクなら anchor、
    // 履歴の移動なら restore、それ以外は top。Open anyway の描画の Scroll に使う（IMP-192）。Mode が空なら
    // 控えは無い。pendingConfirm と一緒に立てるが、捨てる時点は違う（画面が確認画面でなくなったとき。IMP-192）
    pendingScroll ScrollDTO

    // pendingEditor は BrowseEditor で選ばれた「確定前の候補」（IMP-310）。
    // 実行ファイルの絶対パスであり、フロントエンドへ渡さない（IMP-309, NFR-035）。
    pendingEditor string

    // editorTarget はエディタ選択ウィンドウを開いた時点で控えた、エディタで開くファイル（FR-091。4.75.0）。
    // ListEditors なら target（文字のファイルのときだけ）、ListEditorsForTree なら IMP-135 で確かめたファイル。
    // OpenInEditor はこれを開き、起動の成否に関わらず終わったら捨てる。ウィンドウを閉じたら（CloseEditor）も捨てる。フロントエンドへ渡さない
    editorTarget string

    // historySeq は history:changed（IMP-323）の版。送るたびに 1 増やす（4.75.0）
    historySeq uint64

    // docSeq は表示している文書の版（4.116.0）。文書が切り替わるたびに 1 増やし（同じ文書の再描画では変えない）、
    // 状態画面へ移ったときも増やす（IMP-192）。DocumentDTO.DocSeq に載せる（IMP-302）。
    // 図の PNG 保存の途中に文書が切り替わったら取りやめるためにだけ使う（FR-123, IMP-197）
    docSeq uint64

    // editBoxOpen は、フロントエンドで編集欄（セル・コードブロック・コメントの入力欄（4.169.0））が開いているか（SetEditBoxOpen。4.75.0）。
    // ドロップを拒むためにだけ使う（FR-140, IMP-313）。書き込みの判断には使わない（IMP-109 が正）
    editBoxOpen bool

    // closing は、OnBeforeClose を過ぎたか（IMP-194。4.105.0）。立った後の captureWindowState は何もしない
    // （遅れて届いた NoteWindowSize と保存の予約が、破棄されつつあるウィンドウのランタイムを呼ばない）
    closing bool

    // ioMu は表示中ファイルの読み直しと書き込みを 1 つずつ順に行うための錠（FR-143）。
    // 取る順序は常に ioMu → mu とする。
    ioMu sync.Mutex

    // pngMu は図の PNG の書き込み（document.Replace / Create）の間だけ取る錠（IMP-197。4.117.0）。
    // 終了処理がその書き込みを待つためにある（IMP-194）。PNG の書き込みは、持っている間に ioMu と mu を取らない。
    // 終了処理だけは ioMu → pngMu → mu の順に取る（取ったまま終わる）。
    pngMu sync.Mutex

    // edit は編集モードの状態と判断（IMP-109）。Go 側が正（IMP-300 の 4）。
    // ioMu の内側でだけ触る。
    edit document.EditSession
}
```

- すべての状態変更は `mu` で保護する（IMP-024）。**`edit` だけは例外で、`ioMu` で保護する**（`edit` を触る経路はすべて `ioMu` を取るため。`Plan` の構文解析の間 `mu` を持ち続けない）。
- **`ioMu` は、文書を開く処理（IMP-192）、編集モードの切り替えと書き込み（IMP-195）、コメントの書き込み（IMP-199。4.169.0）、削除の受け取り（IMP-195）の全体を包む。** 読み込みと変換は `mu` の外で行う（IMP-192）が、`ioMu` の内側で行う。**`mu` だけでは、読み直しの途中に書き込みが割り込み、自分の書き込みを外部の変更と取り違える**（FR-143, FR-144）。**錠を取る順序を逆にしない**（デッドロックを避ける）。
- **`current` を替えるのは、開く処理の反映（IMP-192 の `commit`）と、本文を描き直さないコメントの書き込み（IMP-199 の 8）の 2 か所だけとする。** どちらも `ioMu` の内側で、写しに置き換える（その場で書き換えない。4.178.0 で書き足した）。
- **`sync.Mutex` は再入できない。** `ioMu` を持ったまま文書を開く処理を呼ぶ経路（IMP-195 の 4 と 8、**IMP-199 の 4 と 8**（4.169.0・4.170.0）、**編集モードを始めたときの描き直し（IMP-195）、戻る・進む（IMP-191 の手順）**。4.75.0。**再読み込み（`Reload`）と確認画面の `Open anyway`（`OpenConfirmed`）と監視のイベントの読み直しも**——画面の対象・確認待ち・表示中の文書を `ioMu` の内側で読んでから開くため。IMP-192 の「イベントの照合」、IMP-310, IMP-314。4.105.0 で実物に合わせて書き足した）は、錠を取らない `openLocked`（IMP-192）を呼ぶ。`open` を呼ぶと止まる。
- **`pngMu` は図の PNG の書き込みの間だけ取る**（IMP-197。4.117.0。利用者の判断）。表示中のファイルの読み書きではないため `ioMu` を取らず（外部の更新の読み直しと編集モードの書き込みを、大きな PNG の書き込みで待たせない）、終了処理（IMP-194）が待てるように専用の錠を置く。**PNG の書き込み（IMP-197 の手順 9）は、持っている間に `ioMu` と `mu` を取らない**。**終了処理（IMP-194）だけは `ioMu` → `pngMu` → `mu`（設定の保存）の順に取る**——書き込みの側がほかの錠を取らないので、止まらない。
- **ファイルパスの履歴やツリールートをディスクへ書き出す経路を持たない**（NFR-042）。`config.Config` にそれらのフィールドが存在しないことで構造的に保証する（IMP-150）。

> [!IMPORTANT]
> **`target` と `current` を取り違えない。** `current` は「読み込みと変換に成功した文書」であり、状態画面（`confirm-large` / `too-large` / `render-error`）を出している間は**前に開いていた文書のまま残る**（IMP-192）。一方 `target` は画面が示している対象であり、**ウィンドウタイトル（UI-013）およびステータスのパス表示（DSP-302）と常に一致する。** 画面が `current` を表示しているかは `showing` で表す——**`target == current.Path` で代えない。** 表示中の文書を読み直したら 50 MB を超えていた場合、状態画面の対象は `current` と同じファイルになる。
>
> 「エディタで開く」（FR-090）は `target` を使う。ここで `current` を渡すと、利用者が `big.md — too large` の画面を見ながら押したのに前の文書が開き、**エラーも出ないため気づけない**（NFR-035 の 2）。
>
> **4.75.0 で、エディタ選択ウィンドウを開いた時点の対象を `editorTarget` に控え、`Open` ではそれを開くようにした**（FR-091。利用者の判断）。ウィンドウを開いている間にドロップで文書が切り替わっても（UI-090）、ウィンドウに出ている名前のファイルが開く。ファイルツリーから開いた場合（FR-036）も同じ欄を使う。

### IMP-191: 表示履歴 **MUST**

FR-051 を実装する。**配置は `internal/session`**（IMP-012）。

```go
package session

type Entry struct {
    Path      string
    ScrollTop int    // フロントエンドから受け取るスクロール位置
    Anchor    string // アンカー付きリンクで開いた場合のフラグメント（復号済み。IMP-302）
    ScrollAnchor string // 図と数式を描き終える前に離れたとき、上端に保っていた行き先の名前。無ければ空（IMP-311。4.196.0）
}

type History struct {
    entries []Entry
    index   int // 現在位置
}

const MaxHistory = 50 // FR-051

func NewHistory() *History
func (h *History) Push(e Entry)              // 前方履歴を破棄して追加
func (h *History) SetScrollTop(top int, anchor string) // 現在位置のスクロール位置と ScrollAnchor を更新（anchor は 4.196.0）

// 戻る・進む（4.75.0。v1.1.0 の Back / Forward は、開く前に位置を動かしていた。BUG-023）
func (h *History) Peek(delta int) (Entry, bool) // 位置を動かさずに、delta（-1: 戻る / +1: 進む）先の項目を返す
func (h *History) Step(delta int)               // 位置を delta 動かす。開けた後（状態画面を含む）に呼ぶ
func (h *History) Drop(delta int)               // delta 先の項目を取り除く。位置が指す文書は変えない。開けなかった後に呼ぶ（4.76.0）
func (h *History) CanBack() bool                // 戻れるか（FR-051 のボタンの淡色。IMP-323）
func (h *History) CanForward() bool             // 進めるか
```

- 履歴はメモリ上のみ。プロセス終了で破棄する（FR-051, NFR-042）。
- `Push` の前に、現在位置のエントリのスクロール位置を更新する。戻ったときに元の位置へ復元できるようにするため（FR-050）。
- 上限を超えた場合、先頭から捨てる。

**戻る・進むの手順**（FR-051。4.75.0。[BUG-023](../bugs/2026-11-08-bug-023-history-step-on-open-failure.md)）

1. `Peek(delta)` で移動先の項目を得る。無ければ何もしない（履歴の端。IMP-308）。
2. 項目を開く（`openFromHistory`。IMP-192）。
3. **開けた（文書を表示した）、または状態画面になった**なら `Step(delta)`。状態画面は「開けなかった」に入れない——画面がその文書を対象にしている（UI-013。BUG-024 で状態画面も履歴に積むことにした）。
4. **表示を変えない失敗**（`not-found` / `permission` / `not-supported`。IMP-192 の `target` の表）なら、`Drop(delta)` で移動先の項目を取り除き、**位置は動かさない**。理由はステータス領域に出す（FR-110）。

- **`Drop` は、位置より前の項目（`delta` が負）を取り除いたら、位置を 1 つ前へずらす**（位置が指す文書を変えない）。位置より後ろ（`delta` が正）なら位置は変わらない。**何を取り除き、位置をどこに置くかを 1 つの呼び出しにまとめ、`desktop` に添字の計算を置かない**（IMP-012。BUG-023 の調査報告の「判断は `internal/session` に置く」。4.75.0 は `Remove(Index() + delta)` と書いており、組み合わせが単体テストの外に残っていた。4.76.0）。`delta` が 0（位置そのもの）なら、位置は 1 つ前（先頭なら 0）を指す（App はこの使い方をしないが、境界として定める。UT-804）。空の履歴・範囲外の `delta` では何もしない。**すべて取り除いたら空の履歴に戻る**（位置が空の履歴を指したままだと `SetScrollTop` が panic する。UT-804 のケース 13。4.88.0）。**`Step` も、範囲外の `delta` では何もしない**（App は `Peek` が通った後にしか呼ばないが、位置が範囲の外を指すと次の `SetScrollTop` が panic する。FR-111。UT-804 のケース 14。4.88.0 で書いた——それまでは決めていなかった）。
- **v1.1.0 は開く前に位置を動かし（`Back` / `Forward`）、開けなくても戻さなかった。** 画面は前の文書のまま、位置だけが消えた文書を指し、その間に別の文書を開くと、位置より後ろを捨ててから積むため、**見ていた文書が履歴から消えて戻れなくなった**（BUG-023）。
- **1 回の操作で 1 つ戻る**ことは変えない（開けない項目を飛ばして、その先の文書を開かない。FR-051）。
- **1〜4 は 1 つの `ioMu` の中で行う**（IMP-310 の `HistoryBack` / `HistoryForward`）。2 回続けて押したとき、2 回目が 1 回目の `Step` より前の位置から移動先を求めると、同じ項目を 2 回開いて位置だけが 2 つ進む。

表示用パスの算出も同じパッケージに置く（IMP-025, UT-805）。

```go
// DisplayPath はステータス領域に出すパスと、ツリー外かどうかを返す
// （UI-060, FR-052）。ツリールートの内側なら相対パス、外側なら絶対パス。
func DisplayPath(root, target string) (display string, outside bool)
```

- ファイルシステムには触れない。`target` は絶対パスであることを前提とし、`filepath.Clean` だけを行う。
- 区切り文字は OS のものをそのまま使う。ツリー外で絶対パスを出すときと表記を揃えるため。
- ツリールートが定まっていない（空文字）場合は絶対パスを返し、**`outside` は false とする**。ツリーがない状態で `(outside tree)` と表示しても意味を持たないため。
- **ファイルツリーの `Copy relative path`（FR-036）も、この関数で相対化する**（4.101.0。利用者の判断）。ステータス領域の左と同じ起点・同じ区切り文字になることを、関数を 1 つにすることで保つ。呼び出し側（IMP-196）は IMP-135 の検査を通ったパス（ツリールートの中で、ツリールートそのものではない）だけを渡すため、結果は常にツリールートからの相対パスになる。**`filepath.Rel` の結果のとおり、ディレクトリでも末尾に区切り文字を付けない。**

パスの比較も同じパッケージに置く（IMP-025）。

```go
// SamePath は 2 つのパスが同じ場所を指すかを返す。Windows では大文字小文字を
// 区別せず、Linux では区別する。シンボリックリンクは解決しない。
func SamePath(a, b string) bool
```

`app.go` はツリールートの変更判定にこれを使う（IMP-192）。単純な `!=` で比べると、Windows で大文字小文字だけが違うパスを別のルートとみなし、同じ場所を指しているのに `tree:root-changed` を送ってツリーを組み直してしまう。

**同じファイルかどうか**（[1.7](01-overview.md)）の判定も同じパッケージに置く（UT-809）。

```go
// SameFile は a と b が同じファイル（1.7）かを返す。両方を filepath.EvalSymlinks で
// 解決し、SamePath で比べる。解決に失敗した側は、解決前のパスのまま比べる。
func SameFile(a, b string) bool
```

- **`DocumentDTO.SameDocument` の値を決める判断そのもの**であり、編集モードを終えるか（FR-140 の MUST）の入力になる（IMP-192 → IMP-109 の `Loaded`）。**`desktop` に置くと単体テストの対象外になる**（UT-002）。4.44.0 で `package main`（4.60.0 から `desktop`）の `sameFile` から移した。
- 標準ライブラリだけで書ける（`path/filepath`）。`session` の依存（IMP-012）は増えない。
- ファイルシステムに触れる（`EvalSymlinks`）。`DisplayPath` と違い、存在しないパスでも失敗にせず、解決前のパスで比べる。

**実物の綴り**（IMP-025）も同じパッケージで求める（UT-832。4.144.0。[BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）。

```go
// ActualPath は、存在するファイルかディレクトリの絶対パスを、ファイルシステムに記録されている綴りに
// して返す。無い・調べられない・絶対パスでないものは、渡されたまま返す。Linux では何もしない。
func ActualPath(path string) string
```

- Windows で、パスの要素を 1 つずつ `FindFirstFile` で引き、記録されている名前に置き換える。**直すのは、大文字と小文字・8.3 形式の短い名前・ドライブ文字だけとする。**共有の名前（`\\server\share`）は変えない。
- **シンボリックリンクとジャンクションを解かない。** `filepath.EvalSymlinks` も綴りを直すが、リンクまで解く。ツリーに並ぶのはリンクの名前であり（IMP-025）、実体のパスに変えると行と一致しない。
- **調べられない要素は、書かれたまま残して続ける**（中を一覧できないディレクトリの下のファイルも開ける）。
- **直したパスが元と同じ項目を指すことを、最後に確かめる**（`os.Lstat` と `os.SameFile`。違えば元のパスを返す）。Windows でも、ディレクトリごとに大文字と小文字を区別できる（WSL が作るものなど）。取り違えると、編集モードで別のファイルを書き換える（FR-143）。`FindFirstFile` が `*` や `?` を読み替えた場合も、ここで落ちる。
- **エラーを返さない。** 直せなくてもファイルは開ける。

### IMP-192: 文書を開く共通処理 **MUST**

FR-010 / FR-011 / FR-012 / FR-033 / FR-050 / FR-051 のすべてが、この 1 つの内部処理を通る（AR-060）。

```go
type openSource int

const (
    openFromDialog openSource = iota // FR-010
    openFromDrop                     // FR-011
    openFromArgs                     // FR-012, FR-013（起動時の表示。引数なしで見つけた README も同じ経路）
    openFromTree                     // FR-033, FR-036（メニューの Open）。開く前に IMP-135 の検査を通す（IMP-196）
    openFromLink                     // FR-050
    openFromHistory                  // FR-051
    openFromReload                   // FR-014, FR-015
    openFromConfirm                  // FR-016 の Open anyway
)

// openRequest は open への指示。アンカー（FR-050）と復元位置（FR-051）を
// 渡す必要があるため、位置引数ではなく構造体で受ける。
type openRequest struct {
    path        string
    src         openSource
    anchor      string // アンカー付きリンクを踏んだときのフラグメント（復号済み。IMP-302）
    scrollTop   int    // openFromHistory で復元する位置
    confirmed   bool   // FR-016 の Open anyway。同じファイルの読み直しでは下の規則で決める
    trigger     string // DocumentDTO.Trigger（IMP-302）。"open" | "reload" | "watch" | "edit"
    refKey      string // 空でなければ LoadOptions.RefKey に渡す（IMP-102）。IMP-195 の 8 と IMP-199 の 8 だけが渡す
    expectDigest [sha256.Size]byte // refKey と対で LoadOptions.ExpectDigest に渡す（IMP-102）
}

// open は ioMu を取って openLocked を呼ぶ。バインドメソッドとドロップはこちらを呼ぶ
// （ioMu を自分で取るもの——戻る・進む、再読み込み、確認画面の Open anyway、編集モードとコメントの処理——と、
// 監視のイベントを除く。4.105.0 で実物に合わせた）。
func (a *App) open(req openRequest) (*DocumentDTO, error)

// openLocked は ioMu を持った呼び出し元から呼ぶ。錠を取らない。呼び出し元は IMP-195 の 4 と 8 と編集モードの開始、IMP-199 の 4 と 8（コメント）、
// IMP-191 の戻る・進む、Reload（target を ioMu の内側で読む。IMP-310）、OpenConfirmed（確認待ちを ioMu の内側で
// 読む。IMP-314）、監視のイベント（下の「イベントの照合」を ioMu の内側で行う）。
func (a *App) openLocked(req openRequest) (*DocumentDTO, error)
```

**呼び出し元ごとの `src` / パス / `trigger`** は次のとおりとする。

| 呼び出し元 | `src` | 開くパス | `trigger` |
| --- | --- | --- | --- |
| ダイアログ・ドロップ・引数・ツリー・リンク・履歴 | それぞれの経路 | 受け取った（解決した）パス | `open` |
| 確認画面の `Open anyway`（`OpenConfirmed`） | `openFromConfirm` | `pendingConfirm` | `open` |
| 手動の再読み込み（`Reload`） | `openFromReload` | **`target`**（状態画面の間はその対象。IMP-310） | `reload` |
| 監視のイベント（IMP-140） | `openFromReload` | `current.Path`（下の「イベントの照合」を通ったもの） | `watch` |
| 書き込み前の不一致による読み直し（IMP-195 の 4。コメントは IMP-199 の 4） | `openFromReload` | `current.Path` | `reload` |
| 書き込みの直後の読み直し（IMP-195 の 8。**コメントは IMP-199 の 8 で、本文の行番号が動くときだけ**。4.170.0） | `openFromReload` | `current.Path` | `edit` |
| **編集モードを始めたときの読み直し**（修飾の目印を付けて描き直す。IMP-195。4.75.0） | `openFromReload` | `current.Path` | `reload` |

**外からパスが入る所では、受け取った直後に `session.ActualPath`（IMP-191）で実物の綴りに直し、以後はその値を持つ**（IMP-025。4.144.0。[BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）。引数とカレントディレクトリは `session.ResolveStartup`（IMP-193）、ダイアログは `OpenFileDialog`、ドロップは IMP-313（ツリールートにするディレクトリも）、リンクは IMP-312 で、在ることを確かめた後に直す。**ツリー・履歴・再読み込み・`Open anyway`・監視では直さない**——すでに直した値であり、開くたびに直すと、動いている間に名前の大文字と小文字だけを変えられたときに、ツリールートやツリーの行と食い違う。

ツリールート・履歴・スクロールについて、各 `openSource` による差異は以下に限る。

| source | ツリールート | 履歴 | スクロール |
| --- | --- | --- | --- |
| `openFromDialog` / `openFromDrop` | 親ディレクトリへ変更 | 積む | 先頭 |
| `openFromArgs` | **変更しない**（起動時に `session.ResolveStartup` が決めたツリールートのまま。IMP-193。4.188.0） | 積む | 先頭（`--anchor` があれば、その見出しの位置。IMP-193。4.186.0） |
| `openFromTree` / `openFromLink` | **変更しない**（FR-030, FR-052） | 積む | 先頭（アンカー指定時はその位置） |
| `openFromHistory` | 変更しない | 積まない | `restore`: 記録された位置を復元（**`ScrollAnchor` が空でなければ、`anchor`: その見出しの位置。`Top` に記録された位置も入れ、見出しが無くなっていたらそこへ**。描きかけの本文での位置は、描き終えた後と違う。IMP-311。4.196.0） |
| `openFromReload` | 変更しない | **積まない**（FR-051） | `keep`: 現在位置を維持（**確認画面を読み直して描画できたときは、控えた指示 `pendingScroll`**。4.132.0） |
| `openFromConfirm` | **変更しない**（確認時に変更済み） | **積まない**（確認時に積み済み） | **確認画面を出した時点で控えた指示**（`pendingScroll`。アンカーの位置・記録された位置・先頭のどれか。FR-016。4.132.0。それまでは常に先頭） |

**`openFromArgs` は、4.187.0 までは「親ディレクトリへ変更」だった。** 起動時のツリールートは、対象のファイルの親ディレクトリに決まっていたので、変えても同じだったためである。`--tree-root`（FR-012。4.186.0）で、対象より上のディレクトリも渡されるようになり、ここで親ディレクトリへ移すと、渡された値が捨てられる——新しいウィンドウのツリールートが、いまのウィンドウと同じにならない（FR-054）。`v1.2.0-rc.8` の実装の途中で、実物の画面で見つけた。

ツリールート・履歴・スクロールについては、この表以外の差異を持ち込まない。分岐が増えると FR-030 の不変条件（リンク遷移でツリールートが動かない）を壊しやすくなる。`trigger` による違い（同じ内容なら送らない、鍵の引き継ぎ、同意の引き継ぎ）は、下の規則だけで定める。

実装上の規約を以下に定める。

- **読み込みと変換は `mu` の外で行う。** 10 MB 近い文書では時間がかかり、その間ほかのバインドメソッド（ツリー・設定・情報など）を止める理由がない。`renderer` は状態を持たず同時に呼んでよい（IMP-024）。状態への反映だけを `mu` の内側で行う。**`ioMu` の内側では行う**——文書を開く処理と書き込みどうしは 1 つずつ順に行う（IMP-190。`ioMu` を取らないバインドメソッドは止まらない）。
- **Wails の呼び出し（`tree:root-changed` の送出）もロックの外で行う。** ツリールートが変わったかどうかはロックの内側で判定し、送出は解いた後に行う。
- ツリールートが変わるのは `filepath.Dir` を取った結果が現在の値と異なる場合に限る。比較は `session.SamePath` で行う（IMP-191）。
- 確認待ちのパス（`pendingConfirm`）はこの処理の中でのみ更新する。`ErrNeedsConfirm` で立て、**開けたときと、確認以外の失敗のときに消す**（IMP-314）。残したままにすると、確認画面を閉じたあとの操作で開けてしまう。
- **`pendingConfirm` を立てるときに、その経路のスクロールの指示（上の表の「スクロール」の列）を `pendingScroll` に控える**（FR-016。4.132.0）。`Open anyway` は、確認画面を出した操作の続きだからである。**捨てるのは、画面が確認画面でなくなったとき（文書を表示した・別の種類の状態画面になった）だけとする。** 別の確認画面になったら、新しい指示で上書きする。**表示を変えない失敗では `pendingConfirm` だけを捨て、控えは残す**——確認画面はそのまま出ており、`F5` で出し直せる（IMP-314）。**`openFromReload` のときは、控えがあればそれを使い**（画面が確認画面だった。再び確認画面になれば控えを残し、ファイルが 10 MB 以下になって描画できたら `keep` の代わりに控えを使う）、無ければ、確認画面になったときの控えを先頭とする（描画していた文書が 10 MB を超えた場合）。履歴の項目のスクロール位置は、状態画面の間は書き換わらない（フロントエンドが `SetScrollTop` を呼ばない。IMP-311）。
- **画面の対象（`target`。IMP-190）もこの処理の中でのみ更新する。** 規則はウィンドウタイトル（UI-013）とまったく同じで、**画面の対象が変わったときだけ**書き換える。

| 結果 | `target` |
| --- | --- |
| 読み込みに成功した | 開いた文書の絶対パス |
| 状態画面を出した（`confirm-large` / `too-large` / `render-error`） | **その対象の絶対パス。** 描画していなくても書き換える |
| 表示を変えない失敗（`not-found` / `permission` / `not-supported`） | **変えない。** FR-110 が「直前の内容を維持」と定めており、画面の対象も変わっていない |

  **判定はタイトル更新と同じ条件で行い、2 か所に分けて書かない。** 片方だけ直すと、タイトルと「エディタで開く」の対象が食い違う。

  **ウィンドウタイトル（UI-013）は Go 側が変える**（4.132.0 で担当を書いた。それまでは、どの節にも書かれていなかった）。`target` を書き換えたとき（上の表の 1 行目と 2 行目）に、`runtime.WindowSetTitle` へ `<target のベース名> - MarkView` を渡す。**`target` を空にしたとき（対象の分からない回復したパニック。IMP-310）は `MarkView` だけを渡す。**呼ぶのは `mu` の外、`ioMu` の内側とする。**初めの値は `wails.Run` に渡すタイトル（`MarkView`）であり、`target` が空のまま変わらなければそのまま残る**（文書未表示）。**フロントエンドでは変えない**——Wails v2 は、`document.title` をウィンドウのタイトルへ写さない。
- **`showing` と監視も、`target` と同じ 3 つの結果で決める。**

  | 結果 | `showing` | 監視（`watcher`） | `currentConfirmed` |
  | --- | --- | --- | --- |
  | 読み込みに成功した | 真 | 開いた文書へ切り替える（`Watch`） | `req.confirmed` の値 |
  | 状態画面を出した | **偽** | **外す（`Unwatch`）** | 偽 |
  | 表示を変えない失敗 | 変えない | 変えない | 変えない |

  **状態画面を出したら、前の文書の監視を外す**（FR-014 の「表示対象を切り替えたときは、以前のファイルの監視を解除する」、FR-016 の「確認画面を表示しているだけの状態では監視しない」）。**v1.0.0 は外していなかった**——確認画面の間に前の文書が外部で更新されると、`ev.Path` をそのまま開き直して `document:changed` を送り、**確認画面が前の文書の表示に置き換わっていた**（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md)）。
- 監視は常に 1 つ以下とし、`Watch` の失敗でも開く操作は成功とする。自動更新が効かなくなるだけで、利用者は再読み込みできる（FR-014, FR-015, FR-111）。**`Watch` / `Unwatch` は `mu` の外で呼ぶ**（IMP-140。`ioMu` の内側ではある）。
- **状態画面の失敗を返すときは、`ErrorDTO.DisplayPath` / `OutsideTree` に画面の対象の表示用パスを入れる**（IMP-307。`session.DisplayPath(treeRoot, target)`。ツリールートは、状態画面でツリーを移した後の値）。**`ErrorDTO.TargetKind` に画面の対象の種類（`mdfile.KindOf(target)` の文字列）を入れる**（状態画面の間の「エディタで開く」の淡色。UI-021, IMP-202。4.76.0）。フロントエンドは状態画面の間、ステータス領域の左にこれを出す（DSP-302, FR-016）。**v1.0.0 は渡しておらず、状態画面の間も前の文書のパスが残っていた**（BUG-012）。
- **処理の全体を `ioMu` で包む**（IMP-190, FR-143）。包むのは `open` であり、中身は `openLocked` に書く。
- **状態画面を出したときも、積む経路（ダイアログ・ドロップ・引数・ツリー・リンク）なら、その対象を履歴に積む**（FR-051。4.75.0。[BUG-024](../bugs/2026-11-08-bug-024-state-screen-not-in-history.md)）。**v1.1.0 は確認画面（`confirm-large`）だけを積み**（IMP-314）、上限超過とレンダリングエラーの状態画面から `Alt+←` を押すと直前の文書を飛ばした。積むかどうかは上の表の「履歴」の列に従い、**経路の規則は変えない**（履歴・再読み込み・確認からは積まない）。**ツリールートも、状態画面の 3 種類とも上の表のとおり動かす**（ダイアログ・ドロップなら親ディレクトリへ。FR-010, FR-011, FR-030。4.76.0。利用者の判断。引数では、起動時に決めたまま動かさない。4.188.0）。**v1.1.0 は確認画面のときだけ移し、上限超過とレンダリングエラーでは移さなかった**——起動時の引数では移しており（IMP-193）、経路によって結果が違っていた。`Open anyway`（`openFromConfirm`）は確認のときに移し済みであり、二重に動かさない（IMP-314）。
- **履歴を変えたら（`Push`・`Step`・`Drop`。IMP-191。4.77.0 で `Remove` から直した）、錠を解いた後で `history:changed`（IMP-323）を送る。**
- **修飾の目印**（IMP-120）: `LoadOptions.TextRefs` は、**編集モードの間（`edit.On()`）で、直前の `showing` が真で、`session.SameFile(current.Path, 開くパス)` が真のとき**だけ真にする（同じ文書の再描画。4.75.0）。文書の切り替えでは編集モードが終わるため付けない（FR-140）。

**同じファイルかどうか**（[1.7](01-overview.md)）もこの処理の中で 1 度だけ判定し、`DocumentDTO.SameDocument`（IMP-302）として返す。判定は `session.SameFile`（IMP-191）で行う。

| 条件 | `SameDocument` |
| --- | --- |
| 読み込みに成功し、**直前の `showing` が真**で、`session.SameFile(直前の current.Path, 開いた文書のパス)` が真 | 真（**開き直し・再読み込み・更新検知・書き込みの後の読み直しのいずれも**） |
| それ以外（別のファイル、直前が状態画面や未表示だった） | 偽 |

- **直前が状態画面なら、同じファイルでも偽とする。** 状態画面へ移った時点で文書の切り替えが起きており（DSP-352, IMP-109 の `Left`）、引き継ぐ状態が残っていない。`current` は前の文書のまま残っているため、`current` だけを見ると真になってしまう。

**文書の版 `docSeq`**（IMP-190。4.116.0）もこの処理の中で決める。

| 結果 | `docSeq` |
| --- | --- |
| 読み込みに成功し、`SameDocument` が偽 | 1 増やす |
| 読み込みに成功し、`SameDocument` が真（開き直し・再読み込み・更新検知・書き込みの後の読み直し） | 変えない |
| 状態画面を出した | 1 増やす（画面の対象が変わる。**同じファイルの再描画で状態画面へ移ったときも増やす**——図の PNG 保存はそこで取りやめる。FR-123。4.116.0） |
| 表示を変えない失敗 | 変えない |

- `DocumentDTO.DocSeq`（IMP-302）に載せる。**`RefKey` で代えない**——`RefKey` は同じ文書の再描画でも変わるが、図の PNG 保存は同じ文書の再描画では続け、文書の切り替えでは取りやめる（FR-123, IMP-197）。

**同意の引き継ぎ**（FR-016）

- **読み込みの前に、`showing` が真で、`currentConfirmed` が真で、`session.SameFile(current.Path, 開くパス)` が真なら、`confirmed` を真にして読む。** 監視・再読み込み・書き込みの後の読み直し・同じファイルの開き直し（ツリーやドロップ）のいずれも同じに扱う。**確認して描画した 10 MB 超の文書で、保存や `F5` のたびに確認画面へ戻さないため**であり、**書き込みの直後の読み直しが `ErrNeedsConfirm` になって、裏で編集モードが終わるのに画面は編集モードのまま残る**ことを防ぐ（FR-140, FR-143）。
- 50 MB を超えれば `ErrTooLarge`（IMP-102）。状態画面を出した時点で `currentConfirmed` は偽になり、以後の読み直しは確認し直す。

**イベントの照合**（監視のイベントを受けたとき）

- **`ioMu` を取った後で、`showing` が真で、`session.SameFile(ev.Path, current.Path)` が真であることを確かめる。** 違えば何もしない（読み直さず、送らない）。`ioMu` を待つ間に別の文書を開く処理が済んでいると、古いイベントが後から届く。**確かめないと、表示中の B に対して A を開き直し、B の表示が A に戻る。** 削除のイベント（IMP-195）も同じ照合を通す。

**編集モードと取り消し履歴**（FR-140, FR-144）もこの処理の中で決める。**フロントエンドに判断させない**（IMP-300 の 2）。判断そのものは `document.EditSession`（IMP-109）が持ち、この処理は呼ぶだけにする。

| 結果 | 呼ぶもの |
| --- | --- |
| 読み込みに成功した | `a.edit.Loaded(doc, SameDocument)` |
| 状態画面を出した（`confirm-large` / `too-large` / `render-error`） | `a.edit.Left()` |
| 表示を変えない失敗（`not-found` など。上の `target` の表） | 呼ばない |

- **監視のイベント（`trigger` が `watch`）で読み直した内容が、表示中の `current.Digest` と同じで、かつ `edit.Deleted()` が偽なら、`document:changed` を送らない**（FR-014）。書き込み（IMP-195）の直後に届くイベントで、同じ再描画を繰り返さないためである。**このとき `current` を差し替えず、`edit.Loaded` も呼ばず、`openLocked` は `(nil, nil)` を返す**（呼び出し側は何も送らない）——差し替えると鍵（`RefKey`）だけが新しくなり、画面の目印と食い違って以後の指示がすべて `Stale` になる。**手動の再読み込み（FR-015。`trigger` が `reload`）は、同じでも送る。**
  - **送らないときも、監視だけは確かめる**（`Watch` を呼ぶ。IMP-140 の「監視の付け直し」。4.194.0。[BUG-135](../bugs/2026-12-27-bug-135-watch-lost-on-recreated-dir.md)）。ディレクトリが消えてすぐ（デバウンスの間）に同じ内容で戻ったときもここを通り、監視は終わっているためである。
  - **削除の印（`edit.Deleted()`）が立っていれば、同じ内容でも送り、`edit.Loaded` を呼ぶ。** 削除した後に同じ内容で戻る場合がある（`git checkout`、150 ms を超える削除と作成の保存）。送らないと、Go 側は削除の印が残って編集モードを二度と始められず、フロントエンドは `document:removed` で淡色にしたボタンとステータスの表示が戻らない。
- 返す `DocumentDTO` の `EditMode` / `Editable` / `EditSeq` / **`CommentRev`**（4.169.0）は、上の呼び出しの**後の**値（`edit.On()` / `edit.CanStart(current, true)` / `edit.Seq()` / **`edit.CommentRev()`**）とする。**`CommentRev` に前の値や 0 を載せると、コメントの書き込みがすべて `Stale` になり、知らせも無く失敗する**（4.171.0 で書き足した）。

### IMP-193: 起動シーケンス **MUST**

FR-012 / FR-013 / AR-080 を実装する。**判定部分の配置は `internal/session`**（IMP-012）。`main.go` はコマンドライン引数を渡すだけとし、探索の判断をここへ集約する。

```go
package session

// Startup は起動時に決定した表示対象とツリールートを表す。
type Startup struct {
    TreeRoot  string // 絶対パス
    Initial   string // 表示対象の絶対パス。なければ空文字
    Requested string // 引数で指定されたパスの絶対形。解決に失敗した場合も残す
}

// ResolveStartup は起動時の表示対象とツリールートを決定する。
// cwd と exeDir を引数で受け取ることで、テストから差し替えられる（UT-803）。
// treeRoot は --tree-root の値（4.186.0。無ければ空）。
func ResolveStartup(args []string, treeRoot, cwd, exeDir string) (Startup, error)

// ParseCascade は --cascade の値を 0〜MaxCascade に丸める（FR-012。4.186.0）。数として読めなければ 0。
func ParseCascade(value string) int

const MaxCascade = 20

// CascadeShift は、steps 段目のウィンドウを、中央から右下へずらす量を返す（UI-011。4.196.0。4.195.0 までの CascadeStep に代わる）。
// step は 1 段の大きさ、marginX / marginY は中央に置いたときの作業領域の左上からの余白（単位はどれも同じ）。
func CascadeShift(steps, step, marginX, marginY int) (x, y int)
```

`os.Getwd()` と `os.Executable()` の呼び出しは `main.go` 側で行い、結果を引数として渡す。**実行環境に依存する値を関数内で直接取得しない**（UT-035）。

1. `--version` / `--help` は Wails を起動する前に処理し、標準出力へ書いて終了する（FR-012）。

   > [!IMPORTANT]
   > **Windows では、標準出力へ書く前に親プロセスのコンソールへ繋ぎ直す必要がある。**
   > Wails が作る Windows の実行ファイルは GUI サブシステムであり、コンソールから
   > 起動されてもコンソールに接続されない（`GetStdHandle` が NULL を返す）。
   > そのまま書いても行き先がなく、利用者がターミナルで `MarkView --version` と
   > 打っても何も表示されない。`AttachConsole(ATTACH_PARENT_PROCESS)` を呼び、
   > `CONOUT$` を開き直してから出力する。実装は `console_windows.go` に置き、
   > Windows 以外は何もしない実装を `console_other.go` に置く（IMP-031）。
   >
   > ただし**標準出力がすでに有効な場合（リダイレクトやパイプ）は繋ぎ直さない。**
   > 繋ぎ直すと、リダイレクト先ではなくコンソールへ出力してしまう。
   > また、繋ぎ直すのは `--version` / `--help` / 未知のオプションを処理する経路に
   > 限る。ウィンドウを開く経路でコンソールを掴み続けると、起動元のターミナルを
   > 閉じられなくなる。
   >
   > **シェルはプロセスの終了を待たずにプロンプトを返す。** GUI サブシステムの
   > 実行ファイルに対する Windows の既定の挙動であり、出力はプロンプトが出た後に
   > 現れる。見え方は不格好だが、出力そのものは届いており、リダイレクトや
   > パイプで起動した場合はシェルが待つため終了コードも正しく取れる（E2E-102,
   > E2E-103, E2E-105 は CI で出力を捕捉して実行するため成立する）。
   > これを解消するにはコンソールサブシステムでビルドすることになるが、その場合は
   > エクスプローラからのダブルクリック起動（UC-01。本アプリの主たる使い方）で
   > 黒いコンソール窓が開いてしまう。**主たる使い方を優先し、この見え方を許容する。**
2. 引数にパスがある場合、ファイルなら「親ディレクトリ + そのファイル」、ディレクトリなら「そのディレクトリ + 直下の README」、**存在しない・読めない（`os.Stat` が失敗した）なら「カレントディレクトリ + なし」とし、エラーを返す**（`Requested` は残す。FR-012。4.105.0 で実物に合わせて書いた）。
3. 引数がない場合、以下の順で README（拡張子を除いた名前が `README` の Markdown。大文字小文字を区別しない）を探す（FR-013）。**探すのは Markdown のままである**（`mdfile.IsMarkdown`。図や画像のファイルを探さない。4.75.0）。
   1. `os.Getwd()`
   2. `os.Executable()` を `filepath.EvalSymlinks` で解決したディレクトリ
4. どちらにも見つからない場合、ツリールートをカレントディレクトリとし、表示対象なしとする。

**返すパスは、実物の綴りに直す**（`ActualPath`。IMP-025, IMP-191。4.144.0。BUG-075）。引数のパスは在ることを確かめた後に、カレントディレクトリと実行ファイルのディレクトリは README を探す前に直す。シェルによっては、カレントディレクトリにも打った綴りが残る。**確かめに失敗したときの `Requested` は、打たれた綴りのまま残す**（知らせに出す。FR-012）。

```go
// FindReadme はディレクトリ直下から README を探す。
// 完全一致 "README.md" を優先し、次に大文字小文字を無視した一致のうち
// 名前のバイト列の昇順で先頭のものを返す（FR-013。ファイルツリーの名前の比べ方（FR-038）ではない。
// 4.120.0。利用者の判断）。配置は internal/session。
func FindReadme(dir string) (string, bool)
```

**`--tree-root`・`--anchor`・`--cascade`**（FR-012, FR-054。4.186.0）

- 引数の解析（`parseArgs`）は `main.go` に置き、`--名前=値` の形だけを受け付ける。`=` の無い `--tree-root` は、知らないオプションと同じ（終了コード 2）。同じものを 2 度書いたら、後ろを使う。
- `--tree-root` は、`os.Stat` でディレクトリと確かめられたときだけ `Startup.TreeRoot` にする（実物の綴りに直す）。そうでなければ、無かったものとして上の 2〜4 の決まりに従う。表示対象の決め方（上の 2・3）は変えない。
- `--anchor` は `desktop` の起動の要求（`openRequest`）の `anchor` に入れ、リンクのアンカー（IMP-312）と同じ道を通す。先頭の `#` は、あれば 1 つだけ除く。表示対象がディレクトリや README のときも効く。
- `--cascade` は、`onStartup` の `WindowCenter` の直後に使う。**Windows だけで行う**（`desktop/cascade_windows.go`。ほかの OS は何もしない `cascade_other.go`）:
  1. `runtime.WindowGetPosition` で中央の位置を控え、`runtime.WindowSetPosition(0, 0)` の後にもう一度読む。Wails v2.15.0 の Windows の実装は、**読む値は画面の座標、書く値は作業領域の左上からの座標**なので、2 つの差が、中央に置いたときの余白になる
  2. 1 段の大きさは、32 に画面の拡大率（`ScreenGetAll` の `PhysicalSize` と `Size` の幅の比。取れなければ 1）を掛けた画素数とする
  3. `CascadeShift` の返した量を、余白に足した位置へ `WindowSetPosition` で置く。**縦と横を別々に数え、余白に入る段数（`margin / step`）を超えたら、その向きだけ 1 段目に戻る**（`((steps - 1) % 入る段数 + 1) * step`。1 段も入らなければ 0。4.196.0。利用者の判断）
- 渡された段数を `App.cascade` に控える（1 段目に戻した向きがあっても変えない。4.196.0）。**新しいウィンドウを開くたびに 1 ずつ増やした値を渡す**（`App.nextCascade`。同じウィンドウから続けて開いても重ならない）。20 を超えたら 1 に戻す。
- 段数が 0 のとき（ふつうの起動）は、位置を読み直さず、`WindowCenter` のままとする。
- **`--anchor` と `--cascade` の値は、`desktop.StartOptions`（`Anchor`・`Cascade`）として `desktop.NewApp` に渡す**（4.188.0）。`session.Startup` には入れない——`ResolveStartup` が決めるのは、開くものとツリールートだけである。

**設定は `main.go` が Wails の起動前に読む**（`config.Load`）。ウィンドウの初期サイズ（UI-110）が `wails.Run` のオプションとして必要であり、`App` の生成より先に確定していなければならないためである。**`WindowStartState` は指定しない。** 最大化状態は復元しないため、常に既定の `options.Normal` で開く（UI-111, UI-115）。`Load` はエラーを返さない。設定がない・壊れている場合も既定値で起動する（UI-113, IMP-151）。

**起動したウィンドウを画面に収める**（UI-011。4.105.0。[BUG-035](../bugs/2026-11-30-bug-035-window-fit-screen.md)）。`wails.Run` に渡す大きさ（初回の既定の 1280 × 860 か、保存した大きさ）は、画面より大きいことがある。**Wails v2.15.0 には作業領域（タスクバーなどを除いた領域）を得る API が無いため、画面の大きさ（論理ピクセル）に対して収める。** `onStartup`（`desktop/lifecycle.go`）で、`WindowCenter` の前に次を行う。

1. `runtime.ScreenGetAll` で画面の一覧を得て、プライマリの画面（`IsPrimary`）、無ければ現在の画面（`IsCurrent`）の論理ピクセルの大きさ（`Screen.Size`。`PhysicalSize` ではない）を使う。一覧が 1 つも返らない・どちらの画面も無い・大きさが 0 以下のときは、何もせずに 3 へ進む。**一覧と一緒にエラーが返っても、一覧があれば使う**（4.108.0）——Wails v2.15.0 の Windows の実装は、情報か DPI を得られなかったモニタを 0 の `Screen{}`（`IsPrimary` も `IsCurrent` も偽）として一覧に入れたうえでエラーを返す。エラーで諦めると、プライマリの画面が取れていても、ほかのモニタが 1 つ取れないだけで縮めない（rc.3 の実装の独立したレビューで見つけた）。取れなかったモニタは `IsPrimary` も `IsCurrent` も偽のため選ばれない。
2. `session.FitWindow(幅, 高さ, 画面の幅, 画面の高さ)` で、幅と高さをそれぞれ画面の 90 % 以下に縮める。変わったときだけ `runtime.WindowSetSize` で大きさを変える。
3. `runtime.WindowCenter` で中央へ置く（UI-011, UI-111）。

```go
// FitWindow は、ウィンドウの幅と高さを、それぞれ画面の 90 % 以下に縮めて返す（UI-011。4.105.0）。
// 90 % は切り捨てで求める。縮めた結果が最小（640 × 480。UI-011）を下回るなら最小とする。広げはしない。
// 画面の幅か高さが 0 以下なら、受け取った大きさをそのまま返す。配置は internal/session。
func FitWindow(w, h, screenW, screenH int) (int, int)
```

- **縮めるか・どこまで縮めるかの判断を `desktop` に置かない**（IMP-012）。`desktop` は画面の大きさを読み、結果を当てるだけにする。単体テストは UT-820 である。
- **最小の 640 × 480 は `session` の非公開の定数として持つ。** `internal/` 同士の依存は 2 系統に限られ（IMP-012）、`session` から `config.MinWindowW` / `MinWindowH`（IMP-153）を参照できない。値を変えるときは両方を見る（IMP-171 の `SamePath` と同じ扱い）。
- **初回の既定の大きさにも、保存した大きさにも当てる。** 保存した大きさは、大きな画面で使っていたときのものでありうる。
- **縮めたら、`WindowSetSize` を呼んだ後に、縮めた大きさを `mu` の内側で `App.cfg` の `WindowWidth` / `WindowHeight` に控える**（4.130.0。[BUG-049](../bugs/2026-12-13-bug-049-window-size-mutter-auto-maximize.md)）。以後は、ほかの大きさと同じく、`NoteWindowSize`・保存の予約・閉じるときに読んだ値で置き換わる（IMP-194）。`App.savedCfg` は起動時の値のままなので、`SaveChanges` は「変えた項目」として書く。縮めなければ何も変えない。
  - **4.129.0 までは「`App.cfg` に書かず、届いた `resize` から控える」としていた。** GNOME（mutter）は、開いた窓の面積が作業領域の 80 % を超えると直ちに最大化する（`auto-maximize`。既定で有効）。画面の 90 % まで縮めた窓は必ず当たり、最大化の間は `captureWindowState` が大きさを読まない（IMP-194）ため、縮めた大きさを控える機会が無かった——画面より大きい保存値が残り、起動のたびに同じことが起きた。**GNOME が最大化すること自体は受け入れる**（UI-011。利用者の判断）。
- **Linux では、`WindowSetSize` が GTK をメインスレッドの外から呼ぶ**（4.108.0）。Wails v2.15.0 の Linux の実装（`linux/window.go` の `SetSize`）は `gtk_window_resize` を呼び出し側の goroutine から直接呼び、`OnStartup` は別の goroutine で呼ばれる（`Center` や `Size` はメインスレッドへ回す）。Wails には外から使えるメインスレッドへの回し方が無いため、そのまま呼び、**L1 で落ちないことを E2E-312 の手順 9 と確認内容 8 で見る**（利用者の判断。C の層で落ちると `recover` では拾えない。FR-111）。縮めが働くのは、画面の 90 % を超える大きさのときだけである。
- **v1.0.0〜v1.2.0-rc.2 は収めていなかった**（UI-011 の「90 % に収まるサイズへ縮小する」が実装されていなかった。BUG-035）。

**Windows では WebView2 のユーザデータ領域をテンポラリへ寄せる**（AR-004, NFR-033）。`options.App` に次を渡す。

```go
// AR-004。この下に WebView2 が EBWebView を作る。
// 設定ファイル（IMP-152）と同じ %TEMP%\MarkView の下にまとめる
Windows: &windows.Options{
    WebviewUserDataPath: filepath.Join(os.TempDir(), "MarkView", "webview2"),
},
```

- **指定しないと `%APPDATA%\MarkView.exe` が使われる。** 既定値は go-webview2 が `filepath.Join(os.Getenv("AppData"), <実行ファイル名>)` で組み立てており、NFR-033 に反する。
- **環境変数では代替できない。** go-webview2 は環境生成の直前に `preventEnvAndRegistryOverrides` で `WEBVIEW2_USER_DATA_FOLDER` を自身の計算値へ上書きするため、外から与えた値もレジストリの設定も効かない。このオプションが唯一の手段である。
- パスは `config.Dir()`（IMP-152）を使わず `os.TempDir()` から直接組み立てる。`config.Dir()` はディレクトリを作成しエラーを返しうるが、ここは `wails.Run` のオプション値であり、失敗しても起動を止めてはならない（FR-012）。ディレクトリは WebView2 が自分で作る。
- Linux には対応するオプションが無い。`linux.Options` には渡さない（AR-004）。

**WebView の標準の右クリックメニューを出さない**（AR-060 の MUST, FR-063）。

- `options.App.EnableDefaultContextMenu` は**指定しない（`false` のまま）**。Wails v2.15.0 は、リリースビルドではこれが偽のとき、Windows では `AreDefaultContextMenusEnabled` を偽にし、Linux では WebKitGTK のメニューを抑止する。**`true` にしてはならない**——標準のメニューには「戻る」「再読み込み」「検証」が含まれる（AR-060）。
- **開発ビルド（`wails dev`、`-debug`）では、Wails はこの指定に関わらず標準のメニューを出す。** そのためフロントエンドは `contextmenu` を常に `preventDefault()` する（IMP-249）。**リリースビルドと開発ビルドで右クリックの振る舞いを変えない。**

> [!IMPORTANT]
> **指定したパスが使えないと、WebView2 の環境生成に失敗して `os.Exit(1)` する**（go-webview2 の `Embed` → `errorCallback`）。これは FR-111 が禁じる異常終了に当たるが、**指定しない場合も `%APPDATA%` が書けなければ同じ結果になる**ため、この変更が新たな失敗経路を作るわけではない。むしろ書き込み先が UI-112 と同じテンポラリに揃い、前提が 1 つ減る。

起動時の表示対象が読み込めない場合も、**ウィンドウは必ず開く**（FR-012）。エラーの種類に応じて `InitialStateDTO.StateKind` を設定し、状態画面を初期表示とする（IMP-303）。

| 起動時の事象 | `StateKind` | `Document` |
| --- | --- | --- |
| 正常に読み込めた | `""` | 文書 |
| 表示対象が見つからない | `"welcome"` | null |
| 10 MB 超（`ErrNeedsConfirm`） | `"confirm-large"` | null（`Error` にパスとサイズ） |
| 50 MB 超（`ErrTooLarge`） | `"too-large"` | null（同上） |
| 変換に失敗した | `"render-error"` | null（`Error` に内容） |
| 存在しない・読めないパス、**開けない種類のファイル**（FR-012。ツリールートは、**`os.Stat` が失敗したパス**（存在しない・途中のディレクトリを読めない）なら**カレントディレクトリ**（親ディレクトリも存在するとは限らない）、**`os.Stat` が通るファイル**（読む権限が無い・開けない種類）ならその親ディレクトリ。4.105.0 で実物（`session.ResolveStartup`）に合わせた。それまでは、どちらも親ディレクトリと書いていた）を指定された | `"welcome"` | null（加えてエラーをステータス表示。`not-found` / `permission` / `not-supported`） |

**`os.Stat` がどの失敗を返しても `welcome` とする**（4.141.0。[BUG-072](../bugs/2026-12-14-bug-072-startup-unusable-path.md)）。無ければ（`fs.ErrNotExist`）`not-found`、**それ以外はすべて `permission`**（`Cannot access: <パス>`。ツリールートを変えるときの `filetree.CanRead` の分け方（IMP-196）と同じ）で知らせる。**文書を開く経路の分類（分類できなければ `render-error`。IMP-315）を使わない**——まだ文書を開いておらず、画面の対象（`target`）も無い。`v1.2.0-rc.5` までは使っており、OS が受け付けない名前（W1 の `*.md` など）で「描画できなかった」の画面が出て、`F5` も「エディタで開く」も効かなかった。

`confirm-large` で起動した場合、`pendingConfirm`（IMP-190）にそのパスを、`pendingScroll` に先頭を設定し、`OpenConfirmed` を受け付けられる状態にする。

**`StateKind` が `welcome` 以外のとき、`target`（IMP-190）にもそのパスを設定する。** 起動直後に「エディタで開く」を押せる状態にするためであり、規則は IMP-192 と同一である（`showing` は偽、監視は張らない、`Error.DisplayPath` / `OutsideTree` / `TargetKind` を入れる）。`welcome` のときは空のままとする。

### IMP-194: 終了処理 **MUST**

- **書き込みの途中なら、終わるまで上限つきで待つ。** `OnShutdown` は `ioMu` を最大 2 秒待ってから（`TryLock` を短い間隔で試す）後の処理へ進む。待たずに終わると、`document.Replace`（IMP-107）の途中でプロセスが終わり、**一時ファイルが残りうる**（FR-143, NFR-031）。上限を設けるのは、読み込みと変換（大きな文書では秒単位）で終了を止めないためである。**図の PNG の書き込み（IMP-197）も同じく待つ**——`ioMu` を取れたら、**同じ 2 秒の残りの間** `pngMu` を `TryLock` で待つ（PNG の書き込みは `ioMu` を取らないため、`ioMu` だけを待つと、保存ダイアログを閉じた後の書き込みの途中で終わり、保存先に一時ファイルが残りうる。NFR-031, FR-123。4.117.0。利用者の判断）。取れた `pngMu` も解かずに持ったまま進む（その後の設定の保存で `mu` を取る。順序は `ioMu` → `pngMu` → `mu`。IMP-190）。**2 秒のうちに書き終わらない大きな PNG（約 261 MB まで。IMP-185）では、待たずに終わり、一時ファイルが残りうる**——終了を止めないことを優先する（表示中の文書の書き込みを待つ `ioMu` と同じ考え方。上限は利用者の判断で `ioMu` と同じにした）。**取れた `ioMu` は解かずに持ったまま後の処理へ進む**（4.67.0）——解くと、その直後に遅れて届いた書き込み（`SetTask` など）が始まり、その途中でプロセスが終わって一時ファイルが残りうる。`OnShutdown` の後にプロセスは終わるため、持ち続けて困る呼び出し元は無い。
- `watcher` を停止し、ゴルーチンを終了させる。
- `config.SaveChanges(App.savedCfg, App.cfg)` を呼び、成功したら `App.savedCfg` を `App.cfg` に置き換える（UI-114, UI-115, IMP-151。4.97.0。保存の予約も同じ）。**このインスタンスが変えた項目だけを書く**——終了したウィンドウが、他のウィンドウで後から変えたテーマを起動時の値へ巻き戻さない（[BUG-031](../bugs/2026-11-12-bug-031-theme-reset.md)）。失敗しても終了を妨げない。
- 履歴・表示中パスは保存しない（NFR-042）。

**ウィンドウのサイズは Go 側で取得する。** 値はフロントエンドから受け取らない（`ConfigDTO` に含まれない。IMP-303）ため、Wails のランタイムから読み出す。**読み出す契機は、保存の直前と、ウィンドウの大きさが変わったとき（`NoteWindowSize`。4.104.0）である**——保存の直前だけでは、大きさを変えてから最大化して閉じると、変えた大きさを一度も読まないまま終わる（[BUG-032](../bugs/2026-11-29-bug-032-window-size-maximized.md)）。最大化しているかどうかも同時に読むが、これは**保存しないと決めるための判定**であって、保存する値ではない（UI-111）。

> [!IMPORTANT]
> **取得は `OnBeforeClose` で行う。`OnShutdown` では取得できない。**
> `OnShutdown` が呼ばれる時点でウィンドウは既に破棄されており、
> `runtime.WindowGetSize` は DPI を 0 として除算し、**panic する**
> （Wails v2.15.0 / Windows で実測。`winc.ScaleToDefaultDPI`）。
> 終了のたびにアプリケーションが異常終了することになり、FR-111 に反する。
>
> 役割を次のように分ける。
>
> | 契機 | 行うこと |
> | --- | --- |
> | `OnStartup` | ウィンドウを画面に収めてから中央へ置く（IMP-193 の「起動したウィンドウを画面に収める」。4.105.0。[BUG-035](../bugs/2026-11-30-bug-035-window-fit-screen.md)）。**縮めたら、その場で `App.cfg` に控える**（届いた `resize` を待たない。4.130.0。[BUG-049](../bugs/2026-12-13-bug-049-window-size-mutter-auto-maximize.md)） |
> | `OnBeforeClose` | `captureWindowState` を呼んでから `closing` を立てる（以後の `captureWindowState` は何もしない。4.105.0）。`false` を返して閉じる操作を通す |
> | 保存の予約（UI-114 の 1 秒） | `captureWindowState` + `config.SaveChanges`。ウィンドウは生きている |
> | ウィンドウの大きさが変わった（フロントエンドの `resize` から `NoteWindowSize`。IMP-246。4.104.0） | `captureWindowState` のみ。**ディスクへは書かず、保存も予約しない**（UI-114 の例外。4.105.0。書くのは保存の予約と `OnShutdown`。4.104.0 は「上の 2 つと」と書いていたが、`OnBeforeClose` は書かない）。最大化・最小化している間と、`OnBeforeClose` の後は何もしない（`captureWindowState` の中で判定する） |
> | `OnShutdown` | 保存の予約を止め、`ioMu` と `pngMu` を合わせて上限つきで待ち（4.117.0）、`watcher` を閉じ、`config.SaveChanges`。**Wails のランタイムを呼ばない** |
>
> `captureWindowState` 自体にも `recover` を置く。ウィンドウの状態を読む API は
> ウィンドウの生存に依存しており、取りこぼしても保存は続けるべきである
> （FR-111, IMP-022）。**`OnBeforeClose` の後は読まない**——フロントエンドから遅れて届いた
> `NoteWindowSize` や保存の予約が、破棄されつつあるウィンドウのランタイムを呼ばないようにする（4.105.0）。

```go
// OnBeforeClose と、保存の予約と、NoteWindowSize（ウィンドウの大きさが変わったとき）から呼ぶ
func (a *App) captureWindowState() {
    defer recoverQuiet() // ウィンドウの状態を読む API はウィンドウの生存に依存する（FR-111, IMP-022）

    a.mu.Lock()
    ctx, closing := a.ctx, a.closing
    a.mu.Unlock()
    // 終了の処理を始めた後（OnBeforeClose の後）は読まない（4.105.0）
    if ctx == nil || closing {
        return
    }
    // 最大化中は画面いっぱいの値が、最小化中は最小化した窓の大きさが返るため、サイズを取り込まない。
    // 最大化・最小化していること自体は保存しない（UI-111, IMP-150。最小化は 4.105.0）
    if runtime.WindowIsMaximised(ctx) || runtime.WindowIsMinimised(ctx) {
        return
    }
    w, h := runtime.WindowGetSize(ctx) // Wails の呼び出しは錠の外で行う（IMP-192）

    // 状態の変更は mu の内側で行う（IMP-190。NoteWindowSize は UpdateConfig と同時に走りうる。4.105.0）
    a.mu.Lock()
    a.cfg.WindowWidth, a.cfg.WindowHeight = w, h
    a.mu.Unlock()
}
```

- 最大化状態で終了した場合、**そのときの画面いっぱいのサイズを保存しない。** 保存すると、次回のウィンドウが画面いっぱいの大きさで開く。幅と高さは最大化する前の値を保つ。**最大化する前の値は、大きさが変わるたびに `NoteWindowSize` で控えておく**（4.104.0。[BUG-032](../bugs/2026-11-29-bug-032-window-size-maximized.md)。v1.0.0〜v1.2.0-rc.2 は閉じるときと保存の予約でしか読まず、大きさを変えてから最大化して閉じると、変える前の大きさが残った）。**最大化状態そのものは保存しないため、次回は通常状態で開く**（UI-111, UI-115）。
- **最小化している間も大きさを取り込まない**（4.105.0）。最小化した窓の大きさは利用者が選んだ大きさではなく、最小（640 × 480）を下回れば次回の起動で既定値へ戻される（IMP-153）。最小化したまま閉じた場合も、最小化する前の値を保つ。
- ウィンドウ位置と最大化状態は保存しない。構造体にフィールドが存在しない（IMP-150, UI-111）。
- **ウィンドウの大きさも、他の項目と同じく変えたときだけ書く**（`SaveChanges`。4.97.0）。取り込んだ大きさが起動時（前回の保存）と同じなら、他のウィンドウが書いた大きさを残す。

### IMP-195: 編集モードの処理 **MUST**

FR-140〜FR-147 を実装する（コメントの FR-161 は IMP-199。4.169.0）。**バインドメソッドの入口は `desktop/editmode.go`、書き込みの手順（下の表の 1〜8）は `desktop/editwrite.go` に置く**（4.178.0。コメントの書き込み（IMP-199）と同じ関数を使う。戻り値の型への写し方だけが違う）**。ここに書くのは、錠を取ること、ファイルを読み書きする関数を呼ぶこと、イベントを送ることだけとする。** 状態と判断は `document.EditSession`（IMP-109）が持つ（IMP-012）。`editor.go`（外部エディタ。IMP-331）と混ぜない。

**編集モードの開始と終了**（`SetEditMode`。IMP-316）

- **`ioMu` を取る**（IMP-190）。取らないと、文書を開く処理が `edit` を決めてから `document:changed` を送るまでの間に割り込み、状態が食い違う。
- `mu` の内側で `current` と `showing`（IMP-190）を控える。
- 開始なら `a.edit.Start(current, showing)`、終了なら `a.edit.Stop()` を呼ぶ。**開始できなかった場合も失敗として通知しない**（ボタンは淡色のはずである）。
- **編集モードを始めたら（`Start` が編集モードでない状態から始めたとき）、表示中の文書が Markdown なら、同じ `ioMu` の内側で、修飾の目印付きで描き直す**（4.75.0。IMP-120。利用者の判断）。`openLocked`（`trigger: "reload"`）を呼び、`document:changed` を送る。**鍵は引き継がない**（FR-143。描き直しは自分の書き込みではない）。描き直しが届くまでの間に押したチェックボックスは `Stale` で戻る（通知しない）。**図のファイルでは描き直さない**——修飾の目印を付けない（FR-146 の対象外。IMP-126, IMP-127）ため、描き直しても図を描き直すだけである。読み直しに失敗したら、書き込みと同じく `error` イベントを送る（下記）。**図と数式も描き直しになる**（同じ文書の再描画。DSP-352）。
- **編集モードを終えても描き直さない**（利用者の判断）。描画に残った修飾の目印は、次の再描画で消える。**フロントエンドは編集モードでない間は修飾の操作を出さず（IMP-265）、Go 側も編集モードでない指示を拒む**（IMP-109 の 1）ため、残っていても使われない。
- `EditModeDTO{On: a.edit.On(), Seq: a.edit.Seq()}` を返す。描き直した `document:changed` との到着順は決まっていない（IMP-260 が `Seq` で扱う）。

**書き込み**（`SetTask` / `SetCell` / `SetCode` / `ApplyFormat` / `UndoEdit` / `RedoEdit`。IMP-316）

処理の順序を固定する。**全体を `ioMu` で包む**（IMP-190）。番号は IMP-109 の判断の番号と揃えている。

| # | 処理 | 当てはまらないとき |
| --- | --- | --- |
| 1, 2 | `mu` の内側で `current` と `showing` と `cfg.CommentsVisible`（4.169.0）を控え、`a.edit.Check(current, showing, shown, op)` を呼ぶ（IMP-109） | `ErrStale` なら `Stale` を返す（何もしない） |
| 3 | 実体のパス（`filepath.EvalSymlinks`）を求め、`os.Stat` の大きさが `document.MaxSize` 以下なら `os.ReadFile` で読む | 解決・読み込みの失敗は `edit-failed`。**`MaxSize` を超えていれば読まずに `ErrChanged` として 4 へ進む**（把握している内容は `MaxSize` 以下で読み込んだものであり、一致しえない） |
| 4, 5 | `a.edit.Plan(a.renderer, raw, current.Kind, op)` を呼ぶ（IMP-109） | **`ErrChanged` なら `edit-conflict`。** 書き込まず、**`a.edit.Discard()` を呼んでから**、`openLocked`（`trigger: "reload"`）で読み直して `document:changed` を送る。取り消し履歴は、読み直しに成功すれば `edit.Loaded` が作り直す（FR-143, FR-144）。**読み直しに失敗したら `error` イベント（`ErrorDTO`）を送る**（下記）。`ErrStale` なら `Stale`。**`ErrNotEditable` なら `edit-failed`**（パスを添える。不正なバイト列・位置の食い違い）。**`ErrRejected` なら `edit-rejected`、`ErrLocked` なら `code-locked`、`ErrCannotFormat` なら `format-rejected`**（4.75.0。確かめで拒んだ。IMP-106, IMP-122, IMP-124）。`changed` が偽なら `Changed: false`（何も書かない） |
| 6 | `Change.Apply`（4.169.0。IMP-106）で新しい内容を作り、**3 で解決した実体のパス**を `document.Replace` に渡して書き込む | `edit-failed`（パスを添える）。**`Commit` を呼ばない**（履歴を動かさない）。`Change.Apply` の `ErrChanged` は 4 と同じく `edit-conflict` として扱う |
| 7 | `a.edit.Commit(op, entry, newContent)` を呼ぶ（IMP-109）。`Plan` が `widened` を返していたら、戻り値の `Notice` を `format-widened` にする（FR-146。警告） | — |
| 8 | **監視のイベントを待たずに `openLocked`（`trigger: "edit"`、`refKey: current.RefKey`、`expectDigest: sha256(newContent)`）を呼び、`document:changed` を送る**（FR-014, AR-061）。**内容が書き込んだものと一致すれば鍵を引き継ぐ**（IMP-102, FR-143）。同意は IMP-192 の規則で引き継ぐ（FR-016） | 書き込みは成功として返す。**読み直しに失敗したら `error` イベント（`ErrorDTO`）を送る**（下記） |

- **取り消しとやり直しで、取り出した `Entry` がコメントだけの操作で、本文の行番号が動かないもの（`Comment` が真で `Reflow` が偽。FR-161）だったときは、8 を行わない**（4.169.0。`Reflow` は 4.170.0。真なら 8 を行い、`document:changed` で一覧も届く）。本文が変わらないため、IMP-199 の手順 8 と同じく `current` の要約と一覧だけを合わせ、戻り値の `Comments`（IMP-316）に載せて返す。**編集モードでないときに取り消せるのは、`Comment` が真のものだけである**（FR-144）。
- **読み直し（4 と 8）に失敗したら、監視のイベントと同じく `error` イベントで `ErrorDTO` を送る**（IMP-320）。状態画面になる失敗（しきい値をまたいだ・50 MB を超えた・変換に失敗した）では、`openLocked` が `edit.Left()` と `target` の書き換えと監視の解除を済ませており（IMP-192）、**送らないと Go 側だけが状態画面へ移り、画面は編集モードのまま残る**（以後の指示はすべて `Stale` で黙って戻り、セルは `.cell-pending` のまま残る。IMP-262）。表示を変えない失敗（削除・権限）では、フロントエンドはステータスに出すだけでよい。
- **3 で解決した実体のパスを 6 に渡す。** `Replace` の 1（IMP-107）で改めて解決すると、その間にリンク先が変わった場合に、読んだファイルと書くファイルが食い違う。
- **1 と 2 を省かない。** フロントエンドは見た目を先に変えてから呼ぶ（IMP-261, IMP-262）ため、呼び出しは描画より遅れて届きうる。**その間にドロップなどで文書が切り替わっていると、`current` は既に別の文書を指している**——鍵の照合がそれを止める（FR-143）。
- **`Stale` は失敗として通知しない**（FR-143 の「拒んだことは通知しない」）。フロントエンドは見た目を戻すだけにする。
- **4 と 8 は、1〜7 と同じ `ioMu` の内側で `openLocked` を呼ぶ。** 錠を解いてから読み直すと、その間に次の書き込みが入り、自分の書き込みを外部の変更と取り違える（FR-143）。**`open` を呼ばない**——`ioMu` を二重に取って止まる（IMP-190）。
- **4 と 5 の構文解析（`Plan`）は `mu` の外で行う。** 50 MB の文書でも、その間ほかのバインドメソッドを止めない（IMP-192 と同じ考え方）。
- **書き込みの呼び出しの戻り値に `DocumentDTO` を載せない**（AR-061）。表示は 8 の `document:changed` だけで届く。**戻り値とイベントの到着順は決まっていない**ため、フロントエンドはどちらが先でも成り立つように書く（IMP-261）。

**セルとコードブロックのソースの取得**（`GetCellSource` / `GetCodeSource`。IMP-316）

- 書き込みの 1〜3 と同じ手順を踏み（`ioMu` の内側）、`a.edit.CellSource(a.renderer, raw, ref)`（コードブロックと図は `a.edit.CodeSource(a.renderer, raw, current.Kind, ref)`）の結果を返す。`ErrChanged` なら `edit-conflict` として 4 と同じ処理をする。**編集欄を開く前に食い違いに気づかせる**ためである。`ErrStale` なら `Stale` を返す。**`ErrLocked` なら `code-locked` を返す**（編集欄を開かず、警告を出す。FR-145）。
- **3 の解決・読み込みの失敗は `Stale` を真で返し、通知しない。** `edit-failed` の文言は「Failed to save: <path>」であり、保存していない操作には合わない（IMP-310 の `GetCellSource` の回復したパニックと同じ扱い）。編集欄が開かないだけで済み、ファイルの削除や権限の変化は監視と次の書き込みが伝える。

**削除**

- 監視が `Removed` を送ったとき、**`ioMu` を取って**、IMP-192 の「イベントの照合」（`showing` と `session.SameFile(ev.Path, current.Path)`）を通ったときだけ `a.edit.Removed()` を呼び、`document:removed`（IMP-320）を送る（IMP-109）。編集モードは終わり、次に読み込めるまで開始できない。**編集欄を入力ごと残し、閉じた時点で編集モードの表示を解くのはフロントエンドである**（FR-140。IMP-264）。その間の確定はフロントエンドが Go へ送らずに拒む（`edit-removed`）。送っても、Go 側は編集モードでないため `Stale` で拒む（IMP-109 の 1）。**照合しないと、`ioMu` を待つ間に開いた別の文書 B に対して削除の印を立て、B で編集を始められなくなる。**

**状態を変える経路**

- `edit` を変えるのは、上の `SetEditMode`・書き込み・削除と、コメントの書き込み（IMP-199。4.169.0）と、文書を開く処理（IMP-192 の `edit.Loaded` / `edit.Left`）だけとする。**いずれも `ioMu` の内側である。**

**編集欄が開いている間の操作**（FR-140 の表。4.75.0）

- **拒む・保留するの判断はフロントエンドが行う**（IMP-264）。編集欄はフロントエンドにしか無い。**拒む操作は Go を呼ばない**（文書の切り替え・同じファイルの開き直し・再読み込み・他の書き込み・**コメントの操作**（4.169.0）・編集モードの終了・表の並べ替え・`GitHub view` の切り替えと、**コメントの入力欄が開いている間の、編集モードの開始とコメントペインを隠す操作**）。
- **例外はドロップである。** Linux ではドロップが JavaScript を通らずに Go へ届く（IMP-313）ため、フロントエンドは止められない。**フロントエンドは編集欄を開いたら `SetEditBoxOpen(true)`、閉じたら `false` を呼び（IMP-310）、Go 側は `editBoxOpen`（IMP-190）が真の間に届いたドロップを開かずに拒む**（`error` イベントで `edit-busy` を送る。FR-140）。この値は書き込みの判断には使わない。
- **外部の更新による再描画の保留も、フロントエンドが行う。** Go 側は今どおり読み直して `document:changed` を送り、取り消し履歴を扱う（IMP-109 の `Loaded`）。フロントエンドは、届いた描画を画面へ当てずに控える（IMP-264, IMP-321）。保留の間の確定は、フロントエンドが Go へ送らずに拒む（`edit-held`）。送っても、鍵が新しくなっているため Go 側は `Stale` で拒む（FR-143）——**安全は Go 側の照合が保ち、フロントエンドの判断は知らせ方を決める。**

> [!IMPORTANT]
> **書き込みの判断をフロントエンドの状態に委ねない。** フロントエンドの `state.editMode`（IMP-210）は写しであり、ボタンの見た目のためにある。**Go 側が編集モードを持ち、書き込みのたびに確かめる**（IMP-109 の `Check`）。フロントエンドの不具合で編集モードの外から呼ばれても、ファイルは書き換わらない（FR-140）。

### IMP-196: ファイルツリーの操作 **MUST**

FR-030 / FR-032 / FR-033 / FR-036 / FR-037 / NFR-035 / AR-062 を実装する（4.75.0。`CopyTreeRelativePath` は 4.101.0）。バインドメソッドの入口は `desktop/tree.go` に置く。**検査の判断は `filetree.Check`（IMP-135）が持ち、ここは錠を取り、検査を呼び、結果を起動・クリップボード・ツリールートの変更へ渡すだけにする**（IMP-012）。

| メソッド（IMP-310） | 検査（`filetree.Check` の `want`） | 通ったら | 戻り値 |
| --- | --- | --- | --- |
| `OpenFromTree(path)` | `WantOpenable` | `open(openFromTree)`（IMP-192） | `OpenResultDTO` |
| `ReadDir(path)` | `WantDir`。ツリールートそのものも可。**`path` が空文字ならツリールートを読む**（検査の前に `App.treeRoot` に置き換える。ツリールートが未確定なら空の一覧。IMP-310） | `filetree.ReadDir(path, show, sort)` | `([]TreeNodeDTO, error)` |
| `ListEditorsForTree(path)` | `WantText` | `editorTarget` に控え、`ListEditors` と同じ一覧を返す | `EditorListDTO` |
| `OpenInNewWindow(path)`（4.186.0） | `WantOpenable` | いまのツリールートを添えて `opener.OpenNewWindow`（IMP-174, FR-054） | `TreeActionDTO` |
| `OpenInFileManager(path)` | `WantDir`。ツリールートそのものも可 | `opener.OpenDir(path)`（IMP-173） | `TreeActionDTO` |
| `OpenContainingFolder(path)` | `WantOpenable` | `opener.OpenDir(filepath.Dir(path))` | `TreeActionDTO` |
| `SetTreeRoot(path)` | `WantDir`（ツリールートそのものは受け付けない） | ツリールートを変える（下記） | `TreeActionDTO` |
| `SetTreeRootUp()` | **パスを受け取らない。** いまのツリールートの親を Go 側で求める | 同上 | `TreeActionDTO` |
| `CanSetTreeRootUp()` | パスを受け取らない | いまのツリールートに親があるか（根でないか）を返す。メニューの `Set parent as tree root` と「上へ」のボタンの淡色に使う（UI-032, UI-035。IMP-270, IMP-273） | `bool` |
| `CopyTreePath(path)` | `WantAny`。ツリールートそのものも可 | 絶対パスをクリップボードへ（`CopyToClipboard` と同じ経路。AR-062）。メニューの `Copy absolute path` | `TreeActionDTO` |
| `CopyTreeRelativePath(path)` | `WantAny`。**ツリールートそのものは受け付けない**（ツリールートの名前の行には項目が無い。UI-032） | `session.DisplayPath(ツリールート, path)`（IMP-191）で求めたツリールートからの相対パスをクリップボードへ（同じ経路）。メニューの `Copy relative path`（4.101.0） | `TreeActionDTO` |

- **`show`（IMP-134）は `App.cfg` の `TreeShowDiagrams` / `TreeShowImages` から作る。** ツリールートは `App.treeRoot`。どちらも `mu` の内側で読み、検査・読み込み・起動は `mu` の外で行う。
- **検査の結果の扱い**: `ErrNotInTree` は何もしない（`OpenResultDTO` と `TreeActionDTO` は空、**`ReadDir` は空の一覧と `nil`**、`ListEditorsForTree` は一覧を空で返し、フロントエンドはウィンドウを出さない）。**`ErrMissing` は `not-found`**（パスを添える。FR-036, FR-110）。**`ReadDir` は種別を返さない**（IMP-308）ため、`ErrMissing` とほかの失敗は Go の `error` として返し、`ErrMissing` の文言を `File not found: <path>` とする（フロントエンドはそのまま出す。4.76.0）。**`ErrNotInTree` を `error` で返さない**（4.105.0。[BUG-040](../bugs/2026-11-30-bug-040-readdir-not-in-tree.md)）——フロントエンドは `ReadDir` の `error` の文言をそのままステータスに出す（IMP-308）ため、Go の内部の文言（`...: path is not shown in the tree`）が出る。v1.2.0-rc.2 までの実装は返しており、4.104.0 までの本項も「空の一覧とエラー」と書いていた。`ErrNotInTree` はツリーから操作する限りほぼ起きない（展開の途中でツリールートが変わったときなど、競合でだけ起きる）。**`Check` がほかの失敗（権限が無い等）を返したら `permission`**（`Cannot access: <path>`。v1.1.0 の `OpenFromTree` と同じ文言。4.76.0）。
- **`OpenFromTree` も検査を通す**（4.75.0）。v1.1.0 は検査せず、`document.Load` が Markdown 以外を拒むことで足りていた。開けるファイルが 3 種類になり、**ツリーに出していない種類（フィルターで隠した画像など）をツリーの経路で開かない**ためである（FR-033）。
- **`ReadDir` も検査を通す。** 展開は読むだけで何も起動しないが、ツリーに出していないディレクトリ（`.git` など）の中身をフロントエンドへ返さない（FR-036。利用者の判断。実現性検討の表の 69）。
- **`OpenContainingFolder` は、ファイルの親ディレクトリを開く。** 親はツリールートそのものでもよい（FR-036）。ファイルを選んだ状態にはしない（IMP-173）。
- **`OpenInNewWindow` は、文書・履歴・`target`・編集モードに触らない**（4.186.0。FR-054）。編集欄が開いていても拒まない。起動の失敗は `new-window-failed`（IMP-315）、`ErrMissing` は `not-found`。**検査と起動の間にファイルが消えたとき（`opener.ErrNotFound`。IMP-174）も `not-found` とする**（4.188.0。利用者から見れば同じことである）。
- **ファイルマネージャの起動の失敗**（`opener.ErrNotFound` / `opener.ErrNotDir` / 起動できない）は `open-failed`（IMP-315）としてステータスに出す。
- **`CopyTreePath` / `CopyTreeRelativePath` の失敗は `clipboard`**（IMP-315）。成功は知らせない（UI-060。情報を出すのは、エディタの起動と、図の PNG の保存とその準備の途中と、コメントのまとめ直し・すべて削除（4.170.0）だけである）。パスの文字列はフロントエンドも持っているが、**ツリーからパスを受け取る操作はすべて同じ検査を通す**（FR-036。ファイルが消えていれば `not-found` を出す）。
- **`CopyTreeRelativePath` は、ツリールートを `mu` の内側で 1 回だけ読み、検査と相対化の両方にその値を使う**（4.101.0）。別々に読むと、間にツリールートが変わったとき、検査を通したのと違うルートから相対化する。**相対化はフロントエンドで行わない**（IMP-300 の 2）。`DisplayPath` が `outside` を返したら（検査を通ったパスでは起きない）何もしない——絶対パスをコピーしない。
- **ツリールートを変える**（`SetTreeRoot` / `SetTreeRootUp`。FR-030）:
  - **戻り値の表示用パスは、ステータス領域だけでなく、ツリーの強調と経路の展開にも使われる**（IMP-270, IMP-317。4.130.0。[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）。
  - `SetTreeRootUp` は `filepath.Dir(treeRoot)` を新しいルートとする。**ファイルシステムの根・ドライブの根・共有の根（`filepath.Dir` が自分自身を返す）では何もしない**（メニューの項目とボタンは淡色。UI-032, UI-035）。
  - **新しいルートを読めることを、`App.treeRoot` を変える前に確かめる**（FR-039。4.131.0。`SetTreeRoot` にも当てる）。`filetree.CanRead(dir)` が、ディレクトリを開いて 1 件だけ列挙してみる（全部は読まない。下の一覧の読み込みと二重にしないため）。**失敗したらツリールートを変えず**、無い（`fs.ErrNotExist`）・ディレクトリでない（`filetree.ErrNotDir`）なら `not-found`、**それ以外の失敗（権限が無い・入出力の誤りなど）はすべて `permission`** を `TreeActionDTO.Error` に入れて返す（`Root` は空のまま。上の `Check` の失敗の扱いと同じ形。FR-039 の「理由を出す」を、どの失敗でも満たす。4.132.0 で書き分けた）。**4.130.0 までは先に変えており、読めないディレクトリへ上がるとツリーが空になり、親が無いときは黙って何もしなかった。**
  - **表示中の文書・表示履歴・編集モード・監視・`target` は変えない**（文書の切り替えではない。FR-030）。ツリールートの比較は `session.SamePath`（IMP-191）で行い、同じなら何もしない。
  - 戻り値の `TreeActionDTO` に、新しいルートと、**画面の対象の表示用パス**（`session.DisplayPath(新しいルート, target)`。FR-052）を載せる。フロントエンドはツリーを読み直し、ステータス領域のパスを差し替える（IMP-270）。**パスを自分で相対化しない**（IMP-300 の 2）。
  - **`tree:root-changed` は送らない。** 呼び出したフロントエンドが戻り値で更新する（AR-061）。
  - ツリールートは保存しない（NFR-042）。
- **`ListEditorsForTree` は、`ListEditors`（IMP-310）と同じ一覧に、開くファイルの名前（`EditorListDTO.FileName`。IMP-309）を載せて返す。** `OpenInEditor` は `editorTarget` を開く（IMP-171）。**エディタで開くのは文字のファイルだけ**であり（`WantText`。FR-036）、画像はここで拒まれる。
- **並び順も `App.cfg` から作って渡す**（`treeSort()`。`TreeSortKey` と `TreeSortDesc` から `filetree.Sort` を作る。FR-038。4.116.0）。`treeShow()` と同じく、**フロントエンドから並び順を引数で受け取らない**。並べ替えの枚で変えた値は設定（`UpdateConfig`。IMP-303）として届いてすぐ `App.cfg` に写り、その後の `ReadDir` から効く（フロントエンドは `saveConfig` の応答を待ってから読み直す。IMP-272）。
- **`ReadDir` の戻り値（`TreeNodeDTO`。IMP-304）に、項目の作成日時と更新日時（IMP-130）が載る**（4.116.0。項目のツールチップ。UI-034）。
- 各メソッドの入口で `recover` する（IMP-022）。`OpenFromTree` で回復したパニックは IMP-310 の文書を開くメソッドと同じに扱い、`ListEditorsForTree` はエディタのメソッドと同じく `editor-failed` とし、その他は通知しない（何もしなかったものとする）。**ただし `ReadDir` は Go の `error` を返す（IMP-308）ため、回復したパニックも `error` として返す**——フロントエンドはステータスに出して展開しない（空の一覧で展開すると、中身の無いディレクトリに見える。4.89.0。利用者の判断。v1.1.0 からの振る舞い）。

### IMP-197: 図の PNG 保存の処理 **MUST**

FR-123 / NFR-030 / NFR-031 / NFR-033 / NFR-042 を実装する（4.116.0）。配置は `desktop/png.go`。**判断は `internal/pngsave`（IMP-185, IMP-186。名前・確かめ・書き込み方の `Plan`）・`internal/document`（IMP-107）・`internal/session`（`SameFile`。IMP-191）にあり、ここはファイルシステムの問い合わせ（`os.Lstat`）と呼び出しと Wails の保存ダイアログだけにする**（IMP-012, UT-002。`desktop` で組み合わせるのは利用者の判断）。

```go
// SaveDiagramPNG は、フロントエンドが作った図の PNG を、OS の保存ダイアログで選んだ場所へ保存する（FR-123）。
// docSeq は画像を作った文書の版（DocumentDTO.DocSeq）、kind は "mermaid" / "plantuml" / "wavedrom"（最後は 4.131.0）、
// number は目印の番号（0 起点）、data は PNG の base64（data: の接頭辞なし）。
// **保存先のパスを受け取らず、返さない**（返すのはベース名だけ）。
func (a *App) SaveDiagramPNG(docSeq uint64, kind string, number int, data string) SavePNGResultDTO
```

| # | 処理 | 結果 |
| --- | --- | --- |
| 1 | `mu` の下で、`docSeq` が `App.docSeq` と同じで、`showing` が真であることを確かめる | 違えば `Canceled`（知らせない） |
| 2 | `pngsave.ValidKind(kind)` と `number >= 0` を確かめる | だめなら `png-invalid` |
| 3 | **`len(data)` が `pngsave.MaxBase64Len`（IMP-185）以下であることを確かめてから**、base64（`StdEncoding`）として復号し、`pngsave.Check`（IMP-185） | 長すぎる・だめなら `png-invalid`（復号の前に長さで止め、復号に使うメモリを縛る。NFR-020） |
| 4 | `mu` の下で、**1 と同じことをもう一度確かめ**（2・3 は `mu` の外で行い、その間に文書が切り替わりうる）、`target` を控え、そのディレクトリ（初めのディレクトリ）と `pngsave.DefaultName(filepath.Base(target), kind, number, current の種類が Mermaid ファイルか WaveDrom ファイル)`（初めのファイル名。IMP-186）を決める | 違えば `Canceled`（切り替わった後の文書のディレクトリと名前でダイアログを出さない） |
| 5 | `png:dialog`（IMP-320。**受け取った `docSeq` を運ぶ**。4.117.0）を送ってから、`runtime.SaveFileDialog` を呼ぶ（`DefaultDirectory`・`DefaultFilename`・`Filters` は PNG の 1 つだけ（`*.png`）・`CanCreateDirectories` は真）。**`DefaultDirectory` には `session.DialogDir(初めのディレクトリ)`（IMP-198）を渡す**——ディレクトリが無ければ空になり、OS の既定から始まる（4.130.0。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)。4.129.0 までは「無ければ空にする」とだけ書き、`os.Stat` で確かめていたため、ジャンクションとシンボリックリンクで保存ダイアログが出なかった） | エラーは `dialog-failed`（4.130.0。4.129.0 までは `png-failed` とし、書いてもいないのに「書き込めなかった」と知らせていた）、空文字（取り消し）は `Canceled` |
| 6 | `mu` の下で、1 と同じことをもう一度確かめる | 違えば `Canceled`。**書かない**（初めの名前とディレクトリが、切り替わる前の文書のものだったため。FR-123） |
| 7 | `pngsave.EnsureExt(path)`（IMP-186）で `.png` を足したか（`added`）を得る | — |
| 8 | `session.SameFile(path, 4 で控えた target)` | 真なら `png-same-file`（表示中の文書そのものへは保存しない。FR-123） |
| 9 | `os.Lstat(path)` で何かあるか（`exists`）を得て、**`pngsave.Plan(added, exists)`（IMP-186）に書き込み方を決めさせる**。**`pngMu` を取って**（IMP-190。4.117.0）、`ActionReplace` なら `document.Replace(path, png)`、`ActionCreate` なら `document.Create(path, png)`（IMP-107）を呼び、解く | `pngsave.ErrExists`（足した名前が既にある。保存ダイアログの上書きの確認を通っていない。FR-123）と `document.ErrExists` は `png-exists`、`document.ErrPermission` は `png-permission`、それ以外は `png-failed` |
| 10 | 成功 | `Saved` と `Name`（`filepath.Base(path)`） |

- **`ioMu` を取らない**（表示中の文書の読み書きではない）。**書き込み（9）の間だけ `pngMu` を取る**——終了処理（IMP-194）が書き込みの終わりを待てるようにするためで、ほかの処理はこの錠を取らない（4.117.0。利用者の判断）。`mu` は 1・4・6 で短く取るだけで（読むのは `docSeq`・`showing`・`target`・表示中の文書の種類。設定は読まない）、**保存ダイアログを出している間と書き込みの間は持たない**（ダイアログは利用者が閉じるまで戻らない。IMP-024）。
- **`docSeq`（IMP-190, IMP-192）で比べ、`RefKey` では比べない**——`RefKey` は同じ文書の再描画でも変わるが、FR-123 は同じ文書の再描画では保存を続ける（作り始めた画像のまま）。**保存の途中に文書が切り替われば取りやめる**（1・4・6。知らせを出さない）。**同じ文書の再描画で状態画面へ移ったときも取りやめる**——状態画面へ移ると `docSeq` が増え（IMP-192）、`showing` も偽になる（FR-123。4.116.0。利用者の判断）。画像を作っている間の切り替えはフロントエンドもやめる（IMP-254）が、base64 を渡す間にも切り替わりうるため、Go 側で比べる（大きな図は渡すのに数秒かかる。実現性検討の 5.7）。
- **保存は 1 つずつ**——フロントエンドは保存の途中、すべての図の保存のボタンを押せなくする（FR-123, IMP-254）。Go 側は重なりを錠で拒まない。**文書の切り替えで取りやめた保存は、フロントエンドが結果を待たずに次の保存を始めてよい**（IMP-310, IMP-254。4.117.0。利用者の判断）ため、取りやめた呼び出しと新しい呼び出しが重なりうる——取りやめた方は 1・4・6 のどれかで `Canceled` になり、その `png:dialog` は運ぶ `docSeq` でフロントエンドが見分ける（IMP-320）。**ほかのダイアログと重なって出ても**（`Preparing the PNG...` の間に `Ctrl+O` でファイル選択ダイアログを開くなど。Wails はダイアログを UI スレッドに積む）、**閉じた後の `docSeq` の確かめ（6）で、切り替わった文書のための保存は書き込まずに止まる**（4.116.0 の独立したレビューで、「保存ダイアログはウィンドウに 1 つしか出ない」という確かめていない前提を外した。Claude の案）。
- **上書きの確認は OS の保存ダイアログに任せる**（Windows も GTK も、既にあるファイルを選ぶと確かめる。実現性検討の付録 A.5。GTK の確認は試作で利用者が実機で確かめた。Windows は rc の手動テストで見る）。**Windows のダイアログはフィルターの拡張子を既定の拡張子として名前に足し、足した名前でも確かめるが、GTK は足さない**（Wails v2.15.0）。7 で足した名前は確認を通っていない（FR-123。9 の `Plan` が `pngsave.ErrExists` を返す）。
- 既にあるファイルを置き換えるときは `Replace`（IMP-107）の規則による——**読み取り専用は置き換えない**、**シンボリックリンクはリンク先の実体を置き換える**、**権限は元のまま**。新しいファイルは `Create`（IMP-107）で作り、**権限は `0666` から umask を引いたもの**とする（Linux。FR-123）。どちらも一時ファイルを残さない（NFR-031）。
- **保存先のパスをディスクに書かず、ログにも出さない**（NFR-042。`applog` にも書かない）。設定に残すのは倍率と背景だけで、フロントエンドが枚で選んだその場で `UpdateConfig` で送る（IMP-150, UI-110）。**OS の保存ダイアログが自分で記録する履歴（Windows のレジストリの `ComDlg32` の、アプリごとに最後に使ったディレクトリなど）は NFR-033 / NFR-042 の例外**であり、止める手段は無い（Wails v2.15.0。FR-123）。
- 入口で `recover` する（IMP-022）。回復したパニックは `png-failed` とする（IMP-310, IMP-315）。
- **どの終わり方でも、結果を返した後に Go が使い終えたメモリを OS へ返す**（`time.AfterFunc(1 秒, debug.FreeOSMemory)` を `defer` で予約する。`recover` より先に登録し、パニックでも呼ぶ。NFR-020 の例外の「保存を終えたら元に戻ること」。4.126.0。利用者の判断）。受け取った base64 と復号したバイト列は、保存を終えると Go のゴミになるが、手元で何もしていない間は GC が走らず、W1 で 6,209 万画素の図の保存の後 180 秒たっても Go のプロセスが 60 → 127 MB のままだった（直した後は 10 秒で 89 MB）。**戻る前に呼ばない**——Wails が引数の文字列とメッセージを手放すのは、バインドメソッドが戻って応答を送った後である。別のゴルーチンで呼ぶため、結果を返すのは遅れない。残る約 30 MB は Go のヒープの外（WebView2 から受け取ったメッセージのネイティブのメモリと見立てる）で、Go からは返せない（NFR-020 に書いた）。
- 戻り値は `SavePNGResultDTO`（IMP-318）、エラーの種類と文言は IMP-315、呼び出しの流れは IMP-333。

### IMP-198: ファイルのダイアログの初めのディレクトリ **MUST**

FR-010 / FR-123 を実装する（4.130.0。[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）。**ファイル選択ダイアログと保存ダイアログの両方が、この 1 つの関数を通す。** 配置は `internal/session`（判断を `desktop` に置かない。IMP-012）。

```go
package session

// DialogDir は、OS のファイルのダイアログに初めのディレクトリとして渡す値を返す（FR-010, FR-123）。
// ディレクトリが無ければ空文字を返し、初めの場所を OS の既定に任せる。
// ディレクトリがあれば、末尾に区切り文字を付けて返す。
func DialogDir(dir string) string
```

| `dir` | 返すもの |
| --- | --- |
| 空文字（ツリールートが未確定） | 空文字 |
| `os.Stat` が失敗する・ディレクトリでない | 空文字 |
| ディレクトリ（**シンボリックリンクとジャンクションを含む**） | 末尾に OS の区切り文字を付けたもの。**既に付いていれば（ドライブの根 `P:\`・`/` など）そのまま** |

- **Wails v2.15.0 は、`DefaultDirectory` が空でなく、そのディレクトリが無いと、ダイアログを出さずにエラーを返す。** その確かめは `os.Lstat` で行うため、**リンクをディレクトリと認めない。** 末尾に区切り文字を付けると、`os.Lstat` もリンクの先を見る（実測）。
- 呼び出すのは `OpenFileDialog`（`DialogDir(GetTreeRoot())`。IMP-310）と、図の PNG 保存（IMP-197 の手順 5）の 2 か所だけである。`BrowseEditor` は初めのディレクトリを渡さない。
- **残っている親のディレクトリから始める形は採らない**（利用者の判断。OS の既定に任せる。Windows ではそのアプリケーションで最後に使った場所か「ドキュメント」になる）。**ディレクトリが消えてもツリールートを自動で移さない**（FR-030 の契機に無い。ネットワークドライブが一時的に切れただけでも動いてしまう）。
- 確かめてからダイアログを開くまでの間に消えることはありうる。そのときは Wails のエラーを `dialog-failed` として知らせる（IMP-308, IMP-315。**保存ダイアログも同じ種別とする**。`SavePNGResultDTO.Error`。IMP-197, IMP-318）。

### IMP-199: コメントの処理 **MUST**

FR-161 / FR-162 / FR-143 / NFR-030 / NFR-031 を実装する（4.169.0。FR-162 は 4.170.0）。バインドメソッドの入口は `desktop/comment.go` に置く。**錠を取ること、ファイルを読み書きする関数を呼ぶことだけとし、判断は `document.EditSession`（IMP-109）と `document` のコメントの関数（IMP-139）が持つ**（IMP-012）。

| メソッド（IMP-310） | `Op` |
| --- | --- |
| `AddComment(req)` | `OpAddComment` |
| `UpdateComment(index, req)` | `OpUpdateComment` |
| `DeleteComment(index, rev)` | `OpDeleteComment` |
| `MoveCommentsToEnd(lines, rev)`（4.170.0） | `OpMoveComments` |
| `DeleteAllComments(rev)`（4.170.0） | `OpDeleteAllComments` |
| `MarkComment(index, color, done, rev)`（4.186.0） | `OpMarkComment` |
| `DeleteDoneComments(rev)`（4.186.0） | `OpDeleteDoneComments` |

処理は IMP-195 の書き込みの表と同じ順に行い、**次だけが違う。** 全体を `ioMu` で包むことも同じである。

| # | IMP-195 との違い |
| --- | --- |
| 1, 2 | **編集モードかどうかを見ない。** コメントペインを出す設定（`cfg.CommentsVisible`）と、一覧の版（`CommentRev`）を見る（IMP-109 の 1） |
| 4, 5 | `ErrNoCommentPlace` は `comment-rejected`（警告。IMP-315）。`ErrChanged` は IMP-195 と同じ（`edit-conflict`。読み直して `document:changed` を送る。**フロントエンドは、コメントの入力欄が開いている間は当てずに控える**。IMP-264） |
| 7 | 同じ |
| 8 | **`Entry.Reflow` が真なら、IMP-195 の 8 と同じく `openLocked`（`trigger: "edit"`、鍵を引き継ぐ）を呼んで `document:changed` を送り、戻り値の `Redraw` を真にする**（途中のコメントを取り除いた・行数を変えた。本文の行番号が動く。4.170.0）。**偽なら、`openLocked` を呼ばず、`document:changed` も送らない**（本文が変わらない。FR-161）。代わりに、`mu` の内側で `current` を、`Digest`・`Size`・`LineCount`・`Comments` だけを新しい内容のものに替えた写し（`Document.AfterComments`。4.178.0）に置き換える。**`HTML`・`RefKey`・`TextRefs` は変えない**——画面の目印がそのまま有効であり、続けて編集モードの操作ができる（FR-143） |

- 戻り値は `CommentResultDTO`（IMP-324）とし、新しい一覧・版・総行数を載せる。**描き直すとき（`Redraw`）は載せない**——一覧は `document:changed` で届く（4.170.0）。まとめ直しとすべて削除では、移した数・消した数（`Count`）も返す（FR-162 の知らせ）。
- **8 で `current.Digest` を新しくするので、150 ms 後に届く監視のイベントは「同じ内容」として送られない**（IMP-192）。
- **`Document.AfterComments(r, raw)` は、書いた内容を解き直して一覧を読む**（IMP-100。単体テストは UT-116 のケース 17）。確かめ（IMP-139 の 4）を通った後なので失敗しないが、失敗したら、`Reflow` が真のときと同じに描き直す（4.178.0）。
- **ファイルに書く前に、`current` を先に変えない。** 書き込みに失敗したら、画面と Go 側の両方が書き込む前のままになる。
- **コメントを読むだけの操作（吹き出しを開くなど）は Go を呼ばない。** 一覧は `DocumentDTO.Comments`（IMP-302）で届いている。
- 各メソッドの入口で `recover` し、`edit-failed` とする（IMP-022, IMP-310）。

## 11.13 要求一覧

| ID | 概要 | 必須度 |
| --- | --- | --- |
| IMP-100 | document 型定義 | MUST |
| IMP-101 | サイズ閾値 | MUST |
| IMP-102 | 読み込み | MUST |
| IMP-103 | 文字コードの正規化 | MUST |
| IMP-104 | 行数の算出 | MUST |
| IMP-105 | 拡張子と種類の判定（`internal/mdfile`） | MUST |
| IMP-106 | 書き換え位置の対応 | MUST |
| IMP-107 | 置き換えによる書き込みと新しいファイルの作成 | MUST |
| IMP-108 | 取り消し履歴 | MUST |
| IMP-109 | 編集モードの判断 | MUST |
| IMP-110 | renderer 型定義 | MUST |
| IMP-111 | goldmark の構成 | MUST |
| IMP-112 | GitHub Alerts 拡張 | MUST |
| IMP-113 | 数式の保護 | MUST |
| IMP-114 | シンタックスハイライト | MUST |
| IMP-115 | コードブロックのラッパと Mermaid | MUST |
| IMP-116 | サニタイズ | MUST |
| IMP-117 | 見出しアンカーの生成 | MUST |
| IMP-118 | 画像 URL の書き換え | MUST |
| IMP-119 | PlantUML ブロックの取り出し | MUST |
| IMP-120 | 編集・並べ替え・リンクの目印 | MUST |
| IMP-121 | 書き換え位置の特定 | MUST |
| IMP-122 | コードブロックと図の書き換え | MUST |
| IMP-123 | 見える文字の対応付け | MUST |
| IMP-124 | 修飾の書き込み | MUST |
| IMP-139 | コメントの読み書き | MUST |
| IMP-125 | Front Matter の表と原文 | MUST |
| IMP-126 | PlantUML ファイルの変換 | MUST |
| IMP-127 | Mermaid ファイルと WaveDrom ファイルの変換 | MUST |
| IMP-128 | 画像ファイルの変換 | MUST |
| IMP-129 | 行番号の目印 | MUST |
| IMP-138 | 裸の URL の自動リンク | MUST |
| IMP-145 | 大きく出す絵文字の包み | MUST |
| IMP-146 | GitHub が文字のまま出す数式の目印 | MUST |
| IMP-147 | 絵文字のショートコード | MUST |
| IMP-148 | HTML の中の数式 | MUST |
| IMP-130 | filetree 型定義 | MUST |
| IMP-131 | 読み込み | MUST |
| IMP-132 | フィルタ規則 | MUST |
| IMP-133 | 空ディレクトリの判定 | SHOULD |
| IMP-134 | 表示する種類 | MUST |
| IMP-135 | ツリーの操作の検査 | MUST |
| IMP-136 | ツリーの日時の取得 | MUST |
| IMP-137 | ツリーの並び順 | MUST |
| IMP-140 | watcher 型定義とライフサイクル | MUST |
| IMP-141 | 監視方式 | MUST |
| IMP-142 | デバウンス | MUST |
| IMP-150 | config 型定義 | MUST |
| IMP-151 | 読み書き | MUST |
| IMP-152 | 保存先の解決 | MUST |
| IMP-153 | 値の範囲 | MUST |
| IMP-160 | アセットサーバのハンドラ | MUST |
| IMP-161 | ローカル配信の検査順序 | MUST |
| IMP-162 | 応答ヘッダ | MUST |
| IMP-170 | 外部委譲 | MUST |
| IMP-171 | エディタの起動 | MUST |
| IMP-172 | プリセットの検出 | MUST |
| IMP-173 | ディレクトリをファイルマネージャで開く | MUST |
| IMP-174 | 新しいウィンドウの起動 | MUST |
| IMP-175 | OS のテーマ設定の取得 | MUST |
| IMP-180 | バージョン情報 | MUST |
| IMP-181 | 同梱資産の情報 | MUST |
| IMP-185 | PNG の確かめ（`internal/pngsave`） | MUST |
| IMP-186 | 保存の名前と書き込み方（`internal/pngsave`） | MUST |
| IMP-190 | App が保持する状態 | MUST |
| IMP-191 | 表示履歴 | MUST |
| IMP-192 | 文書を開く共通処理 | MUST |
| IMP-193 | 起動シーケンス | MUST |
| IMP-194 | 終了処理 | MUST |
| IMP-195 | 編集モードの処理 | MUST |
| IMP-196 | ファイルツリーの操作 | MUST |
| IMP-197 | 図の PNG 保存の処理 | MUST |
| IMP-198 | ファイルのダイアログの初めのディレクトリ | MUST |
| IMP-199 | コメントの処理 | MUST |
