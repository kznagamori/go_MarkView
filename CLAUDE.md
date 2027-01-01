# CLAUDE.md

MarkView — Markdown の**閲覧に特化した**軽量デスクトップアプリケーション（Go + Wails v2）。

## 現状

**最新のリリースは `v1.2.0`**（2027-01-01）。**次は `v1.2.1-rc.1`**（範囲はまだ決めていない。現在地は進捗ファイル）。

| 区分 | いまの状態 |
| --- | --- |
| **リリース済み** | `v1.0.0`（2026-09-07）、`v1.1.0`（2026-10-05。編集モード・図と画像の拡大表示・表の並べ替え・右クリックメニュー）、`v1.2.0`（2027-01-01。`main` の `377a52b`。足したものは下の行） |
| **直前の rc** | `v1.2.0-rc.10`（2027-01-01。タグは `3b0a38e`。`v1.2.0` と中身が同じ）。**手動テスト 141 件を行い、OK 138 / NG 2 / 対象外 1**。**NG 2 件（E2E-239・E2E-413）を残したまま、リリースには十分と利用者が判断した** |
| **v1.2.0 で足したもの** | 図と画像のファイルの表示（FR-025〜FR-027）、ツリーの右クリックメニュー・フィルター・並び順・「上へ」（FR-036〜FR-039）、コードと図の書き換え・取り消し線・文字色（FR-145〜FR-147）、行番号（FR-028）、Front Matter の見せ方（FR-029）、図の PNG 保存（FR-123）、WaveDrom（FR-150, FR-151）、`GitHub view`（FR-072）、図の見た目の設定（FR-073）、コメント（FR-160〜FR-164）、図とコードの切り替え・表の拡大画面（FR-124〜FR-126）、新しいウィンドウ（FR-054）、本文に重ねるボタンの表示・非表示（FR-127。rc.9） |
| **未修正の不具合** | **起票したものは無し。** BUG-001〜BUG-249 は、直したか、決着している（BUG-239 は、コードを変えず、目安を改めた）。直さずに違いを書いたものは、MD-003 の 2 つ目の表と調査報告にある。**`v1.2.0-rc.10` の手動テストで見つけ、まだ起票していないものがある**（一覧は `docs/history.md` の「まとめ」。扱いは v1.2.1 で決める） |
| **未実施** | **無し**（v1.2.0 の手動テストは rc.10 で全件行った）。v1.2.1 で 41 章を改訂したら、その rc で全件やり直す（E2E-201） |
| **ある** | `main.go`（ルート。CLI・埋め込み・Wails の起動）と `desktop/`（Wails との境界。`App` とバインドメソッド）、`internal/` 14 パッケージ、`frontend/`（HTML / CSS / JS / アイコン / **同梱資産は Mermaid・KaTeX・PlantUML・WaveDrom・JSON5 の 5 つ**。PlantUML にはテーマの定義 `themes.js` も入る）、`go.mod`、`wails.json`、`scripts/`（`copyicons`・`genchroma`・`genlicenses`・`smoke`・`gentestdata`・`e2e`・`pack`・`vendorupdate`・**`domids`**・**`jscheck`**・**`ghcompare`**）、`licenses/THIRD_PARTY.md`、`testdata/`（`showcase.md`・`smoke.md`・`images/`・`e2e/`）、`docs/`（利用者向け 5 文書と索引 + `img/` の画面キャプチャ 63 枚（と showcase の見本の画像 3 枚）+ 仕様 20 文書 + `bugs/` の調査報告 250 件（番号の無い 1 件を含む） + `tests/`（記録用 Excel の生成スクリプトと実施記録））、`assets/`、`.github/workflows/`（`ci.yml`・`release.yml`）、ルート `README.md` |

**これまでの経緯・不具合の一覧・過去の rc の結果は [`docs/history.md`](docs/history.md) にある。** 次のときに読む（全体ではなく、語で探す）。

- 見つけた症状が、前に起きた不具合と同じでないかを調べるとき（不具合の一覧に、症状・ケース・直した場所がある）
- 決まりがなぜあるのかを知りたいとき、直した所をもう一度変えるとき（そこから調査報告へたどる）

> [!IMPORTANT]
> **「前の rc で OK だったから無い」とは言えない。** これまでの教訓が 3 つある（経緯は `docs/history.md`）。
>
> - **手動テストは不具合を通り抜けさせる**（BUG-006 / BUG-007 は、rc.2 の 67 件を通り抜けた）
> - **片方の OS だけでは見えない不具合がある**（BUG-008 / BUG-009 は、初めて Linux を実施した rc.3 で現れた）
> - **確認内容があいまいだと、実装が無くても OK が付く**（UI-031 は、未実装のまま 2 回 OK になった）

**Linux のビルド、Linux でだけ走る単体テスト、`-race` は CI でしか走らない**（この開発ホストには cgo も、Linux の Go も無い。`GOOS=linux` の `go vet`・`go test -c`・`govulncheck` は手元で回せる）。**rc.6 の実装からは、Linux PC（L1）の仮想の画面（broadway）で実物の WebKitGTK を動かして確かめた**（利用者の判断。実際の画面を使うときは、そのたびに伺う）。**仮想の画面では GNOME の振る舞い（窓の最大化など）は見えない**——rc の手動テストで見る。

> [!NOTE]
> **41 章の「確認内容」は番号付きになった**（E2E-200, E2E-204）。**不具合の指摘は「E2E-223 の確認内容 2 が NG」と番号で行う。** 記録用 Excel にも同じ番号で出る。同じ原因の NG には同じ不具合番号（`BUG-nnn`）を付ける。
>
> `v0.1.0-rc.1` / `rc.2` は CI を試すための試験用タグであり、E2E-205 の検証対象ではない。

> [!IMPORTANT]
> **ルート `README.md` は配布アーカイブに同梱され、引数なし起動で最初に表示される文書でもある**（BR-020, FR-013, E2E-211）。GitHub の顔であると同時に、受け取った人が最初に読むものになる。
>
> - **配布物に無いパスへの相対リンクを書かない。** `docs/` への参照は絶対 URL にする。相対リンクが許されるのは、同梱される `LICENSE` だけ
> - 利用者向けドキュメントは `docs/`（`usage.md` / `markdown.md` / `showcase.md` / `settings.md` / `troubleshooting.md` と索引の `README.md`）。**`docs/` 内どうしは相対リンクでよい**。同じ場所に一緒に置かれるため
> - `docs/showcase.md` は「こう書くと、こう出る」の見本。**`testdata/showcase.md` とは別物**（あちらは描画を固定するゴールデンテストの入力であり、こちらは利用者が読む対訳）。記法を足したときは両方を見る
> - 日本語で書く。UI-024 が英語と定めているのは UI 文言・エラーメッセージ・`--help` / `--version` の出力であり、文書は含まない
> - **画面を説明する記述は、仕様書の図（03 章）か `frontend/index.html` を開いてから書く。** ペインの並びは `Files` → `Outline` → 本文であり（コメントペインは、本文ペインの中の右端の細い列。UI-059）、ツールバーのボタンは **v1.2.0 でいつも出す 16 個と、編集モードの間だけ出す 2 つ**——群ごとに区切り線で分け、`Back` `Forward` | `Open` `Reload` | `File tree` `Outline` `Line numbers`（行番号。番号付きの箇条書き）`Front matter`（Front Matter の見せ方を 非表示 → 表 → 原文 と巡る。コードの書かれた紙）`Comments`（コメントペインを出す・隠す。吹き出し）`Overlay buttons`（本文に重ねるボタンを出す・消す。重なった 3 枚の板（`stack`）。**出している間が押した見た目**）`GitHub view`（GitHub に上げたときと同じ見た目に切り替える。本の形（`repo`））`Diagram style`（図の見た目の枚を開く。つながった 2 つの箱）`Theme` | `Open in editor`（エディタで開く。**四角から矢印が出る形**）`Edit mode`（編集モード。チェック付きの四角）| `Strikethrough` `Text color`（編集モードの間だけ）と、右端の `?`（UI-020。検索と倍率のボタンは無い。**`Line numbers` と `Front matter` は rc.4 の後の追加要望で、`GitHub view` は rc.5 の後の追加要望で、`Comments` と `Diagram style` は rc.6 の後の追加要望で、`Overlay buttons` は rc.8 の後の追加要望で足した**——いつも出すのは `v1.2.0-rc.4` までは 10 個、rc.5 は 12 個、rc.6 は 13 個、rc.7・rc.8 は 15 個。**最小のウィンドウ幅では、同じ大きさのボタンはもう 1 つも足せない**——編集モードの 18 個は、間隔を詰めて 576 px（Linux の最小は 588。詰める境目は 656 px）で、19 個では 606 px になる——次に足すときは、先にまとめ方を決める）。**ファイルツリーのツリールートの名前の行の左に「上へ」（`Up`）のボタンがある**（UI-035。rc.6）。**ファイルツリーのボタンはアウトラインの左**（ペインの並びとそろえた）。**ファイルツリーペインの見出しには、並べ替え（`Sort`）とフィルター（`Filter`）のボタンがこの順に並ぶ**（UI-030）。**鉛筆は本文の中のコードブロックと図の編集のボタン**である（UI-053）。**v1.1.0 は 8 つ**（`Open` `Reload` `Theme` `Outline` `Files` と、鉛筆の `Open in editor`・`Edit mode`・`?`）、**v1.0.0 は 7 つ**で、`Edit` は「エディタで開く」を指していた。**利用者向け文書は、実装した版の `index.html` に合わせて書く。** **間違えても機械が教えてくれない種類の記述**である
> - **画面の見た目と操作は、MarkView の画面キャプチャで説明する**（NFR-073。4.100.0）。対象は `usage.md`・`settings.md`・`troubleshooting.md`・`markdown.md`。PNG を `docs/img/` に置いて相対パスで参照し、**文章と表は残して、キャプチャに写したものを文章でも説明する**（代替テキストには何が写っているかを書く）。部品の多い画面は番号と枠を書き込み、本文の表で番号ごとに説明する。**ルートの `README.md`・索引の `docs/README.md`・`docs/showcase.md` には載せない**（README は配布アーカイブに同梱されるが、アーカイブは階層を持たず画像を同梱できない。BR-021）。Windows・Light・倍率 100 % で撮り、写すのは MarkView 自身の `docs/` と検証用データ（書き換える画面は写しで）。**個人を特定しうる情報（利用者名・コンピュータ名と、それらを含む絶対パス）を写さない。** **画面を変えたら、その画面のキャプチャも撮り直す**（rc を打つ前に。BR-080）。rc.3 から rc.9 まで使っている道具は `workspace/tmp/_capture/`（コミットしない。使い方は進捗ファイル。**rc.7 からは、見えないデスクトップで撮る**——利用者の画面に何も出ない。変わっていない画面の 10 枚が、rc.6 の画像と 1 バイトも違わないことを確かめた。**撮った画像は前の画像と画素で比べ、変わったものだけを差し替える。** 図の見た目だけを見せる画像は、本文に重ねるボタンを消して撮る（FR-127）。ドラッグ中の案内の 1 枚だけは利用者が撮る。利用者のマウスとキーボードに触れずに、UI Automation と WebView の窓へのメッセージで操作する。分けた TMP / TEMP で起動する。**ツリーの行のツールチップは WebView のネイティブの窓で、窓へのメッセージでは出ず PrintWindow にも写らないため、利用者の許可を得て本物のマウスで出し、画面から写した**）
> - **アスキーアートの画面図は置かない**（NFR-073。同じ画面を 2 つの形で持つと、画面を変えたときに片方が古いまま残る）。画面ではない図（ファイルの中身の例など）をアスキーアートで書くときは、組み立ててから桁を検証し、枠内は ASCII のみにする（日本語の全角幅で崩れるため）

仕様は `specs-4.2.0` タグの時点で一度完成しており、その後の改訂は `docs/specs/README.md` の改訂履歴に記録する（現在 **4.343.0**）。実装時は**仕様を正とし、迷ったら実装ではなく仕様を読む**。仕様と違う判断をしたときは、同じ変更で仕様書を直し、**改訂履歴に 1 行足して版を上げる**（NFR-071）。

> [!IMPORTANT]
> **進捗の唯一の状態は `workspace/plans/implementation-progress.md`**（現在地・タスク一覧・検証ログ・決定と逸脱の記録・未解決の課題）。作業を始める前に読む。手順は同じディレクトリの `implementation-prompt.md`——**v1.2.0 の手順は終了した**（2027-01-01 にリリース）。v1.2.1 の範囲が決まるまでは、次の手順の始め方だけを書いてある。
> **`workspace/` は `.gitignore` で除外されており、コミットされない。** 別クローンや `git clean -xdf` では失われるため、仕様に関わる決定はここに書いたうえで `docs/specs/` へ反映する。

## 仕様書の構造

`docs/specs/README.md` が索引。5 層構成で、**上位が下位を規定し、矛盾したら上位を正とする**。

| 層 | 文書 | ID | 内容 |
| --- | --- | --- | --- |
| 要求 | 01〜07 | `FR` `UI` `MD` `AR` `BR` `NFR` | 何を満たすか（238 件。v1.2.0 の 12 件も、実装・表示・テストの仕様まで書いた。4.79.0。4.100.0 で NFR-073 を、4.114.0 で rc.4 の後の追加要望の 8 件を、4.131.0 で rc.5 の後の追加要望の 12 件を、4.169.0・4.170.0 で rc.6 の後の追加要望の 8 件を、4.186.0 で rc.7 の後の追加要望の 6 件を足した） |
| 実装 | 10〜13 | `IMP` | どう作るか（185 件） |
| 表示 | 20〜22 | `DSP` | どう見えるか（99 件） |
| 単体テスト | 30〜31 | `UT` | 部品が正しいか（190 件） |
| E2E テスト | 40〜41 | `E2E` | 配布物が動くか（168 件。うち手動テストのケース 141 件） |
| 横断 | 90 | — | 要求 ↔ 実装 ↔ 表示 の対応表 |

実装に着手するときは `docs/specs/90-traceability.md` で要求 ID から `IMP` / `DSP` を引く。必須度は RFC 2119（MUST / SHOULD / MAY）。

## 破ってはいけない規約

いずれも仕様に根拠があり、**破ると別の要求が成立しなくなる**もの。ID は根拠。

### 構造

- **`internal/` は Wails に依存しない。** Wails の API を呼んでよいのは `main.go`（`package main`）と `desktop/`（`package desktop`）だけ（IMP-012）。これが崩れると単体テストに GUI 依存が付いてくる（UT-002）。**ルートに Go のファイルを足さない**——ルートは `main.go` と `console_*.go` だけにする（IMP-011。4.60.0。利用者の判断）。`App` のメソッドを持つファイルは `App` と同じ `desktop/` にしか置けない（Go は 1 ディレクトリ 1 パッケージ）。
- **`App` の公開メソッドはすべてフロントエンドから呼べる**（Wails の `Bind`。IMP-300）。公開メソッドは IMP-310 の一覧に限る。**ライフサイクルの関数（`onStartup` ほか）を公開メソッドにしない**——Wails は起動オプションに渡された関数を関数名で照合して外すだけであり、`main.go` で包んで渡すと JavaScript から呼べるようになる。`desktop.LifecycleOf` で取り出す。
- **判断を伴うロジックを `app.go` に置かない。** 履歴・起動時の対象解決・表示用パスの算出（**ツリーの相対パスのコピーも同じ `session.DisplayPath`**。FR-036）・**同じファイルの判定（`session.SameFile`）**・**起動したウィンドウを画面に収める大きさ（`session.FitWindow`。UI-011。[BUG-035](docs/bugs/2026-11-30-bug-035-window-fit-screen.md)）**は `internal/session` へ、編集モードの判断と、コメントの読み取り・書く形・書き換えの組み立て（IMP-139）は `internal/document` へ、**ツリーの操作の検査（`filetree.Check`）は `internal/filetree` へ**、**図の PNG の確かめと保存の名前・書き込み方の判断（`pngsave.Check` / `Plan`）は `internal/pngsave` へ**、**ファイルのダイアログの初めのフォルダ（`session.DialogDir`。IMP-198。[BUG-067](docs/bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）と、外から入るパスを実物の綴りに直すこと（`session.ActualPath`。IMP-025。[BUG-075](docs/bugs/2026-12-15-bug-075-path-spelling-tree-highlight.md)）は `internal/session` へ**、**ツリールートを移す前に、移る先を読めるかの確かめ（`filetree.CanRead`。FR-039）は `internal/filetree` へ**（IMP-012, IMP-191, IMP-193, IMP-109, IMP-131, IMP-135, IMP-185, IMP-186）。**新しいウィンドウをずらす段数（`session.ParseCascade`・`CascadeShift`）と、起動のオプションで渡されたツリールートの扱いも `internal/session` へ置く**（FR-012, FR-054）。
- **`internal/` 同士の依存は 2 系統のみ**（IMP-012）。`document → renderer` と、任意のパッケージ → **葉パッケージ**（`mdfile` / `localurl` / `applog`）。葉は標準ライブラリしか使わず、**葉に依存を追加してはならない**。それ以外の共通処理は `app.go` で組み合わせる。**`mdfile` は名前に反して Markdown だけでなく、開けるファイルの 3 種類（Markdown・図・画像）の拡張子と種類を決める**（IMP-105。v1.2.0）。拡張子の表を 2 か所に書かない（FR-010, FR-022）。**文書と画像を「ファイルとして扱えるか」も `mdfile.NotFile` の 1 つで決める**——`Mode().IsRegular()` で判定しない。Windows の再解析ポイントは Go で `ModeIrregular` になり（`IsRegular` が偽）、場所ごとに判定が違うと「開けるのに書き込めない・画像が出ない」が起きる（IMP-105。[BUG-034](docs/bugs/2026-11-30-bug-034-irregular-file-onedrive.md)。OneDrive のクラウドのファイルで起きると見立てたが、rc.2 の W1 では起きなかった）。**エディタの実行ファイルの検査だけは `IsRegular` のまま**（IMP-172）。
- **`internal/pngsave`（図の PNG の確かめと保存の名前。FR-123）は標準ライブラリだけを使い、`desktop` からだけ使う**——`internal/` のどのパッケージからも import しない（葉の例外ではない。ほかのパッケージが使うなら IMP-012 を改めてから）。**書き込みは `document` の `Replace`（上書き）と `Create`（新しいファイル）を `desktop`（`png.go`）で呼び、書き込みの手順を `pngsave` に複製しない**（読み取り専用・リンク・一時ファイル・権限の判定が 2 か所で食い違う。BUG-034 と同じ形。IMP-012, IMP-107）。
- フロントエンドから任意のパスを開く汎用 API を作らない。開く経路は 6 つに限る（IMP-300, IMP-192）。**ドロップは、空のパスを除いてから扱う**（`session.DropPaths`。Linux の Wails は、ファイルでないものを空のパスで渡す。IMP-313。[BUG-248](docs/bugs/2027-01-01-bug-248-drag-inside-window-error.md)）。**ファイルツリーの操作（開く・展開・エディタで開く・ファイルマネージャで開く・ツリールートにする・絶対パスと相対パスのコピー）はフロントエンドからパスを受け取るが、すべて `filetree.Check` を通し、いまのツリーに出ているものだけを受け付ける**（IMP-135, IMP-196, NFR-030）。形が正しくても信じない。**`Set parent as tree root` はパスを受け取らない**（親は Go 側で求める）。**パスのコピーは `Copy absolute path`（`CopyTreePath`）と `Copy relative path`（`CopyTreeRelativePath`）の 2 つ**（FR-036。rc.2 までは `Copy path` の 1 つ）——相対パスの起点はツリールート（表示中の文書ではない）、区切り文字は OS のもの、末尾に区切り文字を付けない。ツリールートの名前の行は `Copy absolute path` だけ。**展開（`ReadDir`）で `ErrNotInTree` が返ったら、空の一覧と `nil` を返す**（通知しない。下の枝とまとめると nil の参照で落ちる。IMP-196。[BUG-040](docs/bugs/2026-11-30-bug-040-readdir-not-in-tree.md)）。**ツリールートを 1 つ上へ移す操作（「上へ」・`Alt+↑`・`Set parent as tree root`）は、移る先を `filetree.CanRead` で読めると確かめてから `App.treeRoot` を変える**（FR-039, IMP-196, IMP-273。rc.6）。**ツリールートを変えたら ①ツリールート → ②表示用パス → ③ツリーの順に当てる**——表示用パスより先にツリーを読み直すと、表示中の文書の強調と経路が出ない（IMP-319, IMP-320。[BUG-068](docs/bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）。**ファイル選択ダイアログと保存ダイアログには、`session.DialogDir` を通したディレクトリだけを渡す**（文書のフォルダが無くなっても、リンクのフォルダでも出す。出せなければ `dialog-failed`。[BUG-067](docs/bugs/2026-12-13-bug-067-open-dialog-missing-tree-root.md)）。
- **ツリーの並び順（FR-038）は Go が並べてから 1000 件で切る**（`filetree.sortNodes`。IMP-131, IMP-137）。画面で並べ直さない。**名前は `golang.org/x/text/collate`（`language.Und`・`Loose`・`Numeric`）で比べ、`Collator` は `sortNodes` を呼ぶたびに作る——パッケージ変数で共有しない**（複数のゴルーチンから同時に使えない。IMP-137）。表の並べ替え（`Intl.Collator`）と同じ規則であり、同じ例を Go（UT-302）と描画スモーク（UT-814 のケース 19・20）で突き合わせる。並び順は `desktop` が `App.cfg` から作り、ツリールートごとに覚えない。日時は Windows は列挙の情報、Linux は `statx` で取り、取れなければ 0（最も古いものとして並ぶ。IMP-136）。

### Markdown 変換

- **変換とシンタックスハイライトは必ず Go 側。** JS の Markdown パーサやハイライタを入れない（AR-031）。フロントで実行するのは Mermaid・KaTeX・PlantUML・WaveDrom（と、WaveDrom の原文を読む JSON5 の解析器）だけ。**WaveDrom の原文（WaveJSON）を Go 側で解かない**（Go が出すのは図のブロックと目印だけ。AR-031）。
- **`html.WithUnsafe()`（IMP-111）と bluemonday サニタイズ（IMP-116）は対で意味を持つ。** 片方だけ変更しない。
- **生 HTML（インラインと HTML ブロック）を書き出すときに GFM の tagfilter を当てる**（`rawfilter.go`。MD-072, IMP-111。[BUG-084](docs/bugs/2026-12-19-bug-084-raw-html-disallowed-tags.md)）——`title` `textarea` `style` `xmp` `iframe` `noembed` `noframes` `script` `plaintext` はタグごと文字で出す。**名前の後ろが `/` なら、`>` が続かなくても当てる**（`<script/x>`。GFM は `/>` だけだが、トークナイザは名前を `/` で切る。4.161.0）。**`noscript` はタグの名前を読み替える**（`golang.org/x/net/html` のトークナイザは中身を文字として読む）——**トークナイザがタグとして読む所だけ**（属性の値・注釈の中は読み替えない。区切りは `rawscan.go` がトークナイザに合わせる。HTML ブロックは行をつないで 1 回だけ当てる。4.161.0）。ほかの許さない要素は `AllowElementsContent` でタグだけを落とし、中を残す——**bluemonday の既定（中身ごと飛ばす）に戻さない**（閉じが無いと後ろの本文がすべて消えた）。文字にしたタグは見える文字に数える（IMP-123）。
- **サニタイズの許可リストに `svg` を追加しない。** Alerts のアイコンは Go 側で出さず、フロントが後処理で付与する（IMP-112, IMP-225）。**Alert にするのは文書の一番外側の引用だけ**（MD-040。リスト・引用・脚注の中は普通の引用。[BUG-025](docs/bugs/2026-11-08-bug-025-nested-alerts.md)）。
- **`style` を許すのは `span` の `color` で、値が文字色の一覧（FR-147）にあるものだけ**（MD-072, IMP-116）。サニタイズの後の走査で `style` を外して `md-color-<名前>` のクラスに置き換え、色は CSS が与える（Dark では Dark の色）。**`md-color-*` を `class` の許可リストに入れない**——入れると、書き手が「画面では色が付くのに Go が色と読まない `span`」を作れ、修飾の書き換え（IMP-124）と画面が食い違う。配置・大きさ・重なりの指定は許さない（生 HTML をチェックボックスやセルの上に重ねさせない）。**`align` は値が `left` / `center` / `middle` / `right` のものに限り、文字を持つ要素のどれにも（`alignTextElements`）・`img`・`table` と表のセルに許す**（MD-072, IMP-116。[BUG-041](docs/bugs/2026-11-30-bug-041-raw-html-align.md)・[BUG-151](docs/bugs/2026-12-27-bug-151-align-elements.md)）。すぐ中が `<code>` の `<pre>` だけは落とす（`preAlign`）。**ブロックの要素を許可に足すときは、`allowedElements`・`alignTextElements`・`visible.js` の `LI_BLOCK_TAGS` の 3 つをそろえる**（`section`。[BUG-197](docs/bugs/2026-12-30-bug-197-section-tag.md)）。`img` の `left` / `right` はフロントエンドが画像の器へ写す（IMP-228）。**回り込む器は文字の側に外側の余白（倍率 100 % で 20px。倍率に追随）を取り、中の画像をブロックにする**——GitHub は `img[align]` そのものに 20px の `padding` を付ける。器の内側の余白（`padding`）にしない（器の右上のボタンが、左に寄せた画像で画像の外へずれる。DSP-121。[BUG-078](docs/bugs/2026-12-17-bug-078-aligned-image-gap.md)）。**余白は本文の幅から引かない**（器は `width: 100%`・`max-width: max-content`）——引くと、本文より広い画像が GitHub より 20px 小さくなる。余白は本文の左右の余白に収まり、本文ペインは横にはみ出さない。**`width: max-content` と書かない**（表のセルの中で列を押し広げる）。**文字との縦の位置（`middle`・`absmiddle` など）を写した器も、中の画像をブロックにする**（器が 1 行分の高さを持つと、小さい画像ほど下にずれる。[BUG-096](docs/bugs/2026-12-19-bug-096-inline-image-vertical-position.md)）。**画像の器に手を入れたら、器を外した同じ `img` と位置・大きさ・まわりの高さを比べる。** **表の属性（`colspan` / `rowspan` / `valign` / `width` / `height` と、`tr`・`thead` などの `align`）も、値を正規表現で縛って GitHub と同じ範囲だけ許す**（MD-072, IMP-116。rc.6）。**`align` と `valign` の値は大文字と小文字を区別しない**（`CENTER` も効く）。**値を縛らずに許可を広げない**——ただし、`img` の `width` / `height` で縛るのは**頭の数の大きさ**であり、後ろに付いた余分な文字は通す（`sizePattern` の 1 か所で決め、`imageframe.js` の `writePercent` とそろえる。[BUG-148](docs/bugs/2026-12-27-bug-148-image-size-trailing-text.md)）。表の外の属性（`start`・`value`・`type`・`dir`・`lang`・`title`・`hspace`・`hr` の `width`・`clear`・`nowrap`・`frame`・`rules`）と `id`（どの要素にも）・`a` の `name` も 4.160.0 で足した（[BUG-085](docs/bugs/2026-12-19-bug-085-raw-html-attributes.md)・[BUG-086](docs/bugs/2026-12-19-bug-086-raw-html-id-anchor.md)）。`caption` は許可要素から外した。 **`open` は `details` にだけ許し、値は見ない**（`ontoggle` は通さない。[BUG-081](docs/bugs/2026-12-18-bug-081-details-open.md)）。
- **裸の URL は `bareLinkExtension`（IMP-138）で読み、goldmark の `extension.Linkify` を戻さない**（4.163.0。[BUG-093](docs/bugs/2026-12-19-bug-093-bare-url-autolink.md)）。**GitHub は 2 段でリンクにし、決まりが違う**——1 段目は Markdown の文字（終わりは ASCII の空白か `<`）、2 段目は変換した HTML の文字（生 HTML・Front Matter の表・角括弧の中。全角の空白でも終わり、対の無い全角の閉じの括弧も落とす。`a` `pre` `code` `kbd` の中は見ない）。1 つにまとめない。**終わりは既定の表示と `GitHub view` で違う**（MD-003。利用者の判断）: 既定は ASCII でない文字の手前、`GitHub view` は GitHub と同じく空白まで。Go は範囲の違う所だけを `span[data-link-github]`（鍵付き）で囲み、`githublinks.js` が範囲を替える。**空白の無い長い 1 行で、URL ごとに行の終わりまで見直す書き方にしない**（時間が 2 乗に伸びる。UT-235 のケース 37）。
- **生 HTML の `<img>` の `src` も、画像の記法と同じ規則（IMP-118 の `rewriteImageURL`）で書き換える**——サニタイズの後の走査で、**どの画像も 1 回だけ**（IMP-116。rc.2 までは画像の記法だけを書き換え、生 HTML の相対パスの画像は壊れた画像になっていた。[BUG-033](docs/bugs/2026-11-30-bug-033-raw-html-img-relative.md)）。**画像の記法の書き換えをサニタイズの後へ移さない**（`![](C:/img/a.png)` が `c:` のスキームとして先に落ちる）。走査では Go が書き換えた URL と書き手の URL を形で見分けられないため、画像の記法の URL に**変換ごとの乱数の印**を付けて走査で外す（書き手の `/__local/…` も 1 回書き換える。UT-210 のケース 15・16）。**印を出力のどこにも残さない**（文字として読む要素の中も。ケース 18）。生 HTML の `<img>` で、ドライブ文字で始まるパスは表示しない（制限。MD-072。GitHub も表示しない）。**空白を含む `<img src>` と `<a href>` は、サニタイズの前の走査（`beforeSanitize`）で空白を `%20` に置き換える**（[BUG-087](docs/bugs/2026-12-19-bug-087-raw-html-url-space.md)）。**リンクのドライブ文字で始まる絶対パス（`[a](C:/docs/a.md)`）は、サニタイズの許可を広げずに `href` を `/C:/…` の形で出し、開くときに戻す**（FR-050, IMP-118, IMP-120, IMP-312。[BUG-074](docs/bugs/2026-12-14-bug-074-drive-letter-link.md)）。生 HTML の `<a href="C:/…">` は文字だけになる（制限）。
- **サニタイズの前後の走査をするかと、画像の記法の URL に印を付けるかは、`walksAround`（`sanitize.go`）の 1 か所で決める**（IMP-116, IMP-118。[BUG-097](docs/bugs/2026-12-20-bug-097-toml-front-matter-image.md)）。走査するのは、生 HTML があるときと、**TOML の Front Matter があるとき**（別の goldmark で描くので、構文木からは中が分からない）。別々に判定すると、画像の URL を 2 回書き換えて壊す。
- **生 HTML の `<img>` の `width` / `height` は `50%`・`200px` も通し、`<picture>` の `<source>` は `media`・`type`・`srcset` を通す**（MD-072, IMP-116。4.171.0。[BUG-100](docs/bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。**bluemonday は `srcset` の URL を見ない**ので、サニタイズの後の走査で候補を 1 つずつ組み立て直す（この走査を通さずに許可しない）。`media` か `type` の形が合わない `<source>` は**要素ごと**落とす（属性だけ落とすと、いつも選ばれる）。明暗の選び分けは `picturetheme.js` が `media` を書き換えて行う——WebView に任せると、アプリのテーマではなく OS の設定に従う（IMP-226）。
- **文書の一番外側に直にある生 HTML の `<img>` を、1 枚ずつ `<p>` で包む**（`rootimage.go`。MD-071, IMP-116。4.181.0。[BUG-113](docs/bugs/2026-12-20-bug-113-image-only-line.md)。GitHub と同じ）。**一番外側かは、木を組んで決める**——開いたタグを数えると、閉じ忘れた `<p>` や `<b>` の後ろで取り違える。GitHub に貼り付けて上げた画像（`https://github.com/user-attachments/assets/…`）だけは包まない（利用者の判断）。
- **書き手の生 HTML が閉じていないまま、後ろに続けて書かない**（IMP-111, IMP-125）。文書の終わりでは改行と注釈の閉じを補い（脚注の一覧が消えた。[BUG-107](docs/bugs/2026-12-20-bug-107-unfinished-html-at-end.md)）、TOML の本文の部分は開きと閉じをそろえてから器に入れる（本文が丸ごと消えた。[BUG-111](docs/bugs/2026-12-20-bug-111-toml-body-unclosed-html.md)）。
- **行き先が空か `#` だけのリンクも、リンクとして出す**（`emptylink.go`。FR-050。[BUG-106](docs/bugs/2026-12-20-bug-106-empty-link-destination.md)）。空は押しても何も起きず、`#`（と、目印の無い `#top`）は文書の先頭へ移る。
- **生 HTML の `<pre lang>` は、同じ言語のフェンス付きのブロックを組み立てて本文と同じ goldmark にもう一度通す**（`prelang.go`。IMP-115。[BUG-088](docs/bugs/2026-12-19-bug-088-raw-html-pre-lang.md)）。**目印は `<鍵>:<種類>:h<n>` にして、書き換え（FR-145）の対象にしない**——`walkRefs` の番号を動かさない（動かすと編集で別のブロックを書き換える）。編集の入口（`codeedit.js`・`editmode.js`）は `refs.js` の `isEditableRef` を使う。
- chroma は **`WithClasses(true)` 必須**。インラインスタイルを出すとテーマ切り替えのたびに再変換が要る（IMP-114, UI-105）。
- 見出し ID は goldmark の `WithAutoHeadingID` を使わず、GitHub 互換のスラッグを自前生成する（IMP-111, IMP-117, MD-021）。**`id` 属性の値は `user-content-` + スラッグ**とし、スラッグそのものは変えない（AR-053）。
- Mermaid ブロックには `data-source` を付ける。描画後に `<pre>` が SVG へ置き換わり原文が失われるため（IMP-115）。**PlantUML と WaveDrom も同じ**（IMP-115, IMP-119）。**あわせて変換ごとの鍵の付いた `data-ref`（`<鍵>:mermaid:<n>` / `<鍵>:plantuml:<n>` / `<鍵>:wavedrom:<n>`）を付ける**（IMP-120）。**`class="code-block"` と `data-source` は生 HTML でも書ける**ため、フロントは鍵の合うブロックだけを描き、鍵の合うブロックの `data-source` だけをコピーする（[BUG-014](docs/bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。
- **Front Matter は前処理（`internal/renderer/frontmatter.go` の `preprocess`）が区間を決め、YAML も TOML も本文から除いて goldmark に渡さない。`goldmark-meta` を戻さない**（MD-073, IMP-111, IMP-125。4.116.0）。`goldmark-meta` は前後の空白を除いて `-` だけでできた行をすべて区切りとみなし、YAML を読めないと Front Matter の行を本文に残した（[BUG-042](docs/bugs/2026-12-06-bug-042-front-matter-delimiters.md)）。**区切りは 1 行目の `---` / `+++` だけの行**（後ろの空白とタブは許し、行頭の空白・`----`・`...` は区切りとしない）、**閉じが無ければ本文**、**読めなくても本文に出さない**。**区間は前処理の 1 か所で求め、器・書き換えの位置（`Locate`）・行の目印・見える文字（`Visible`）が同じずれ（`shift`）を使う**（IMP-121, IMP-123, IMP-129）。器（`div.front-matter`。鍵付きの `data-ref`）は構文木に入れず、`Render` が goldmark の出力の前に置いて、まとめてサニタイズに通す。原文は `div.code-block` で包まない（コピーと編集のボタンの対象にしない。UI-057）。
- **YAML は `go.yaml.in/yaml/v3`、TOML は `github.com/pelletier/go-toml/v2` の `unstable`**（AR-032, IMP-010, IMP-125）。`gopkg.in/yaml.v3` は 2025-04 にアーカイブされたため使わない。**`unstable` は互換を約束しない API であり、`go.mod` で版（いまは v2.4.3）を固定し、自動で上げない**——上げるときは IMP-125 の前提（値のノードの生のバイト列とキーの位置）をソースで読み直す。TOML のキーの行は `Parser.Shape` ではなく `Raw.Offset` から行の索引で引く（`Shape` は呼ぶたびに入力の先頭から数え、キー 20,000 個で 4.6 秒かかった。4.123.0）。
- **行番号の目印（`data-line="<鍵>:<行>"`）は Go が常に付け、構文木の子の並びを変えない**——目印のノードを差し込まず、属性で付ける（IMP-129。行番号を出していなくても付ける）。差し込むと Alerts の判定（引用の最初の子が段落か）が外れ、脚注の一覧で goldmark が落ちた（実現性検討の試作）。生 HTML のブロックの前だけ `span.line-mark` を書く。**中身が注釈だけのブロックには付けない**（4.171.0。[BUG-098](docs/bugs/2026-12-20-bug-098-comment-line-number.md)。末尾のコメントを足しても引いても HTML が変わらないこと——本文を描き直さない根拠——も、これに乗っている。FR-161）。**目印と器を除けば、付けても付けなくても同じ HTML になる**ことを UT-230 のケース 19 が見る。行はファイルの物理行（Front Matter の行も数える）。サニタイズは `data-line` を決めた要素に限り、値が `^[0-9a-f]{16}:[1-9][0-9]*$` の形のものだけを通す（IMP-116）。

### GitHub の描き方に合わせた変換

rc.8 で、GitHub の公開ファイルと突き合わせて足した決まり（IMP-111, IMP-112, IMP-117, IMP-125, IMP-145〜IMP-148）。**どれも「GitHub の実物で確かめた形」だけを変えており、未確認の形は仕様か調査報告に「未確認」と書いてある。**

**共通**

- **「どの要素の中か」は、開いたタグの数ではなく、組み立てた木で決める**（`mathplace.go`・`mathopencode.go`・`alertplace.go`・`mathhtml.go`）。閉じ忘れがあると、数では取り違える。
- **文字の全体を、場所ごとに探し直さない。** 長い 1 行や、閉じていない `<!--` が続く文書で、時間が 2 乗に伸びた（BUG-142・BUG-191）。閉じが無いと分かった始まりは、同じブロックの後ろでは探さない（`rawunclosed.go`）。
- **途中で付ける印は、変換ごとの乱数を含めて作り、最後に出力の全体から取り除く**（場所ごとに取り除かない。BUG-155・BUG-179）。サニタイズは、印の付いた名前だけを通す（脚注のクラス。`footnoteclass.go`）。
- goldmark はどれも `newParser()` で組み立てる（本文・TOML の本文・数式を守らない解析器）。**goldmark を上げるときは、振る舞いを写した部分を読み直す**——`lazytag.go`・`lazytable.go`・`tablecolumns.go`・`tableend.go`・`tableloose.go`・`rawdecl.go`。
- `testdata/showcase.md` の行を増減したら、中のコメント 3 つの行番号も直す。`testdata/smoke.md` に足したら、`scripts/smoke` の `layout.go` の一覧と、`marks_test.go`・`refs_test.go`（scale 部の図なら `scale_test.go`）の数も直す。

**表とタグだけの行**

- **見出しの行と区切りの行の列の数が違えば、表にしない**（`tableExtension`。`extension.Table` を直に使わない。BUG-202）。区切りの行が、見出しの行と同じ入れ物（引用・項目）に届いていなければ、これも表にしない（BUG-212）。
- **表は、リスト・字下げのコード・下線の見出しの始まりで終わる**（`tableend.go`。BUG-203）。入れ物に届いていない行は、外の段落になる（BUG-213）。見出しの行だけの表の後ろに項目が続くリストは、広いリストにする（BUG-214）。
- **リストの項目・引用・表のすぐ次の、タグだけの行は、続きにせずそこで切る**（`lazytag.go`。[BUG-177](docs/bugs/2026-12-29-bug-177-tag-line-after-list-or-quote.md)・BUG-195）。`</style>` などの閉じだけの行、`<pre/>`、`</br/>` の扱いも同じファイルにまとめてある（BUG-196・BUG-204・BUG-215）。
- **合わせないと決めたもの**（MD-003 の 2 つ目の表）: 閉じていない `<select>`、表の中の `|` だけの行、` ```math ` と `$` の数式が一緒にあるリストや折りたたみ（GitHub は ` ```math ` をコードのまま出す。**`testdata/showcase.md` の見本では、この 2 つを同じリストに書かない**——`ghcompare` に毎回出る）。`<video>` は、中の文字を出したままにする。

**Alert**（MD-040, IMP-112）

- 種別の行は、書かれたままの行ではなく**見える文字**で決める（`alertmarker.go`。行の終わりの `\`・`<br>`・注釈は種別の行に含める。BUG-160）。種別の後ろの空白は、段落を終わらせるタグ（`<div>` など）の前なら無いものとみなし、`<br>` の前では落とさない（BUG-227）。**本文が無ければ、普通の引用のまま**（`alertbody.go`。BUG-176）。`<details>` や `<div>` の中の引用は Alert にしない（`alertplace.go`。[BUG-175](docs/bugs/2026-12-29-bug-175-alert-inside-html-element.md)）。**リストの項目の中では、すぐ外の要素が HTML の表のセルだと分かったものだけを Alert にする**（[BUG-224](docs/bugs/2026-12-30-bug-224-alert-in-list-item-table-cell.md)）。Alert を探すときは `eachAlertPlace` を使う（文書の直下だけを見ない）。**種別の後ろが `<div>` などのブロックのタグなら、開きの `<p>` を書かない**（`headOf`。題の下に空の段落ができる。BUG-226）。
- **引用のまま木に組んでから、箱に替える**（`alertbox.go`。BUG-189）。中で閉じ忘れた `<div>` が、後ろの本文を飲み込まない。**Alert の変換（優先度 75）は、数式の変換（80）より先**（BUG-188）。

**数式**（MD-060, IMP-146, IMP-148）

- **`$` は、次の `$` だけを見て決め、先の `$` まで探さない**（BUG-142）。閉じの直後が ASCII の英数字か `_`、閉じが `\$` なら文字。変数の名前と金額を数式にしない。
- **独立した行に描くかは、Go の印 `data-display` だけで決める**（BUG-145）。`$$…$$` のほかに文字の無いタグ・画像・注釈しか無い段落も、独立した行に描く（`mathdouble.go`。BUG-172・BUG-173・BUG-190）。リストの項目・折りたたみ・セルの中では、`GitHub view` だけ独立した行にしない（BUG-159）。
- **既定の表示の範囲は変えず、`GitHub view` だけを GitHub の範囲にする**（`data-math-github` / `data-tex-github` / `data-math-only-github`。入れ替えは `githubmath.js` だけ。[BUG-143](docs/bugs/2026-12-27-bug-143-github-view-math-text.md)・[BUG-152](docs/bugs/2026-12-27-bug-152-github-view-math-backslash.md)・BUG-158・BUG-164）。
- **コードの中の `$` は数式にしない**——生 HTML の `<code>`・`<pre>`、間に空行のあるもの、閉じ忘れも（`rawCodeRecorder`・`openCodeSpans`。BUG-165〜BUG-170）。タグの切れ目をはさむ `$…$` も（`mathtagcut.go`。[BUG-216](docs/bugs/2026-12-30-bug-216-math-across-tags.md)）。
- HTML のブロックの中の数式は、変換した HTML から作る（`mathhtml.go`。[BUG-153](docs/bugs/2026-12-27-bug-153-html-math.md)）。`GitHub view` の `math` の `text-align: start` を外さない（L1 で、寄せた式がばらける）。
- **KaTeX の MathML は、狭い空き（`\,` など）を、WebView が無視する形で置く。** 描いた直後の `spaceMathML`（`githubmath.js`）を外さない（`GitHub view` で空きが消える。[BUG-225](docs/bugs/2026-12-30-bug-225-math-space-lost.md)）。

**絵文字・見出し・コード・Front Matter**

- **ショートコードは `findShortcodes` の 1 か所で決める**（IMP-147。`goldmark-emoji` の構文解析器に戻さない。BUG-146・BUG-147）。文字で出すタグ（tagfilter の 9 種）は、要素ではなく文字として扱い、続いた文字を分けない（[BUG-217](docs/bugs/2026-12-30-bug-217-shortcode-in-escaped-tag.md)）。大きく出す絵文字は `emojisize.go` が包む（IMP-145。BUG-115）。
- **見出しの文字（アウトライン）と、アンカーの元は、別に組み立てる**（IMP-117。BUG-138〜BUG-140・BUG-154・[BUG-222](docs/bugs/2026-12-30-bug-222-heading-filtered-tag-text.md)）。アンカーの決まりは、GitHub の実物と突き合わせてから変える。生 HTML の見出しのアンカーは、HTML が出来上がってから木にして付ける（`rawheading.go`）。
- **コードの太さは `genchroma` の `boldFamilies` で、GitHub の系統ごとに決める。** `ghcompare` が受け入れる太さの違いは、Markdown の水平線と、1 行が長くて色を付けなかった Markdown のブロックの見出しだけ。**本文のコードブロックだけに効く色の規則を足したら、Front Matter の原文（`.front-matter-source`）にも届くかを見る**（DSP-013。[BUG-244](docs/bugs/2027-01-01-bug-244-front-matter-yaml-colors.md)）。
- **1 行が長いコードは、手間を数えて、上限（400 万）を超えたら色を付けない**（`highlightcost.go`。対象は `slowLexers`。[BUG-184](docs/bugs/2026-12-29-bug-184-long-yaml-line-highlight.md)・BUG-185）。**終わらない言語は `highlightlexers.go` で差し替えてある**（BUG-186。chroma を上げるときは、その 3 言語を見直す）。色付けのパニックは、ブロックごとに受け止める。
- **Front Matter は、YAML の一番外が対応表のものだけ**（`---` で始まる文章を消さない。BUG-171）。YAML は行の頭の `...` で終わる（BUG-183）。GitHub が断る YAML のエラーの見た目は、`GitHub view` の間だけ合わせる（`data-escape`・`data-problem`・`data-tail`。BUG-187・BUG-199・BUG-207）。
- `src` のある `<image>` は、サニタイズの前に `<img>` へ替える（許可リストに `image` を足さない。BUG-150）。題の無い `<details>` には、`Details` を足す（`detailstitle.go`。既定の題は環境で言葉が違う。BUG-200）。太字のすぐ内側の太字のタグは出さない（`strong.go`。BUG-208）。`data-no-link-github` のリンクは、`GitHub view` では文字だけにする（BUG-178）。
- **MD-003 の 2 つ目の表に行を足したら、`scripts/ghcompare` の `classify.go` と `classify_test.go` も直す。** 作業用に保存した MarkView の出力を、GitHub の描画と取り違えない（`data-line=` があれば MarkView、`markdown-heading` があれば GitHub）。

### フロントエンド

- **Node.js・バンドラ・UI フレームワークを導入しない**（BR-001, AR-050）。`frontend/` はそのまま `go:embed` される。
- 表示・非表示は `hidden` 属性で切り替える。`style.display` を直接触らない（IMP-202）。**隠す要素の中にフォーカスがあれば、隠す前に移す**——隠した後では、フォーカスが `body` へ落ちて `Tab` の起点が失われる（修飾の群は `#btn-editmode` へ。押せなければ本文ペイン。IMP-260。[BUG-036](docs/bugs/2026-11-30-bug-036-format-group-focus.md)）。
- **文書から生まれる id（見出し・脚注・生 HTML の `id`）は `user-content-` で始め、画面の id はこの接頭辞で始めない**（AR-053）。**本文の要素を id で探すときは `findInDocument` を通し、`document.getElementById` をフラグメントにそのまま使わない**（IMP-223）。文書の書き手は id を自由に決められるため、**名前を避ける方式では防げない**（[BUG-011](docs/bugs/2026-09-14-bug-011-document-id-collision.md)）。**アウトラインとスクロール連動は、見出しを完全な id で `#markdown` の `h1`〜`h6` の中だけ探す**（`findHeading`。IMP-224）——`findInDocument` は接頭辞を補うため、`## user-content-foo` の見出しがあると別の見出しに当たる。
- **`js/visible.js` は自前の他のモジュールを import しない**（IMP-266, IMP-200）。描画スモーク（BR-054）が直接読み、Go 側の見える文字の数え方（IMP-123）と突き合わせる。**どちらかの数え方を変えたら、もう一方とスモークを同じ変更で直す。**
- **目印（`data-ref` / `data-link` / `data-link-github` / `data-line`）と Front Matter の器の鍵を読むのは `js/refs.js` だけにする**（IMP-260。行の目印は `lineOf`、器は `ownFrontMatter`。4.116.0）。サニタイズを通った後の HTML では、生 HTML で書いた属性と GFM や図のブロックが付けた属性を**形で区別できない**。照合を 1 か所でも忘れると、生 HTML の要素が編集・並べ替え・図の描画・コピーの対象になる（NFR-030, [BUG-014](docs/bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。生 HTML で書いた `data-line` で偽の番号を出させず、偽の器を Front Matter として扱わない。
- **行番号は見えている範囲だけに置く**（IMP-267）。全件に置かない——実現性検討の試作は全件に置き、実機の Linux で約 2 秒止まった。**行を数えるのは Go であり、画面は目印の位置に番号を置くだけ**（AR-031）。範囲からはみ出す原文（長いコードブロック・図の原文・Front Matter の原文）が範囲にかかっている間は、スクロールでも置き直す（4.125.0）。**列を出すか・桁・幅は本文を差し替える前（IMP-220 の手順 0c）に当てる**——後で当てると、アンカーで開いた見出しの位置が列の分の折り返しでずれる（4.125.0）。
- **Front Matter の切り替え（非表示・表・原文）は再描画でも文書の切り替えでもない**——Go が表と原文の両方を出し、画面が `hidden` で 1 つだけ見せる（FR-029, IMP-268）。Front Matter は検索の対象であり、鍵の合う器があるときだけ、切り替えで検索を閉じる（4.125.0）。
- **`index.html` の要素に `id="status"` を付けない**（IMP-202）。同梱の `plantuml.js` が `document.getElementById('status')` を決め打ちで探し、**`textContent` を自分のログで上書きする**。ステータス領域の子要素が DOM から消え、**以降のすべての通知（FR-110）が出なくなる**（BUG-006）。ステータス領域の id は **`statusbar`**。**資産は改変できない**（BR-042）ため、避けるのはこちら側である。
- **文書を表示したら本文ペインへフォーカスを移す**（UI-051, IMP-220 の手順 11）。`html, body` は `overflow: hidden` であり、**スクロールする器は `#viewer` だけ**である。フォーカスが外にあると `PageUp` / `PageDown` が空振りする（BUG-007）。**アウトラインの項目を押したときも移す**（[BUG-243](docs/bugs/2027-01-01-bug-243-outline-click-focus.md)）。**`focus({ preventScroll: true })` とする**——付け忘れると `F5` と `Alt+←` のスクロール位置維持（DSP-350）が壊れる。**ただし、ダイアログ・拡大画面の表示中と、ツリーのフィルターの枚・並べ替えの枚の中にフォーカスがある間は奪わない**（IMP-220 の手順 11 の条件 2、IMP-264 の `canTakeFocus`。[BUG-039](docs/bugs/2026-11-30-bug-039-filter-panel-focus.md)。並べ替えの枚は追加要望で足した。**図の保存の枚はここに入れない**——文書を表示する契機では先に閉じ、保存の途中の再描画では枚の中にフォーカスがあっても本文ペインへ移す。UI-051）。**枚は「開いている」ではなく「中にフォーカスがある」で判定する**——開いたままツリーから開いたら本文へ移す。**ツリーの右クリックメニューの `Open` は例外**で、枚の中にフォーカスがあっても本文ペインへ移す（UI-051。4.109.0）。
- **UI 文言はすべて `js/strings.js` に集約する。** 他のモジュールに文字列リテラルを書かない（IMP-290）。
- **英日併記はツールバーのボタンと、ファイルツリーペインの見出しのボタン（並べ替え・フィルター）・「上へ」のボタン・並べ替えとフィルターの選択肢のツールチップだけ**（`Open / 開く`、`Filter / フィルター (Markdown, Diagrams)`、`Sort / 並べ替え (Name, ascending)`、`Up / 上へ (Alt+↑)`。v1.2.0 でフィルターを、追加要望で並べ替えと「上へ」を足した）。他の UI テキストはすべて英語（UI-024）——本文の中のボタン（`Actual size` / `Expand` / `Edit` / `Save as PNG`）・右クリックメニュー・フィルターと並べ替えと図の保存の枚の見出しと選択肢の文言・ツリーの行のツールチップ（作成日時と更新日時）も英語だけである。ロケール判定機構を持たない（NFR-062）。
- KaTeX は `.math-inline` / `.math-block` に対して**要素単位で `katex.render`** を呼ぶ。auto-render を使わない（IMP-232）。
- **本文の `a` を行き先の有無で選ぶときは、`[href]` ではなく `[*|href]` と書く**（DSP-121。[BUG-094](docs/bugs/2026-12-19-bug-094-anchor-without-href-color.md)）。Mermaid の図の中の SVG のリンクは `xlink:href` に行き先を書くため（BUG-015）、`[href]` では行き先が無いものに数えてしまう。
- **Mermaid は 13 で、`@mermaid-js/mermaid-max` を ES モジュールとして `import()` で読む**（AR-021, BR-042, IMP-230, IMP-231。4.168.0。利用者の判断）。`window.mermaid` は使わない。標準の `mermaid` の配布物に替えない——ラベルの HTML・数式・ELK の配置が無い。**`chunks/` のファイルの名前と置き方を変えない**（本体が相対の場所から読む。空のファイルも 1 つあり、要る）。
- **Mermaid の図は、器に入れた後に `bindFunctions(器)` を必ず呼ぶ**（`lazy.js` の `mountDiagram`。IMP-231）。13 の SVG の文字列にはラベルの中身が無く、この関数が差し込む。呼ばないと**文字の無い図**になる。PNG 保存の描き直しは、画面の外の見えない器（`.mermaid-offscreen`）に入れてから文字列に戻す。**`GitHub view` のラベルの絞り込みと線のラベルの枠を外すのも、差し込んだ後に行う。**
- **既定の表示の図は、Mermaid の既定のテーマのまま**（Light は `default`、Dark は `dark`。MD-080, DSP-270。4.168.0。利用者の判断。それまでは影の無い `classic` に固定していた）。**利用者が見た目も色も選んでいない間は、見た目に関わる設定を渡さない**（選んだときだけ渡す。下の「図の見た目の設定」）。資産の更新で既定が変われば見た目も変わる——**黙って変わったことに気づくため、描画スモーク（UT-816）がノードと影の色を見張り、違えばリリースを止める**。止まったら、**新しい見た目を利用者が見てから**期待値と DSP-270 を直す（[BUG-021](docs/bugs/2026-09-28-bug-021-mermaid-neo-look.md) は、気づかずに配布した）。
- **`GitHub view` の図は GitHub に寄せる**（`mermaidstyle.js` の `GITHUB_DIAGRAM` と `GITHUB_VARIABLES`。DSP-024。図の見た目の設定の `GitHub` も同じ設定で描く）。GitHub はまだ Mermaid 12 の `neo` で（2026-12-20 に図のページで確かめた）、13 に同じ見た目は無い。`classic` のテーマに、矢じり・余白・影・枠のグラデーションの値を足している。**合わない所（シーケンス図の行の間隔ほか）は MD-003 の 2 つ目の表にある。GitHub が 13 へ上げたら見直す。** 値を変えるときは `mermaidstyle.js`・`scripts/smoke`（UT-816）・IMP-231 / DSP-024 を一緒に変える。気づく場は E2E-234 の確認内容 7・8 である。 **URL を付けたノードの枠は Dark でも 1 色**で、色は決め打ちせず、グラデーションなしで描き直した同じ図から写す（[BUG-236](docs/bugs/2026-12-31-bug-236-github-view-link-node-gradient.md)）。
- **図の見た目の設定**（FR-073, UI-028, MD-092, DSP-275。rc.7。ツールバーの `Diagram style`）は、Mermaid（`Default` / `Mono` / `Classic` / `GitHub`）・PlantUML（`Default` / `Mono` / `Classic`）・WaveDrom（`Default` / `Mono`）を別々に選び、`Default` では 5 色も選べる。**ファイルと、コピーする原文は変えない。**
  - **図が自分で書いた見た目と色を優先し、1 枚の中で設定の色と混ぜない。** Mermaid は `theme`・`themeVariables`・`themeCSS`・`look` のどれかを書いた図（`hasOwnStyle`。`mermaid.parse` の結果で見る。見た目が `GitHub` のときは見分けない）、PlantUML は `!theme` を書いた図（`followsSetting`）に、設定を当てない（利用者の判断）。
  - **色で項目を見分けるグラフ（円グラフ・ガントなど。`CHART_TYPES`）に、色分けの並びを渡さない**——渡すと、項目がすべて同じ色になる。図ごとに設定が違うため、Mermaid は 1 枚ごとに `initialize` と `render` を組で呼ぶ（IMP-231, IMP-235）。
  - **組み立ては `mermaidstyle.js`・`pumlstyle.js`・`waveskin.js` の、DOM も `state` も読まない関数に置き、Mermaid と PlantUML の色の値は `diagramcolors.js` の 1 か所に置く**（描画スモークが直接読む。WaveDrom の色は `waveskin.js`）。本文・拡大画面・PNG 保存が同じものを使う。
  - **PlantUML には `@start…` のすぐ後ろに `<style>` の行を差し込む。エラー図か空の図が返ったら、差し込まずに描き直す**（IMP-236）——エラー図の行番号がずれ、空の図は真っ白で理由も出ない。`@startsalt`・`@startdot`・`@startcreole` の図には効かない。
  - **色を変えたら、文字が読めることを全種類の図で測る**（描画スモークの style 部。UT-835。文字と地のコントラスト比）。**`Midnight` の Light だけは、箱の中と外で文字の色が違う**——ほかの 9 通りで読めても、ここで地に沈む。**資産の更新で図の種類が増えたら、`CHART_TYPES` と DSP-275 を見直す**（知らない種類は箱の図として扱う）。
  - **図の中のリンクの文字（PlantUML の `[[URL]]`・ガントの `click`）は、処理系が明暗に関わらず 1 つの色で書く**ので、描いた後に `linkcolor.js` が替える（[BUG-241](docs/bugs/2027-01-01-bug-241-diagram-link-color-dark.md)）。**明暗ではなく、文字の下の地とのコントラスト比（4.5）で決める**——Dark で一律に明るい青にすると、書いた人が明るく塗った箱の中で読めなくなる。見た目の `GitHub` のガントは、GitHub の実物を見るまで変えない。
  - **Mermaid の囲み（サブグラフ・状態遷移図の囲み・名前空間）の地を、透明にしない**（`diagramcolors.js` の `groundOf`。DSP-275。[BUG-245](docs/bugs/2027-01-01-bug-245-container-shadow-inside.md)）。影は図形の写しで描くので、塗りが無いと中に透ける。
  - **フローチャートの部品（`.node`）の中を読むときは、`click` で作りが変わることを考える**（`lazy.js` の `isOutsideLabel`。[BUG-242](docs/bugs/2027-01-01-bug-242-midnight-link-node-label.md)）。URL を付けると、形と名前が `a` の中に入り、説明を付けると、`title` が前に入る。「最初の子が形」と決めると、文字の色を取り違えるか、図がまるごと描けなくなる。
- **図のラベルに、本文の文字の決まり（`overflow-wrap` など）を及ぼさない**（`components.css` の `.mermaid-rendered foreignObject`。MD-080, IMP-231）。Mermaid 13 はラベルの幅を `body` の直下で測るため、及ぶと描いた後に折り返しが増えて切れる。描画スモークの scale 部の「切れ目の無い語」が見張る。
- **描く途中の測定を守る対策（`freshmeasure.js`）を戻さない**（4.168.0。利用者の判断）。[BUG-082](docs/bugs/2026-12-18-bug-082-mermaid-stale-layout-measurement.md) と [BUG-083](docs/bugs/2026-12-18-bug-083-mermaid-label-clipped-display-scale.md) の対策は、Mermaid 12 が描く途中の SVG を `getBBox` で測り、幅を `===` で比べていたためのもの。13 は SVG を測らない。**描画スモーク（UT-833）が「描く間に `getBBox` が 0 回」を見張り**、落ちたら対策が要るかを見直す。枠と中身を比べる確かめも、13 の正常な図を弾くので戻さない。
- **WaveDrom は、原文を JavaScript として実行する標準の入口（`eva`・`ProcessAll`・`RenderWaveForm`・`EditorRefresh`）を呼ばない**（MD-089, NFR-030。受け取った文書を開いただけで書き手のコードが動く）。原文は同梱の JSON5 で読み（式は構文エラーになる）、`renderAny` で作った SVG を**文字列のまま `data:` URL にして `<img>` で出す**——`innerHTML` や `DOMParser` で画面の DOM に入れない（WaveDrom の SVG は `text { … }` の規則と重なりうる `id` を持ち、本文や他の図の見た目まで変える）。`renderAny` と `onml` を使うのは `wave.js` の 1 か所だけ（IMP-234）。**描く前に大きさを見積もって止め、見積もりに使った数を値に書き戻してから WaveDrom に渡し、描いた後にも幅・高さ・要素の数を確かめる**（MD-088。負の値・`Infinity`・文字列の数をすり抜けさせない。上限は L1 で測って決めた）。**`skinFor` は写しを返す**（WaveDrom はスキンの要素をそのまま図に入れ、写さないと Dark の色が後の Light の図に残る）。**図の本来の大きさは `naturalWidth` ではなく `width` / `height` 属性から読む**（L1 の WebKitGTK は、縮めて出した SVG の `naturalWidth` に表示中の幅を返す。IMP-228）。
- **`GitHub view` の切り替え（FR-072, IMP-269）は `githubview.js` が受け持ち、`main.js` からだけ import する**（ほかから import すると循環する。ほかのモジュールは `state.gitHubView` を読む。IMP-200）。効くのは Markdown の文書の本文だけで、ツールバー・サイドペイン・ステータス領域と、PlantUML・WaveDrom・画像のファイルは変えない（Mermaid のファイルは図の見た目だけ）。**切り替えで文書を読み直さない**（読んでいた所・編集モード・原寸表示を保つ。図は描き直す）。**編集欄が開いている間は切り替えない**（`edit-busy`）。
  - **4.160.0 で `GitHub view` だけに足したもの**（[BUG-090](docs/bugs/2026-12-19-bug-090-github-view-copy-button.md)〜[BUG-092](docs/bugs/2026-12-19-bug-092-github-view-front-matter.md)）: コピーボタンを GitHub の置き方にする（`github.css` だけ。**既定の表示は枠付きのまま**）／Mermaid のラベルのタグを GitHub の許可リストで絞る（`ghlabels.js` の `githubLabels`）・図の器を最低 180px／Front Matter の別名はエラーと原文、TOML は本文の文字（`frontmatter.js`）。**4.163.0 で、裸の URL のリンクの範囲も足した**（`githublinks.js`。中の要素を作り直さずに動かし、切ると元の HTML に戻る。範囲の中にフォーカスがあれば、切り替えの前に本文ペインへ移す）。
- **`Tab` の判定は `util.js` の `isTabKey` の 1 か所で行う**（IMP-244。[BUG-052](docs/bugs/2026-12-13-bug-052-shift-tab-key-webkitgtk.md)）。**WebKitGTK は `Shift+Tab` の `key` を `"Unidentified"` で届ける**ため、`event.key === "Tab"` だけでは L1 で働かない（`event.code` も見る）。**`scripts/jscheck` が、ほかに `"Tab"` の比較が無いことと、`strings.js` に使われていない文言が無いこと（[BUG-044](docs/bugs/2026-12-13-bug-044-open-anyway-rendering-label.md)）を見る**（BR-052, UT-830。CI が毎回実行する）。
- **入力欄（検索・セルとコードブロックの編集欄・コメントの入力欄）の `Ctrl+Z` / `Ctrl+Y` と、貼り付け・切り取り・字下げの置き換えは自分で行い、編集モードの取り消し（IMP-263）へ回さない**（IMP-264。[BUG-050](docs/bugs/2026-12-13-bug-050-input-undo-webkitgtk.md)。L1 では打った文字が取り消せなかった）。置き換えは `util.js` の `replaceInInput` を通し、**ほかの所で `setRangeText` を使わない**（取り消しの履歴に載らない。`replaceInInput` の中で、エンジンの編集（`execCommand`）が使えないときの落とし先だけ）。**改行を含む文字列は `insertText` ではなく `insertHTML` で入れる**（L1 で 200 行の字下げに 31 秒かかった。4.137.0）。IME の変換中は何もしない。
- **文書を開く操作の戻り値で画面を差し替えるのは、`navigate.js` の `handleResult` の 1 か所だけにする**（IMP-250。4.180.0。[BUG-112](docs/bugs/2026-12-20-bug-112-link-state-screen-edit-box.md)）。応答を待つ間に編集欄が開いていれば控えること（IMP-264）も、ここだけが行う。リンクの分を別に書いていたため、編集欄が入力ごと消え、開いた扱いだけが残って、以後の操作がすべて断られた。**状態画面を出すのは `enterStateScreen` だけ**とする（後始末・上から見せる・本文ペインへのフォーカス。倍率も効く。[BUG-102](docs/bugs/2026-12-20-bug-102-state-screen-zoom.md)）。
- **ツリーで対象の文書までの経路を開くのは、別の文書へ移ったときだけ**（FR-014, FR-032, IMP-211, DSP-331。[BUG-101](docs/bugs/2026-12-20-bug-101-tree-reopens-on-update.md)）。同じ文書の更新では開かない——利用者が閉じたフォルダが、保存のたびに開き直した。
- **状態画面（確認画面・上限超過・描画できなかった画面）と操作案内を出したら、アウトラインを空にする**（IMP-250, UI-052。[BUG-066](docs/bugs/2026-12-13-bug-066-outline-on-state-screen.md)）。前の文書の見出しを残さない。
- `outlineVisible`（利用者の意思・保存する）と `outlineSuppressed`（幅不足による一時抑制・保存しない）を別の変数で持つ（IMP-246, UI-026）。
- Go を経由しない文字列を `innerHTML` に渡さない。UI 文言と**コメントの文**は `textContent`（IMP-220, FR-160）。
- 本文中のリンクは**常に `preventDefault()`**。WebView 内でページ遷移を発生させない（IMP-223, AR-060）。**`click` だけでなく `auxclick` も受ける**——中ボタンは `auxclick` で届き、リンクをたどる処理はその既定の動作である。**左ボタン以外では何もしない**（`event.button` を見る。WebKitGTK 2.46 より前は中ボタンでも `click` を出す。[BUG-016](docs/bugs/2026-09-17-bug-016-link-middle-click.md)）。
- **本文への移動は `util.js` の `openAncestorDetails` を通す**（IMP-241, IMP-223, IMP-224）。検索・アンカー（リンクのクリックと、開いた直後の復元）・アウトラインの 4 か所が同じ関数を使う。**閉じた `<details>` の中は `scrollIntoView` の対象にならない**——大きさは返るのにスクロールは起きず、自動で開きもしない（BUG-004）。**「大きさを持っているか」で検知しようとすると見落とす。**
- **描画エンジンの既定の振る舞いに、要求の充足を委ねない**（NFR-061）。「ブラウザが既定でこう描くから」を根拠に実装を省くと、**その既定が違う環境で要求が満たされなくなる。** **読み込みに失敗した画像は `<img>` を `<span class="img-broken">` へ置き換え、`alt` を `textContent` で描く**（IMP-226, DSP-123）。**WebKitGTK は `alt` を描かず、自前の壊れ画像アイコン（□＋`?`）を描く**——枠だけが出て中身が空になっていた（BUG-008）。**委ねてよいのは、差が出ても要求が壊れないものだけである**（チェックボックスの寸法は 2px 以内の差を許容する。BUG-009）。
- **本文の見た目の基準は 2 つある**（MD-002, MD-003。rc.6。それまでは 1 つで、既定の表示が GitHub を追っていた）。**`GitHub view` は GitHub の「いまの」表示に合わせる**（DSP-024 と `github.css`。違ってよいのは MD-003 の 2 つ目の表だけ）。**既定の表示も GitHub の「いまの」見た目をできるだけそのまま使い、見づらい所だけを変える**（変えた所は MD-003 の 1 つ目の表——行の高さ・日本語の書体・Mermaid の既定のテーマなど。4.149.0・4.150.0 で利用者が 1 行ずつ見直した）。**表に無い違いは拾い漏らしとして直す**（[BUG-069](docs/bugs/2026-12-13-bug-069-github-style-omissions.md)・[BUG-076](docs/bugs/2026-12-16-bug-076-default-view-style-omissions.md)・[BUG-078](docs/bugs/2026-12-17-bug-078-aligned-image-gap.md)）。**GitHub は予告なく体裁を変える**——MarkView を何も変えていなくても、見比べで差が出る。**差が出たら、MarkView の退行か GitHub の変更かを確かめる**（`scripts/ghcompare`。BR-055。rc を打つ前に人が動かす）。**GitHub の変更なら `GitHub view` は追いかけ、既定の表示をどうするかは、そのたびに利用者が、その変更と MD-003 の 1 つ目の表のすべての行について決める**（4.149.0。統一のため）。**既定の表示を黙って GitHub に合わせない。**`v1.1.0-rc.3` では GitHub が水平線を 0.25em の帯から 1px の線に（[BUG-022](docs/bugs/2026-10-04-bug-022-github-hr-thickness.md)）、`v1.2.0-rc.5` では Mermaid の図を `neo` に変えていた（[BUG-047](docs/bugs/2026-12-13-bug-047-github-mermaid-neo-look.md)）。**画像に地を敷かない**（DSP-123。4.150.0。それまでの「透過 PNG の視認性のため」は誤りで、本文の地と同じ色だった）。**`markdown.css` の手本は `github-markdown-css` 5.9.0 であり、GitHub の現在の CSS とは別物である**（同梱資産ではない。DSP-001）。
- **「GitHub はこうする」の根拠にしてよいのは、GitHub のファイルの表示（README とブロブのページ）だけである**（MD-002, BR-055。4.162.0。[BUG-089](docs/bugs/2026-12-19-bug-089-github-view-www-autolink.md)）。確かめ方は 2 つ——**見本**（`testdata/showcase.md` に足し、push した後に `scripts/ghcompare`）と、**公開ファイル**（既存のファイルの描画を `gh api repos/<owner>/<repo>/contents/<path> -H "Accept: application/vnd.github.html"` で読む）。
  - **GFM の仕様の文面と Markdown API は、見当を付けるためだけに使う。** Markdown API のモードは**どちらもファイルの表示と違う**（`gfm` は Issue とコメントの描き方。`markdown` は Alert・タスクリスト・数式を描かない。違いの表は BR-055）。**`mode` を手で書かず、`go run ./scripts/ghcompare -probe <見本.md>` を使う**（いつも両方を呼び、食い違う所を出す）。
  - **仕様・報告書・コメント・利用者への質問に GitHub の振る舞いを書くときは、何で確かめたか（見本・公開ファイル・未確認）を添える。** MD-003 の 2 つ目の表の行には「実物での確かめ」の列がある。
  - **見た目は、CSS の文面ではなく実物のページの計算後の値で確かめる**（`ghcompare -dump`）。GitHub の CSS には `a:not([href])` の下線を消す規則があるが、実物では後ろの規則が勝ち、下線は残る（[BUG-094](docs/bugs/2026-12-19-bug-094-anchor-without-href-color.md)）。
  - **GitHub に合わせる直しは、push した後の `ghcompare` で見本を見るまで「済」としない。** それまでの単体テストと DOM 検査は、自分の前提どおりに動くことしか見ていない。
  - **根拠の誤りが分かったら、同じ確かめ方で得た根拠をすべて確かめ直し、決まりを仕様と本ファイルに書く。** `gfm` の違いには 2026-11-09 に一度気づいていたが、作業の記録に残しただけで、同じ誤りを繰り返した。
- **ツリーのキーボード操作は `#tree` の 1 か所で受け、修飾キー付きは扱わない**（UI-031, IMP-248）。**`Shift+F10` とアプリケーションキーもここで扱わない**——WebView が出す `contextmenu` から、IMP-249 がツリーのメニュー（IMP-270）を開く（v1.2.0）。**`Alt+←` / `Alt+→` は履歴の移動である**（UI-090）——ツリーが横取りすると戻れなくなる。**`Enter` で開いた後のフォーカスは本文ペインへ移す**（IMP-220 の手順 11）。経路ごとに分けない。ツリーに残すと `PageUp` / `PageDown` が効かず、**利用者から見れば BUG-007 と同じ症状になる。** フォーカスリングは **`.tree-item:focus-visible > .tree-row`** に出す——`li` に出すと展開中は配下の木全体が囲まれる（DSP-330, DSP-016）。
- **倍率が変えるのは文字の大きさと `em` で定めた余白だけ**（DSP-021）。**画像・Mermaid 図・PlantUML 図・WaveDrom 図は倍率に追随しない**——固有の px を持ち、**本文幅そのものが 1076 論理ピクセルの固定値**（UI-050。文字の並ぶ幅は 1012px。4.150.0 で GitHub に合わせた。それまでは 980 / 916）であるため上限も動かない。**倍率を変えても、読んでいた所を保つ**（FR-081, IMP-267。rc.6。段落の途中は折り返しが変わるため 1〜3 行前後する——受け入れた。4.152.0）。**「本文幅に従う」ことは「倍率に追随する」ことにならない。**
- **大きさを持たない画像（`width` / `height` の無い SVG）を `naturalWidth` だけで見分けない**——Chromium（W1）は 0 ではなく 300 × 150 を返す。**`naturalWidth` が 0 か、画像の器の中で幅 0 に縮んだものを `is-fluid` とし**（本文の幅いっぱいに描く。IMP-228。[BUG-029](docs/bugs/2026-11-09-bug-029-svg-no-size-collapsed.md)）、**拡大画面の本来の大きさ（`media.js` の `naturalSize`）も同じ判定にする**（IMP-253。判定が 2 か所で食い違い、W1 の `1:1` が 300 × 150 になった。[BUG-038](docs/bugs/2026-11-30-bug-038-expand-nosize-svg.md)）。

### 体裁と位置

rc.8 で足した決まり（IMP-203, IMP-220, IMP-242, IMP-246, IMP-267, DSP-121）。**L1（WebKitGTK）だけの違いは、エンジンの名前ではなく、起動時に測って見分ける**（NFR-061）。

- **CSS の変数は、使う要素にだけ書く**（NFR-012。[BUG-121](docs/bugs/2026-12-26-bug-121-first-resize-style-recalc.md)）。本文の祖先に書くと、書くたびに本文の全体を計算し直す。**書く所を足したら、理由と一緒に `scripts/jscheck/cssvars.go` に登録する**（登録が無いと CI が止まる）。
- **出し入れや幅で変わる余白を、`#markdown` に付けない。** 本文を包む器（`#markdown-frame`）に付ける（IMP-202, DSP-120。[BUG-240](docs/bugs/2027-01-01-bug-240-comment-pane-slow-after-svg-webkitgtk.md)）。WebKitGTK は、文字の入った SVG の画像（README のバッジなど）を一度でも読むと、書体を決めている要素（`#markdown`）の体裁を計算し直すたびに、本文の全体を計算し直す。**L1 で速さを測るときは、`testdata/e2e/README.md` を先に開いてから測る**（開かないと、この遅さが出ない）。器に `position` と書体を付けない。
- **倍率の変更は、続けて届いた分を 1 回にまとめる**（`flushZoom`。[BUG-123](docs/bugs/2026-12-26-bug-123-zoom-slow-webkitgtk.md)）。本文の中のアイコンに `<use>` を使わない。すべての要素の `::before` / `::after` に当たる規則を足さない（どれも L1 で、1 MB の文書の 1 段が数百 ms 延びる）。Linux の書体の並びの `Helvetica` と `Arial` は外さない（記号の絵が変わる）。**速さは、まだ使っていない倍率で測る**——一度使った倍率は、書体を探し直さない分だけ速い（[BUG-239](docs/bugs/2026-12-31-bug-239-zoom-1mb-webkitgtk.md)。Linux の約 1 MB の文書の目安は 5 秒。NFR-012）。
- **決めた位置は、図と数式を描き終え、画像を読み終えるまで保つ**（`readpos.js` の `moveTo`・`holdUntil`。[BUG-124](docs/bugs/2026-12-26-bug-124-scroll-position-diagrams.md)）。途中で離れるときは、画面の位置ではなく、当て直すつもりの値を履歴に記録する。**画像を待つのは最長 3 秒**（`imagewait.js`。手元とネットワークを区別しない。利用者の判断）で、読み終えている画像も `decode()` が済むまで待つ。**画像を器に入れて測る間は本文が一瞬縮むので、位置を控えて戻す**（`keepScrollTop`。外すと、切り詰めを利用者のスクロールと取り違える。[BUG-233](docs/bugs/2026-12-31-bug-233-scroll-position-images.md)）。
- **行番号の高さは `linehead.js` が決める**（先頭のコード・表・見出しは、その 1 行目で測る。読み込めなかった画像は中身に数え、`.table-actions` は飛ばす。Front Matter の表は、値の中の表の 1 行目で測る（`nestedCell`。[BUG-246](docs/bugs/2027-01-01-bug-246-nested-front-matter-line-number.md)）。[BUG-220](docs/bugs/2026-12-30-bug-220-wrapped-table-line-number.md)・BUG-210・BUG-211・BUG-221）。**コードブロックから始まる項目の行と、コードの前の空の `<a>` の行と、コードを包んだ `<div>` などの行には番号を出さない。コードの番号のほうを消さない**（コードの行と番号が合わなくなる。その行のコメントの●は、コードの 1 行目に出す。[BUG-231](docs/bugs/2026-12-31-bug-231-line-number-before-code.md)）。**1 つの行に位置が 2 つあれば、「下」ではなく「いちばん内側」を選ぶ**（`linerows.js` の `innermost`。[BUG-201](docs/bugs/2026-12-30-bug-201-duplicate-line-number.md)）。行の目印が間に入っても、余白の規則が崩れないようにする（`li + .line-mark + li`・`.is-tail`）。
- **リストの項目の頭が、表・コード・数式・水平線・中身の無い要素なら、L1 だけ、項目の印を置く高さ 0 の行を足す**（`decorate.js` の `markItemHeads`・`initItemMarker`・`lowerItemMarkers`。[BUG-192](docs/bugs/2026-12-29-bug-192-list-marker-before-code-block.md)・[BUG-219](docs/bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)・[BUG-223](docs/bugs/2026-12-30-bug-223-list-marker-tall-first-row.md)）。`lh` 単位を使わない。W1 には何も足さない。**描いた図の器には、両方の環境で、本文の 1 行と同じ体裁の印の行を置く**（`components.css`。`GitHub view` の値は `github.css`。外すと、黒丸が図の下端に出る。[BUG-249](docs/bugs/2027-01-01-bug-249-list-marker-below-diagram.md)）。**横に動かす役は、式の外の器ではなく中の `.katex-display` に持たせる**（外の器が動くと、印が切り取られる。[BUG-174](docs/bugs/2026-12-29-bug-174-list-marker-before-display-math.md)）。**`GitHub view` の項目の中の ` ```math ` は、印の行を足さないエンジンでだけブロックで置く**（`github.css`。行の中の箱のままだと GitHub より低くなり、L1 でブロックにすると印の行と式の行が分かれる。[BUG-228](docs/bugs/2026-12-30-bug-228-github-view-math-item-height.md)）。折りたたみの三角も、記号が重なるエンジンでだけ CSS が描く（`initFoldTriangle`。[BUG-156](docs/bugs/2026-12-27-bug-156-list-details-triangle-webkitgtk.md)）。
- **Mermaid の図の影は、ぼかしが無ければ図形の写し（`data-shadow`）で、あれば `<filter>` で描く**（`diagramfix.js` の `drawShadows`。MD-080, IMP-231。[BUG-118](docs/bugs/2026-12-26-bug-118-mermaid-shadow-webkitgtk.md)・[BUG-230](docs/bugs/2026-12-31-bug-230-diagram-drag-slow-webkitgtk.md)）。WebKitGTK は、CSS の `drop-shadow()` を SVG の中では描かず、`<filter>` の付いた図形は動かすたびに描き直す（拡大画面のドラッグが遅い）。**図の中の図形を選ぶ処理と検査は、写しを除く。**
- **図のラベルに及ぼさない本文の決まりに、`text-align` と、`<code>`・`<kbd>` の場所を取る体裁（余白・枠・字の大きさ）も入れる**（[BUG-206](docs/bugs/2026-12-30-bug-206-mermaid-label-kbd.md)・[BUG-218](docs/bugs/2026-12-30-bug-218-mermaid-label-shifted.md)）。Mermaid は、本文の外で測った大きさで箱を決めるため、及ぶと文字が切れる。`code` の中の `<br>` を見せない規則も、図のラベルには当てない（BUG-181）。
- **図の中の SVG のリンクのフォーカスの枠は、`outline` ではなく、リンクの中に置いた四角で描く**（`linkring.js` と `.link-ring`。DSP-016, IMP-296。[BUG-237](docs/bugs/2026-12-31-bug-237-diagram-link-focus-ring-webkitgtk.md)）。WebKitGTK は、SVG の中の要素の `outline` を描かない。**両方の環境で同じにし、図の図形の線の色では示さない**（PlantUML の文字だけのリンクには図形が無い）。本文の変化を見張る所を足したら、枠だけの変化（`isRingOnly`）を除く。図を複製する所では枠を除く（`dropRings`）。
- 見た目を `pre > code` で選ばない（`pre code`。間に要素が入ると、後ろのコードだけが別の体裁になった。[BUG-167](docs/bugs/2026-12-29-bug-167-code-inside-pre.md)）。空のコードブロックは高さ 44px を下限にする（BUG-193）。**コードの右上に重ねるボタンを足したら、コードの右の余白（`components.css` の 44 / 76 / 108px）もその分だけ広げる**——広げないと、右端まで動かしても行の終わりがボタンの下に残る。`GitHub view` は GitHub と同じ 16px のままとし、MarkView だけのボタン（編集モードの鉛筆・Mermaid のコードの表示）が並ぶときだけ空ける（`github.css` の 32px。[BUG-232](docs/bugs/2026-12-31-bug-232-copy-button-over-code.md)）。題の見出しは三角の横に並べ、アンカーのアイコンの基準にしない（[BUG-141](docs/bugs/2026-12-27-bug-141-summary-heading.md)）。
- **検索の比べ方は `searchmark.js` の `fold` の 1 か所**（文字の数を変えない。`İ` や `Σ` でハイライトがずれた。BUG-137）。
- **WebKitGTK は、キーで開いたメニューでも `event.button` に 2 を入れる**（[BUG-122](docs/bugs/2026-12-26-bug-122-keyboard-context-menu-target-webkitgtk.md)）。キーで開いたかを、これで見分けない。

### 図とコード・大きな表・新しいウィンドウ・重ねるボタン

rc.8 の追加要望（FR-124〜FR-126, FR-054, UI-104, IMP-174, IMP-257〜IMP-259）。

- **図とコードの切り替え**（`codeview.js`）: 図は描き直さず、隠して残す。コードは `drawing.js` の `sourcePre` で、Go と同じ形に作る。**隠した `pre` を本文に残さない**（検索とコメントが、隠れた文字を二重に数える）。鍵の合わないブロック（生 HTML の偽の図）は切り替えない。設定に保存しない。
- **重ねる横スクロールバー**（`hscroll.js`）: WebView のスクロールバーを借りない（L1 では薄れて消える）。**スクロールの 1 コマごとに対象を選び直さず、候補を `IntersectionObserver` で見張らない**（表が 1,000 個ある文書で、1 コマが 7〜18 ms 延びた）。新しい「横に動く器」を作ったら、対象の候補に足す（IMP-258）。
- **表の拡大画面**（`tableexpand.js`・`tablebutton.js`）: 表の要素そのものを舞台へ移し、閉じたら戻す。**本文の表を包まない**（余白の規則・検索・行の目印の並びが変わる）。開いている間は、コメントの位置・行番号・横スクロールバーを求め直さない（`is-table-expanded`）。同じ文書の描き直しの前に、表を本文へ返す（`lendTable`）——描き直しの手順は、どれも本文の中だけを見る。 **待ってから描くもの（`drawMath`）は、始めるときに集めた相手も使う**——待つ間に表が舞台へ移る（[BUG-234](docs/bugs/2026-12-31-bug-234-expanded-table-math.md)）。セルの書き換えとコメントは、本文の表でだけ行う。
- **新しいウィンドウ**（`desktop/newwindow.go`・`opener.OpenNewWindow`）: **起動するのは `os.Executable()` だけ**で、引数は `--tree-root` / `--anchor` / `--cascade` とファイルのパスに限る（`NewWindow` に項目を足さない。NFR-035）。値は `=` でつないだ 1 つの引数にする。パスは、いまのウィンドウで開くときと同じ確かめ（`filetree.Check`・リンクの解決）を通す。**利用者が項目を選んだときだけ呼び、いまのウィンドウの状態は変えない**（編集欄を開いていても断らない）。
- **本文に重ねるボタンの表示・非表示**（`overlaybuttons.js`。FR-127, IMP-274, DSP-136。rc.9）: **見せるかを決めるのは `#app` の `is-overlay-hidden` と CSS だけ**で、ボタンを作る側は消しているかを知らない。**`display: none` にしない**——画像のボタンの置き場所を、ボタンの並びの幅から決めている。器ごと `visibility: hidden` にし（見えない器が下の文字の選択を受け取らない）、編集モードの鉛筆だけを見せる。**本文の寸法は 1 つも変えない**（コードの右の余白も残す）。消すボタンにフォーカスがあれば、消す前に本文ペインへ移す。**`checkVisibility()` は、引数なしでは `visibility` を見ない**（ボタンへフォーカスを戻す所は、実際に受け取ったかで確かめる）。**本文の右上に重ねるボタンを新しく足したら、消す対象（`markdown.css`・`overlaybuttons.js` の `HIDDEN`・`scripts/smoke/collectoverlay.js`）にも足す。**

### PlantUML

**Mermaid に似ているが、同じやり方では書けない**。同梱するのは PlantUML 本体ではなく、TeaVM で JavaScript へ移植された `@plantuml/core` である。

- **`viz-global.js` を先に、`plantuml.js` を後に読む**（IMP-230, IMP-233）。逆にすると Graphviz が見つからない。
- **`viz-global.js` の読み込みに失敗したら、PlantUML の描画を一切行わない**（IMP-233）。Graphviz 不在のまま class 図を投げると**処理系ごと止まり、以降のすべての描画が返ってこなくなる**。
- **`render()` は Promise を返さない。** 完了は `MutationObserver` で待つ（IMP-233）。`await` して終わりにできない。
- **図の大きさの上限は `render()` に `maxSvgSize` を渡して明示する**（MD-083, IMP-233。4.64.0）。**値は 100000**（4.96.0。v1.2.0-rc.1 までは 4096。[BUG-030](docs/bugs/2026-11-11-bug-030-plantuml-size-limit.md)）。**1.2026.8 から処理系の既定が 8192 px になった**——省くと同梱資産の更新だけで描ける大きさが変わり、`plantuml-limits.md` の検証が崩れる（次の rc の資産で描画スモークが失敗して見つけた）。1.2026.7 以前は指定を無視する。
- **上限超えの拒否は例外を投げない**（IMP-233）。`render()` は正常に戻り、**出力先の要素へ例外のテキストが書き込まれる**（`Diagram too large for browser rendering: <幅>x<高さ> (max <上限>…`）。**`try` / `catch` ではなく「SVG 以外が入った」経路で拾う。** **`skinparam dpi` はこの移植版では大きさに影響しない**（BUG-010）。
- **`!include` 系の指令は Go 側で弾く**（MD-084, IMP-119, NFR-032）。フロントで `XMLHttpRequest` を潰す方式は採らない。**`from` の無い `!theme plain` は拒まない**（組み込みのテーマ。下の `themes.js`）。
- **`viz-global.js` を改変・再圧縮・結合しない。先頭の著作権表示を削らない**（BR-042）。このファイルには **Graphviz（EPL-2.0）**がオブジェクトコードで入っており、**改変しないことがコピーレフトを伝播させない条件になっている**（NFR-051）。サイズが厳しくてもここを削れない。**改行コードの正規化も改変である**——`frontend/vendor/** -text` を `.gitattributes` から外さない。
- **組み込みのテーマ（`!theme`）の定義は、別のファイル `themes.js` にある**（MD-083, IMP-236。4.176.0。[BUG-104](docs/bugs/2026-12-20-bug-104-plantuml-theme-ignored.md)）。**無いと、処理系はエラーも出さずに `!theme` を無視する**——`v1.0.0` から rc.6 まで、仕様と利用者向け文書に「使える」と書きながら効いていなかった。原文の行の頭に `!theme` があるときだけ読み（`pumlengine.js` の `ensureThemes`）、**読めなければその図を描かない**。**配布できないテーマ（GPL と、読み替えられないライセンス。いまは `sunlust`）の行は、取り込むときに除く**（「資産を改変しない」の、ただ 1 つの例外。BR-042。利用者の判断）。**`themes.js` を手で写さず、`scripts/vendorupdate` で取り込む。** 残っていないことは CI が毎回見る（`-check-themes`。BR-052）。
- **図を 1 つ描くたびに、その直前に、捨てる小さなシーケンス図を描かせる**（`pumlengine.js` の `primePlantUML`。MD-083, IMP-233 の 6。[BUG-103](docs/bugs/2026-12-20-bug-103-plantuml-previous-kind.md)）。処理系は前に描いた図の種類を先に試すため、省くと、クラス図のすぐ後のシーケンス図がクラス図になる。原文の行の数などで省かない。
- **資産を更新するときはライセンスを見る**（BR-043）。`@plantuml/core` は **1.2026.5 以前が GPL-3.0-or-later**であり、版を下げると NFR-051 に反する。
- **構文エラーは PlantUML のエラー図をそのまま出す**（FR-024, DSP-272）。Mermaid と違って、こちらでエラー文言を組み立てない。
- **`plantuml.js` は渡した要素の外にも書く**（IMP-230, IMP-233 の 5）。描画のたびに `#status` を決め打ちで書き換える。**同梱資産と自前の DOM の id が衝突していないことを `scripts/domids` で検査する**（CI が毎回実行する。BR-052。資産の更新時は BR-043 の表の 1・2 で、違反すればリリースを止める）。**Mermaid 12 までには `cy` という決め打ちがあった**（13 には無い）。`domids` は `.mjs` も見る（4.168.0）。
- **処理系は配置を計算し終えてから大きさを確かめる**（BUG-030。実測）。**上限を下げても待ち時間は減らない**——上限が決めるのは「計算した図を画面に出すか」だけであり、値は画面に出す手間で決めた（MD-083）。**計算の間はメインスレッドが止まる**（Graphviz を使わない図は全体が 1 つのタスク。NFR-012 の例外。仕様の「細切れに実行され最大停止 4 ms」は v1.0.0 の資産から誤りだった）。**上限を時間の対策に使わない。**
- **描き終えるまで原文を出しておく**（DSP-272, IMP-233。4.96.0）。器は `hidden` にして原文の後ろに置き、そこへ描かせ、SVG が入ったら原文と入れ替える。**先に原文を器へ置き換えない**——処理系が細切れに動く間（Graphviz の図）、図の場所が空になる（v1.2.0-rc.1 まで）。隠した器へ描かせても得られる図は変わらない（実測）。**描いている間は器に印（`data-pending`）を付け、図の地と角丸に変えるのは印の無い器を持つブロックだけにする**（DSP-272。**見た目を器の有無や `hidden` で選ばない**——隠れた器にも図の地の選択子が当たり、描いている間の原文がコードブロックの地と角丸を失った。[BUG-037](docs/bugs/2026-11-30-bug-037-plantuml-drawing-look.md)）。**印を外すのは原文と入れ替える 1 か所だけ**。コードブロックの編集欄の取り消しも、印の付いた器を見せない（IMP-264。4.109.0）。
- **描けないものがある**（MD-083）。標準ライブラリ（C4 / awslib / tupadr3）・`ditaa`・100,000 px 超えと、**アイコン（`<&key>`）と絵文字の書き方（`<:smile:>`）——使うと、その図の全体が描けない**（`openiconic.js` / `emoji.js` を同梱していない。4.133.0 で実測した）。**`salt` は `@startsalt` で始めれば描ける**（`@startuml` の中の `salt` は構文エラーの図。4.132.0 までは「描けない」としていた）。**`@end…` の無い図は処理系にそのまま渡し、図になるかは PlantUML の版で決まる**（決めない。[BUG-051](docs/bugs/2026-12-13-bug-051-plantuml-missing-end-rendered.md)。描画スモークの engine 部が動きを見る）。**利用者向け文書に明記する。**
- **図の大きさはフォントで変わる**——同じ図でも **Linux の CI の Chrome は Windows の Chromium より 1 割ほど低い**（`plantuml-limits.md` の 9 節が 79,212 px と 90,120 px）。**上限の近くを見る検証用データと閾値は、両方の環境で余裕を取る**（4.99.0。Windows の実測だけで決めた閾値 80,000 px が Linux の CI で落ちた。いまは閾値 60,000 px、6 節は区間あたり 130 回）。
- **性能の目標は Windows 基準**（7.1, NFR-010）。Linux は測らないが、**描けなければ不具合**である（NFR-061, E2E-239）。

### 外部エディタ

**この製品で唯一「任意の実行ファイルを起動する」機能**である。いずれも NFR-035 に根拠がある。

- **外部プログラムを起動する経路は 5 つだけ**（NFR-035, IMP-170。rc.8 で、もう 1 つの MarkView の起動（FR-054, IMP-174）を足した）。既定ブラウザ（`http` / `https` / `mailto` のリンク。FR-050）・既定アプリ（**開けないファイル**へのリンク。FR-050。**画像へのリンクは v1.2.0 から MarkView で開き、ここを通らない**。FR-053）・**既定のファイルマネージャ（ツリーの右クリックメニュー。ディレクトリだけ。FR-036, IMP-173）**・利用者が選んだエディタ（FR-090, FR-036）・**いま動いている MarkView 自身（`opener.OpenNewWindow`。FR-054。下の「図とコード・大きな表・新しいウィンドウ・重ねるボタン」）**。6 つ目を作らない。**OS の設定の問い合わせ（Linux の `gsettings`。IMP-175）は数に入れない**——コマンドも引数も固定で、文書や利用者の入力で変わらないためであり（NFR-035 の例外）、この条件を満たさない起動を足すときは NFR-035 を改める。
- **ファイルマネージャへはディレクトリだけを渡す**（`opener.OpenDir`。IMP-173, NFR-035）。経路は既定アプリと同じであり、**ファイルを渡すと実行ファイルなら実行される。** 呼び出し側の `filetree.Check` に加えて、**起動の直前にもう一度ディレクトリであることを確かめる。** ファイルを選んだ状態で開く手段（`explorer.exe /select,` など）を足さない。
- **起動処理は `internal/opener` に置く**（IMP-171, IMP-172）。**`internal/editor` を作らない。** `internal/` 同士の依存は 2 系統に限られており（IMP-012）、新パッケージからは `opener` を呼べず、プロセス起動が 2 か所に複製される。
- **エディタに渡すのは、エディタ選択ウィンドウを開いた時点で控えた `App.editorTarget` であり、`current`（表示中の文書）ではない**（IMP-190, FR-091）。ツールバーと `Ctrl+E` から開いたなら `App.target`（画面がいま対象にしているファイル。ウィンドウタイトルと常に一致する）、ツリーの `Open in editor...` から開いたなら `filetree.Check` で確かめたファイルを控える。状態画面を出している間 `current` は**前に開いていた文書のまま残る**ため、渡すと利用者が見ているのと違うファイルが静かに開く。**`OpenInEditor` でフロントエンドからパスを受け取らない。** ウィンドウを開いている間にドロップで文書が切り替わっても、控えたファイル（ウィンドウに名前が出ているもの）を開く。**画像ファイルはエディタで開かない**（FR-090。ボタンを淡色にする）。
- **エディタに渡す引数は、その絶対パス 1 つだけ。** コマンドテンプレート・起動オプション・行番号のいずれも足さない。**一度足すと外せない。**
- **`EditorDTO` に実行ファイルのパスを載せない**（IMP-309）。フロントエンドを通るのはプリセットの ID と `custom` だけで、パスは Go の中で生まれて Go の中で消費される（IMP-300 の 3）。
- **`config.Editor` は絶対パス以外を保持しない**（IMP-153）。`Normalize` で捨てる。相対パスやコマンド名を残すと `$PATH` の内容で起動対象が変わる。
- **エディタとして MarkView 自身を起動しない**（IMP-171）。`os.Executable()` と `EvalSymlinks` で解決して比較する。押すたびにウィンドウが増える。**この検査を `OpenNewWindow` と 1 つの関数にまとめない**——まとめると、エディタの経路の守りを外す引数ができる（IMP-174）。
- **エディタ選択ウィンドウに項目を追加しない**（UI-103）。決められるのは「どのエディタか」の 1 つだけ。引数や関連付けを足した時点で**設定画面**になり、「MarkView に設定画面はありません」が崩れる。
- **押すたびに選択ウィンドウを出す**（FR-091, UI-103）。保存値で直接起動するようにすると、変更手段が画面から消え、設定画面を作る以外に手がなくなる。
- **`%TEMP%\MarkView` の権限（Linux は `0700` / `0600`）を緩めない**（UI-112）。設定ファイルにエディタのパスが入った以上、これは閲覧の秘匿だけでなく**任意コード実行の防止**にも効いている。
- **端末エディタ（`vim` / `nano`）に対応しない**（IMP-172）。端末を持たずに起動され、利用者からは「押しても無反応」に見える。プリセットに入れない。

### 編集モード

**表示中のファイルを書き換える経路は、編集モードと、次の「コメント」の 2 つだけ**である（NFR-031。4.168.0 までは編集モードだけ）。4.39.0 で「アプリ内に編集機能を持たない」（1.3.2）と「表示中のファイルを書き換える経路を持たない」（NFR-031）を改訂し、**書き換えは構造を変えない 2 種類（タスクリストのチェックボックス・表のセルの文字）に限り、編集モードの中でだけ行う**と決めた。**4.73.0（v1.2.0）で 4 種類にした**——コードブロックと図の中身（FR-145。言語指定と囲いの種類は変えない）と、1 つのブロックの中で選んだ文字の取り消し線と文字色（FR-146, FR-147。`<del>` と決めた 7 色の `<span>` を差し込む・取り除くだけで、文字は変えない）を足した。**対象を増やすときは FR-140 系の改訂から始める**——「ついでにここも」と足すと境界が消えてエディタになる。**段落や見出しの文字・ブロックの追加と削除・リンク先・画像は、今も外部エディタへ委ねる。** 画像ファイルは編集モードを始められない（FR-140）。

- **生 HTML と GFM の区別は、変換ごとの乱数の鍵（IMP-120）でだけ行い、属性の有無や形で判断しない。** 文書の書き手は鍵を知りようがない。属性で判断すると、書き換えの対象を偽装できる（NFR-030。図のブロックの [BUG-014](docs/bugs/2026-09-14-bug-014-diagram-marker-spoofing.md) と同じ形）。
- **書き換えの処理と、編集モードの状態と判断（`EditSession`。IMP-109）は `internal/document` に置く。** `internal/editor` を作らない（IMP-012）。`desktop/editmode.go`（入口）と `desktop/editwrite.go`（書き込みの手順。コメントと同じ関数を使う。IMP-195, IMP-199）は、錠・読み書きの呼び出し・イベントの送出だけにする。
- **取り消しの履歴は 1 本で、1 回の操作が 2 か所以上を書き換えうる**（`Change` と `Entry`。IMP-106, IMP-108, FR-144。4.169.0）。**コードブロックの書き換えで行数が変わったら、その下を指すコメントの行番号を同じ書き込みの中で直す**（`ShiftComments`。コメントペインを出していなくても）。編集モードを終えたら、最後に本文を書き換えた後のコメントの操作の分だけを残す。
- **`Render` と `Locate` は同じ数え方の関数を共有する**（IMP-121）。描画で付けた目印の番号と、書き換える位置の番号が別の数え方になると、違うチェックボックスやセルを書き換える。
- **書き込み先は Go 側が保持する表示中のファイルだけ**とし、フロントエンドから書き込み先のパスを受け取らない（FR-143, IMP-300）。フロントエンドが伝えるのは「どの目印か」と新しい文字列だけである。**修飾（FR-146, FR-147）では、ブロックの目印と、選択の始まりと終わりの位置（見えている文字の中の符号位置）と、そのブロックの見えている文字の全体を送る**（IMP-124）。**画面の選択をソースの位置に対応付けるのは Go 側**であり（AR-031。IMP-123）、Go 側が組み立てた見えている文字と 1 文字でも違えば書き込まない。**フロントエンドの数え方（`visible.js`。IMP-266）と Go 側（`VisibleTexts`）は描画スモークの照合で一致を見る**（UT-817）。**書き込みの指示は、それを作った描画に対してだけ有効とする**（`EditSeq`。FR-143, IMP-109）——見た目を先に変えるため、指示が届く前に別の文書へ切り替わっていることがある。
- **書き込みは一時ファイル＋リネームで行い、書き換える箇所以外のバイト列を 1 バイトも変えない**（FR-143, IMP-107）。BOM・改行コード・末尾の改行・Front Matter を残し、**読み込み時の正規化（FR-021）を書き戻さない。** 読み取り専用のファイルは置き換えない。
- **表示中ファイルの読み直しと書き込みは `ioMu` で 1 つずつ行う**（IMP-190）。割り込ませると、自分の書き込みを「外部の変更」と取り違えて取り消しの履歴を捨てる。**錠を取る順序は常に `ioMu` → `mu`**（逆にするとデッドロックする）。**`ioMu` を持ったまま文書を開き直すときは `openLocked` を呼ぶ**——`open` は `ioMu` を取り、`sync.Mutex` は再入できない（IMP-192）。
- **状態の正は Go 側**（IMP-195）。フロントエンドは届いた `DocumentDTO.editMode` / `editable` / `editSeq` に従う。
- **`Open anyway` で開いた文書は、同じ文書の再描画では確認し直さない**（`currentConfirmed`。FR-016, IMP-192）。確認し直すと、書き込みの後の読み直しで確認画面になり、編集モードが黙って終わる。
- **再描画と文書の切り替えで引き継ぐ状態は DSP-352 の表に従う**（並べ替え・原寸表示・拡大画面・編集モード・取り消し履歴・セルとコードブロックの編集欄・修飾の選択・ツリーのフィルターの枚・コメントの吹き出しと入力欄）。機能ごとに別々に決めると、1 つだけ違う振る舞いになる。
- **セル・コードブロック・図・修飾の書き込みは、書き込む内容を解き直して、ブロックの数と種類が変わらないことを確かめてから書く**（FR-143。修飾ではさらに見えている文字とインラインの要素の並び）。**規則で「壊れない」と言えても、パーサに依存する部分を規則だけで保証しない**（4.43.0 でセルのエスケープの規則がパーサと食い違っていた）。
- **編集欄（セル・コードブロック・コメントの入力欄。同時に 1 つだけ）が開いている間は、入力を黙って捨てない**（FR-140 の表）。文書の切り替え・同じファイルの開き直し・再読み込み・ほかの書き込み・編集モードの終了・表の並べ替えを拒み（`edit-busy`。警告）、外部の更新と自分の書き込みの直後の再描画は編集欄を閉じるまで保留する。**編集欄はフォーカスが外れても閉じない**（v1.1.0 のセルは外れたら取り消していた）。

### コメント

**読みながら、文書のファイルに HTML の注釈としてコメントを書く**機能である（FR-160〜FR-164, UI-059, MD-093。rc.7。色と完了は rc.8）。**本文は変えず、編集モードでなくても書ける。** 読み取り・書く形・書き換えはすべて Go（`internal/document` の `comment*.go` と、注釈の位置を集める `internal/renderer/commentblocks.go`）が行い、画面は一覧を本文の上に置くだけである（AR-031）。

- **書き込むのは、利用者がコメントペインを出している間の操作だけ**（FR-161, NFR-031）。ペインを出すことが、書き込みを始める意思表示になる。例外は 2 つ——編集モードの間の取り消し・やり直しと、コードブロックの書き換えに伴う行番号の直し。**文書の中身を契機に書き込む経路を作らない**（NFR-030）。画面が送るのは、行番号・控える文字・コメントの文・どのコメントか、だけで、パスは受け取らない。
- **新しいコメントはいつもファイルの末尾に足し、読むのは文書のどこにあっても読む**（文書の一番外側に単独で置かれたものだけ。MD-093）。形に合わない注釈は飛ばし、触らない。
- **書く前に、書き込む内容を解き直して確かめる**（IMP-139）: 本文のブロックの種類・深さ・中身（`Locations.Digest`）が同じ／読み直した一覧が、書こうとした一覧と同じ／閉じていない注釈のある文書では、描いた HTML も同じ。満たさなければ書かない。**決めた例だけで「壊れない」と判断しない**——でたらめに組み立てた文書に操作を 12 万回あてて、決めた例では見えない誤りを見つけた（4.178.0）。
- **途中のコメントは、前後のブロックを区切る役目も持つ。** ただ取り除くと段落やリストがつながるので、その形では中身の無い注釈 `<!-- -->` を残す（MD-093 の「取り除き方」。前後のブロックの組み合わせを UT-128 が見る）。
- **空白は、半角空白・タブ・改行・復帰・改ページの 5 つだけとし、字は Unicode の符号位置で数える**（Go と画面の両方。MD-093, IMP-139, IMP-281）。`unicode.IsSpace` と `strings.Fields`、JS の `\s` は、全角の空白と NBSP も空白とみなすので、控える文字を作る側でも探す側でも使わない。
- **コメントは一覧の中の番号で指すので、一覧の版を添えて送り、1 つ済むまで次の操作と取り消しを受け付けない**（`commentwait.js`。IMP-109, IMP-280）。省くと、別のコメントを直したり消したりする。**自分の書き込みの後の読み直しでは版を増やさない**（増やすと、開いていた入力欄が知らせも無く書けなくなる）。
- **書き込んだ後に本文を描き直さない**（図・検索・読んでいた位置を保つ）。例外は、本文の行番号が動くとき（途中のコメントの行数が変わる直し・削除・まとめ直し。`Change.Reflows`）だけ。
- **位置を求め直す契機は、`commentplace.js` の見張り（`MutationObserver`）の 1 つに任せる**（IMP-280）。図・数式・検索・並べ替えなどの側から頼ませない——1 か所でも忘れると、コメントが「見つからない」のまま残る。1 MB の文書では 1 フレームに収まらないので、重い文書では変化が落ち着いてから求め直す。
- **ハイライトは、見えている文字にだけ塗る**（DSP-132）——WebKitGTK は、閉じた折りたたみの中の範囲を、後ろの別の文字に塗る。 **登録し直す前と外す前に、前の `Highlight` を `clear()` する**——WebKitGTK は `CSS.highlights.delete` だけでは描き直さず、消したコメントの色が残る（[BUG-238](docs/bugs/2026-12-31-bug-238-comment-highlight-remains-webkitgtk.md)）。
- **L1 では、本文に重なるスクロールバーが、見えていない間も右端の 21px の押下を受け取る**（UI-059, IMP-280）。幅は起動時に測り（`util.js` の `overlayScrollbarWidth`）、コメントペインをその分だけ左へ寄せる。**エンジンの名前で決めない。**
- **見えないだけで、ファイルの中には残る**（原文・差分・複製では誰でも読める）。利用者向け文書に書いてある。**書いた人の名前と日時は書かない**（NFR-042）。
- **色と完了**（FR-163, IMP-139, IMP-282。rc.8。灰・数の表示・`Turn gray when done` は rc.9。4.317.0）: 印（`[yellow]`・`[gray, done]` など）は行番号のすぐ後ろにだけ書き、**色はいつも書く**（rc.8 までは黄を省いていた。色の無いものは黄として読む）。**色の無い既存のコメントに `[yellow]` を書き足すのは、そのコメントを直した・色か完了を変えたときと、まとめ直しのときだけ**——開いただけ・ほかのコメントの操作では書かない（利用者の判断）。知らない語のある印は、コメントとして読まない。色は 5 つ（灰は `FYI`）で、名前と 1 対 1 とし、名前を変えられるようにしない。
- **色と完了は別々に持つ。灰を「完了」の意味で使わない**（FR-163, IMP-282）。未完了の灰もあり、`F8`・未完了の数・ツールバーの点・ハイライト・●の `✓` は、完了かどうかだけで決める。**`Done` で灰に変えるか（設定 `commentGrayDone`。既定は変える）を決めるのは画面の `colorAfter` だけ**で、Go へは色と完了を一緒に送る（1 回の `Ctrl+Z` で両方が戻る）。元の色は控えない——灰を `Reopen` すると黄になる。**`Hide done` は画面だけの状態で、保存しない**（位置は隠したものも求める。まとめ直しに要る）。ツールバーの点は、未完了のものがあるときだけ付ける。
- **コメントを消した後は、フォーカスを吹き出しに置き、`Delete` のボタンへ戻さない**（番号が詰まり、`Enter` を続けて押すと次のコメントまで消える。IMP-282）。
- **図のコードに付けたコメントは、図の表示の間は図の上端の●にまとめ、コードの表示ではその行に出す**（FR-124, FR-160）。行番号を押して移るときは、図をコードの表示にしてから移る（`showCode`）。
- **末尾に足すときは、空行ありとなしの両方を試し、確かめでは行番号の目印も比べる**（IMP-139。BUG-132・BUG-133）。閉じていない注釈と要素は、脚注の一覧の前で閉じる（`unclosed.go`）。
- **`docs/showcase.md` の末尾に、本物のコメントが 1 つある。** 行番号（`L720`）が本文の説明とそろっているので、それより前の行を増減したら、両方を直す。

### 図の PNG 保存

**表示中の文書ではないファイルを書く経路**である（FR-123。NFR-031 / NFR-033 の例外。4.114.0）。利用者が保存ダイアログで選んだ場所にだけ書く。

- **保存先のパスをフロントエンドから受け取らず、フロントエンドへ返さない**（IMP-197, IMP-300）。パスは OS の保存ダイアログ（`runtime.SaveFileDialog`）で Go が得て、Go の中で使い切る。返すのはベース名だけ。`App` に足した公開メソッドは `SaveDiagramPNG` だけ（IMP-310）。
- **表示中の文書そのものへは保存しない**（`session.SameFile`。`png-same-file`。FR-123）。**`.png` を足した名前が既にあれば書かない**——足した名前は保存ダイアログの上書きの確認を通っていない（`pngsave.Plan`。IMP-186）。
- **`ioMu` を取らない**（表示中の文書の読み書きではない）。書き込みの間だけ `pngMu` を取り（終了の処理が書き込みの終わりを待つため）、`mu` は版の照合で短く取るだけにする——**保存ダイアログを出している間は錠を持たない**（IMP-197）。**保存の途中に文書が切り替われば取りやめる。比べるのは `docSeq` であり、`RefKey` ではない**（同じ文書の再描画では保存を続ける）。
- **上限の数（`MaxPixels` / `MaxSide`）をフロントエンドに書き写さない**（IMP-185。画面は `InitialStateDTO` で受け取る）。Go 側でも `pngsave.Check` で確かめ直し、base64 は復号の前に長さで止める（NFR-020）。`MaxPixels` は 2^26 画素（W1 と CI のランナーで測った。4.126.0）。
- **PNG を作る canvas は `getContext('2d', { willReadFrequently: true })` で CPU で描かせる。外さない**（IMP-255。4.126.0。利用者の判断）——GPU の canvas は、W1 で WebView2 の GPU のプロセスに画像の大きさの十数倍のメモリを取らせ、2,800 万画素の `1x` で MarkView 全体が 2.3 GB を超えた（CPU の canvas では 631 MB）。WebKitGTK でも、既定の canvas は作るたびにメモリが増えて戻らなかった。本文の表示は GPU のままでよい。
- **SVG は data URL で画像に読む。blob URL と `createImageBitmap` を使わない**（IMP-255）——Mermaid の HTML のラベル（`foreignObject`）を含む SVG を blob URL で読むと、W1 でも WebKitGTK でも canvas が汚れて `toBlob` が拒まれる。
- **保存を終えたら、Go が使い終えたメモリを OS へ返す**（`SaveDiagramPNG` が結果を返した 1 秒後に `debug.FreeOSMemory()`。IMP-197, NFR-020。4.126.0）。返さないと、6,209 万画素の保存の後に Go のプロセスが 60 → 127 MB のまま戻らなかった。
- **画像を作り始める前に、画面が 1 回描かれるのを待つ**（`pngpanel.js` の `painted`。IMP-254。[BUG-247](docs/bugs/2027-01-01-bug-247-png-preparing-late.md)）。同じスレッドで動くため、待たないと、終わるまで知らせが見えない。画像に渡すものは、待つ前に読む。
- **保存先のパスをディスクにもログにも書かない**（NFR-042）。設定に残すのは倍率と背景だけ。OS の保存ダイアログが自分で記録する履歴は例外（下の「永続化とプライバシー」）。

### 永続化とプライバシー

- **`config.Config` に「ウィンドウ位置・表示倍率・最大化状態」のフィールドを作らない。** 構造体になければ保存も復元も起こり得ない（IMP-150, UI-111）。倍率と最大化状態は**多重起動のために外した**（UI-115）。設定ファイルは全インスタンスで共有され、保存は項目ごとの後勝ちになるため、ウィンドウごとに変える値を保存対象にしてはならない。
- **ウィンドウの大きさは、変わるたびにフロントエンドが `NoteWindowSize()` を呼び、Go 側の `App.cfg` に控える**（IMP-194, IMP-246, IMP-310。[BUG-032](docs/bugs/2026-11-29-bug-032-window-size-maximized.md)）——閉じるときだけ読むと、最大化したまま閉じたときに最大化の前に変えた大きさを失う。**値はフロントエンドから受け取らない**（`innerWidth` は外枠を含まない。IMP-300）。**ディスクへは書かない**（書くのは閉じるときと、ほかの設定の保存の予約のとき）。**最大化・最小化の間と、終了の処理を始めた後（`App.closing`）は控えない**。`captureWindowState` は `mu` を取る（錠の順序 `ioMu` → `mu` を崩さない）。
- **保存した大きさが画面より大きければ、起動時に画面の 90 % 以下に縮めてから中央に置く**（UI-011。最小 640 × 480。広げない）。判断は `session.FitWindow`、当てるのは `onStartup` の `WindowCenter` の前（IMP-193）。**画面は `runtime.ScreenGetAll` のプライマリ（無ければ現在）の論理ピクセル（`Size`。`PhysicalSize` ではない）**であり、作業領域ではない（Wails v2.15.0 に作業領域の API が無い）。**0 の画面は「取れなかった」**とみなす（v1.0.0 から実装されていなかった。[BUG-035](docs/bugs/2026-11-30-bug-035-window-fit-screen.md)）。
- **設定は、そのインスタンスが変えた項目だけを書く**（`config.SaveChanges(App.savedCfg, App.cfg)`。UI-115, IMP-151, IMP-194。4.97.0）。保存の直前にファイルを読み直し、変えていない項目は他のインスタンスが書いた値を残す。**成功したら `App.savedCfg` を `App.cfg` に置き換える。** **`config.Save(App.cfg)` で構造体まるごと書かない**——テーマに触れていないウィンドウが、終了時に起動したときのテーマを書き戻す（[BUG-031](docs/bugs/2026-11-12-bug-031-theme-reset.md)）。**読み直した値を `App.cfg` や画面へ反映しない**（実行中に他のインスタンスへ追従しない）。`Config` に項目を足したら UT-507 のケース 4 の表に行を足す（`Merge` は項目をリフレクションで並べる）。
- **`UpdateConfig` のテーマは `config.ThemeFromPatch` で当てる**（FR-071, IMP-303）。フロントエンドはこのウィンドウで切り替えるまで空文字を送り、**起動時に保存値を当てても `state.themeExplicit` は立たない**（往路の `ConfigDTO.Theme` は解決済みの値だけ）。空文字をそのまま写すと、保存したテーマがペインの開閉だけで OS への追従へ戻る（BUG-031）。
- 開いたファイルのパス・ツリールート・表示履歴・検索語を**ディスクのどこにも書かない**（NFR-042）。**図の PNG 保存で選んだディレクトリと名前も保存しない**（保存ダイアログは毎回、表示中の文書のディレクトリから始める。UI-111）。**編集モードの状態・取り消し履歴・並べ替え・原寸表示・拡大画面の状態も保存しない**（NFR-042, UI-111）。取り消し履歴は文書の断片を含む。**設定に残す図の見た目（5 項目）と、コメントペインを出すか・完了で灰に変えるかは、表示と操作の値だけである**（UI-110。4.169.0）。**WebView 自身がリモート画像をキャッシュすることは許容している**（NFR-042。Wails v2.15.0 に止める手段が無い）。
- 設定の保存先はテンポラリのみ。`%APPDATA%` / `~/.config` / レジストリに書かない（UI-112, NFR-033）。**OS のファイル選択ダイアログと保存ダイアログが OS の機能として記録する履歴は例外**（NFR-033 / NFR-042。4.115.0・4.128.0。利用者の判断）——Windows はレジストリの `ComDlg32`（アプリごとに最後に使ったフォルダーの `LastVisitedPidlMRU` に `MarkView.exe`、拡張子ごとの `OpenSavePidlMRU` に保存したファイルの名前）、Linux（GTK）は「最近使ったファイル」（`~/.local/share/recently-used.xbel`。保存ボタンを押した時点で記録され、ファイルを消しても残る。Linux PC で試作から確かめた）。MarkView 自身は書かず、Wails v2.15.0 に止める手段も無い。消し方は `docs/settings.md`。**Linux のファイル選択ダイアログで開いたファイルも「最近」に載るかは確かめていない**（rc.5 の L1 で見る）。
- **`wails.Run` に `Windows: &windows.Options{WebviewUserDataPath: ...}` を必ず渡す**（AR-004, IMP-193）。渡さないと WebView2 が `%APPDATA%\MarkView.exe` に数十 MB を書き、NFR-033 に反する。**環境変数では代替できない**（go-webview2 が `WEBVIEW2_USER_DATA_FOLDER` を毎回上書きする）。Linux には指定手段が無く、既定に従うことを NFR-033 の例外として認めている。
- 設定がない・壊れている・書けない場合もエラーにせず既定値で動く（UI-113）。

### エラー処理

- `panic` を使わない。番兵エラーを返し、呼び出し側は `errors.Is` で判定する（IMP-021）。
- **モーダルダイアログを使わない。** 通知先はステータス領域・本文中・本文ペインの状態画面の 3 か所（FR-110, UI-052）。
- **監視を外すときは `Remove` を使わず、監視ごと閉じて作り直す**（IMP-140。[BUG-134](docs/bugs/2026-12-27-bug-134-watcher-double-close.md)。fsnotify の Windows の実装がハンドルを 2 回閉じ、まれに MarkView ごと終わった）。閉じ終わりは 0.5 秒まで待つ（待たないと、Linux で inotify の数の上限に達する）。**フォルダの名前が同じことを、監視が続いていることとみなさない**——作り直されていれば、`F5` で監視し直す（BUG-135）。
- **Go が整数で受けるものには、画面の寸法と位置を丸めて渡す**（IMP-311。[BUG-136](docs/bugs/2026-12-27-bug-136-open-blocked-display-scale.md)。表示スケール 125 % で、文書を開く操作が止まった）。位置の記録に失敗しても、開く操作は止めない。
- **ファイルの監視（`internal/watcher`）は、監視のゴルーチンが取る錠（`mu`）を持ったまま、fsnotify の `Add` / `Remove` を呼ばない**（IMP-140。[BUG-077](docs/bugs/2026-12-17-bug-077-watcher-switch-deadlock.md)）。fsnotify の Windows の実装は `Add` / `Remove` を読み取りのゴルーチンに頼んで返事を待ち、その間に監視のゴルーチンがイベントの照合で錠を待つと、3 つが互いを待つ（対象以外のファイルのイベントも照合を通る）。文書を開く処理は `ioMu` を持ったまま `Watch` を呼ぶため、止まると文書の操作がすべて止まる。`Watch` / `Unwatch` どうしは `opMu` で 1 つずつにし、監視対象は fsnotify を呼ぶ前に差し替える。**CI でだけ落ちるテストを、時間に頼るテストのゆれと決めつけない**——UT-405 のケース 4 は遅いランナーでだけこの筋を捕まえ、2 度ゆれと見誤った。
- どの異常系でも異常終了しない。`desktop` の各バインドメソッドの入口（`desktop/recover.go`）と `renderer` の変換で `recover` する（FR-111, IMP-022）。

### ビルド

- **Linux ビルドは `-tags webkit2_41` を必ず指定する**（AR-003, BR-010）。忘れると 4.0 系にリンクされ Ubuntu 24.04 で起動しない。
- **CI とリリースがビルドに使う Go の版は `go.mod` の `toolchain` が決める**（現在 `go1.26.12`。BR-001, IMP-010）。`go` の行（1.26.0）は下限であり、`toolchain` が無いと `setup-go` は `go` の行の版をそのまま入れる——**v1.0.0 までは修正版の出る前の標準ライブラリでビルドしていた**（`govulncheck` で 33 件）。**CI の `govulncheck` が失敗したら、依存か `toolchain` を上げる**（NFR-034, BR-052。Linux と Windows の両方で走る）。`toolchain` を消さない。**下限が 1.26 なのは `golang.org/x/net` の修正版の要求である**（4.82.0。それまでは Wails の要求で 1.25）。**v1.1.0 のリリースの後に、新しく公開された脆弱性で CI が止まった**（2026-11-08。`go1.26.8` の標準ライブラリに 13 件。**2026-11-12 にも、BUG-031 の push の CI で `go1.26.10` の `net/http` に 1 件**（GO-2026-6859）。4.98.0 で `go1.26.11` にした。**2026-12-13 にも、rc.6 の実装の前の確かめで `go1.26.11` の `net/http` に 3 件**（GO-2026-7049・7051・7052）。4.136.0 で `go1.26.12` にした）——コードを変えていなくても、検査は日々の公開で落ちる。
- **Windows の実行ファイルのプロパティの版は、`-ldflags` ではなく `wails.json` から入る**（BR-030。[BUG-229](docs/bugs/2026-12-31-bug-229-exe-version-property.md)）。`productVersion` の目印 `0.0.0-dev` をリリース CI がタグの版に置き換え、E2E-102 のケース 5・6 が見る。**`productVersion` と `copyright`、`build/windows/info.json` の `FileVersion` を消さない**——Wails が黙って `1.0.0` を入れるか、PowerShell から全部が空に見える。手元の組み立てで目印を置き換えてコミットしない。
- **UPX 等の実行ファイル圧縮を使わない**（BR-010, NFR-052）。ウイルス対策ソフトの誤検知を招く。
- **大きさの目標は、実行ファイルが 36 MiB、配布アーカイブが 15 MiB**（1.3.2, NFR-021, BR-060。超えても止めない——CI が警告し、リリース CI の E2E-107 が見る）。4.169.0 で、Mermaid 13 と PlantUML のテーマのために 32 MB と 12 MB から引き上げた（利用者の判断）。**v1.2.0 の追加要望で Windows の実行ファイルが 30 MB を超え（`x/text/collate` の照合の表が 1.26 MB）、4.125.0 で 30 MB から引き上げた**（利用者の判断）。依存や埋め込み資産を足すときは、大きさへの寄与を測ってから決める。rc.6 の手元のビルド（WaveDrom と JSON5 を足した）は 30.87 MiB（32,374,272 バイト）、rc.7 は 32.16 MiB（33,721,856 バイト。アーカイブは 12.2 MiB）、rc.8 の実装の終わりは 32.64 MiB（34,230,272 バイト）。
- アイコンの原本は `assets/` が唯一の正。ビルド前に `build/` へ複製する（BR-013）。`assets/icon.ico` を `go:embed` しない（IMP-032）。
- 既定ではログを出さない。`MARKVIEW_DEBUG=1` のときだけ標準エラーへ（IMP-023, NFR-041）。**環境変数を読むのは `internal/applog` だけ**にする。`grep -rn '"MARKVIEW_DEBUG"' --include=*.go .`（**引用符ごと**探す）が `internal/applog` の 1 ファイルしか返さないこと——引用符を付けないと、語に触れているコメント（`main.go` / `internal/watcher`）まで返る。判定が散ると、そのうち 1 か所が漏れて配布物が出力を始める。

## テストの書き方

`docs/specs/30-test-policy.md` が方針、`31-test-cases.md` がケース。この仕様は「有効なテストを書くこと」と「**有効でないテストを書かないこと**」を等しく重視する。

対象は `internal/` と、**`scripts/` のうち合否を判定するもの**（`scripts/domids` と、`scripts/smoke` の判定と、`scripts/vendorupdate` のリリースを止める判定（UT-818）と、`scripts/jscheck` の判定（UT-830）と、`scripts/ghcompare` の違いの振り分けと取り出し（UT-831））。**`package main`（`main.go` / `console_*.go`）と `desktop` パッケージ（`desktop/` の `.go` すべて）** / フロントエンド / WebView / ネットワークは対象外（UT-002, IMP-042）。**生成・取得・梱包を行うスクリプトも対象外**——出力そのものを CI が突き合わせるため（BR-041）。`scripts/e2e` も対象外（それ自体が配布物に対する E2E である）。**「`main.go` と `app.go` の 2 つだけ」ではない。** 境界はファイル名ではなくパッケージで引く。

> [!IMPORTANT]
> **描画スモークテスト（`scripts/smoke`）は Chromium 系ブラウザしか起動しない。** Linux で実行しても WebKitGTK は一度も使われず、**描画エンジン間の差は原理的に見えない**（BR-054, E2E-109, NFR-061）。**エンジン差の検証は手動テストだけである**（E2E-231 / E2E-236 / E2E-239）。**「スモークが緑だから Linux も大丈夫」とは言えない。**

> [!IMPORTANT]
> **「関数が正しく動くこと」と「呼び出し側が正しい値を渡すこと」は別である。** BUG-005 は、`buildinfo.Environment` の単体テストが**両方の枝とも緑のまま**、呼び出し側（`bind.go`）が常に空文字を渡す状態を通り抜けた。**呼び出し側を見るのは E2E だけ**であり、31 章 31.10 の備考に「何を見て、何を見ていないか」を書く（UT-061）。

特に守るもの:

- **カバレッジ率を目標にしない**（UT-060）。網羅性は「要求 ID ごとにテストがあるか」で追跡する（UT-061, 31 章 31.10）。
- 期待値は**人が書いたリテラル**。実装と同じ式で計算して比較しない（UT-031）。
- **書いたテストは一度失敗させて確かめる**（UT-033）。
- goldmark や chroma の仕様を網羅しない。「自分たちの設定が正しいか」までを見る（UT-034）。
- `time.Sleep` で待たない。チャネル + `select` で同期する（UT-037, UT-019）。
- **テストと調査に使う文書は、ウイルス対策ソフトの誤検出で消されることがある**（UT-020。4.311.0）。公開の Markdown を書き出した調査で、ESET が文書と一緒に `MarkView.exe` まで消した。**攻撃の手口を扱う文書（Web シェル・CTF・侵入テストの解説など）を書き出さず、`testdata/` にも足さない。** 入力が無い・数が足りないことは、スキップではなく失敗にする。実行ファイルやデータが急に消えたら、MarkView の不具合と決める前に検出の記録を見る。
- 境界値と異常系を先に書く（UT-013）。閾値ちょうどの扱いを必ず含める。
- 各テストに対応する仕様 ID をコメントで書く（UT-010）。
- ゴールデンファイルは差分を読まずに `-update` しない（UT-039）。

## コマンド

```bash
# ビルド（BR-010）
wails build -platform windows/amd64 -ldflags "-s -w" -o MarkView.exe
wails build -platform linux/amd64 -tags webkit2_41 -ldflags "-s -w" -o MarkView

# 開発（BR-012）
wails dev

# テスト（UT-062）
go test ./...
go test -race ./...          # CI で最低限これを実行する
go test -shuffle=on ./...    # 順序依存の検出
go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...   # 既知の脆弱性（NFR-034）。CI は Linux（-tags webkit2_41）と Windows で実行し、見つかれば失敗
go test ./internal/renderer -update   # ゴールデンの更新（差分を必ず読む）

# 生成物（コミットする。手で書き換えない）
go run ./scripts/genchroma            # frontend/css/chroma.css（IMP-114, DSP-013）
go run ./scripts/genlicenses          # licenses/THIRD_PARTY.md（BR-040, FR-101）

# 同梱資産の決め打ち id と index.html の id が衝突していないこと（BR-042, BR-052）
#   どちらの id も user-content- で始まらないことも見る（BR-043 の表 2, AR-053）
go run ./scripts/domids               # CI が毎回実行する。判定の単体テストは UT-810

# フロントエンドの決まり（BR-052）。strings.js の使われていない UI 文言（BUG-044）と、Tab の判定が
#   util.js の isTabKey の 1 か所だけで、event.code も見ていること（BUG-052）と、CSS の変数を書く所が
#   cssvars.go の一覧にあること（BUG-121。足したら、本文の全体を計算し直させない理由と一緒に登録する）
go run ./scripts/jscheck              # CI が毎回実行する。判定の単体テストは UT-830

# GitHub と GitHub view の見た目の突き合わせ（BR-055）。**rc を打つ前に人が動かす**（E2E-205 の手順 1）。CI には入れない
#   既定は、push 済みの develop/work の testdata/showcase.md の GitHub のページと、作業ツリーの同じ文書を Light と Dark で比べる
#   （中身が違えば知らせる）。「確かめるもの」が出たら、GitHub の変更か MarkView の退行かを確かめる（MD-002）。判定は UT-831
go run ./scripts/ghcompare
go run ./scripts/ghcompare -url <URL> # 比べる GitHub のページを指定する
#   **「受け入れる違いのうち、この文書で起きなかったもの」も読む**——見本が無い行は、実物と比べていない（4.162.0。BUG-089）
go run ./scripts/ghcompare -probe <見本.md>  # push していない書き方の見当を付ける（Markdown API の 2 つのモードの食い違い。
#   自分で書いた見本だけを渡す。**これだけで「GitHub はこうする」と決めない**）

# 描画スモークテスト（BR-054, E2E-109）。同梱資産を更新したら必ず実行する
#   **8 部走る**（4.172.0。rc.6 までは前の 6 部）。assets（同梱資産と画像。WaveDrom は Light と Dark）・limits（PlantUML の制限）・
#   engine（PlantUML の処理系の動きの決めた例。@end… の無い図・構文エラー・salt・アイコンと絵文字・!theme・前に描いた図の
#   種類に左右されないこと。UT-827）・
#   github（GitHub view に入れて描き、切り替える。UT-826）・headings（見出しの探索の速さ。BUG-043。UT-829。画像のある文書で開いた位置と戻った位置も。BUG-233。UT-842）・
#   scale（表示スケール 175 % で描いた Mermaid の長いラベルと切れ目の無い語が切れないことと、題のある図が出ること。
#   BUG-083・BUG-082。UT-834。ラベルの <kbd> と <code>（BUG-206・BUG-218）も）・style（図の見た目の設定。37 個の図を、見た目・色・明暗の 22 段で描き、色と、文字と地の
#   コントラスト比を見る。UT-835）・comments（コメントの位置の求め方。控える文字・見つけ方・ハイライト。Go の書く形と
#   突き合わせる。色とまとめ方・図のコードの行も。UT-836）。github 部は、図とコードの切り替え・数式とリンクの
#   範囲・行番号・項目の印の行（rc.8）と、本文に重ねるボタンの表示・非表示（UT-841。rc.9）と、図の中のリンクのフォーカスの枠（UT-843。rc.10）と、本文の置き場所（UT-844。rc.10）と、Front Matter の見た目（UT-845。rc.10）も見る。assets 部は、Mermaid が描く間に SVG を測らないことも数える（BUG-082。UT-833。4.168.0）。
#   WaveDrom の大きさの見積もり（MD-088）は 30 の入力で見る（UT-825）。Mermaid の図の枠のはみ出し（BUG-057）は UT-828
#   判定には単体テストがある（UT-811, UT-812。同梱資産の描画と JavaScript のエラーの判定は UT-819。4.105.0）
#   画像は 5 枚: 読める画像 3 枚（うち 1 枚は生 HTML の <img> に相対パスで書いたもの）と壊れた画像 2 個。
#   生 HTML の画像の src を書き換えないと .img-broken に置き換わって落ちる（UT-811 のケース 12・13。4.106.0。BUG-033）。
#   このほかに、<picture> の画像がテーマの切り替えで選び直されることを見る（UT-811 のケース 15〜20。BUG-100）
#   文書の id の名前空間・表の並べ替えの比較・目印の照合（図のブロックとコピーの原文を含む）も見る
#   （BR-054。判定は UT-813〜UT-815）
#   Mermaid の図のノードと影の色が、既定の表示では Mermaid の既定のテーマ、GitHub view では GitHub に合わせた値であることも
#   見る（判定は UT-816。BUG-021・BUG-047。4.168.0）。**落ちたら、期待値を直す前に、新しい見た目を利用者が見る**
#   見える文字の照合: Go 側（renderer.VisibleTexts）と画面の visible.js の数え方が一致すること
#   （修飾の位置の対応付けの前提。BR-054。判定は UT-817。v1.2.0）。目印の照合は code / text も含む
#   固有の大きさを持たない SVG（e2e/images/nosize.svg）を読み込みの失敗と取り違えないことも見る（UT-811）
#   行の目印（data-line）と Front Matter の器も目印の照合に含め、生 HTML の偽の器と偽の行の目印を使わないことを見る
#   （UT-815）。ツリーの名前の比べ方の例が Go（x/text/collate）と画面（Intl.Collator）で同じ順になることも見る
#   （UT-814 のケース 19・20。v1.2.0 の追加要望）
#   limits 部は、PlantUML の上限（100,000 px）を超える図（6 節）が理由表示になり、上限のすぐ下の図（9 節）が
#   描けることを両側から見る（UT-812。BUG-030）
#   **`retry` の行は、ブラウザが読めなかったファイルがサーバーに届かず、その部をやり直した印**（BUG-080。3 回まで。資産の問題ではない）。
#   足りない資産・壊れた資産ではやり直さない。落ちたら、**一覧の 1 行目から読む**（読み込みの失敗の巻き添えが後ろに並ぶ）
go run ./scripts/smoke                # Chromium 系ブラウザを自動で探す
go run ./scripts/smoke -only engine,style   # 決めた部だけ（直している間に使う。終わりには付けずにすべて動かす）
#   MARKVIEW_SMOKE_BROWSER=... で明示指定。Node.js は要らない（BR-001）

# E2E の検証用データのうち巨大なもの（E2E-012）。コミットしない
go run ./scripts/gentestdata          # testdata/e2e/generated/ に作る（slow-plantuml.md は E2E-271 の検索の確認用。
                                      #   sort/ と many/ は E2E-249 のツリーの並べ替え。sort/ は作成日時を分けるため 7 秒ほどかかる。
                                      #   comments-400.md は E2E-468 のコメント 400 個）
go run ./scripts/gentestdata -clean   # 消す
go run ./scripts/gentestdata -edit    # generated/edit/ の中身だけを作り直す（G18・G20・G22〜G24・G26 の各ケースと、ファイルを書き換える手順の前に実行する）
#   -edit が作り直すのは、編集モードの検証用（G18 の E2E-381〜388、G20 の E2E-401〜405）と、図の PNG 保存の
#   検証用（G22 の E2E-421〜425。上限の近くの図の png-large.md と、保存先の png/）と、コメントの検証用（G26 の
#   E2E-461〜467 と、色と完了・図のコードの E2E-469〜472。comments*.md）と、ファイルを書き換える
#   ほかの手順（E2E-236・E2E-262・E2E-391・E2E-394 ほか）のデータ。work/ にはコミットされたファイルの写し
#   （media.md・docs/img/・images/alpha.png・tables.md・png.md）を毎回写し直す。大きなファイルは作り直さない
#   generated/edit/ 自体は消さない（MarkView が監視していても作り直せる）。expected/ は人が書いたリテラル

# 自動 E2E テスト（E2E-101〜108）。リリース CI が配布物に対して実行する
#   **ビルド時に版を埋めること。** 既定は dev であり、埋めないと E2E-102 が NG になる
#   -ldflags "-s -w -X <module>/internal/buildinfo.Version=<tag>"
go run ./scripts/e2e archives -dir dist -version v1.0.0-rc.4
go run ./scripts/e2e binary -archive dist/MarkView-v1.0.0-rc.4-windows-amd64.zip -version v1.0.0-rc.4
#   binary は **対象 OS の上でしか実行できない**（合わなければ中断する）
#   Windows では MarkView の窓が見えてから終了要求を出す（起動から最大 30 秒。見えなければ E2E-104 のケース 2 が NG）
#   **Wails v2.15.0 は WebView2 の準備が終わるまで WM_CLOSE を捨てる**——ランナーで最初の起動は準備が 5 秒を超えうる（4.113.0）

# 配布アーカイブを詰める（BR-020, BR-021）。リリース CI が呼ぶ
go run ./scripts/pack -exe build/bin/MarkView.exe -os windows -arch amd64 -version v1.0.0

# 同梱資産を最新安定版へ（BR-043）。リリース CI が rc タグで呼ぶ
go run ./scripts/vendorupdate              # frontend/vendor/ を書き換える
go run ./scripts/vendorupdate -dir <path>  # 別の場所へ出して確かめる
go run ./scripts/vendorupdate -check-themes  # 取り込まずに、配布できない PlantUML のテーマが残っていないかを見る
#   （BR-042, BR-052。CI が毎回実行する。通信しない。判定は UT-818）

# 手動テストの記録用 Excel を生成（E2E-200）
python docs/tests/gen_manual_test_xlsx.py --version v1.0.0-rc.4
#   -> docs/tests/results/MarkView_手動テスト結果_v1.0.0-rc.4.xlsx
#   要 openpyxl。41 章のケース定義と「テストケース一覧」節が食い違うと生成せずエラー終了する
#   スクリプトは節番号ではなく見出し（`Gn` と「テストケース一覧」）でケースを探す（E2E-200）
#   **手順と確認内容はどちらも番号付きリスト**。行頭が `1.` でない行は読み取られない（E2E-200）
#   実施済みのファイルは上書きしない（--force が要る）
```

## 仕様書を変更するとき

- 機能を追加・変更したら、**同じ変更で仕様書の該当箇所も直す**（NFR-071）。乖離を残さない。
- 要求・実装・表示を増減したら `90-traceability.md` を、単体テストなら `31-test-cases.md` 31.10 節の対応表を、**E2E なら `40-e2e-auto.md` 40.5 節の対応表を**同じ変更で更新する（UT-061, E2E-032, 90.1.2）。対応表は**範囲表記を使わず 1 行ずつ**書く（UT-902）。
- **不具合を起票したら、`docs/bugs/` の調査報告と、`docs/history.md` の不具合の一覧の 1 行を足す。** 本ファイルには表も経緯も足さない（毎回のセッションの初めに全部読み込まれるため）。本ファイルに書くのは、今の状態と、次からも守る決まりだけである。
- 各章末尾の「要求一覧」に新しい ID を追加する。
- ID は原則として章内で番号順に並べる（**03 / 06 / 11 / 21 / 40 章**は節構成順のため例外。各章冒頭に注記あり）。

変更後は機械的に検証する。

```bash
cd docs/specs
grep -ohE '^#{2,3} (FR|UI|MD|AR|BR|NFR|IMP|DSP|UT|E2E|UC)-[0-9]{2,3}' *.md | sed -E 's/^#+ //' | sort -u > /tmp/def.txt
grep -ohE '\b(FR|UI|MD|AR|BR|NFR|IMP|DSP|UT|E2E|UC)-[0-9]{2,3}\b' *.md | sort -u > /tmp/ref.txt
comm -3 /tmp/def.txt /tmp/ref.txt   # 何も出なければ、定義と参照が一致している
```

## リリース

**プレリリースは省略できない工程**（BR-080, E2E-205）。

> [!NOTE]
> **`v1.1.0-rc.1` で Mermaid 12.0.0（メジャー版）・KaTeX 0.18.7・PlantUML 1.2026.8 が取り込まれた。** 描画スモーク 2 部と `domids` は通ったが、**Mermaid 12.0.0 は図の既定の見た目を `neo`（影とグラデーション）に変えており、rc.1 の手動テストでは誰も見ておらず、rc.2 で見つかった**（[BUG-021](docs/bugs/2026-09-28-bug-021-mermaid-neo-look.md)）。**「図の見た目は手動テストで見る」と書いてあったが、見る確認内容が無かった。** 4.71.0 で `look` を明示し、E2E-234 に GitHub と見比べる確認内容を、描画スモークに `look` と影の検査を足した。**同梱資産のメジャー版が上がったら、既定値の変化を疑う**（PlantUML の `maxSvgSize` と同じ形。4.64.0）。
>
> **`license-rejected` / `notice-mismatch` のときはリリース CI が止まる**（`Stop on rejected assets`。BR-043）。PlantUML の `themes.js` に読み取れない行があるときも `notice-mismatch` で止まる（配布できないテーマを見落とさないため。4.176.0・4.177.0）。取得の失敗（`fetch-failed`）は止めない。**`scripts/vendorupdate` には版を固定する手段が無い**（常に `latest`）ため、止まったら人が原因を確かめ、コードと仕様を新しい版に合わせてから打ち直す。

1. **打つ前に `scripts/ghcompare` を 1 回動かし、`GitHub view` が GitHub の「いまの」表示と合っているかを確かめる**（E2E-205 の手順 1。BR-055）。**作業ブランチ（`develop/work`）の先端に** `v<version>-rc.<n>` を打つ → CI が Mermaid / KaTeX / PlantUML / WaveDrom / JSON5 を最新版へ更新（BR-043）し、自動 E2E テストを通してプレリリースを作る
2. **CI がタグを付け替えたか確かめる。** 資産が更新されると**新しいコミットへタグが移る**。`git fetch --tags --force` して、**そのコミットを作業ブランチへ fast-forward で取り込む**（`main` の先端とタグが違うため、資産の更新はどのブランチにも push されない）
3. **プレリリースの成果物**に対して手動テスト（v1.0.0 は 67 件、v1.1.0 は 86 件、**v1.2.0 は 141 件**（rc.4 までは 99 件、rc.5 は 109 件、rc.6 は 115 件、rc.7 は 128 件、rc.8 は 140 件。追加要望で足した。4.119.0・4.133.0・4.172.0・4.187.0・4.318.0））を実施し、結果を `docs/tests/results/` にコミット。**ローカルのビルドでは代わりにならない**（E2E-011。BR-043 の資産更新が反映されない）。**その前に、Windows の zip を手元のウイルス対策ソフトで、駆除しない設定で検査する**（E2E-205 の手順 3。4.313.0。ESET なら `ecls.exe /clean-mode=none /no-quarantine /arch <zip>`。**Git Bash では `MSYS_NO_PATHCONV=1` を付ける**——付けないと引数がパスに書き換わる）
4. 全て OK なら、**作業ブランチを `main` へ PR でマージし、マージしたコミットに本タグ `v<version>` を打つ**。**本タグでは資産を更新しない**ため、rc で検証した内容がそのまま配布される
5. **rc と本リリースの情報ダイアログの `Bundled` 行が一致することを確認する**（E2E-205 の手順 7）。**実行ファイルのハッシュは版番号とビルド日時が違うため一致しない**——ハッシュでは確認できない

> [!IMPORTANT]
> **`v` で始まるタグの push はリリース CI を起動する**（BR-050）。仕様書やドキュメントの節目に付けるタグは `v` で始めない（例: `specs-4.2.0`）。
>
> **版番号は `v1.0.0` 系を使う。** `v0.1.0-rc.1` / `v0.1.0-rc.2` は「リリースが作られるか」を試すために打った試験用のタグであり、検証対象ではない。

**これまでの rc の結果は [`docs/history.md`](docs/history.md) の「これまでの rc」にある。** rc を打ったら、結果をそこに 1 行足す。

> [!IMPORTANT]
> **rc タグは作業ブランチ（`develop/work`）に打ち、すべて OK なら `main` へ PR でマージして本タグを打つ**（利用者の手順。E2E-205。4.96.0 で仕様を合わせた。それまで本ファイルと仕様は「rc タグは `main` の先端に打つ」としていた）。リリース CI が資産更新をブランチへ push するのは**既定ブランチ（`main`）の先端がタグのコミットと一致するときだけ**であり（BR-043）、**作業ブランチに打った rc では、資産の更新は必ずタグの側にだけ残る。取り込みを忘れると、どのブランチにも載らない。**
>
> **rc.4 で実際に起きた。** CI は KaTeX を 0.18.5 → 0.18.6 へ更新してタグを `2b5ff90` へ付け替えたが、**その資産更新はどのブランチにも載らなかった**（rc.1 の `d33169d` と同じ形。v1.1.0-rc.1 / rc.3 / rc.4、v1.2.0-rc.1 / rc.2 / rc.3 も同じ）。**そのまま作業ブランチに `v1.0.0` を打っていれば、検証していない 0.18.5 が配布されていた。** BR-043 が本タグで資産を更新しないのは「rc で検証した内容と配布物を一致させるため」であり、**その目的が崩れる。**
>
> **だから 3 つを守る。** **(1)** rc を打ったら `git fetch --tags --force` して**タグが動いたか確かめる**（動いていたら作業ブランチへ fast-forward で取り込む）。**(2)** **本タグを打つ前に、rc のタグとの差が手動テストの記録だけであることを確かめる**（`git diff --name-only <rc タグ> HEAD`）。**(3)** **リリース後に `Bundled` 行を突き合わせる**（E2E-205 手順 7）。**この 3 つ目が、実際に食い違いを捕まえる最後の砦である。**
>
> **41 章を改訂したら、前の rc の OK は別のケースに対する結果である。** 全件やり直す（E2E-201）。**BR-080 も「rc と本タグの間に検証に関係しない変更を入れない」と定めており、仕様書の改訂はそれに当たる。**

## 規約

- **コードコメントは日本語**で書く。仕様書と同じ言語にすることで、`FR-016` のような ID の前後の説明をそのまま引ける。コードは `main`・`desktop/`・`internal/` のみで外部から import されないため、英語 godoc の読み手は実質いない。
- ただし**利用者に見えるものはすべて英語**。UI 文言・エラーメッセージ・`--help` / `--version` の出力・Go のエラー値（IMP-021, UI-024）。ツールチップの英日併記のみ例外。
- 命名は IMP-020 に従う。パッケージ名は小文字 1 語・複数形にしない、型名にパッケージ名を繰り返さない（`filetree.Node`）、エラー変数は `Err` + 内容。
- 1 ファイルは目安 400 行以内。超えたら責務で分割する（IMP-011）。**開発用のスクリプト（`scripts/` と `docs/tests/`）も対象**（4.66.0）。**スタイルシート（`frontend/css/`）は対象外**——カスケードの順序が `<link>` の順序の要件になるため（4.57.0）。テストのファイルと同梱資産（`frontend/vendor/`）は数えない。
- コミットメッセージは日本語、`docs:` `feat:` のような接頭辞を付ける。**`-F` でファイルから読ませるときは `--cleanup=verbatim` を付ける**——付けないと **git が `#` で始まる行をコメントとして削除する**。`## 検証` のような Markdown の見出しが**黙って消える**。`git commit` と `git tag -a` の両方に効く。
