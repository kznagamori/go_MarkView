# MarkView

[![Latest Release](https://img.shields.io/github/v/release/kznagamori/go_MarkView?label=release)](https://github.com/kznagamori/go_MarkView/releases) ![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-0078D4)
![UI](https://img.shields.io/badge/UI-Wails%20v2-CF3A2B) ![Language](https://img.shields.io/badge/language-Go-00ADD8) ![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)

## 概要

MarkView は、**Markdown ドキュメントを受け取った側が、追加のセットアップなしに GitHub と
同じ見た目で読める**ようにするためのビューアです。

設計書・手順書・API 仕様といった一次資料は Markdown で書かれ、ZIP や共有フォルダでリポジトリの
外へ渡されます。しかし受け取った側の環境に、それを GitHub と同じ体裁で読む手段があるとは
限りません。テキストエディタでは記法が生のまま出て読みにくく、ブラウザは Markdown を
描画せず、VS Code の導入を相手に強いるのは配布物としては重すぎます。

MarkView はこの隙間を埋めます。**実行ファイル 1 つを Markdown と一緒に配れば、受け取った側は
ダブルクリックするだけで読める。** インストールも、ランタイムの導入も、ネットワーク接続も
要りません。書く道具は既にあるので、MarkView は文章を書きません。読むことと、
**書く道具へ渡すこと**が役目です。

**例外は 2 つです。** **編集モード**に切り替えると、タスクリストのチェックボックス・
表のセルの文字・コードブロックと図の中身・選んだ文字の取り消し線と文字色の 4 つを、その場で直せます。
どれも文書の構造を変えない直しに限っています。もう 1 つは**コメント**で、読みながら気づいたことを、
文書の見た目を変えずにファイルの中へ書き残せます。

> **MarkView** is a lightweight, single-executable Markdown viewer for Windows and Linux.
> No installation, no runtime, no network access. It renders Markdown the way GitHub does.

## 主な機能

- GitHub Flavored Markdown を、GitHub のファイルビューをもとにした見た目で描画。**`GitHub view` に切り替えると、
  GitHub に上げたときと同じ見た目**で確かめられる（ツールバーのボタンか `Ctrl+Shift+G`）
- コードブロックのシンタックスハイライト（Go・Python・TypeScript など 40 言語以上）
- GitHub Alerts 5 種（`> [!NOTE]` `> [!TIP]` `> [!IMPORTANT]` `> [!WARNING]` `> [!CAUTION]`）
- Mermaid 図・PlantUML 図・WaveDrom 図（信号の波形など）の描画。ライブラリを同梱しているため**オフラインでも図が出る**
- **PlantUML（`.puml` など）・Mermaid（`.mmd` など）・WaveDrom（`.wavedrom`）の図のファイル、画像のファイルもそのまま開ける**。
  PlantUML のファイルは図ごとに見出しを付けて並べ、外部のエディタで保存するたびに描き直す
- 数式の描画（KaTeX 同梱、`$...$` / `$$...$$` / ` ```math ` の 3 記法）
- 本文幅に縮めると読めない図と画像を、**原寸で、または画面いっぱいに拡大して**見られる
- Mermaid 図・PlantUML 図・WaveDrom 図を **PNG で保存**（倍率・色・背景を選び、OS の保存ダイアログで保存する）
- 図を 1 つずつ、**元のコードの表示に切り替え**られる（行番号・検索・コピーが使える）
- 図の**見た目と色を選べる**（白黒・昔の見た目・GitHub と同じ見た目と、5 色。Mermaid・PlantUML・WaveDrom を別々に）
- ファイルの**行番号**を本文の左に表示（外部のエディタと同じ、ファイルの行の番号）
- Front Matter を、非表示・**GitHub と同じ形の表**・原文の 3 つで切り替えて表示
- 表を列ごとに**並べ替えて表示**（表示だけで、ファイルは書き換えない）
- 大きな表を、**見出しの行を固定した拡大画面**で見られる。下端まで行かなくても横に動かせる
- 見出しからアウトラインを自動生成し、本文のスクロールに連動して現在位置を強調
- 開けるファイルとディレクトリだけを並べるファイルツリー（遅延展開、`.git` などは除外）。
  並べる種類（図・画像）をフィルターで選べ、並び順を名前・作成日時・更新日時の昇順・降順から選べる。
  右クリックメニューからエディタやファイルマネージャで開いたり、
  絶対パスとツリーの起点からの相対パスをコピーしたりできる
- **ツリーからファイルを選んでも、ツリーの起点は動かない**（起点は「上へ」のボタン（`Alt+↑`）や右クリックメニューで明示的に変える）
- 相対リンクで文書間を移動し、ツールバーの戻るボタンや `Alt+←` で**スクロール位置ごと**元の場所へ戻れる
- ツリーのファイルと文書へのリンクを、右クリックから**もう 1 つのウィンドウで開ける**
- 文書内のインクリメンタル検索（全ヒットをハイライト、現在位置 / 総数を表示）
- 表示倍率 50 %〜300 %（`Ctrl` + ホイールにも対応）
- Light / Dark テーマ。**初回は OS の設定に追従**し、一度切り替えるとその選択を記憶
- コードブロックのコピーボタンと、リンク先を**書かれたとおりの形で**コピーできる右クリックメニュー
- コードブロック・図・画像・表の右上に重なるボタンは、**まとめて消せる**（ツールバーのボタンか `Ctrl+Shift+B`）
- 表示中のファイルが外部で保存されると、**スクロール位置を保ったまま自動で再描画**
- 表示中のファイルを**使い慣れたエディタで開く**ボタン（文章の編集は外部のエディタに委ねる）
- **編集モード**: タスクリストのチェックボックス、表のセル、コードブロックと図の中身、選んだ文字の取り消し線と文字色だけを、
  その場で書き換える。**書き換える箇所以外は 1 バイトも変えず**、外部で先に保存されていたら上書きしない
- **コメント**: 選んだ文字か行に、読みながらコメントを付けられる。文書のファイルに HTML のコメントとして書くので、
  MarkView で開いた相手も読め、GitHub では画面に出ない（**ファイルの中には残る**。まとめて消すこともできる）。
  5 色で重要さを分け、片付いたものは完了にして、残りを `F8` で順に回れる
- 外部 URL は既定のブラウザ、開けないファイルは OS の既定アプリへ委譲（図の中のリンクも同じ）。画像へのリンクは
  MarkView で開く。ウィンドウ内で別のページへ遷移しない
- 開いたファイルのパス・表示履歴・検索語・編集の取り消し履歴を**ディスクのどこにも書かない**

## インストール

[GitHub Releases](https://github.com/kznagamori/go_MarkView/releases) から、環境に合った
アーカイブをダウンロードして展開します。中身は実行ファイルと `LICENSE`、`README.md` の
3 点だけで、ディレクトリ階層はありません。インストーラはありません。

| ファイル | 対象環境 |
| --- | --- |
| `MarkView-<version>-windows-amd64.zip` | Windows 11 (x64) |
| `MarkView-<version>-windows-arm64.zip` | Windows 11 (ARM64) |
| `MarkView-<version>-linux-amd64.tar.gz` | Ubuntu 24.04+ (x64) |
| `MarkView-<version>-linux-arm64.tar.gz` | Ubuntu 24.04+ (ARM64) |

展開したフォルダは USB メモリなどに入れて持ち運べます。

### Windows 11

`MarkView.exe` をダブルクリックします。それだけです。
表示エンジンには OS 標準の WebView2 を使うため、追加のインストールはありません。

### Ubuntu 24.04 以降

WebKitGTK 4.1 が必要です。多くのデスクトップ環境には既に入っていますが、
起動しない場合は次を実行してください。

```sh
sudo apt install libwebkit2gtk-4.1-0
```

```sh
chmod +x ./MarkView
./MarkView
```

### 起動したときに開くもの

引数なしで起動すると、**カレントディレクトリ → 実行ファイルのあるディレクトリ**の順に
`README.md` を探し、最初に見つかったものを開きます。そのファイルのあるディレクトリが
ファイルツリーの起点になります。

つまり**実行ファイルと `README.md` を同じフォルダに入れて配れば、受け取った側は
ダブルクリックするだけ**で読み始められます。

```sh
MarkView docs/design.md    # そのファイルを開き、docs/ をツリーの起点にする
MarkView docs/arch.puml    # 図のファイルや画像のファイルも同じように開ける
MarkView docs/             # docs/ を起点にし、直下の README.md を開く
MarkView --version         # バージョンを表示して終了する
MarkView --help            # 使い方を表示して終了する
```

## ドキュメント

| ドキュメント | 内容 |
| --- | --- |
| [使い方](https://github.com/kznagamori/go_MarkView/blob/main/docs/usage.md) | 起動のしかた、文書の開き方、もう 1 つのウィンドウ、図と画像のファイル、ペイン、ファイルツリーの「上へ」・フィルター・並び順・右クリックメニュー、戻る・進む、検索、倍率、テーマ、行番号と Front Matter、`GitHub view`、図の見た目、図と画像の拡大表示、図とコードの切り替え、図の PNG 保存、大きな表、表の並べ替え、右クリックメニュー、編集モード、コメント、ショートカット |
| [対応する Markdown 記法](https://github.com/kznagamori/go_MarkView/blob/main/docs/markdown.md) | 見出しから Mermaid・PlantUML・WaveDrom・数式・図の見た目・図のファイル・表の属性・文字色・コメント・Front Matter まで、何がどう表示されるか。GitHub の表示との違い |
| [設定と保存されるもの](https://github.com/kznagamori/go_MarkView/blob/main/docs/settings.md) | 何が保存され、何が保存されないか。保存先と消し方 |
| [困ったときは](https://github.com/kznagamori/go_MarkView/blob/main/docs/troubleshooting.md) | 起動しない、図が出ない、誤検知される、といった場合の対処 |

開発者向けの [仕様書](https://github.com/kznagamori/go_MarkView/tree/main/docs/specs)
（要求・実装・表示・テストの 5 層、20 文書）もあります。実装の判断はすべてそちらに根拠があります。

## 署名について

配布物にコード署名を行っていません。個人開発の OSS として、証明書の取得・維持コストが
運用に見合わないためです。

このため Windows では初回に SmartScreen の警告が出ることがあります。実行する場合は
**「詳細情報」→「実行」** を選んでください。ウイルス対策ソフトが誤検知することもあります。
リリースに添付している `checksums.txt` で配布物が改変されていないことを確認できます。

```sh
sha256sum -c checksums.txt
```

```powershell
Get-FileHash MarkView-<version>-windows-amd64.zip -Algorithm SHA256
```

詳しい手順は
[困ったときは](https://github.com/kznagamori/go_MarkView/blob/main/docs/troubleshooting.md#windows-の警告が出る)
を参照してください。

## ビルド方法

### 必要条件

- [Go](https://go.dev/dl/) 1.26 以上（ビルドに使う版は `go.mod` の `toolchain` が決めます。
  手元の Go がそれより古ければ、`go` コマンドが自動で取得します）
- [Wails CLI](https://wails.io/) v2 系
- Linux では次のパッケージ

  ```sh
  sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev build-essential pkg-config
  ```

フロントエンドにビルド工程を持たないため、**Node.js は不要**です。

### ビルド手順

```bash
git clone https://github.com/kznagamori/go_MarkView.git
cd go_MarkView

go test ./...

wails build -platform windows/amd64 -ldflags "-s -w" -o MarkView.exe
wails build -platform linux/amd64 -tags webkit2_41 -ldflags "-s -w" -o MarkView
```

実行ファイルは `build/bin/` に生成されます。

> [!IMPORTANT]
> Linux のビルドでは `-tags webkit2_41` が必須です。付け忘れると WebKitGTK 4.0 系に
> リンクされ、Ubuntu 24.04 で起動しない実行ファイルができます。

Linux 版は cgo を必要とするため、Windows ホストからのクロスコンパイルはできません。

## ライセンス

MIT License - 詳細は [LICENSE](LICENSE) を参照してください。

同梱している OSS のライセンス全文は、アプリケーション内の `F1`（アプリケーション情報）から
読めます。

## 開発者

kznagamori

- GitHub: [https://github.com/kznagamori](https://github.com/kznagamori)
