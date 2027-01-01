# 10. 実装仕様: 全体構成と規約

> 索引: [README](README.md) | 実装仕様: **10** / [11](11-impl-backend.md) / [12](12-impl-frontend.md) / [13](13-impl-interface.md)

本文書から始まる実装仕様書（`IMP-nnn`）は、要求仕様書（`01`〜`07`）が定めた「何を満たすか」に対して、**どう作るか**を定める。

## 10.1 本文書群の位置づけ

### IMP-001: 要求仕様との関係 **MUST**

- 要求仕様書が上位であり、実装仕様書が要求仕様書と矛盾する場合は**要求仕様書を正とする**。実装仕様書側を改訂して整合させる。
- 実装仕様書は要求を実現する手段を定める。ここに書かれた型名・関数名・ファイル分割は、同等以上の結果が得られるならば実装時に変更してよいが、変更した場合は本文書を更新する（NFR-071）。
- 各要求 ID がどの実装仕様・表示仕様に対応するかは [90. トレーサビリティ](90-traceability.md) で管理する。

### IMP-002: 記述の範囲 **MUST**

本文書群には型定義・関数シグネチャを記す。これは実装者が迷わず着手できるようにするためのものであり、記述された定義がそのまま最終的なソースコードになることを保証するものではない。処理の詳細なアルゴリズムや最適化は実装者の裁量とする。

## 10.2 実装環境（IMP-010 系）

### IMP-010: 言語とツール **MUST**

| 項目 | 内容 | 根拠 |
| --- | --- | --- |
| Go | 1.26 以上。`go.mod` の `go` ディレクティブは 1.26 とする（Go が正規化して `1.26.0` と書く。`golang.org/x/net` の脆弱性を直した版の要求。4.82.0。BR-001）。**`toolchain` ディレクティブで CI とリリースがビルドに使う版を固定する**（現在 `go1.26.12`。BR-001, NFR-034） | BR-001, NFR-034 |
| モジュールパス | `github.com/kznagamori/go_MarkView` | — |
| フレームワーク | Wails v2 系 | AR-001 |
| フロントエンド | 素の HTML / CSS / JavaScript（ES2020 相当）。ビルド工程なし | AR-050 |
| Node.js | 使用しない。`wails.json` の `frontend:build` は空文字列とする | BR-001 |
| **4.116.0 で直接の依存に足すもの・外すもの** | **足す**: `go.yaml.in/yaml/v3`（Front Matter の表。値の型・引用符の有無・行が分かる。IMP-125。**4.122.0 で `gopkg.in/yaml.v3` から替えた**——2025-04 に作者がアーカイブし、保守は YAML の団体のフォーク `go.yaml.in/yaml/v3` へ移った。API は同じで、v3 の系統はセキュリティの直しだけを出す。利用者の判断）・`github.com/pelletier/go-toml/v2`（TOML の Front Matter の表。`unstable` の構文解析で、値の書かれた形とキーの位置が分かる。IMP-125。利用者の判断）・`golang.org/x/text`（`collate` と `language`。ツリーの名前の比べ方。IMP-137）。いずれも AR-032 の表のとおり。**`golang.org/x/sys` は既に直接の依存であり、Linux の作成日時に使う `unix.Statx`（IMP-136）は同じモジュールにあるため、依存は増えない。** **外す**: `github.com/yuin/goldmark-meta`（Front Matter は前処理で除く。IMP-111, IMP-125。利用者の判断。[BUG-042](../bugs/2026-12-06-bug-042-front-matter-delimiters.md)）と、それだけが使っていた `gopkg.in/yaml.v2`（`go mod graph` で、`yaml.v2` を求めるのは goldmark-meta だけであることを確かめた。4.116.0）。**go-toml/v2 の `unstable` パッケージは互換を約束しないため、`go.mod` で版を固定し（自動で上げない）、上げたら組み立てと単体テストで気づく**。版は実装の初めに決める（**4.122.0 で決めた: `go.yaml.in/yaml/v3 v3.0.6`・`github.com/pelletier/go-toml/v2 v2.4.3`・`golang.org/x/text v0.44.0`**。どれもその時点の最新の安定版で、ライセンスは MIT と Apache-2.0・MIT・BSD-3-Clause）。足し外ししたら `go mod tidy` の後に `licenses/THIRD_PARTY.md` を生成し直し（BR-040。goldmark-meta と yaml.v2 の行が消え、`go.yaml.in/yaml/v3`・go-toml/v2・x/text の行が増える）、`govulncheck`（NFR-034）と実行ファイルの大きさ（NFR-021。照合の表は大きくなりうる）を確かめる | AR-032, BR-040, NFR-021, NFR-034 |

### IMP-011: ディレクトリ構成 **MUST**

AR-011 の構成を実装単位まで具体化したもの。

```
go_MarkView/
├── main.go                     エントリポイント、CLI 解析、埋め込み（IMP-030）、Wails 起動
├── console_windows.go          親プロセスのコンソールへ繋ぎ直す（IMP-031, IMP-193）
├── console_other.go            同上。Windows 以外は何もしない（IMP-031）
├── desktop/                    Wails との境界（package desktop。IMP-012）
│   ├── desktop.go              パッケージの説明と、ライフサイクルの関数の取り出し（IMP-193, IMP-194）
│   ├── app.go                  App 型の状態（IMP-190）
│   ├── lifecycle.go            ライフサイクルの関数と設定の保存（IMP-193, IMP-194, UI-114）
│   ├── open.go                 文書を開く共通処理（IMP-192）
│   ├── open_commit.go          開いた結果の状態への反映（target・ツリールート・履歴・確認待ち。IMP-192, IMP-314）
│   ├── open_route.go           文書を開いた経路と、経路によって変わるもの（IMP-192）
│   ├── watch.go                表示中ファイルの監視のイベントの受け取り（IMP-140, IMP-192）
│   ├── drop.go                 ファイルのドロップの受け取りと判定（IMP-313）
│   ├── bind.go                 バインドメソッド（IMP-310）
│   ├── clipboard.go            クリップボードのバインドメソッド（IMP-310, AR-062）
│   ├── editor.go               エディタで開くバインドメソッド（IMP-310, IMP-331）
│   ├── editmode.go             編集モードのバインドメソッド。錠・読み書きの呼び出し・イベント送出だけ（IMP-195, IMP-316）。外部エディタの editor.go と混ぜない
│   ├── tree.go                 ファイルツリーの操作のバインドメソッド。検査は filetree、相対パスのコピーの相対化は session（IMP-196, IMP-135, IMP-191）
│   ├── history.go              戻る・進むのバインドメソッドと history:changed の送出（IMP-191, IMP-310, IMP-323）
│   ├── link.go                 リンク遷移の判定（IMP-312）
│   ├── newwindow.go            新しいウィンドウで開くバインドメソッドと、渡すツリールート・段数（IMP-196, IMP-312, IMP-174。4.186.0）
│   ├── cascade_windows.go      起動したウィンドウを中央からずらす（IMP-193。4.186.0）
│   ├── cascade_other.go        その、何もしない実装（同上）
│   ├── recover.go              バインドメソッドの入口で回復したパニックの扱い（IMP-022, IMP-310）
│   ├── errors.go               エラーの分類（IMP-315）
│   ├── dto.go                  フロントエンドとの境界の型（IMP-302, IMP-305, IMP-307, IMP-308）
│   ├── dto_state.go            起動直後の状態と設定の型（IMP-303）
│   ├── dto_about.go            アプリケーション情報の型（IMP-306）
│   ├── dto_editor.go           外部エディタの型（IMP-309）
│   ├── dto_editmode.go         編集モードの型（IMP-316）
│   ├── dto_tree.go             ファイルツリーと、その操作と履歴の型（IMP-304, IMP-317, IMP-319, IMP-323。IMP-319 は 4.130.0）
│   ├── editwrite.go            表示中のファイルへの書き込みの手順（IMP-195 の表の 1〜8）。編集モードとコメントのバインドメソッドが共に使う（4.178.0）
│   ├── comment.go              コメントを付ける・直す・消す・まとめ直す・すべて消すバインドメソッド（IMP-199, IMP-310。4.169.0）
│   ├── dto_comment.go          コメントの型（IMP-324。4.169.0）
│   ├── png.go                  図の PNG 保存のバインドメソッド。ダイアログと書き込みの呼び出しだけ（IMP-197, IMP-310。4.116.0）
│   ├── dto_png.go              図の PNG 保存の結果の型（IMP-318。4.116.0）
│   ├── webview_windows.go      WebView2 の版の取得（IMP-031, IMP-181）
│   └── webview_other.go        WebKitGTK の版の取得（IMP-031, IMP-181）
├── go.mod / go.sum
├── wails.json
├── internal/
│   ├── mdfile/                 IMP-105（依存を持たない葉パッケージ）
│   │   ├── mdfile.go           パッケージの説明、Markdown の拡張子の一覧と IsMarkdown（IMP-105）
│   │   ├── kind.go             種類の判定（KindOf ほか）、図の拡張子と画像の拡張子・Content-Type の表（IMP-105）
│   │   ├── notfile.go          ファイルとして扱えるかの判定（NotFile。BUG-034。IMP-105。4.117.0 で実物に合わせた）
│   │   ├── mdfile_test.go
│   │   └── notfile_test.go
│   ├── localurl/               AR-040（依存を持たない葉パッケージ）
│   │   ├── localurl.go         /__local/ URL の組み立てと解読（IMP-118, IMP-161）
│   │   ├── version.go          画像の版（Version。IMP-118, IMP-160）
│   │   └── localurl_test.go
│   ├── applog/                 IMP-023（依存を持たない葉パッケージ）
│   │   ├── applog.go           MARKVIEW_DEBUG の判定とログの初期化
│   │   └── applog_test.go
│   ├── document/               IMP-100 系
│   │   ├── document.go         Document 型、Load（種類ごとの変換。画像は中身を読まない）、サイズ判定、番兵エラー
│   │   ├── encoding.go         BOM・改行・UTF-8 検証、行数
│   │   ├── edit.go             書き換え位置と生バイト列の対応、Patch（IMP-106）
│   │   ├── editcell.go         表のセルの書き換え（PlanCell / CellSource）と、書いた後の表の形の確かめ（IMP-106）
│   │   ├── editcode.go         コードブロックと図の書き換え（PlanCode / CodeSource）と確かめ（IMP-122）
│   │   ├── editdiagram.go      図のファイル（PlantUML ファイル・Mermaid ファイル・WaveDrom ファイル）の書き換え（IMP-122。4.87.0。WaveDrom は 4.131.0）
│   │   ├── editformat.go       修飾の入口（PlanFormat）と選択の整え方・色と取り消し線の読み取り（IMP-124）
│   │   ├── editformatpos.go    修飾のタグの差し込み・取り除きの位置の決め方（IMP-124 の 4〜7。4.87.0）
│   │   ├── editformatpatch.go  差し込みと取り除きの Patch へのまとめと、解き直しての確かめ（IMP-124 の 8・9。4.94.0）
│   │   ├── write.go            一時ファイル + リネームによる置き換えと新しいファイルの作成（IMP-107。Create は 4.116.0）
│   │   ├── editlog.go          取り消し履歴（IMP-108）
│   │   ├── editsession.go      編集モードの状態と判断（IMP-109）
│   │   ├── editsource.go       編集欄の初期値を返すもの（EditSession の CellSource / CodeSource。IMP-109。4.178.0 で分けた）
│   │   ├── commentformat.go    コメントの読み取りと書く形（MD-093, IMP-139。4.169.0）
│   │   ├── comment.go          コメントを付ける・直す・消すときの Patch と、書く前の確かめ（IMP-139。4.169.0）
│   │   ├── commentmark.go      コメントの色と完了の印の読み書きと、印だけを変える Change（FR-163, IMP-139。4.186.0）
│   │   ├── commentmove.go      途中のコメントの取り除き方と、まとめ直し・すべて削除の Change（IMP-139。4.170.0）
│   │   ├── commentshift.go     行数が変わる書き換えをしたときの、コメントの行番号のずらし（IMP-139。4.169.0）
│   │   ├── commentsession.go   コメントの書き込みの判断（EditSession のメソッド。IMP-109, IMP-139。4.169.0）
│   │   └── *_test.go
│   ├── renderer/               IMP-110 系
│   │   ├── renderer.go         goldmark パイプラインの構築と実行、前処理（Front Matter を YAML も TOML も除く。4.116.0 から。IMP-111, IMP-121, IMP-125）
│   │   ├── alertmarker.go      GitHub Alerts の種別の行を読む（IMP-112。4.221.0）
│   │   ├── alertplace.go       HTML の要素の中の引用を Alert にするかを決める（IMP-112。4.247.0）
│   │   ├── alerts.go           GitHub Alerts 拡張（IMP-112）
│   │   ├── alertbody.go        種別の行のほかに、画面に残る本文があるかを調べる（IMP-112。4.248.0）
│   │   ├── math.go             数式ノードの保護（IMP-113）
│   │   ├── mathgithub.go       GitHub が文字のまま出す数式の目印（IMP-146。4.204.0）
│   │   ├── mathdouble.go       段落の途中の `$$…$$` と、行をまたぐ `$…$`（IMP-113。4.206.0）
│   │   ├── mathtex.go          GitHub が数式に渡す TeX の目印（IMP-146。4.213.0）
│   │   ├── mathhtml.go         HTML の中の数式（IMP-148。4.214.0）
│   │   ├── mathplace.go        数式と絵文字がどの要素の中にあるか（IMP-146〜IMP-148。4.220.0）
│   │   ├── mathrawcode.go      文の中に HTML のタグで書いた code・pre の中の $（IMP-113。4.235.0）
│   │   ├── mathopencode.go     ブロックをまたぐ code・pre の範囲（IMP-113。4.236.0）
│   │   ├── mermaid.go          mermaid ブロックの取り出し（IMP-115）
│   │   ├── wavedrom.go         wavedrom ブロックの取り出し（IMP-115。4.131.0）
│   │   ├── plantuml.go         plantuml ブロックの取り出しと指令の検査（IMP-119）
│   │   ├── highlight.go        chroma 設定とコードブロックのラッパ（IMP-114, IMP-115）
│   │   ├── prelang.go          生 HTML の pre lang をコードブロックへ置き換える（IMP-115。4.160.0）
│   │   ├── rawfilter.go        生 HTML を書き出すときの tagfilter と noscript の読み替え（IMP-111。4.160.0）
│   │   ├── rawdecl.go          文の途中の宣言を、GitHub と同じ決まりで読む（IMP-111。4.218.0）
│   │   ├── rawscan.go          その下で、タグとして読まれる所の区切りを求める（IMP-111。4.161.0）
│   │   ├── anchor.go           見出しスラッグ生成（IMP-117）
│   │   ├── imageurl.go         画像 URL の書き換え（IMP-118。source の srcset は 4.171.0）
│   │   ├── rootimage.go        一番外側に直に置いた生 HTML の画像を段落で包む（IMP-116。4.181.0）
│   │   ├── rawheading.go       生 HTML の見出しのアンカーと一覧、生 HTML の有無の印（IMP-116, IMP-117。4.200.0）
│   │   ├── drivelink.go        リンクのドライブ文字で始まる宛先（IMP-118, IMP-120。4.141.0）
│   │   ├── emptylink.go        行き先が空か `#` だけのリンク（IMP-116。4.175.0）
│   │   ├── footnoteclass.go    脚注の体裁のクラスを、脚注の記法から作った要素にだけ残す（IMP-111, IMP-116。4.251.0）
│   │   ├── strong.go           太字のすぐ内側の太字のタグを出さない（MD-025, IMP-111。4.283.0）
│   │   ├── frontmatterproblem.go 読めない YAML の原因の語（IMP-125。4.282.0）
│   │   ├── nolink.go           GitHub が文字だけで出すリンクの目印（IMP-120。4.250.0）
│   │   ├── editref.go          編集・並べ替え・リンクの目印と、番号の数え方 walkRefs（IMP-120）
│   │   ├── barelink.go         裸の URL の自動リンク（ノード・行内の構文解析器・描画器。IMP-138。4.163.0）
│   │   ├── barelinkscan.go     その始まりと終わりの決まり（文字の並びだけを見る）
│   │   ├── barelinktree.go     読み終えた構文木の変換（広い範囲の囲み・メールアドレス・2 段目の URL）
│   │   ├── barelinkhtml.go     生 HTML と Front Matter の表の中の裸の URL
│   │   ├── fence.go            フェンスの囲いの行の記録と FenceLocation・前置きの組み立て（IMP-111, IMP-121, IMP-122）
│   │   ├── locate.go           書き換え位置の特定（Locate。IMP-121）
│   │   ├── highlightcost.go    色付けに時間のかかりすぎるコードの見分け（IMP-114。4.256.0）
│   │   ├── highlightlexers.go  色付けの終わらない言語の差し替え（IMP-114。4.258.0）
│   │   ├── lazytag.go          リストや引用のすぐ次の、タグだけの行を GitHub と同じ所で切る（IMP-111。4.249.0）
│   │   ├── linkend.go          構文解析器の組み立てと、リンクと画像の閉じの位置の記録（IMP-111, IMP-123）
│   │   ├── visible.go          修飾するブロックの見える文字の対応付け、文字色の一覧（IMP-123）
│   │   ├── visiblebuild.go     見える文字の走査（IMP-123）
│   │   ├── visiblemarks.go     記法の記号の区間（IMP-123）
│   │   ├── visibletags.go      生 HTML のタグの対（IMP-123）
│   │   ├── decode.go           エスケープと文字参照の解き方（IMP-117, IMP-123, IMP-113）
│   │   ├── colorstyle.go       文字色の style の判定 ColorOfStyle（IMP-116, IMP-123, IMP-124）
│   │   ├── plantumlfile.go     PlantUML ファイルの切り分けと変換（IMP-126）
│   │   ├── mermaidfile.go      1 ファイル 1 図のファイル（Mermaid ファイルと WaveDrom ファイル）の変換（IMP-127。WaveDrom は 4.131.0）
│   │   ├── imagefile.go        画像ファイルの変換（IMP-128）
│   │   ├── frontmatter.go      Front Matter の区間・器と原文の組み立て（IMP-125。4.116.0）
│   │   ├── frontmatteryaml.go  YAML の Front Matter の表と値の書き直し（go.yaml.in/yaml/v3。IMP-125。4.116.0）
│   │   ├── frontmattertoml.go  TOML の Front Matter の表とキーの行（go-toml/v2 の unstable。IMP-125。4.116.0）
│   │   ├── frontmattergh.go    GitHub view のための Front Matter（別名の印・TOML の本文。IMP-125。4.160.0）
│   │   ├── frontmatterescape.go GitHub だけが断る、二重引用符の中の \' を見つける（IMP-125。4.259.0）
│   │   ├── frontmattermath.go  GitHub view の間だけ数式にする所の目印（IMP-125。4.219.0）
│   │   ├── emojisize.go        大きく出す絵文字の包み（IMP-145。4.186.0）
│   │   ├── emojihtml.go        HTML の中の絵文字のショートコード（IMP-147。4.207.0）
│   │   ├── shortcode.go        絵文字のショートコードの決まりと、Markdown の文字への当て方（IMP-147。4.208.0）
│   │   ├── commentblocks.go    文書の一番外側に単独で置かれた注釈の位置（CommentBlocks。IMP-139。4.169.0。末尾だけでなく全部を返すのは 4.170.0）
│   │   ├── lines.go            行番号の目印（行の数え方・付ける要素・生 HTML の前の目印。IMP-129。4.116.0）
│   │   ├── unclosed.go         閉じていない注釈の見分けと、脚注の一覧の前で閉じること（IMP-111, IMP-121。4.189.0）
│   │   ├── sanitize.go         bluemonday ポリシーと、サニタイズの前後の走査（IMP-116）
│   │   ├── sanitizepatterns.go その値の形の正規表現と、class の語の一覧（IMP-116。4.160.0）
│   │   └── *_test.go
│   ├── filetree/               IMP-130 系
│   │   ├── filetree.go         Node 型、Read / Filter、表示する種類（IMP-134）
│   │   ├── check.go            ツリーの操作の検査と種類の判定（IMP-135）
│   │   ├── sort.go             並び順（IMP-137。4.116.0）
│   │   ├── times_windows.go    作成日時と更新日時（列挙の情報。IMP-031, IMP-136。4.116.0）
│   │   ├── times_linux.go      作成日時と更新日時（statx。IMP-031, IMP-136。4.116.0）
│   │   ├── times_other.go      Windows と Linux 以外（更新日時だけ。IMP-031, IMP-136。4.116.0）
│   │   └── filetree_test.go
│   ├── watcher/                IMP-140 系
│   │   ├── watcher.go          単一ファイル監視
│   │   └── *_test.go
│   ├── config/                 IMP-150 系
│   │   ├── config.go           Config 型、Load / Save
│   │   ├── merge.go            変えた項目だけを書く保存（Read / Merge / SaveChanges）とテーマの当て方（ThemeFromPatch）（IMP-151, IMP-303。4.97.0。BUG-031）
│   │   ├── path.go             保存先の解決
│   │   ├── path_windows.go     %TEMP%\MarkView（IMP-031, IMP-152）
│   │   ├── path_other.go       $TMPDIR/MarkView-<uid>（IMP-031, IMP-152）
│   │   └── config_test.go
│   ├── assetsrv/               IMP-160 系
│   │   ├── assetsrv.go         埋め込み資産とローカル画像の配信（画像の拡張子の表は mdfile。IMP-161）
│   │   └── *_test.go
│   ├── opener/                 IMP-170 系
│   │   ├── opener.go           既定ブラウザ・既定アプリへの委譲（IMP-170）
│   │   ├── newwindow.go        もう 1 つの MarkView を起動する（OpenNewWindow。FR-054, IMP-174。4.186.0）
│   │   ├── opendir.go          ファイルマネージャでディレクトリを開く（OpenDir。IMP-173）
│   │   ├── editor.go           選ばれたエディタの起動（IMP-171）
│   │   ├── open_windows.go     rundll32.exe（IMP-031, IMP-170, IMP-173）
│   │   ├── open_other.go       xdg-open（IMP-031, IMP-170, IMP-173）
│   │   ├── presets_windows.go  既知パスの探索（IMP-031, IMP-172）
│   │   ├── presets_other.go    $PATH の探索（IMP-031, IMP-172）
│   │   └── *_test.go
│   ├── ostheme/                IMP-175（`desktop` からのみ使う。IMP-012 の例外の葉ではない）
│   │   ├── ostheme.go          OS のテーマの取得と、値の解釈
│   │   ├── ostheme_windows.go  レジストリ（IMP-031, IMP-175）
│   │   ├── ostheme_other.go    gsettings（IMP-031, IMP-175）
│   │   └── ostheme_test.go
│   ├── pngsave/                IMP-185 系（`desktop` からのみ使う。標準ライブラリだけ。4.116.0）
│   │   ├── pngsave.go          受け取った PNG の確かめと上限（IMP-185）
│   │   ├── name.go             初めのファイル名・`.png` を足す規則・種類の確かめ・書き込み方の Plan（IMP-186）
│   │   └── pngsave_test.go
│   ├── buildinfo/              IMP-180 系
│   │   ├── buildinfo.go        バージョン情報（IMP-180）
│   │   ├── vendor.go           vendor.json の読み出しと環境情報（IMP-181）
│   │   └── *_test.go
│   └── session/                IMP-190 系のうち Wails に依存しない部分
│       ├── history.go          表示履歴（IMP-191）
│       ├── startup.go          起動時の対象解決（IMP-193）
│       ├── path.go             表示用パスの算出（ツリーでコピーする相対パスを含む）、パスの比較、同じファイルの判定（IMP-025, IMP-191）
│       ├── spelling.go         実物の綴りのパス（ActualPath。IMP-025, IMP-191。4.144.0。BUG-075）
│       ├── spelling_windows.go 1 要素ずつ FindFirstFile で名前を引く（IMP-031, IMP-191）
│       ├── spelling_other.go   何もしない（IMP-031）
│       ├── dialog.go           ファイルのダイアログの初めのディレクトリ（DialogDir。FR-010, FR-123, IMP-198。4.130.0。BUG-067）
│       ├── drop.go             ドロップで届いたパスから空のものを除く（DropPaths。FR-011, IMP-313。4.339.0。BUG-248）
│       ├── cascade.go          新しいウィンドウをずらす段数の判断とずらす量の判断（ParseCascade・CascadeShift。UI-011, IMP-193。4.186.0）
│       ├── window.go           起動したウィンドウを画面に収める大きさ（FitWindow。UI-011, IMP-193。4.116.0 で一覧に足した。BUG-035 の rc.3 の実装から実物にある）
│       └── *_test.go
├── frontend/                   IMP-200 系（12-impl-frontend.md）
│   ├── index.html
│   ├── css/
│   ├── js/
│   ├── icons/
│   └── vendor/
│       ├── vendor.json        名称・版・SPDX・全文の位置・取得元・取得日（BR-042）
│       ├── mermaid/           mermaid-max.esm.min.mjs・chunks/・LICENSE・THIRD_PARTY_NOTICES・licenses/（4.168.0。IMP-231）
│       ├── katex/             katex.min.js・katex.min.css・fonts/・LICENSE（IMP-232）
│       ├── plantuml/licenses/ Viz.js / Graphviz / Expat の全文（バンドルに入っていない）と、Apache-2.0 の全文（themes.js の一部。4.169.0）
│       ├── plantuml/themes.js 組み込みのテーマの定義。配布できないもの（GPL など）を除いたもの（4.169.0。BR-042, IMP-236）
│       ├── wavedrom/          wavedrom.unpkg.min.js・skins/・LICENSE・licenses/（4.131.0。IMP-234）
│       └── json5/             index.min.js・LICENSE.md・licenses/（4.131.0。IMP-234）
├── assets/                     アプリケーションアイコンの原本（UI-025, BR-013）
│   ├── icon.ico                Windows: 実行ファイル・ウィンドウ
│   ├── icon.png                Linux ウィンドウ / 情報ダイアログ
│   └── icon.icns               macOS 用。本バージョンでは未使用
├── build/                      Wails が参照する生成物の置き場（BR-013 が assets から複製）
│   ├── appicon.png
│   └── windows/icon.ico
├── licenses/THIRD_PARTY.md
├── scripts/
├── testdata/
├── docs/
│   ├── specs/
│   └── tests/                  手動テストの記録用 Excel と生成スクリプト（E2E-200）
└── .github/workflows/
```

- `internal/` 配下は外部から import されないことを保証する目的で使用する。
- **4.318.0 で足すもの**（`v1.2.0-rc.9`）: `frontend/js/` の `overlaybuttons.js`（IMP-274）。
- **4.186.0 で足すもの**（`v1.2.0-rc.8`）: `document` の `commentmark.go`（IMP-139）、`renderer` の `emojisize.go`（IMP-145）と `mathgithub.go`（IMP-146。4.204.0）と `mathtex.go`（同。4.213.0）と `mathhtml.go`（IMP-148。4.214.0）と `mathrawcode.go`（IMP-113。4.235.0）と `mathopencode.go`（同。4.236.0）と `mathplace.go`（IMP-146, IMP-148。4.220.0）と `alertmarker.go`（IMP-112。4.221.0）と `emojihtml.go`（IMP-147。4.207.0）と `shortcode.go`（同。4.208.0）、`opener` の `newwindow.go`（IMP-174）、`session` の `cascade.go`（IMP-193）、`desktop` の `newwindow.go` と `cascade_*.go`、`frontend/js/` の `codeview.js`・`hscroll.js`・`tableexpand.js`・`tablebutton.js`・`commentstate.js`（IMP-200）、4.191.0・4.195.0 で分けた `commentmenu.js`・`commentnav.js`・`menuplace.js`・`errortext.js`・`commentindex.js`、4.204.0 で足した `githubmath.js`。**新しいパッケージは作らない。**
- **4.169.0 で足すもの**（`v1.2.0-rc.7` の追加要望）: `document` の `comment*.go`（IMP-139）、`renderer` の `commentblocks.go`（IMP-139）、`desktop` の `comment.go` と `dto_comment.go`（IMP-199, IMP-324）、`frontend/js/` の図の見た目とコメントのモジュール（IMP-200）、`frontend/vendor/plantuml/themes.js`（IMP-236）。**新しいパッケージは作らない。**
- **4.116.0 で足したもの**: `internal/pngsave`（図の PNG 保存。IMP-185 系。利用者の判断）、`renderer` の `frontmatter*.go`（IMP-125）と `lines.go`（IMP-129）、`filetree` の `sort.go`（IMP-137）と `times_*.go`（IMP-136）、`desktop` の `png.go` と `dto_png.go`（IMP-197, IMP-318）。どれも 400 行の目安で分ける（`renderer` の Front Matter は 3 つに分けておく）。あわせて、rc.3 の実装で足した `session/window.go` を一覧に足した。
- **`internal/` の一覧は 4.105.0 で実物に合わせた**（400 行の目安で分けた renderer のファイル、BUG-031 の `config/merge.go`、`opener/opendir.go`、`localurl/version.go`、`mdfile/kind.go` が載っていなかった）。テストのファイルは `*_test.go` でまとめ、個別には挙げない。
- **Wails に依存するものはルートの `main.go`（`package main`）と `desktop/`（`package desktop`）に限る**（IMP-012）。`desktop` を `internal/` の下に置かない——`internal/` の各パッケージが Wails に依存しないという規則を、ディレクトリだけで読み取れるようにする。**ルートに残すのは `main.go` と `console_*.go` だけとする**（4.60.0。利用者の判断）。`go:embed` はパッケージのディレクトリより上を参照できないため、埋め込み（IMP-030）は `main.go` に置く。
  - **Go では 1 つのディレクトリが 1 つのパッケージである。** `App` のメソッドを持つファイルは `App` と同じディレクトリにしか置けない。責務で分けたファイルは `desktop/` の中に足す。
- 1 ファイルの行数は目安として 400 行以内とし、超える場合は責務で分割する。
  - **スタイルシート（`frontend/css/`）はこの目安の対象外とする**（4.57.0。利用者の判断）。規則の効き方は詳細度と並び順（カスケード）で決まり、ファイルを分けると `index.html` の `<link>` の順序が要件になる。代わりに、**表示仕様の ID ごとの節（`/* --- 名前（DSP-nnn） --- */`）で区切る。** v1.0.0 の `components.css` も 1072 行だった。
  - **開発用のスクリプト（`scripts/` と `docs/tests/`）はこの目安の対象とする**（4.66.0。利用者の判断）。配布物に入らなくても、判定を持つもの（BR-052）は読み手が多く、スタイルシートのような分けられない理由（カスケードの順序）も無い。4.66.0 で `scripts/smoke/main.go`（→ `check.go` / `print.go`）・`harness.js`（→ `collect.js`）・`scripts/e2e/binary.go`（→ `startup.go`）・`scripts/vendorupdate/main.go`（→ `manifest.go` / `files.go`）・`scripts/genlicenses/main.go`（→ `modules.go`）・`docs/tests/gen_manual_test_xlsx.py`（→ `manual_cases.py`）を分けた。**テストのファイルと同梱資産（`frontend/vendor/`）は数えない。**

### IMP-012: パッケージの依存方向 **MUST**

依存は一方向とし、循環を作らない。

```mermaid
flowchart TD
    MAIN["main / desktop<br/>（Wails 依存）"] --> DOC["document"]
    MAIN --> REND["renderer"]
    MAIN --> MDF["mdfile"]
    MAIN --> TREE["filetree"]
    MAIN --> WATCH["watcher"]
    MAIN --> CFG["config"]
    MAIN --> ASSET["assetsrv"]
    MAIN --> OPEN["opener"]
    MAIN --> OSTH["ostheme"]
    MAIN --> BI["buildinfo"]
    MAIN --> SESS["session"]
    MAIN --> PNGS["pngsave"]
    DOC --> REND["renderer"]
    DOC --> MDF
    TREE --> MDF
    SESS --> MDF
    ASSET --> MDF
    OPEN --> MDF
    REND --> LURL["localurl"]
    REND --> MDF
    DOC --> LURL
    ASSET --> LURL
    REND --> ALOG["applog"]
    WATCH --> ALOG
    MAIN --> ALOG
```

- `internal/` 同士の依存は、**`document` → `renderer`** と、**任意のパッケージ → `mdfile` / `localurl` / `applog`** の 2 系統のみとする。それ以外は作らない。共通で必要になった処理は、呼び出し側（`desktop`）で組み合わせる。
- **`desktop` は `renderer` を直接使う**——変換器（`renderer.New`）を 1 つ作って保持し、`document.Load` と編集モードの判断（IMP-102, IMP-109, IMP-190）へ渡す。`internal/` 同士の依存ではないため上の 2 系統の外である（図の矢印は 4.105.0 で足した。それまでは描いていなかった）。
- `mdfile`（IMP-105）を例外としているのは、開けるファイルの拡張子と種類の判定を `document`（IMP-102。種類ごとの読み込み）と `filetree`（IMP-132, IMP-135）と `session`（IMP-193）と `assetsrv`（IMP-161。画像の拡張子と Content-Type の表。4.75.0）が必要とするためである（`opener` は下の `NotFile` だけを使う。図の矢印は 4.117.0 で足した）。**`renderer` も使う**（`<source>` の `srcset` の候補のうち、配信できない拡張子のローカルの画像を落とすため。IMP-116。4.174.0 で図の矢印を足した）。**ファイルとして扱えるかの判定（`NotFile`。`document` の読み込みと書き込み、`assetsrv` の配信、`opener` のエディタに渡す文書の検査、`filetree` の種類の判定）も同じ理由でここに置く**（4.105.0。[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md)）。**`mdfile` は他のどのパッケージにも依存しない葉**であり、これを参照しても重い依存はテストバイナリに入らない。逆に判定を `document` に置くと、`document` 以外の使い手が `renderer` 経由で goldmark と chroma を引き込むことになる。**`mdfile` に依存を追加してはならない。** 依存を持たないことがこの例外の唯一の根拠である。
- `localurl`（AR-040）を例外としているのは、`/__local/` URL を**組み立てる側**（`renderer` の IMP-118）と**解く側**（`assetsrv` の IMP-161）が互いに依存できない一方（**`document` も画像ファイルの版 `Version` を使う**。IMP-102。4.75.0）、両者の規則は必ず一致していなければならないためである。食い違えばローカル画像がすべて 404 になる。逆変換の対を 1 か所に置くことで、片方だけが変わる事故を防ぐ。`mdfile` と同じく**依存を持たない葉**であり、**`localurl` に依存を追加してはならない**。
- `applog`（IMP-023）を例外としているのは、「既定ではログを出さない」（NFR-041）が**判定を 1 か所に集めないと守れない**ためである。`MARKVIEW_DEBUG` の判定が散れば、そのうち 1 か所が漏れて配布物が出力を始める。実際に go-webview2 が標準ロガーへ直接書いていた件（IMP-023）を E2E-104 で検出しており、これは自前のコードでも同じように起こりうる。`mdfile` / `localurl` と同じく**標準ライブラリしか使わない葉**であり、**`applog` に依存を追加してはならない**。
- `internal/` の各パッケージは Wails に依存しない。**Wails の API を呼んでよいのは `package main`（`main.go`）と `desktop` パッケージ（`desktop/` の `.go`。IMP-011）だけとする。** これにより、GUI なしのユニットテストが可能になる（NFR-070）。**「`main.go` と `app.go` の 2 つだけ」ではない。** `desktop/` は責務ごとに分割されており（`bind.go` / `editor.go` / `link.go` ほか）、ファイル名を数え上げる書き方では、追加されたファイルの扱いが読めなくなる。境界は**パッケージ**で引く。**`internal/` から `desktop` を import しない。**
- **図の PNG 保存（FR-123。4.116.0）は、受け取った画像の確かめと保存の名前の規則を新しいパッケージ `internal/pngsave` に置き（IMP-185, IMP-186）、書き込みは `document` の `Replace`（上書き）と `Create`（新しいファイル。IMP-107）を使い、`desktop`（`png.go`。IMP-197）で組み合わせる**（利用者の判断）。`pngsave` は標準ライブラリだけを使い、**`internal/` のどのパッケージからも import しない**（`ostheme` と同じく `desktop` からだけ使う。上の 2 系統の例外の葉ではないため、ほかのパッケージが使うことになったら、この規則を改めてから使う）。**`.png` を足した名前が既にあるときに保存しない・上書きか新しいファイルかの判断も `pngsave` の関数（`Plan`。IMP-186）に置き、`desktop` は `os.Lstat` の結果を渡して呼ぶだけにする**（判断を `desktop` に置かない。UT-002。4.116.0 のレビューで直した）。**書き込みの手順（読み取り専用を置き換えない・リンクは実体・一時ファイルを残さない・権限）を `pngsave` に複製しない**——2 か所に書くと、判定が食い違う（[BUG-034](../bugs/2026-11-30-bug-034-irregular-file-onedrive.md) と同じ形）。`desktop` から `document` を呼ぶのは `internal/` 同士の依存ではないため、2 系統の規則は変わらない。
- **編集モードの書き換え処理と判断（IMP-106〜IMP-109、コードブロックと図の IMP-122、修飾の IMP-124）と、コメントの読み取りと書き込みの判断（IMP-139。4.169.0）は `document` に置く。新しいパッケージ（`internal/editor` など）を作らない。** 位置を求めるには `renderer` の goldmark の構成が要り（IMP-121）、上の 2 系統のうち `renderer` を呼べるのは `document` だけである。**`internal/editor` という名前は特に使わない**——外部エディタの起動（IMP-171）と取り違えやすく、そちらを別パッケージに分けない理由（IMP-170）とも紛れる。
- **判断を伴うロジックを `desktop`（`app.go` ほか）に置かない。** 履歴の操作（戻る・進むで開けなかった項目の取り除きを含む。IMP-191）、起動時の対象解決、表示用パスの算出、**ファイルのダイアログの初めのディレクトリ（IMP-198。4.130.0。`desktop` に直接書いていたため単体テストの対象から漏れ、[BUG-067](../bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md) が残っていた）**は `internal/session` に、**編集モードの状態と書き込みの判断は `internal/document`（IMP-109）に**、**ツリーの操作の検査は `internal/filetree`（IMP-135）に**置き、`desktop` のファイル（`app.go` / `history.go` / `editmode.go` / `tree.go` ほか）からは呼ぶだけにする。`desktop` に置いたロジックは `desktop` のテストとなり、テストバイナリに Wails（Linux では cgo と WebKitGTK）がリンクされるため、単体テストの前提（UT-002）が崩れる。

## 10.3 実装規約（IMP-020 系）

### IMP-020: 命名 **SHOULD**

| 対象 | 規約 | 例 |
| --- | --- | --- |
| パッケージ名 | 小文字 1 語。複数形にしない | `document`, `filetree` |
| 公開型 | パッケージ名を語頭で繰り返さない | `filetree.Node`（`filetree.FileTreeNode` としない） |
| コンストラクタ | `New` + 型名（型が 1 つなら `New`） | `renderer.New()` |
| エラー変数 | `Err` + 内容 | `ErrTooLarge`, `ErrNotSupported` |
| テスト | `Test` + 対象 + `_` + 条件 | `TestLoad_InvalidUTF8` |

### IMP-021: エラー処理 **MUST**

- 関数は `error` を返して呼び出し元へ委ねる。`panic` は使用しない。
- 事象の判別が必要なエラーは番兵エラー（`errors.New` によるパッケージ変数）として定義し、呼び出し側は `errors.Is` で判定する。
- 文脈を追加する場合は `fmt.Errorf("...: %w", err)` でラップする。
- ユーザに見せる文言はエラー値に含めない。`desktop`（`errors.go`。IMP-011）が `ErrorDTO` の種別へ写し、文言はフロントエンドが選ぶ（IMP-315）。エラー値そのものは開発者向けの英語とする。

主要な番兵エラーは以下とする。

```go
// internal/document
var (
    ErrNotFound     = errors.New("file not found")
    ErrPermission   = errors.New("permission denied")
    ErrNotSupported = errors.New("not a supported file") // 4.75.0。v1.1.0 の ErrNotMarkdown（IMP-102）
    ErrTooLarge     = errors.New("file exceeds the maximum size")
    ErrNeedsConfirm = errors.New("file requires confirmation before rendering")

    // 編集モード（IMP-106）
    ErrBadRef      = errors.New("malformed edit reference")
    ErrRefNotFound = errors.New("edit target not found")
    ErrNotEditable = errors.New("document is not editable")
    ErrChanged     = errors.New("file changed on disk")
    ErrStale       = errors.New("edit instruction is stale") // IMP-109。通知しない
    ErrRejected     = errors.New("edit would change the document structure") // IMP-106, IMP-122（edit-rejected）
    ErrLocked       = errors.New("code block cannot be edited")              // IMP-122（code-locked）
    ErrCannotFormat = errors.New("formatting cannot be applied")             // IMP-124（format-rejected）
    ErrExists       = errors.New("file already exists")                      // IMP-107 の Create（png-exists。4.116.0）

    // コメント（IMP-139。4.169.0）
    ErrNoCommentPlace = errors.New("comments cannot be added to the end of this document") // comment-rejected
    ErrBadComment     = errors.New("malformed comment request")                            // 通知しない（stale と同じ扱い）
)

// internal/pngsave（IMP-185, IMP-186。4.116.0）
var (
    ErrInvalid  = errors.New("not a valid PNG")     // png-invalid
    ErrTooLarge = errors.New("image too large")     // png-invalid
    ErrExists   = errors.New("file already exists") // Plan（IMP-186）。png-exists
)

// internal/filetree（IMP-131, IMP-135。4.75.0）
var (
    ErrOutsideRoot = errors.New("target is outside the tree root")  // PathTo（IMP-131）。表示中の文書がツリー外（FR-052）
    ErrNotInTree   = errors.New("path is not shown in the tree")    // 何もしない
    ErrMissing     = errors.New("path no longer exists")            // not-found
    ErrNotDir      = errors.New("not a directory")                  // CanRead（IMP-131。FR-039。4.131.0）。not-found（opener.ErrNotDir は open-failed）
)

// internal/opener（IMP-170, IMP-171）
var (
    ErrUnsupportedScheme = errors.New("unsupported URL scheme")
    ErrNotFound          = errors.New("file not found")
    ErrNotAbsolute       = errors.New("editor path must be absolute")
    ErrSelf              = errors.New("MarkView cannot be used as an editor")
    ErrNotDir            = errors.New("not a directory") // IMP-173（4.75.0）
)
```

- **パッケージが違えば、同じ名前の番兵エラーも別の値である**（`document.ErrNotFound` と `opener.ErrNotFound`）。写すときは経路ごとに分ける（IMP-315。エディタは `editor-failed`、リンクの委譲とファイルマネージャは `open-failed`）。

### IMP-022: パニックの遮断 **MUST**

FR-111（異常終了の回避）を実装レベルで保証するため、以下の 2 点で `recover` を行う（ほかに、扱いの違う 3 か所が自分の中で回復する。下記。4.117.0・4.258.0）。

1. `desktop` の各バインドメソッドの入口（バインドメソッドを持つファイル。いまは `bind.go` / `clipboard.go` / `editor.go` / `editmode.go` / `tree.go` / `history.go` / `png.go`（`png.go` は 4.116.0。4.117.0 で書き足した）/ `comment.go`（4.169.0）。回復の関数は `recover.go`。IMP-011）。**扱いは IMP-310 に従う**（IMP-310 が正。4.76.0。4.105.0 で IMP-310 にそろえた——それまで `ReadDir` を通知しないものに含めて読め、`NoteWindowSize` が無く、`link.go` を入口に挙げていた（`FollowLink` の入口は `bind.go`））。
   - 文書を開くもの: 状態画面（UI-052）の `render-error`
   - エディタのメソッド（`ListEditorsForTree` を含む）: `editor-failed`
   - 編集モードの書き込みの 6 つと、コメントの書き込みの 5 つ（`AddComment` / `UpdateComment` / `DeleteComment` / `MoveCommentsToEnd` / `DeleteAllComments`。4.169.0。後の 2 つは 4.170.0）: `edit-failed`
   - 図の PNG 保存（`SaveDiagramPNG`）: `png-failed`（`SavePNGResultDTO.Error`。IMP-197, IMP-318。4.117.0 で書き足した）
   - Go の `error` を返すもの: `ReadDir` は Go の `error` として返す（展開せずにステータスに出る。IMP-308。4.89.0。**`ErrNotInTree` のときは空の一覧と nil**。[BUG-040](../bugs/2026-11-30-bug-040-readdir-not-in-tree.md)）。`CopyToClipboard` / `ReadClipboard` も Go の `error` として返す（`clipboard` / `paste`）
   - **通知しないもの**: `SetEditMode` とソースの取得（`GetCellSource` / `GetCodeSource`）、ツリーの操作（`OpenFromTree` と `ListEditorsForTree` と `ReadDir` を除く）、**DTO に失敗の欄を持たないバインドメソッド（戻り値なし・真偽値・文字列・設定など）は、パニックを回復しても通知しない**（4.105.0 で一般化した。それまでは `CloseEditor` / `SetEditBoxOpen` だけを挙げていた）——`SetScrollTop` / `UpdateConfig` / `NoteWindowSize` / `SetEditBoxOpen` / `CloseEditor` / `Quit` は何もしなかったものとし、`CanSetTreeRootUp` は偽、`GetTreeRoot` は空文字、`GetAbout` と `GetInitialState` はゼロ値を返す。**`GetInitialState` は回復するとゼロ値を返し、フロントエンドは操作案内（`welcome`）を出す**（IMP-310）

   **すべてを状態画面にしない。** ステータス領域に出る操作で本文が消えると、利用者は何が失敗したのか分からない。
2. `renderer` の変換処理。goldmark 拡張や chroma の想定外の入力で発生したパニックを、変換エラーとして返す。

**自分の中で回復する 3 か所**（変換エラーにも通知にもしない。4.117.0 で書き足した）: コードブロックの色付け（IMP-114。そのブロックだけを色なしで出し、文書の変換は続ける。4.258.0。[BUG-186](../bugs/2026-12-29-bug-186-endless-highlight.md)）と、Front Matter の組み立て（IMP-125。読めないとして器を出し、文書の変換は続ける）と、ウィンドウの状態の取り込み（IMP-194 の `captureWindowState`。取りこぼしても保存を続ける）。

`recover` した内容は、開発モード（IMP-023）でのみ標準エラー出力へスタックトレースを出力する。

### IMP-023: ログ **MUST**

- 既定ではログを出力しない（NFR-041）。
- 環境変数 `MARKVIEW_DEBUG=1` が設定されている場合に限り、標準エラー出力へログを出す。ファイルには出力しない。
- ログ出力には標準ライブラリの `log/slog` を用い、出力先を `os.Stderr` に固定する。

配置は `internal/applog` とする。**依存を持たない葉パッケージ**であり、どのパッケージから参照してもよい（IMP-012）。

```go
package applog

// Enabled は MARKVIEW_DEBUG=1 かを返す。
//
// **環境変数を読むのはこの関数だけとする。** 他のどこでも os.Getenv しない。
// 判定が散れば、そのうち 1 か所が漏れて配布物が出力を始める。
func Enabled() bool

// New は出力先を固定したロガーを返す。
// Enabled() が false なら io.Discard を出力先とする。
func New() *slog.Logger

// Recovered は recover した値とスタックトレースを記録する（IMP-022）。
// where は "renderer.Render" のような発生箇所。
func Recovered(where string, v any)
```

- 関数名を `NewLogger` としない。パッケージ名と語が重複する（IMP-020）。
- **`"1"` 以外はすべて無効とする。** `0` / `true` / 空文字 / 未設定のいずれでも出力しない。ここを緩めると、意図しない値で出力が復活する（UT-806）。
- `Recovered` は `recover` した直後に呼ぶ。スタックは巻き戻ると取れないため、呼び出し側で `debug.Stack()` を持ち回らない。
- 検査は機械的に行える。`grep -rn '"MARKVIEW_DEBUG"' --include=*.go .`（**引用符ごと探す**）が `internal/applog` の 1 ファイルだけを返すこと。引用符を付けないと、語に触れているコメント（`main.go` / `internal/watcher`）まで返る（4.105.0 で実物に合わせた。それまでは引用符を付けない形を書いていた）。

- **標準の `log` パッケージの出力先も捨てる。** 「ログを出さない」は自分が書かなければ満たせるものではなく、**依存ライブラリが標準ロガーへ直接書く**。`go-webview2` は環境の初期化に成功したことを `log.Printf` で報告しており（v1.0.22 の `pkg/edge/chromium.go`）、そのままだと配布物が起動のたびに標準エラーへ 1 行出す。ウィンドウを起動する経路の入口で `log.SetOutput(io.Discard)` を呼ぶ（`applog.Enabled()` が true のときは呼ばない）。MarkView 自身は `log/slog` を使うため、これで自前のログが消えることはない。**ここでも環境変数を直接読まず `applog.Enabled()` を使う**（判定を 1 か所に保つため）。
  - 2026-09-02 に E2E-104 のケース 5 で検出した。**要求としては最初から MUST だったが、誰も確かめていなかった。**

### IMP-024: 並行性 **MUST**

- Wails のバインドメソッドは複数のゴルーチンから呼ばれうる。アプリケーション状態（表示中の文書、ツリールート、履歴）は `App` 内のミューテックスで保護する。
- ファイル監視（`watcher`）はゴルーチンでイベントを待ち受け、チャネル経由で `App` へ通知する。`App` はイベントを受けてからフロントエンドへ送出する。
  - **通知のチャネルへの送信で止まらない**（バッファ 1、未取り出しなら新しい値で置き換える。IMP-140）。受け手は `ioMu` を待つため取り出しが遅れうる。送信で止まると監視のゴルーチンが止まり、`ioMu` を持ったまま `Watch` を呼んだ処理と互いに待ち合う（Windows の fsnotify。IMP-140）。**監視を外すときは、fsnotify の監視ごと閉じる**（`Remove` を使わない。4.193.0。IMP-140）。
  - **`watcher.Watch` / `Unwatch` を `mu` の内側で呼ばない**（IMP-192）。
- 変換処理（`renderer`）は状態を持たず、goldmark インスタンスを使い回す。goldmark の `Convert` はゴルーチンセーフであるため、インスタンスを共有してよい。
- **表示中ファイルの読み直しと書き込みは `App.ioMu` で 1 つずつ順に行う**（FR-143, IMP-190, IMP-195）。錠を取る順序は `ioMu` → `mu` に固定する。**`ioMu` を持ったまま文書を開く処理を呼ぶときは、錠を取らない `openLocked` を使う**（`sync.Mutex` は再入できない。IMP-192）。
- **`golang.org/x/text/collate` の `Collator` は複数のゴルーチンから同時に使えない**（比べるための作業領域を中に持つ）。ツリーの並べ替え（IMP-137）は `ReadDir` の呼び出しごとに作り、パッケージ変数で共有しない（4.116.0。Claude の案）。`ReadDir` はバインドメソッドから並行に呼ばれうる。
- **図の PNG 保存（IMP-197）は `ioMu` を取らない**（表示中のファイルの読み書きではない。4.116.0）。**書き込み（`document.Replace` / `Create`）の間だけ専用の `pngMu` を取り、終了処理（IMP-194）がそれを待つ**（4.117.0。利用者の判断。PNG の書き込みは `pngMu` を持つ間に `ioMu` と `mu` を取らない。終了処理だけは `ioMu` → `pngMu` → `mu` の順に取る。IMP-190）。`target`・`docSeq`・`showing`・表示中の文書の種類を読むときだけ `mu` を取り（設定は読まない）、**保存ダイアログを出している間と書き込みの間は `mu` を持たない**（ダイアログは利用者が閉じるまで戻らない）。
- ゴルーチンはアプリ終了時に必ず停止させる。`context.Context` をアプリのライフサイクルに紐付け、監視ゴルーチンはその `Done` で終了する（NFR-020 のリーク禁止）。

### IMP-025: パスの扱い **MUST**

- 内部で保持するファイルパスは**常に絶対パス**とし、`filepath.Abs` と `filepath.Clean` を通す。
- ユーザに表示するパスは、ツリールートからの相対パス（UI-060）を都度算出する。`filepath.Rel` が失敗した場合、またはツリー外の場合は絶対パスを表示する（FR-052）。**ファイルツリーの `Copy relative path` でコピーする相対パスも、同じ算出による**（FR-036。4.101.0。IMP-191, IMP-196）。
- **Windows では、外から入るパスを、ファイルシステムに記録されている綴り（実物の綴り）に直してから持つ**（`session.ActualPath`。IMP-191, IMP-192。4.144.0。[BUG-075](../bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）。画面は、ツリーの行（実物の綴りで並ぶ）と表示中の文書のパスを文字列の一致で照合する（IMP-248, IMP-300）。受け取った綴りのまま持つと、`readme.md` と打って開いた文書が強調されない。
- パスの比較は、Windows では大文字小文字を区別せず、Linux では区別する。この判定と表示用パス（コピーする相対パスを含む）の算出は `internal/session` に置く（IMP-012, UT-805）。
- シンボリックリンクは `filepath.EvalSymlinks` で解決してから検査する（AR-041, NFR-031。アセットサーバの配信・文書の読み込み・監視・同じファイルの判定）。**ただしファイルツリーの操作の検査と、ツリーのパスのコピーは、ツリー上のパス（解決する前のパス）で見る**（IMP-135, FR-036。4.74.0 の利用者の判断。4.101.0 で本項に書き足した）——ツリールートの外を指すリンクも、ツリーに並んでいる名前のとおりに扱う。

## 10.4 埋め込み（IMP-030 系）

### IMP-030: go:embed の構成 **MUST**

```go
//go:embed all:frontend
var frontendFS embed.FS

//go:embed licenses/THIRD_PARTY.md
var thirdPartyLicenses string
```

- `all:` 接頭辞を付け、`_` や `.` で始まるファイルも含める。
- **埋め込みはルートの `main.go` に置く。** `go:embed` はパッケージのディレクトリより上を参照できない。ライセンス一覧は `desktop.NewApp` へ引数で渡す（`desktop` から埋め込まない。IMP-011）。
- `frontend/vendor/vendor.json` も同じ FS に含め、`buildinfo` から読み出す（IMP-181）。
- 埋め込み対象に不要なファイル（`.map` 等のソースマップ）を含めない。vendor 取得時に除外する（BR-042）。

### IMP-031: ビルドタグ **MUST**

| タグ | 用途 |
| --- | --- |
| `webkit2_41` | Linux ビルドで必ず指定する（AR-003, BR-010） |
| `dev` | 開発ビルド。開発者ツールの有効化に用いる（BR-012） |

OS 差異のある実装（設定パスの解決、既定アプリの起動）は、ビルドタグではなく `runtime.GOOS` による分岐、またはファイル名サフィックスで分ける。後者を優先する。**サフィックスは `_windows.go` と `_other.go`（`//go:build !windows`）の対とする**（IMP-011 の一覧と v1.0.0 の実装）。

- **例外: Linux にしか無い API を使うものは、`_windows.go`・`_linux.go`・`_other.go`（`//go:build !windows && !linux`）の 3 つにする**（4.116.0。ツリーの日時の `times_*.go`。IMP-136。Claude の案）。作成日時を取る `unix.Statx` は Linux にしか無く、`!windows` の 1 つに置くと Windows と Linux 以外では組み立てられない。`_other.go` は更新日時だけを返す（作成日時は取れないとする）。配布物は Windows と Linux だけであり（BR-010）、`_other.go` は開発の手元で `go vet` を通すためにある。

### IMP-032: アプリケーションアイコン **MUST**

UI-025 / BR-013 を実装する。アイコンは 3 つの経路で使われ、それぞれ取得元が異なる。

| 用途 | 取得元 | 実装 |
| --- | --- | --- |
| Windows 実行ファイルのアイコン | `build/windows/icon.ico` | Wails のビルドが実行ファイルのリソースへ埋め込む。Go のコードからは何もしない |
| Windows ウィンドウ・タスクバー | 同上 | 実行ファイルのリソースから OS が自動的に用いる。明示的な指定は不要 |
| Linux ウィンドウ・タスクバー | `assets/icon.png` を `go:embed` したバイト列 | Wails のオプションへ明示的に渡す（下記） |
| 情報ダイアログの表示 | 同上を内部アセットサーバで配信 | `/appicon.png` として提供する（IMP-160） |

```go
//go:embed assets/icon.png
var appIconPNG []byte
```

Wails のアプリケーションオプションには、Linux 向けにこのバイト列を渡す。

```go
wails.Run(&options.App{
    Title:  "MarkView",
    Linux:  &linux.Options{ Icon: appIconPNG },
    // Windows は実行ファイルのリソースから取得されるため、ここでの指定は不要
})
```

- **`assets/icon.ico` を `go:embed` しない。** Windows のウィンドウアイコンは実行ファイルのリソース経由で解決されるため、バイナリに二重に含める意味がなく、サイズを無駄に増やす（NFR-021）。
- 埋め込むのは `icon.png` のみとする。`icon.icns` は埋め込まない。
- アイコンの読み込みに失敗する状況（ファイルの欠落）は、`go:embed` がビルド時に失敗するため実行時には起こらない。実行時のフォールバック処理を書かない。

## 10.5 テスト方針（IMP-040 系）

> [!NOTE]
> 本節はテストに関する**実装側の前提**（何をテスト可能な形に保つか）を定める。テストの書き方・禁止事項・具体的なケースは [30. 単体テスト仕様: 方針と禁止事項](30-test-policy.md) と [31. テストケース](31-test-cases.md) で定める。記述が食い違う場合は 30 / 31 章を正とする。

### IMP-040: テストの対象 **MUST**

GUI に依存しない層にユニットテストを用意する（NFR-070）。**対象と対象外の判断は UT-002 を正とする。** 下の表はパッケージごとの主な観点であり、個々のケースは 31 章にある。

| パッケージ | 主なテスト対象 | 対応要求 |
| --- | --- | --- |
| `mdfile` | 拡張子と種類の判定（Markdown・図・画像。大小の別、多重拡張子、境界）、`IsText` / `IsOpenable`、画像の Content-Type の表、**ファイルとして扱えるかの判定（`NotFile`。`ModeIrregular` をファイルとみなす。BUG-034。4.105.0）**、**`.wavedrom`（4.131.0）** | FR-010, FR-025, FR-026, FR-027, FR-031, FR-143, FR-151 |
| `localurl` | `/__local/` URL の組み立てと解読（**逆変換の対**。UT-808）、画像の版（`Version`。IMP-118） | AR-040, FR-014 |
| `document` | BOM・改行コード・不正 UTF-8 の処理、サイズ判定、読み込みエラーの分類、**書き換え位置と生バイト列の対応・`Patch`・置き換え・取り消し履歴・編集モードの状態と判断（`EditSession`。IMP-109）・鍵の引き継ぎの条件（IMP-102）**、**コードブロックと図の書き換え（`PlanCode`。IMP-122）・修飾（`PlanFormat`。IMP-124）・画像ファイルの読み込み（中身を読まない。IMP-102）**（4.76.0）、**新しいファイルの作成（`Create`。既にあれば `ErrExists`。IMP-107。4.116.0）**、**コメントの読み取り・書く形・取り除き方・行番号のずらしと、書き込みの判断（IMP-139, IMP-109。4.169.0・4.170.0）** | FR-021, FR-016, FR-110, FR-140〜FR-147, FR-027, FR-123, NFR-030, FR-160, FR-161, FR-162, MD-093 |
| `renderer` | GFM・Alerts・脚注・絵文字・数式・Mermaid 抽出・**PlantUML 抽出と指令の検査**・**WaveDrom 抽出**（4.131.0）・サニタイズ・アンカー生成・**文書の id の接頭辞（AR-053）**・**目印の付与（図のブロックを含む）と書き換え位置の特定**（`Render` と `Locate` の番号が一致すること。**脚注の中も**。BUG-027）、**見える文字の対応付け（IMP-123）・図のファイルと画像ファイルの変換（IMP-126〜IMP-128）**（4.76.0）、**画像 URL の書き換え（生 HTML の `img` を含む。BUG-033。4.105.0）**、**Front Matter の区切りと表と原文・読めないときと上限（IMP-125）、行番号の目印（IMP-129）**（4.116.0。4.117.0 で書き足した）、**表の属性（MD-072）**（4.131.0）・**注釈の位置（`CommentBlocks`。IMP-139。4.169.0）・`source` の `srcset`（IMP-116。4.171.0）** | MD-020〜MD-091, FR-022, FR-025〜FR-027, FR-028, FR-029, FR-141, FR-142, FR-145〜FR-147, AR-053, NFR-030, MD-093 |
| `filetree` | フィルタ規則、除外ディレクトリ、並び順（**名前・作成日時・更新日時と向き。IMP-137。4.116.0**）、件数上限、**表示する種類（IMP-134）・ツリーの操作の検査（IMP-135）**（4.76.0）、**日時の取得（IMP-136。4.116.0）**、**ツリールートにできるかの確かめ（`CanRead`。IMP-131。4.131.0）** | FR-031, FR-032, FR-036, FR-037, FR-038, FR-039, NFR-030, NFR-035 |
| `config` | 保存先の解決、破損時のフォールバック、範囲外値の丸め、ツリーのフィルターの既定値（4.76.0）、**行番号・Front Matter・PNG の倍率と背景・ツリーの並び順の既定値と丸め（4.116.0）**、**`GitHub view` の既定値（4.131.0）**、**図の見た目の 5 項目とコメントペインの表示の既定値と丸め（4.169.0）** | UI-112, UI-113, FR-037, FR-028, FR-029, FR-038, FR-123, FR-072, FR-073, FR-160 |
| `watcher` | デバウンス、削除とリネームの区別、監視対象の切り替え、**実体のディレクトリの監視（IMP-141）** | FR-014, AR-070 |
| `assetsrv` | 拡張子の許可・拒否、パス正規化、ヘッダ、配信してよいファイルか（`mdfile.NotFile`。BUG-034。4.105.0） | AR-041, NFR-031 |
| `opener` | 引数の組み立てと起動前の検査（実際の起動は行わない） | FR-050, FR-036, FR-090 |
| `ostheme` | レジストリ値と gsettings 出力の解釈（実際の問い合わせは行わない） | FR-071 |
| `applog` | `MARKVIEW_DEBUG` の判定と出力先の切り替え（`"1"` 以外はすべて無効） | NFR-041 |
| `buildinfo` | `vendor.json` の解析と環境情報の組み立て | BR-042, UI-100 |
| `session` | 表示履歴（**戻る・進むで開けなかった項目の取り除き**。BUG-023。4.76.0）、起動時の対象解決、表示用パスの算出（**ツリーでコピーする相対パスを含む**。UT-805。4.105.0 で書き足した）、**同じファイルの判定（`SameFile`。UT-809）**、**起動したウィンドウを画面に収める大きさ（`FitWindow`。UT-820。4.105.0。4.117.0 で書き足した）**、**ファイルのダイアログの初めのディレクトリ（`DialogDir`。IMP-198。4.130.0）**、**外から入るパスを実物の綴りに直すこと（`ActualPath`。UT-832。4.144.0）** | FR-051, FR-013, FR-052, FR-140, FR-036, UI-011 |
| `pngsave` | 受け取った PNG の確かめ（署名・IHDR・一辺と面積・大きさ）、保存の名前（`DefaultName` / `EnsureExt`）、書き込み方の判断（`Plan`）、図の種類（`ValidKind`）（IMP-185, IMP-186。4.116.0。4.117.0 で書き足した。`Plan` を `desktop` から移したのは単体テストの対象にするため） | FR-123, NFR-020, NFR-030 |
| `scripts/domids`・`scripts/smoke`・`scripts/vendorupdate`・`scripts/jscheck`・`scripts/ghcompare`（**判定だけ**） | 同梱資産と画面の id の衝突、描画スモークの結果の判定（ページが返した事実から合否を決める関数）、同梱資産の更新でリリースを止める判定（ライセンスと告知の照合。UT-818。4.81.0 で書き足した）、**使われていない UI 文言と `Tab` の判定の場所（UT-830）**、**GitHub との違いの振り分けと要素の対応付け（UT-831。この道具は合否を出さないが、振り分けを誤ると本当の違いが埋もれる。利用者の判断）**（どちらも 4.133.0） | BR-043, BR-052, BR-054, BR-055, AR-053 |

### IMP-041: ゴールデンテスト **SHOULD**

`renderer` の変換結果は、`testdata/` の入力 Markdown と期待 HTML を対にしたゴールデンテストで検証する（BR-053, UT-214）。

- 期待値の更新は `go test ./internal/renderer -update` で行えるようにする。
- 期待 HTML は整形して保存し、差分がレビューで読めるようにする。
- **更新時は差分を必ず確認する**（UT-039）。無検証の再生成は、誤りを期待値として固定する。

### IMP-042: テストで行わないこと **MUST**

- WebView を起動する自動テストは行わない。CI ランナーでの安定性が確保できないため。表示の確認は BR-054 のスモークテストと手動確認による。
  - **E2E-104 / E2E-105 の起動確認は例外とする**（4.104.0 で書き足した）。配布物を起動して WebView を初期化し、一定時間後に終了させるだけで、**ウィンドウ内を操作しない**（E2E-002, E2E-020）。初期化の失敗（WebView2 ランタイムが無い・WebKitGTK の版が違う）は、ここでしか自動では捕まらない。
  - 描画スモークテスト（BR-054）はこれに当たらない。**MarkView を起動せず**、`frontend/` を配信したヘッドレスブラウザで本番のモジュールを読み込み、`lazy.js` の描画と、BR-054 の表が定める検査のための関数の呼び出し（目印の照合、表の並べ替えの比較など）だけを走らせるものであり、ウィンドウの操作も要素のクリックもキー入力も行わない。
- ネットワークアクセスを伴うテストを書かない。リモート画像（MD-071）の検証は手動とする。**起動確認が開く文書のリモート画像を WebView が取りに行くことはあるが、合否はそれに依存させない**（E2E-020。4.104.0）。

## 10.6 要求一覧

| ID | 概要 | 必須度 |
| --- | --- | --- |
| IMP-001 | 要求仕様との関係 | MUST |
| IMP-002 | 記述の範囲 | MUST |
| IMP-010 | 言語とツール | MUST |
| IMP-011 | ディレクトリ構成 | MUST |
| IMP-012 | パッケージの依存方向 | MUST |
| IMP-020 | 命名 | SHOULD |
| IMP-021 | エラー処理 | MUST |
| IMP-022 | パニックの遮断 | MUST |
| IMP-023 | ログ | MUST |
| IMP-024 | 並行性 | MUST |
| IMP-025 | パスの扱い | MUST |
| IMP-030 | go:embed の構成 | MUST |
| IMP-031 | ビルドタグ | MUST |
| IMP-032 | アプリケーションアイコン | MUST |
| IMP-040 | テストの対象 | MUST |
| IMP-041 | ゴールデンテスト | SHOULD |
| IMP-042 | テストで行わないこと | MUST |
