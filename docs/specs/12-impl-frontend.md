# 12. 実装仕様: フロントエンド側

> 索引: [README](README.md) | 実装仕様: [10](10-impl-overview.md) / [11](11-impl-backend.md) / **12** / [13](13-impl-interface.md)

本文書は `frontend/` 配下の実装仕様を定める。ここでは**構造と振る舞い**（DOM の構成、クラス名、モジュール分割、処理）を定め、**見た目**（配色・寸法・状態の表現）は表示仕様書（`20`〜`22`）で定める。両者はクラス名で接続する。

## 12.1 構成（IMP-200 系）

### IMP-200: ファイル構成 **MUST**

ビルド工程を持たないため、ここに置いたファイルがそのまま埋め込まれる（AR-050, IMP-030）。

```
frontend/
├── index.html              単一のページ。全ペインの骨格を含む
├── css/
│   ├── tokens.css          デザイントークン（DSP-010 系）
│   ├── base.css            リセットと全体レイアウト
│   ├── components.css      ツールバー・ペイン・検索バー・ダイアログ
│   ├── markdown.css        本文の描画（github-markdown-css 由来）
│   ├── github.css          GitHub view の上書き（IMP-269, DSP-024。4.131.0。markdown.css の後に読む）
│   └── chroma.css          シンタックスハイライト配色（IMP-114。GitHub view の 1 組を含む。4.131.0）
├── js/
│   ├── main.js             起動処理・イベントの購読・ショートカットとダイアログの配線
│   ├── navigate.js         文書を開く経路と結果の反映（状態画面を出すのはここだけ。IMP-250）
│   ├── state.js            フロントエンド側の状態
│   ├── api.js              Go バインディングの薄いラッパ（13 章）
│   ├── strings.js          UI 文言の一元定義（IMP-290）
│   ├── errortext.js        エラーの種別から文言と知らせの種類を選ぶ（IMP-290, IMP-315。4.191.0 で strings.js から分けた）
│   ├── toolbar.js          ツールバー（ツールチップと押したときの配線・戻る / 進む・再読み込み・エディタで開くの淡色。IMP-202, IMP-323）
│   ├── filetree.js         ファイルツリーペイン（読み込み・展開と折りたたみ・強調・クリック）
│   ├── treekeys.js         ファイルツリーのキー操作と Tab の着地点（IMP-248。4.143.0 で filetree.js から分けた）
│   ├── treenodes.js        ファイルツリーの項目の組み立てと、項目の中を読む関数（DOM だけを扱う）
│   ├── treemenu.js         ファイルツリーの右クリックメニューの項目と実行（IMP-270。4.75.0）
│   ├── treefilter.js       ファイルツリーのフィルターの枚（IMP-271。4.75.0）
│   ├── treesort.js         ファイルツリーの並べ替えの枚（IMP-272。4.116.0）
│   ├── treeup.js           ツリールートを 1 つ上へ移すボタンと Alt+↑（IMP-273。4.131.0）
│   ├── treeroot.js         ツリールートが変わったことの画面への反映（IMP-270, IMP-319。4.142.0 で main.js から分けた）
│   ├── outline.js          アウトラインペイン
│   ├── viewer.js           本文の挿入と後処理の順序・リンク・スクロール・フォーカス
│   ├── redraw.js           同じ文書の再描画で引き継ぐ状態の控えと当て直し（IMP-220 の 0a・1・6a・11。4.175.0 で viewer.js から分けた）
│   ├── decorate.js         本文の飾り付け（Alerts のアイコン・読み込みに失敗した画像・見出しのアンカー・折りたたみの三角。IMP-220, IMP-225〜IMP-227）
│   ├── linenumbers.js      行番号の列（IMP-267。4.116.0）
│   ├── readpos.js          見ていた本文の位置を保つ（IMP-267 の keepReadingPosition。4.142.0 で linenumbers.js から分けた）
│   ├── imagewait.js        本文の画像を読み終えるのを、最長 3 秒待つ（IMP-220 の手順 8。4.325.0）
│   ├── picturetheme.js     生 HTML の <picture> の明暗の条件を、アプリのテーマに合わせる（IMP-226。4.171.0）
│   ├── frontmatter.js      Front Matter の見せ方の切り替え（IMP-268。4.116.0）
│   ├── githubview.js       GitHub view の切り替え（IMP-269。4.131.0）
│   ├── githublinks.js      GitHub view の間の、裸の URL のリンクの範囲（IMP-269。4.163.0）と、文字だけで出すリンク（4.250.0）
│   ├── githubmath.js       GitHub view の間、GitHub が数式にしない $…$ を文字で出す（IMP-269。4.204.0）。MathML の空きの置き換え（IMP-232。4.305.0）
│   ├── linerows.js         行の目印の見張りと、見えている行の位置（IMP-267 と IMP-280 が使う。4.169.0 で linenumbers.js から分ける）
│   ├── linehead.js         目印の先頭の行の位置（どの要素のどの行の高さで測るか。IMP-267。4.295.0 で linerows.js から分けた）
│   ├── comments.js         コメントの画面の入口。ペインの出し入れと、ペインを押したときの振り分け（IMP-280。4.169.0。4.179.0 で下の 6 つに分けた）
│   ├── commentview.js      コメントの画面の状態と、●・ハイライト・読む吹き出しの出し方（IMP-280。4.179.0）
│   ├── commentedit.js      コメントを付ける・直す・消す・まとめ直す・すべて消す流れと、色と完了の変え方、結果の写し方（IMP-280, IMP-282。4.179.0）
│   ├── commentmenu.js      コメントのメニュー（上端のボタン・●・色の名前）の項目（IMP-249, IMP-282。4.191.0）
│   ├── commentnav.js       未完了のコメントの移動と、行番号を押した移動（IMP-282。4.191.0）
│   ├── commentwait.js      コメントの操作を 1 つずつにする待ち合わせ（IMP-280。4.179.0）
│   ├── commentplace.js     コメントの位置を求める時機と、画面の高さ（IMP-280。4.179.0）
│   ├── commentdots.js      ●・点線の丸の要素と、ペインの高さ（IMP-280。4.179.0）
│   ├── commentfloat.js     文字を選ぶと浮かぶ Comment のボタン（IMP-280。4.179.0）
│   ├── commentbubble.js    コメントの吹き出しと入力欄の組み立て・置き場所（状態を持たない。IMP-280。4.169.0）
│   ├── commentpos.js       控えた文字と行の対応（探す・選択から作る。IMP-281。4.169.0）
│   ├── commentindex.js     本文の文字の索引（どの行のどの文字が、どのノードにあるか。IMP-281。4.195.0 で commentpos.js から分けた）
│   ├── commentstate.js     コメントの色と完了・未完了の移動と数（IMP-282。4.186.0）
│   ├── commentmark.js      コメントのハイライト（CSS Custom Highlight API。IMP-281。4.169.0）
│   ├── copy.js             コードブロックのコピー
│   ├── search.js           文書内検索
│   ├── searchmark.js       検索のハイライトを本文に付ける・解く（IMP-241。4.196.0 で search.js から分けた）
│   ├── zoom.js             表示倍率
│   ├── theme.js            テーマ適用
│   ├── panes.js            ペインの見出し・開閉・リサイズ
│   ├── shortcuts.js        キーボードショートカット
│   ├── tooltip.js          ツールチップ（ツールバー・本文中のボタン・拡大画面。IMP-247）
│   ├── dnd.js              ドラッグ＆ドロップ
│   ├── lazy.js             Mermaid / KaTeX / PlantUML / WaveDrom の遅延ロード（呼び出し側が import する唯一の入口）
│   ├── puml.js             本文の PlantUML のブロックの描画（lazy.js が再 export する。IMP-233）
│   ├── pumlengine.js       PlantUML の処理系の読み込みと 1 枚の描画・捨てる図（lazy.js が再 export する。IMP-233。4.175.0 で puml.js から分けた）
│   ├── wave.js             WaveDrom の読み込み・読み取り・描画（lazy.js が再 export する。IMP-234。4.131.0）
│   ├── waveskin.js         WaveDrom のスキンと色の置き換え・大きさの見積もり（純粋な関数だけ。IMP-234。4.131.0）
│   ├── drawing.js          図の器の連番・描画の世代・描き直しの間の高さ・原文と図の入れ替え・資産の読み込み（lazy.js と puml.js と wave.js と codeview.js が共有する。IMP-230, IMP-257, DSP-370）
│   ├── diagramfix.js       描いた Mermaid の図の影を filter 要素に替える・GitHub の見た目の影とリンクの色の直し（IMP-231。4.186.0）
│   ├── linkcolor.js        描いた図の中のリンクの文字が地に沈むとき、読める色に替える（PlantUML とガント。IMP-231, IMP-236。4.331.0）
│   ├── ghlabels.js         GitHub view の Mermaid の図のラベルを、GitHub の図のページの許可リストで絞る（IMP-231。4.160.0）
│   ├── diagramcolors.js    図の色の表（Light / Dark の 5 色と白黒。値だけ。DSP-275。4.169.0）
│   ├── mermaidstyle.js     Mermaid に渡す設定の組み立てと、図が自分で指定した見た目の見分け（IMP-235。4.169.0 で lazy.js から分ける）
│   ├── pumlstyle.js        PlantUML に差し込む見た目の指定と、!theme・エラー図の見分け（IMP-236。4.169.0）
│   ├── diagramstyle.js     図の見た目の枚（IMP-256。4.169.0）
│   ├── closetop.js         Esc の振り分け（IMP-244。4.177.0 で main.js から分けた）
│   ├── status.js           ステータス領域
│   ├── overlay.js          情報ダイアログ・エディタ選択ダイアログ・状態画面（#overlay の開閉と Tab、各 API）
│   ├── about.js            情報ダイアログの中身（IMP-251）
│   ├── editors.js          エディタ選択ダイアログの中身（IMP-252）
│   ├── editorflow.js       エディタで開く流れ（一覧を Go から得て出す・Browse・Open・閉じたときの控えの破棄。IMP-252, IMP-270。4.93.0）
│   ├── media.js            図と画像のボタン・原寸表示（IMP-228）
│   ├── mediabuttons.js     図と画像のボタンの組み立てと、小さい画像のボタンの置き場所（IMP-228。4.91.0）
│   ├── mediasize.js        図と画像の本来の大きさと、原寸表示の見た目（IMP-228 の naturalSize と setActual。4.142.0 で media.js から分けた。setActual は 4.175.0）
│   ├── imageframe.js       画像を包む器の組み立て（align と % の幅の写し）と、大きさを持たない画像の見分け（IMP-228。4.175.0 で media.js から分けた）
│   ├── tablesort.js        表の表示上の並べ替え（IMP-229）
│   ├── tablebutton.js      画面に収まらない表の Expand のボタン（IMP-259。4.186.0）
│   ├── tableexpand.js      表の拡大画面（IMP-259。4.186.0）
│   ├── codeview.js         図とコードの切り替え（IMP-257。4.186.0）
│   ├── hscroll.js          重ねて出す横スクロールバー（IMP-258。4.186.0）
│   ├── overlaybuttons.js   本文に重ねるボタンの表示・非表示（IMP-274。4.318.0）
│   ├── linkring.js         図の中のリンクのフォーカスの枠（IMP-296。4.326.0）
│   ├── contextmenu.js      右クリックメニュー（IMP-249）
│   ├── menuactions.js      右クリックメニューの項目の実行（IMP-249。4.70.0）
│   ├── menuparts.js        右クリックメニューの項目の組み立てと置き場所（IMP-249。4.93.0）
│   ├── menuplace.js        右クリックメニューの場所の判定と、キーから開いたときの相手（IMP-249。4.191.0 で contextmenu.js から分けた）
│   ├── menukeys.js         右クリックメニューの中のキーと「キーで選んだ項目」の印（IMP-249。4.143.0 で contextmenu.js から分けた）
│   ├── expand.js           拡大画面（IMP-253）
│   ├── expandbar.js        拡大画面の操作バーとキーの表（IMP-253。4.91.0）
│   ├── pngpanel.js         図の保存の枚と保存の流れ（IMP-254。4.116.0）
│   ├── pngimage.js         図を PNG にする（IMP-255。4.116.0）
│   ├── pngparts.js         図の保存の枚の中身の組み立てとラジオボタンの読み方（状態を持たない。IMP-254。4.126.0）
│   ├── pngwire.js          図と画像と表のボタン・2 つの拡大画面・保存の枚の配線と、開いている拡大画面への振り分け（IMP-228, IMP-253, IMP-254, IMP-259。4.126.0）
│   ├── sheets.js           枚と右クリックメニューの排他の登録簿（IMP-254, IMP-271, IMP-272。4.116.0）
│   ├── editmode.js         編集モード・チェックボックス・取り消し・修飾の群（#tb-format）の出し入れ（IMP-260, IMP-261, IMP-263, IMP-202。4.105.0 で toolbar.js の行から移した）
│   ├── blockedit.js        編集欄の共通の部品（開いている間の拒む・保留・確定の待ち・開き直し。IMP-264。4.75.0）
│   ├── celledit.js         セルの編集欄（IMP-262。4.75.0 で editmode.js から分けた）
│   ├── codeedit.js         コードブロックと図の編集欄（IMP-264。4.75.0）
│   ├── format.js           選んだ文字の修飾（取り消し線と文字色。IMP-265。4.75.0）
│   ├── formatdom.js        修飾の仮の見た目と、選択の中の文字の修飾の読み取り（IMP-265。4.143.0 で format.js から分けた）
│   ├── visible.js          修飾するブロックの見える文字の数え方（IMP-266。4.75.0）
│   ├── refs.js             目印の鍵の照合（IMP-260。state.js 以外を import しない）
│   ├── docswitch.js        文書の切り替えと状態画面への移行の後始末（IMP-250 の leaveDocument）
│   └── util.js             共通ユーティリティ
├── icons/                  インライン SVG のソース（IMP-203。ファイル名はシンボル ID）
└── vendor/                 BR-042 が管理する資産
```

- **`about.js` と `editors.js` は `overlay.js` を import しない。** `overlay.js` が 400 行の目安を超えていた（v1.0.0 で 509 行）ため、エディタ選択ダイアログ（v1.0.0）に続いて情報ダイアログの中身も分けた。閉じる処理とリンクの処理は引数（`handlers`）で受け取る（IMP-251, IMP-252）。
- **`treenodes.js` は `filetree.js` を import せず、Go を呼ばず、`state` も読まない。** `filetree.js` が 400 行の目安を超えた（v1.1.0 の BUG-012 の対策で 412 行）ため、項目の要素の組み立て（`fill`）と、項目の中を読む関数（`childByName` / `childGroup` / `depthOf` / `setDirIcons`）を分けた。
- **v1.2.0 で、セルの編集欄（IMP-262）を `celledit.js` へ分け、セルとコードブロックの編集欄に共通する部品を `blockedit.js` に置いた**（4.75.0。v1.1.0 の `editmode.js` は 358 行で、コードブロックの編集欄を足すと 400 行の目安（IMP-011）を超える）。分けても、鍵を読むのは `refs.js` だけとする（IMP-260）。
- **`blockedit.js` は `celledit.js` / `codeedit.js` / `editmode.js` / `viewer.js` / `navigate.js` / `main.js` を import しない**（いずれもこのモジュールを呼ぶ。IMP-264）。
- **`visible.js` は自前の他のモジュールを import しない**（描画スモーク（BR-054）が直接読み、Go 側の数え方と突き合わせる。IMP-266）。
- **`mediabuttons.js` は、自前のモジュールのうち `refs.js`・`strings.js`・`util.js` だけを、`expandbar.js` は `strings.js` と `util.js` だけを import する**（`viewer.js` は、図に番号を振る `numberDiagrams` のために `mediabuttons.js` を import する。4.196.0）（4.91.0。4.105.0 で実物に合わせた。それまでは両方とも `strings.js` と `util.js` だけとしていた——`mediabuttons.js` は図のブロックの種類と番号を鍵で照合するため `refs.js` の `isOwnRef` を使う。`refs.js` は `state.js` しか import しないため循環しない。IMP-260）。`media.js` と `expand.js` はどちらも 400 行で、画像ファイルの表示（FR-027）を足すと 400 行の目安を超えるため、状態を持たない組み立ての部分を分けた。**状態は元のモジュールが持ち、押されたときの処理を渡す**（IMP-228, IMP-253）。元のモジュールの import の制約（IMP-228 / IMP-253）を崩さない。
- **`menuparts.js` は、自前のモジュールのうち `refs.js`・`strings.js`・`util.js` だけを import し、状態を持たない**（4.93.0）。`contextmenu.js` は v1.2.0 の修飾の項目・サブメニュー・文字色の一覧（IMP-249, IMP-265）を足すと 469 行になったため、場所ごとの項目（`buildItems`）・印（`checkable`）・Text color の項目・色の一覧（`colorItems`）・置き場所（`placeAt` / `placeBeside` / `placeBelow`）・リンク先と選択範囲とキーボードから開いたときの位置の求め方（`linkTargetOf` / `selectionIn` / `keyboardPoint`）を分けた。**開閉・フォーカス・場所の判定は `contextmenu.js` に残す。**
- **`editorflow.js` は `main.js` を import しない**（4.93.0）。`main.js` はツリーのメニューの配線（IMP-270）を足すと 400 行の目安を超えるため、エディタで開く流れ（`showEditorDialog` / `openEditorsForTree` / `browseEditor` / `openInEditor` / `closeEditorDialog`）を分けた。**`overlay.js` / `editors.js` は描くだけ**（IMP-201, IMP-252）という分担は変えない。
- **`navigate.js` は `main.js` を import しない**（`main.js` が配線のために `navigate.js` を import する）。`main.js` が 400 行の目安を超えたため、文書を開く経路（ダイアログ・ツリー・リンク・履歴・再読み込み・確認画面の `Open anyway`）と、その結果（`OpenResultDTO` / `LinkResultDTO` / イベントの `DocumentDTO` / `ErrorDTO`）の反映を分けた。
- **`decorate.js` は `viewer.js` / `overlay.js` / `main.js` / `navigate.js` / `docswitch.js` を import しない**（`viewer.js` が `renderDocument` の手順 4〜6 で呼ぶ）。`viewer.js` が 400 行の目安を超えたため、手順の順序を持たない飾り付け（IMP-225 / IMP-226 / IMP-227）を分けた。**`viewer.js` は `markBrokenImages` を再 export する**——描画スモーク（BR-054）は `viewer.js` を動的に読んでこの関数を呼び、`viewer.js` の連結の失敗を 1 件の失敗として捉える（UT-811 のケース 8）。`decorate.js` を直接読むと、その失敗が見えなくなる。
- **`lazy.js` は `puml.js` の `drawPlantUML` / `redrawPlantUML` と、`pumlengine.js` の `ensurePlantUML` / `renderPlantUMLImage`（最後のものは 4.116.0。IMP-233。`pumlengine.js` は 4.175.0 で `puml.js` から分けた）と、`wave.js` の `ensureWaveDrom` / `drawWaveDrom` / `redrawWaveDrom` / `renderWaveDromImage`（IMP-234。4.131.0）と、2 つの `sourceElement`（`plantUMLSource` / `waveDromSource` の名前で。IMP-269。4.131.0）と、`drawing.js` の `startDrawing` を再 export する。** 呼び出し側（`viewer.js` は `drawDiagrams` / `drawMath` / `startDrawing`、`theme.js` は `redrawDiagrams` / `startDrawing`、`codeedit.js` は `redrawDiagrams`（IMP-264）、`pngimage.js` は `renderMermaidImage` / `renderPlantUMLImage`（IMP-255。4.116.0）と `renderWaveDromImage`（4.131.0）、`githubview.js` は `switchDiagramView` / `plantUMLSource` / `waveDromSource`（IMP-269。4.131.0）、描画スモークの `harness.js` は `drawMermaid` / `drawMath` / `drawPlantUML` / `drawWaveDrom`（最後は 4.131.0。BR-054））は `lazy.js` だけを import する（IMP-230 の export の置き場所は変えない）。**`drawing.js` は自前の他のモジュールを import しない**——図の器の連番（IMP-233 の 2 で Mermaid と PlantUML が共有する）と描画の世代を片方に置くと循環する。**`diagramstyle.js` は `switchDiagramStyle` を使う**（IMP-256。4.169.0。本項へは 4.171.0 で書き足した）。
- **4.131.0 で足したモジュールの import の制約**（どれも 400 行の目安（IMP-011）を守り、循環を作らないため）:
  - **`wave.js` は `puml.js` と同じ側に置く**——自前のモジュールのうち `state.js`・`refs.js`・`strings.js`・`util.js`・`drawing.js`・`media.js`（`onDiagramSettled`）・`search.js`（`syncHits`）・`waveskin.js` だけを import し、`lazy.js` を import しない。**`waveskin.js` は自前の他のモジュールを import しない**（描画スモークが直接読めるように）。
  - **`githubview.js` は、自前のモジュールのうち `state.js`・`strings.js`・`refs.js`・`util.js`・`toolbar.js`・`linenumbers.js`・`readpos.js`（4.142.0）・`lazy.js`・`tablesort.js`・`frontmatter.js`・`githublinks.js`（4.163.0）・`githubmath.js`（4.204.0）・`codeview.js`（4.186.0）だけを import する**（IMP-269）。検索を閉じる・保存の枚を閉じる・保存の途中か・編集欄が開いていれば拒む（`refuseIfEditing`）・修飾のボタンの淡色・本文ペインへのフォーカス・**図の見た目の枚を閉じることとボタンの淡色（4.169.0）**は `deps` で受ける。トランジションを止める処理は、`theme.js` の中から `util.js` の `withoutTransitions(fn)` へ出して、両方から使う。**`githubview.js` に依存するのは `main.js` だけとし、ほかのモジュールは `state.gitHubView` を読む**（4.132.0 で `viewer.js` を外した——`renderDocument` からは呼ばない。IMP-269。`lazy.js`・`tablesort.js`・`frontmatter.js`・`format.js` が `githubview.js` を import すると循環する）。
  - **`githublinks.js` と `githubmath.js`（4.204.0）は、自前のモジュールのうち `state.js`・`refs.js` だけを import する**（4.163.0）。`viewer.js` と `githubview.js` が使う。`githubmath.js` は `lazy.js` も使う（`spaceMathML`。IMP-232。4.305.0）。
  - **`treeup.js` は、自前のモジュールのうち `state.js`・`strings.js`・`util.js`・`toolbar.js` だけを import する**（IMP-273）。Go の呼び出しとツリーの組み直しは `deps` で受ける。
- **4.142.0 で、400 行の目安（IMP-011）を超えるため分けた 3 つの import の制約**（rc.6 の実装。どれも中身は元の節のまま）:
  - **`treeroot.js` は、自前のモジュールのうち `state.js`・`status.js`・`filetree.js`・`util.js` だけを import する**。`tree:root-changed` の受け方（IMP-319）・`applyTreeAction`（IMP-270, IMP-273）・控えた再描画の表示用パスの差し替え（IMP-264）を持ち、**購読と配線は `main.js` のまま**とする。
  - **`readpos.js` は、自前のモジュールのうち `refs.js`（`ownFrontMatter`・`lineOf`）と `util.js` だけを import する**。`linenumbers.js`・`frontmatter.js`・`zoom.js`・`githubview.js` と、`viewer.js`・`docswitch.js`・`navigate.js`（決めた位置を保つ。4.192.0）、`outline.js`・`search.js`・`panes.js`・`theme.js`・`commentnav.js`・`tablesort.js`・`tableexpand.js`（4.196.0）が使う。
  - **`searchmark.js` は、自前のモジュールのうち `util.js` だけを import し、使うのは `search.js` だけとする**（4.196.0）。
  - **`zoom.js` は、自前のモジュールのうち `state.js`・`status.js`・`linenumbers.js`・`readpos.js`・`util.js` だけを import する**（4.192.0。IMP-242）。拡大画面を開いているかは `deps.isExpandOpen` で受ける——`expand.js` を直接 import すると、`flushZoom` を使う `search.js`・`outline.js`・`commentnav.js`・`viewer.js`・`navigate.js` との間で循環する。
  - **`mediasize.js` は自前の他のモジュールを import しない**。`media.js` が `naturalSize` を再 export し、`expand.js` と `pngimage.js` は今どおり `media.js` から使う。
- **4.143.0 で、同じ理由で分けた 3 つの import の制約**（rc.6 の実装。どれも中身は元の節のまま）:
  - **`treekeys.js` は、自前のモジュールのうち `treenodes.js` と `util.js` だけを import する**。開く・展開・折りたたみの処理は `initTreeKeys(actions)` で `filetree.js` から受ける（`filetree.js` を import しない）。`filetree.js` は `focusTree` を再 export する（`treeroot.js` と `main.js` が使う）。
  - **`menukeys.js` は `util.js` だけを import する**。項目の実行と選択範囲の当て直しは、`contextmenu.js` が渡す。
  - **`formatdom.js` は `visible.js` だけを import し、状態を持たない**。控え（`saved` / `kept`）と送る処理は `format.js` に残す。
- **4.169.0 で足すモジュールの import の制約**（`v1.2.0-rc.7` の追加要望。どれも 400 行の目安（IMP-011）を守り、循環を作らないため。2026-12-20 の時点で `lazy.js` 396 行・`puml.js` 399 行・`search.js` 401 行・`main.js` 397 行・`overlay.js` 398 行・`contextmenu.js` 392 行・`viewer.js` 394 行・`media.js` 394 行・`linenumbers.js` 376 行であり、既存のモジュールには呼び出しと配線だけを足す）:
  - **`diagramcolors.js`・`mermaidstyle.js`・`pumlstyle.js` は、`state.js` も DOM も読まない。** `mermaidstyle.js` と `pumlstyle.js` が import してよいのは `diagramcolors.js` だけとする。描画スモーク（BR-054）が直接読んで、設定の値を確かめるためである。呼び出し側（`lazy.js` / `puml.js` / `wave.js`）が `state` の値を引数で渡す。
  - **`diagramstyle.js` は、自前のモジュールのうち `state.js`・`strings.js`・`util.js`・`sheets.js`・`diagramcolors.js`・`lazy.js`・`readpos.js`・`linenumbers.js` だけを import する。** 本文ペインへのフォーカスは `deps` で受ける（4.177.0 で、保存の枚を閉じることと保存の途中かを外した。IMP-256）。**import するのは `main.js`・`closetop.js`・`viewer.js`（IMP-220 の手順 11）だけとする。**
  - **`closetop.js`（4.177.0。`main.js` が 400 行に近いため分けた）は `Esc` の振り分け（IMP-244）だけを持つ。** 閉じる側のモジュール（`blockedit.js`・`contextmenu.js`・`diagramstyle.js`・`expand.js`・`overlay.js`・`pngpanel.js`・`search.js`・`treefilter.js`・`treesort.js`）と `util.js` を import し、**import するのは `main.js` だけとする**。
  - **`linerows.js` は、自前のモジュールのうち `linehead.js`（4.295.0）・`refs.js`・`util.js` だけを import する。`linehead.js` は `refs.js` だけを import し、`linerows.js` からだけ使う**（`isShownInBody` は `linerows.js` が出し直すので、ほかのモジュールの import は変わらない）。 `linenumbers.js` と、コメントのモジュール（`commentplace.js`・`commentedit.js`。4.179.0）が使う。**中身は IMP-267 の「見えているか」「置き方」のままで、変えるのは置き場所だけである。**
  - **`picturetheme.js`（4.171.0。IMP-226）は自前の他のモジュールを import しない。** `viewer.js`（手順 1d）と `decorate.js`（`switchPictures`）が使う（4.175.0 で実物に合わせた。`theme.js` は `decorate.js` の `switchPictures` を呼ぶ）。
  - **`imagewait.js`（4.325.0。IMP-220）は自前の他のモジュールを import しない。** `viewer.js`（手順 8）が使う。
- **4.175.0 で分けたモジュールの import の制約**（`v1.2.0-rc.7` の不具合の修正。どれも 400 行の目安（IMP-011）を守るためで、中身は元の節のまま）:
  - **`imageframe.js` は、自前のモジュールのうち `util.js` だけを import し、状態を持たない**（`media.js` が使う）。
  - **`pumlengine.js` は、自前のモジュールのうち `drawing.js`・`linkcolor.js`（4.331.0）・`pumlstyle.js`（4.176.0）・`state.js` だけを import する**（図のブロックも目印も見ない。`puml.js` と `lazy.js` が使う）。
  - **`redraw.js` は、自前のモジュールのうち `media.js`（`captureMedia`）・`refs.js`・`tablesort.js`（`captureSort`）だけを import する**（`viewer.js` が使う）。
  - **`decorate.js` は、`media.js`・`picturetheme.js`・`search.js`（`syncHits`）・`strings.js`・`util.js` を import する**（IMP-226。`theme.js` と `viewer.js` が使う）。
  - **`commentindex.js` は、自前のモジュールのうち `refs.js` だけを、`commentpos.js` は `commentindex.js` だけを import する**（描画スモークが直接読む。4.195.0 で、図のコードの行を索引に入れて 400 行に近づいた `commentpos.js` を分けた。`buildIndex` は `commentpos.js` が再 export し、ほかのモジュールは今までどおり `commentpos.js` を読む）。**`commentmark.js` は自前の他のモジュールを import しない。** **`commentbubble.js` は `strings.js`・`util.js`・`commentstate.js`（4.191.0。色の名前と並び）だけを import し、状態を持たない。**
  - **コメントの画面の入口は `comments.js` だけとする**（4.179.0。1 つのモジュールでは 600 行を超えたため、7 つに分けた）。`viewer.js`（IMP-220 の手順 0c と 10b）・`docswitch.js`（IMP-250）・`editmode.js`（IMP-263）・`closetop.js`（IMP-244 の `Esc`）・`main.js` は、`comments.js` だけを import する（**`comments.js` と下のモジュールは、この 5 つを import しない**。4.178.0 までは `search.js` も挙げていたが、`search.js` からは頼まない。IMP-280 の「求め直す契機」）。`comments.js` は、外で使う関数を下のモジュールから再 export する。Go の呼び出し・右クリックメニュー・本文ペインへのフォーカスは `deps` で受ける。
    - **`commentwait.js` は `state.js` だけを、`commentfloat.js` は `strings.js` と `util.js` だけを、`commentdots.js` はそれに `commentstate.js` を加えた 3 つだけを import する**（`commentdots.js` は 4.191.0 で改めた）。
    - **`commentplace.js` は、`state.js`・`util.js`・`linerows.js`・`commentpos.js`・`commentdots.js`（●の大きさ）・`linkring.js`（`isRingOnly`。4.326.0）だけを import する。**
    - **`commentview.js` は `commentedit.js` を import しない**（`commentedit.js` が `commentview.js` を import する）。吹き出しのボタンの処理は、`comments.js` が `deps` に入れる。
    - **`commentmenu.js` を import してよいのは `comments.js` だけ、`commentnav.js` は `comments.js` と `commentmenu.js` だけとする**（4.191.0。`commentview.js` と `commentedit.js` からは呼ばない——循環する）。
    - ほかに使ってよい自前のモジュールは、`state.js`・`strings.js`・`util.js`・`toolbar.js`・`status.js`・`sheets.js`・`blockedit.js`・`linerows.js`・`readpos.js`・`commentstate.js` と、`commentmenu.js` だけは `shortcuts.js`（キーの表記の `keyLabel`。IMP-244）、`commentnav.js` だけは `zoom.js`（`flushZoom`。IMP-242。4.192.0）と `codeview.js`（`showCode`。IMP-257。4.195.0）とする。
- **`overlaybuttons.js` は、自前のモジュールのうち `state.js`・`util.js` だけを import する**（4.318.0。IMP-274）。図の保存の枚と本文ペインへのフォーカスは `deps` で受ける。依存するのは `main.js` だけとする——ボタンを作る側（`viewer.js` / `mediabuttons.js` / `tablebutton.js`）は、消しているかを知らないまま作る（見せるかは CSS だけが決める）。
- **`linkring.js` は自前の他のモジュールを import しない**（4.326.0。IMP-296。描画スモークが直接読む）。`main.js`（`initLinkRing`）・`commentplace.js` と `hscroll.js`（`isRingOnly`）・`pngimage.js`（`dropRings`）が使う。
- **4.186.0 で足すモジュールの import の制約**（`v1.2.0-rc.8`。どれも 400 行の目安（IMP-011）を守り、循環を作らないため）:
  - **`codeview.js` は、自前のモジュールのうち `state.js`・`strings.js`・`refs.js`・`util.js`・`drawing.js`・`linenumbers.js`・`sheets.js` だけを import する**（IMP-257）。検索を閉じることは `deps.closeSearch` で受ける（IMP-268 と同じ）。`media.js`（ボタン）・`githubview.js`・`codeedit.js`・`redraw.js`・`viewer.js`・`docswitch.js`・`commentnav.js` は `codeview.js` を import してよい（4.195.0 で実装に合わせた）。**ブロックがコードの表示かを見る `isCodeShown` と、原文と図の入れ替え（`takeDown` / `putUp`）は `drawing.js` に置き**、図を描く側（`lazy.js`・`puml.js`・`wave.js`）は `codeview.js` を import しない（循環する）。
  - **`diagramfix.js` は自前の他のモジュールを import しない**（IMP-231。`lazy.js` が使い、描画スモークが直接読む）。
  - **`linkcolor.js`（4.331.0。IMP-231, IMP-236）は `util.js`（`themeColor`）だけを import し、`state` を読まない。** `lazy.js`（ガント）と `pumlengine.js`（PlantUML）が使う。
  - **`hscroll.js` は `util.js` と `linkring.js`（`isRingOnly`。4.326.0）だけを import する**（IMP-258）。
  - **`tablebutton.js` は `strings.js` と `util.js` だけを、`tableexpand.js` は `state.js`・`strings.js`・`util.js`・`expandbar.js`（操作バーとキーの表）・`hscroll.js`（`pinHScroll`）だけを import する**（IMP-259。4.195.0 で実装に合わせた）。`expand.js` と互いに import しない——`#expand-view` の開いている側へキーと知らせを振り分けるのは、`pngwire.js`（拡大画面を開く入口）とする。**`expand.js` と `tableexpand.js` を import してよいのは `pngwire.js` だけとし、`shortcuts.js`・`closetop.js`・`docswitch.js`・`contextmenu.js`・`editorflow.js`・`viewer.js`・`main.js` は、`pngwire.js` の `isExpandOpen`・`closeExpand`・`handleExpandKey`・`leaveExpand`・`attachTables`・`lendTable`・`onTablesReady`・`isTableExpandOpen` を使う**（4.195.0。`pngwire.js` は、この 7 つのどれも import しない）。
  - **`commentstate.js` は `strings.js` だけを import する**（IMP-282。画面に触れない判断だけを置き、描画スモークが直接読む。4.191.0 で、実装した形に狭めた）。
  - **`errortext.js` は `strings.js` だけを import する**（4.191.0）。`strings.js` が 400 行になったため、種別ごとの分岐（`errorText`・`errorLevel`・`warningText`）を分けた。文言そのものは `strings.js` に残す（IMP-290）。
  - **`menuplace.js` は自前の他のモジュールを import しない**（4.191.0。IMP-249）。
- **`ghlabels.js` は自前の他のモジュールを import せず、使うのは `lazy.js` だけとする**（4.160.0。IMP-231。[BUG-091](../bugs/2026-12-19-bug-091-github-view-mermaid-page.md)）。許可リストは描画スモークの判定（UT-816 のケース 15・16）と同じ一覧にする。
- **4.116.0 で足したモジュールの import の制約**（v1.2.0 の追加要望 4 つ。どれも 400 行の目安（IMP-011）を守るために新しいモジュールに分け、400 行に近い既存のモジュール（2026-12-06 の時点で `search.js` 400 行・`contextmenu.js` 395 行・`media.js` 391 行・`main.js` 389 行）には呼び出しと配線だけを足す）:
  - **`sheets.js` は自前の他のモジュールを import しない**（枚と右クリックメニューの排他の登録簿。IMP-254）。図の保存の枚はほかの 3 つ（ツリーのフィルターの枚・並べ替えの枚・右クリックメニュー）と、フィルターの枚と並べ替えの枚は互いに閉じ合う（UI-033, UI-034, UI-058。**右クリックメニューと 2 つのツリーの枚は同時に開ける**。4.117.0 で書き方を直した）ため、互いに import すると循環する。
  - **`linenumbers.js` は、自前のモジュールのうち `state.js`・`readpos.js`（4.142.0）・`linerows.js`（4.169.0）・`util.js` だけを import する**（IMP-267。目印の照合は `linerows.js` が行う。4.179.0）。本文の後処理・表の並べ替え・編集欄・Front Matter・テーマの切り替えなど多くの所から置き直しを頼まれるため、どこから import しても循環しない側に置く。
  - **`frontmatter.js` は、自前のモジュールのうち `state.js`・`refs.js`・`strings.js`・`util.js`・`linenumbers.js`・`readpos.js`（4.142.0）・`toolbar.js`（`setTip`。`theme.js` と同じ）だけを import する**（IMP-268）。検索を閉じる処理は `deps.closeSearch` で受ける（IMP-229 と同じ）。
  - **`treesort.js` は `viewer.js` と `treefilter.js` を import しない**（IMP-272）。フィルターの枚との排他は `sheets.js`、本文ペインへのフォーカスは `deps.focusViewer` で受ける（`treefilter.js` と同じ形）。`viewer.js`（IMP-220 の手順 11）と `main.js` が `treesort.js` を import する。
  - **`pngpanel.js` は、PNG 保存のボタンを持つ側（`media.js` / `mediabuttons.js` / `expand.js` / `expandbar.js`）と `viewer.js` / `main.js` / `navigate.js` / `docswitch.js` を import しない**（IMP-254）。ボタンが押されたときは、`main.js` が `deps` で `togglePngPanel` へつなぐ（IMP-228 / IMP-253 の import の制約を崩さない）。**ダイアログ（情報・エディタ選択）と拡大画面が開いているかは `deps.isDialogOpen` / `deps.isExpandOpen` で受ける**（`overlay.js` と `expand.js` を import しない。IMP-254 の手順 7。4.117.0）。**`pngpanel.js` を import するのは** `viewer.js`（IMP-220 の手順 0a と 11）・`docswitch.js`（IMP-250）・`theme.js`（IMP-243）・`codeedit.js`（IMP-264）・`main.js`（IMP-244 の `Esc` の (2) と (5)。**振り分けは v1.0.0 から `main.js` の `closeTop` にあり、`shortcuts.js` は `close` の割り当てを呼ぶだけで `pngpanel.js` を import しない**。4.126.0 で実装に合わせた）・`pngwire.js`（下の逃がし先）である（4.117.0 で `pngimage.js` の項目から移した）。**拡大画面から開いた枚の間に `S` だけを扱うのは `expand.js` の `handleExpandKey`**（`deps.isPngPanelFromExpand()` を見る。方向キーは扱わずに返す。IMP-253。4.126.0）。**`pngparts.js`（枚の中身の組み立てとラジオボタンの読み方。状態を持たない）は、自前のモジュールのうち `strings.js` と `util.js` だけを import し、`pngpanel.js` が import する**（`pngpanel.js` が 400 行を超えたため分けた。`menuparts.js` と同じ形。4.126.0）。
  - **`pngimage.js` は `mediabuttons.js` / `expand.js` / `expandbar.js` と `viewer.js` / `main.js` / `navigate.js` / `docswitch.js` を import しない**（IMP-255）。**`media.js` は `naturalSize`（IMP-228）のために import する**（`media.js` は `pngimage.js` を import しないため循環しない）。`lazy.js`（保存のための描き直し。IMP-231, IMP-233）と、`pumlstyle.js`（`isErrorDiagram`。IMP-236。4.177.0）と、`linkring.js`（`dropRings`。4.326.0）も import する。`pngimage.js` を import するのは `pngpanel.js` である。
  - **400 行の目安を超えそうなモジュールの逃がし先**（Claude の案。実装で行数を見て決めてよい）: `main.js`（389 行）に足す枚と PNG 保存の配線（`sheets.js` への登録・`png:dialog` の購読・`media.js` と `expand.js` へ渡す `deps`・切り替えの後の `placePngPanel()`）は、新しいモジュール `pngwire.js`（`main.js` から `initPngWiring(deps)` を 1 回呼ぶ。`main.js` を import しない）へ逃がす（**実装では**、`pngwire.js` はこれに加えて `initMedia` / `initExpand` の呼び出しと、拡大画面を開く入口（開く前に枚を閉じる）も持ち、切り替えの後の `placePngPanel()` は `andPlace(fn)`（`fn` の後に `placePngPanel()` を呼ぶ関数を返す）として `main.js` へ渡す。4.126.0）。`search.js`（400 行）の走査から外す要素の判定（`hidden` の中・UI の文言の要素）は、自前の他のモジュールを import しない `searchscope.js` へ逃がす。`contextmenu.js`（395 行）は、`willOpen('menu')` の呼び出しと開く前の控えを 1 つの関数にまとめ、収まらなければ控えと当て直し（`Range` と入力欄の選択）を `menuparts.js` と同じく状態を持たない別のモジュールへ逃がす。

### IMP-201: モジュール方式 **MUST**

- `<script type="module">` による ES モジュールとし、`import` / `export` で依存を明示する。バンドラを使わない（AR-050）。
- グローバル変数を追加しない。`window` への代入は行わない。
- 各モジュールは「初期化関数を 1 つ export する」形を基本とし、`main.js` が順に呼ぶ。

```js
// 例: js/toolbar.js
export function initToolbar(deps) { /* … */ }
```

### IMP-202: DOM の骨格 **MUST**

`index.html` は以下の構造を持つ。クラス名・ID は表示仕様書（21 章）が参照するため、変更する場合は両方を更新する。

```html
<div id="app" data-theme="light">
  <header id="toolbar" class="toolbar">
    <button id="btn-back"     class="tb-btn" type="button" disabled></button>
    <button id="btn-forward"  class="tb-btn" type="button" disabled></button>
    <span class="tb-sep" aria-hidden="true"></span>
    <button id="btn-open"     class="tb-btn" type="button"></button>
    <button id="btn-reload"   class="tb-btn" type="button" disabled></button>
    <span class="tb-sep" aria-hidden="true"></span>
    <button id="btn-filetree" class="tb-btn tb-toggle" type="button" aria-pressed="false"></button>
    <button id="btn-outline"  class="tb-btn tb-toggle" type="button" aria-pressed="true"></button>
    <button id="btn-linenumbers" class="tb-btn tb-toggle" type="button" aria-pressed="false"></button>
    <button id="btn-frontmatter" class="tb-btn tb-toggle" type="button" aria-pressed="false"></button>
    <button id="btn-comments" class="tb-btn tb-toggle" type="button" aria-pressed="false" disabled></button>
    <button id="btn-overlaybuttons" class="tb-btn tb-toggle" type="button" aria-pressed="true"></button>
    <button id="btn-githubview" class="tb-btn tb-toggle" type="button" aria-pressed="false"></button>
    <button id="btn-diagramstyle" class="tb-btn" type="button" aria-haspopup="dialog" aria-expanded="false"></button>
    <button id="btn-theme"    class="tb-btn" type="button"></button>
    <span class="tb-sep" aria-hidden="true"></span>
    <button id="btn-edit"     class="tb-btn" type="button" disabled></button>
    <button id="btn-editmode" class="tb-btn tb-toggle" type="button" aria-pressed="false" disabled></button>
    <span id="tb-format" class="tb-group" hidden>
      <span class="tb-sep" aria-hidden="true"></span>
      <button id="btn-strike" class="tb-btn" type="button" disabled></button>
      <button id="btn-color"  class="tb-btn" type="button" aria-haspopup="menu" aria-expanded="false" disabled></button>
    </span>
    <span class="tb-spacer"></span>
    <button id="btn-about"    class="tb-btn" type="button"></button>
  </header>

  <main id="content" class="content">
    <nav id="pane-filetree" class="pane pane-filetree" hidden>
      <div class="pane-head">
        <div class="pane-title"></div>
        <div class="pane-actions">
          <button id="btn-treesort"   class="pane-btn" type="button" aria-haspopup="dialog" aria-expanded="false"></button>
          <button id="btn-treefilter" class="pane-btn" type="button" aria-haspopup="dialog" aria-expanded="false"></button>
        </div>
      </div>
      <div class="pane-subtitle tree-root-row">
        <button id="btn-treeup" class="pane-btn" type="button" disabled></button>
        <span id="tree-root-name" class="tree-root-name"></span>
      </div>
      <div class="pane-body">
        <ul id="tree" class="tree" role="tree"></ul>
      </div>
    </nav>
    <div id="resizer-filetree" class="resizer" hidden></div>

    <nav id="pane-outline" class="pane pane-outline">
      <div class="pane-title"></div>
      <ul id="outline" class="outline"></ul>
    </nav>
    <div id="resizer-outline" class="resizer"></div>

    <div id="viewer-frame" class="viewer-frame">
      <section id="viewer" class="viewer" tabindex="-1">
        <div class="searchbar-anchor">
          <div id="searchbar" class="searchbar" hidden></div>
        </div>
        <div id="linenumbers" class="linenumbers" aria-hidden="true" hidden></div>
        <div id="markdown-frame" class="markdown-frame">
          <article id="markdown" class="markdown-body"></article>
        </div>
        <div id="commentpane" class="comment-pane" hidden>
          <button id="btn-commentmenu" class="comment-menu" type="button" aria-haspopup="menu" aria-expanded="false"></button>
        </div>
        <button id="commentbtn" class="comment-float" type="button" hidden></button>
        <div id="commentbubble" class="comment-bubble" role="dialog" hidden></div>
        <div id="state-screen" class="state-screen" hidden></div>
      </section>
      <div id="editmode-badge" class="editmode-badge" hidden></div>
    </div>
  </main>

  <footer id="statusbar" class="status">
    <span id="status-path" class="status-path"></span>
    <span id="status-meta" class="status-meta"></span>
    <span id="status-message" class="status-message" hidden></span>
  </footer>

  <div id="overlay" class="overlay" hidden></div>
  <div id="expand-view" class="expand-view" role="dialog" aria-modal="true" hidden></div>
  <div id="contextmenu" class="contextmenu" role="menu" hidden></div>
  <div id="contextsubmenu" class="contextmenu contextmenu-sub" role="menu" hidden></div>
  <div id="treefilter" class="treefilter" role="dialog" hidden></div>
  <div id="treesort" class="treesort" role="dialog" hidden></div>
  <div id="pngpanel" class="pngpanel" role="dialog" hidden></div>
  <div id="diagramstyle" class="diagramstyle" role="dialog" hidden></div>
  <div id="dropzone" class="dropzone" hidden></div>
  <div id="tooltip" class="tooltip" hidden></div>
</div>
```

- **ツールバーのボタンは、群（移動・ファイル・表示・編集・修飾）の順に並べ、群の間に区切り（`.tb-sep`）を置く**（UI-020。4.75.0）。**ボタンの id は変えない**——`panes.js` は `btn-${name}` で id を組み立て、`overlay.js` / `theme.js` も id を直接参照している。並びは `index.html` の順序だけで変わる。**`role="toolbar"` は付けない**（付けると矢印キーでボタン間を移る作法が求められ、`Tab` で移る今の操作（UI-021）と変わる）。
  - **修飾の群（`#tb-format`）は、手前の区切りと一緒に `hidden` で出し入れする**（編集モードの間だけ。UI-020）。**隠すとき、その中のボタンにフォーカスがあれば `#btn-editmode` へ移す**（`hidden` の要素にフォーカスが残ると `Tab` の起点が失われる）。**`#btn-editmode` が `disabled` なら（ファイルの削除・状態画面で終えたとき）、本文ペインへ移す**（`focusViewer()`。4.76.0）。
  - **`GitHub view`（`#btn-githubview`）のボタンは、Front Matter とテーマの間に置く**（UI-020。4.131.0）。`tb-toggle` とし、`aria-pressed` は入れているか。**`disabled` を付けずに読み込み、淡色にしない。** **入れている間は `#btn-frontmatter` を `disabled` にし、`aria-pressed` を偽にする**（UI-021。IMP-269）。
  - **本文に重ねるボタン（`#btn-overlaybuttons`）のボタンは、コメントと `GitHub view` の間に置く**（UI-020。4.318.0）。`tb-toggle` とし、`aria-pressed` は表示しているか。**`disabled` を付けずに読み込み、淡色にしない**（UI-021）。
  - **`#tree-root-name` は、ツリールートの名前の行（`.tree-root-row`）の中の文字の部分とする**（4.131.0。4.130.0 までは行そのものだった）。行は `#btn-treeup`（「上へ」。UI-035）と名前の 2 つを横に並べる。右クリックメニューの場所の判定（IMP-249 の表の 5）は `#tree-root-name` のままとし、ボタンの上では出さない。
  - **v1.1.0 の `#btn-outline` の `margin-left` は消す**（4.75.0。群の間隔は区切りが受け持つ。DSP-032, DSP-103）。
  - **行番号（`#btn-linenumbers`）と Front Matter（`#btn-frontmatter`）のボタンは、表示の群のアウトラインの右・テーマの左に置く**（UI-020。4.116.0）。どちらも `tb-toggle` とし、`aria-pressed` は、行番号なら出しているか、Front Matter なら見せ方が非表示以外（表・原文）か（UI-021）。**`disabled` を付けずに読み込み、淡色にしない**（`GitHub view` の間の Front Matter を除く。上の `GitHub view` の項目）——文書の有無と種類に関わらず押せ、設定だけが切り替わる（FR-028, FR-029, UI-021）。押したときの処理は IMP-267 / IMP-268 にあり、`toolbar.js` が配線する。
  - **押せるかどうか**（UI-021）: `#btn-back` / `#btn-forward` は `state.history`（IMP-323）、`#btn-reload` は画面の対象があるか（`welcome` では押せない。v1.1.0 は淡色にしていなかった）、`#btn-edit` は画面の対象が文字のファイルか（`welcome` と画像ファイルでは押せない。FR-090。種類は `state.doc.kind`、状態画面の間は `state.target.targetKind`（`ErrorDTO.TargetKind`。IMP-307）で見る）、`#btn-editmode` は `state.editable`、`#btn-strike` は IMP-265 の `canFormat()`、**`#btn-color` は `canColor()`（`GitHub view` の間は押せない。4.131.0）**、`#btn-treeup` は `CanSetTreeRootUp()` の応答（IMP-273。4.131.0）。**起動時は `#btn-about` 以外の押せるかが決まらないボタンを `disabled` で読み込む**（確定するまで押せない側に倒す）。
- **ファイルツリーペインは、見出しの行（`.pane-head`）とツリールートの名前の行（`.tree-root-row`）を、スクロールする器（`.pane-body`）の外に置く**（UI-030。4.75.0）。v1.1.0 は `.pane` そのものがスクロールする器で、見出しの行は `position: sticky; top: 0` で縦にしか留まらず、**横にスクロールすると右端に置いたボタンが画面の外へ流れた**（実現性検討の試作で、186px のスクロールで 209px → 23px へ流れた。付録 A.14）。器の外に出すと動かない。**アウトラインのペインは変えない**（ボタンを置かない。DSP-110）。
- **`#btn-treefilter` は `.pane-actions` の中に置き、今後ツリーの機能のボタンを足すときも、ここへ右から左へ並べる**（UI-030）。**並べ替えボタン（`#btn-treesort`）はその左に置く**（UI-030, UI-034。4.116.0）。
- **`#treefilter` と `#contextsubmenu` はペインと本文の外に置く**（4.75.0）。フィルターの枚はペインより広く、アウトラインや本文の上へはみ出す（UI-033）——ペインの中に置くと、ペインの端で切れ、ツリーと一緒にスクロールして流れる（検索バーの受け皿で起きたのと同じ問題）。位置はボタンの位置から求める（IMP-271）。重なり順は DSP-015。**並べ替えの枚（`#treesort`）も同じ理由で外に置く**（UI-034, IMP-272。4.116.0）。
- **ツールバーの文字色の一覧は `#contextmenu` を使い回す**（右クリックメニューと同時に開かない。UI-085。IMP-249）。
- **`#viewer-frame` は v1.1.0 で足した受け皿である**（UI-055, DSP-126）。スクロールしない器として `#viewer` を包み、**編集モードの枠と右下のラベル（`#editmode-badge`）をスクロールに流されない位置に置く。** `#viewer` の中に置くと、`#searchbar` と同じく内容と一緒に流れる（下記）。**`#viewer` がスクロールする唯一の器であることは変わらない**（UI-051）。
  - `#viewer-frame` は `position: relative`（枠とラベルの位置の基準。DSP-126）とし、**これまで `.viewer` が `main` の中で持っていた伸縮（`flex: 1; min-width: 0`）を引き受ける。** 中の `#viewer` は `#viewer-frame` の幅と高さいっぱいに広げる。**本文ペインの寸法とスクロールの振る舞いを v1.0.0 から変えない。**
- **行番号の列（`#linenumbers`）は `#viewer` の中、`#markdown` の前に置く**（UI-056, DSP-130。4.116.0）。`#viewer` はスクロールする唯一の器で `position: relative` を持つため、その中に絶対配置で置いた列と番号は、本文と一緒に縦に流れる（UI-056 の「本文と一緒に縦にスクロールする」。下の検索バーの受け皿とは逆に、流れることが目的である）。**`#markdown` の中に置かない**——本文の差し替え（IMP-220 の手順 1）で消え、検索（IMP-241）・全選択（IMP-249）・コピーの対象になる。`aria-hidden="true"` で読み上げから外す（FR-028）。
- **コメントペイン（`#commentpane`）・吹き出し（`#commentbubble`）・`Comment` のボタン（`#commentbtn`）は `#viewer` の中、`#markdown` の後ろに置く**（UI-059, DSP-132, DSP-133。4.169.0）。行番号の列と同じく、絶対配置で本文と一緒に縦に流れる。**上端のボタン（`#btn-commentmenu`。4.170.0）はペインの最初の子とし、`position: sticky` で見えている範囲の上端にとどめる**（●はその後ろに足す。●を作り直すときにボタンを消さない）。**`#markdown` の中には置かない**——再描画で消え、検索・全選択・コピーの対象になるためである。ペインを出している間は `#viewer` に `has-comments` のクラスを付け、本文の右の余白は CSS が取る（DSP-030）。**ペインの高さは、本文の高さに合わせて `comments.js` が入れる**（IMP-280）——スクロールする器の中の絶対配置は、`top: 0; bottom: 0` では見えている 1 画面分の高さにしかならず、2 画面目から下でペインを押せなくなる（4.171.0）。
- **`#markdown` は、本文の置き場所を決める器（`#markdown-frame`）で包む**（4.329.0。[BUG-240](../bugs/2027-01-01-bug-240-comment-pane-slow-after-svg-webkitgtk.md)）。最大幅と中央寄せ、行番号の列とコメントペインの分の余白（DSP-120, DSP-130, DSP-132）は器が持ち、`#markdown` は書体・倍率・左右のパディングだけを持つ。
  - **行番号とコメントペインの出し入れや、列の幅の変化で、`#markdown` そのものの体裁を変えない。** WebKitGTK は、文字（`<text>`）の入った SVG の画像を一度でも読むと、書体を決めている要素の体裁を計算し直すたびに、中の要素の体裁もすべて計算し直す（NFR-061）。約 1 MB の文書で、ペインを出すのが 1.2〜1.5 秒から 2.8〜3.0 秒に延びていた。器は書体を決めないので、起きない。
  - **器に `position` と書体を付けない。** 中の要素の位置の基準は、今までどおり `#viewer` である。
  - 器に余白を持たせ、`#viewer` の内側の余白（`padding`）にはしない——`padding` の `%` は、スクロールバーの幅を含んだ外側の幅が基準になり、場所を取る形のスクロールバー（W1）で本文の位置がずれる。
- **図の見た目の枚（`#diagramstyle`）は、ツリーの並べ替えの枚と同じく `#app` の直下に置き**、`#btn-diagramstyle` の下に位置を求めて出す（UI-028, IMP-256。4.169.0）。
- **コメント（`#btn-comments`）は `disabled` を持った状態で読み込む**（Markdown の文書を表示するまで押せない側に倒す。UI-021。4.169.0）。**図の見た目（`#btn-diagramstyle`）は `disabled` を付けずに読み込み、`GitHub view` を入れている間だけ `disabled` にする。**
- **図の保存の枚（`#pngpanel`）は 1 つだけ置き、開くときに置き場所へ移す**（IMP-254。4.116.0）——本文から開いたら `#viewer` の中（開いたボタンに付いて本文と一緒にスクロールする。UI-058）、拡大画面から開いたら `#expand-view` の中（拡大画面の上。UI-058）。閉じたら `#app` の直下（上の骨格の位置）へ戻す。**どちらでも `#markdown` の中には置かない**（同じ文書の再描画で消えないように。検索と全選択の対象にしないように）。
- **`#expand-view` と `#contextmenu` を `#overlay` の中に入れない。** `#overlay` は情報ダイアログとエディタ選択ダイアログの暗幕であり、全面を覆う（IMP-251）。拡大画面はステータス領域を覆わず（UI-104）、右クリックメニューは情報ダイアログの**上に**出る（ライセンス欄。FR-063）。重なり順は DSP-015 が定める。
- **新しい id（`viewer-frame` / `editmode-badge` / `expand-view` / `contextmenu`。4.75.0 で `btn-back` / `btn-forward` / `tb-format` / `btn-strike` / `btn-color` / `btn-treefilter` / `contextsubmenu` / `treefilter`、4.116.0 で `btn-linenumbers` / `btn-frontmatter` / `btn-treesort` / `treesort` / `pngpanel` / `linenumbers`、4.131.0 で `btn-githubview` / `btn-treeup`、4.169.0 で `btn-comments` / `btn-diagramstyle` / `commentpane` / `commentbtn` / `commentbubble` / `diagramstyle`、4.170.0 で `btn-commentmenu`、4.318.0 で `btn-overlaybuttons`）も、同梱資産が決め打ちする id と重ならないことを `scripts/domids` で確かめる**（BR-043, 下記の IMPORTANT）。
- **`scripts/domids` が読むのは `index.html` だけであり、JavaScript で作る id は検査されない。** v1.1.0 で足したモジュール（IMP-228, IMP-229, IMP-249, IMP-253, IMP-260〜IMP-263）と v1.2.0 で足したモジュール（IMP-264〜IMP-266, IMP-270, IMP-271。4.116.0 の IMP-254, IMP-255, IMP-267, IMP-268, IMP-272 と、4.131.0 の IMP-234, IMP-269, IMP-273 と、4.169.0 の IMP-235, IMP-236, IMP-256, IMP-280, IMP-281 も）は JavaScript で `id` を作らず、要素はクラスで探す（PlantUML の保存のための描き直しが描かせる器の id は、IMP-233 の 2 の連番を使う。WaveDrom の SVG は多くの `id` を持つが、`<img>` の中にあり画面の DOM に出ない。IMP-234）。
- **画面の id（`index.html` と JavaScript が作る要素）は `user-content-` で始めない**（AR-053）。この接頭辞は文書から生まれる id のためのものである（IMP-117）。**`$(id)`（`util.js`）で画面の要素を探してよいのは、この規則があるからである**——文書から生まれる id（12 までの Mermaid のラベルの id を含む。13 は落とす。IMP-231）は接頭辞で始まり、画面の id と同じ値にならない（[BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md)）。**CSS の id セレクタ（`#app` など）も、同じ id を持つすべての要素に効く**ため、この規則が要る。
- **`#btn-edit` と `#btn-editmode` は `disabled` を持った状態で読み込む。** 押せるかどうかは起動後の状態から決める（UI-021。`#btn-edit` は `welcome` では押せず、`#btn-editmode` は起動時に `unavailable`。DSP-320）。**確定するまで押せない側に倒す。**
- **`#btn-edit`・ショートカットの id `edit`（IMP-244）・`toolbar.js` の `canEdit()` は「エディタで開く」を指す**（v1.0.0 からの名前）。編集モードは `editmode` / `editMode` の名前で持つ。**id と関数名を改名しない**——改名すると `scripts/domids` の検査対象と、それを参照する記述も動く。紛らわしかったのは文言であり、文言は `tipOpenInEditor` へ改めた（IMP-290）。

> [!IMPORTANT]
> **`id="status"` を使ってはならない。** 同梱している `plantuml.js`（@plantuml/core）は、
> 描画のたびに **`document.getElementById('status')` を決め打ちで探し、見つけた要素の
> `textContent` を自分のログで上書きする。** `textContent` への代入は子要素をすべて破棄するため、
> **ステータス領域の 3 要素が DOM から消え、以降のすべての通知（FR-110）が出なくなる**
> （[調査報告](../bugs/2026-09-05-bug-006-status-id-collision.md)）。
>
> **`statusbar` に改名したのはこの 1 点のためである。** 短く自然な名前ほど同梱資産と衝突しやすい。
> **ここを `status` に戻さない。** 資産を更新したときの検査は [BR-043](06-build-release.md) が定める。

- ペインの表示・非表示は `hidden` 属性で切り替える。`style.display` を直接操作しない。
- **`index.html` に利用者向けの文言を書かない。** ペイン見出しの `Files` / `Outline` を含め、文言は `js/strings.js` から与える（IMP-290）。上の骨格でテキストが空の要素は、すべて実行時に埋める。**埋めるモジュールは、その要素の機能の IMP に書く**（ペインの見出しは IMP-240 の `initPanes`）。**担当の書かれていない空の要素は、誰も埋めない**——ペインの見出しは v1.0.0 から空のまま出ていた（[BUG-028](../bugs/2026-11-09-bug-028-pane-title-empty.md)。4.90.0）。
  - **空の要素と埋める担当**（4.105.0 で一覧にした。それまではペインの見出しだけを書いていた）: `.pane-title` は `panes.js` の `initPanes`（IMP-240）、`#tree-root-name` と `#tree` は `filetree.js` の `loadTreeRoot`（読み直す契機は IMP-240）、`#outline` は `outline.js` の `renderOutline`（IMP-224）、`#searchbar` は `search.js` の `initSearch`（IMP-241）、`#markdown` は IMP-220、`#state-screen` は IMP-250、`#editmode-badge` の文字（`S.editModeBadge`）は `editmode.js` の `initEditMode`（IMP-260）、`#status-path` / `#status-meta` は `status.js` の `updateStatus`（IMP-250, DSP-150）、`#status-message` は `status.js` の `showMessage`（DSP-151）、`#overlay` は IMP-251 / IMP-252、`#expand-view` は IMP-253、`#contextmenu` / `#contextsubmenu` は IMP-249、`#treefilter` は IMP-271、`#treesort` は IMP-272、`#pngpanel` は IMP-254、`#linenumbers` は IMP-267（後の 3 つは 4.116.0）、**`#btn-treeup` は IMP-273（4.131.0）、`#diagramstyle` は IMP-256、`#commentpane`（●と点線の丸）・`#commentbubble`・`#commentbtn`（`icon-comments` と `S.commentButton`）・`#btn-commentmenu`（`icon-more` と、`S.commentMenu` の `data-tip`・`aria-label`）は IMP-280（4.169.0・4.170.0。本項へは 4.171.0 で書き足した）**、`#dropzone` は IMP-245、`#tooltip` と各ボタンのツールチップ・`aria-label` は IMP-247（ツールバーのボタンは `toolbar.js`）。**空の要素を足すときは、この一覧に行を足す。**
- テーマは `#app` の `data-theme` 属性で切り替える（DSP-011）。
- 本文は `.markdown-body` に挿入する。`github-markdown-css` が想定するクラス名に合わせる。
- **`#viewer` に `tabindex="-1"` を与える。目的は 3 つある。** 負値のため `Tab` の巡回順には入らない。
  1. 検索バーを閉じたときにフォーカスを本文へ戻す（UI-080）
  2. **文書を表示したときにフォーカスを本文ペインへ移す**（UI-051, IMP-220）。**これが無いとキーボードでスクロールできない**（[調査報告](../bugs/2026-09-05-bug-007-viewer-focus-on-open.md)）
  3. **編集欄（セル・コードブロック・コメントの入力欄）を閉じた後、拡大画面を閉じた後に、フォーカスを本文ペインへ戻す**（IMP-262, IMP-264, IMP-253, IMP-244。いずれも IMP-220 の `focusViewer()` を通す）
- **`#searchbar` は `.searchbar-anchor` の中へ入れ、`#viewer` の先頭に置く**（DSP-160）。
  受け皿は**高さ 0 の `position: sticky`** とする。`#viewer` は `overflow-y: auto` の
  スクロールする器であり、**その中の絶対配置は内容と一緒に流れて画面外へ出る。**

  ```css
  .searchbar-anchor { position: sticky; top: 0; height: 0; z-index: var(--z-search); }
  ```

  - **`sticky` なので本文をスクロールしても留まる**（DSP-160）。
  - **高さ 0 なので本文を押し下げない**（UI-080）。
  - **受け皿は `#viewer` の内容領域に置かれる。** その右端はスクロールバーの内側であり、
    `.searchbar` の `right` がそのまま DSP-160 の「スクロールバーの内側」の意味になる。
    **補正が要らない。**
  - **`#viewer` の外へ出してはならない。** 外の器に置くと `right` の基準がスクロールバーの
    **外側**へ移り、その幅だけ内側が詰まる（実測 31px → 16px）。
    **その幅を CSS だけで得る手段は無い**（2026-09-03 に実測。JS で測って CSS 変数へ渡すことになる）。
  - **`#viewer` の先頭に置く。** 後ろに置くと、スクロールし切るまで現れない。
  - **受け皿に `z-index: var(--z-search)` を与える**（DSP-015 の 20）。
    **`position: sticky` は、`z-index` の指定に関わらず重ね合わせ文脈を作る。**
    与えないと受け皿は `z-index: auto` の層に落ち、**中の `.searchbar` の `z-index: 20` は
    受け皿の中でしか効かない。** 本文のコードブロック（`position: relative`）や
    コピーボタン（`z-index: 10`）が検索バーの手前に来て、**クリックが届かなくなる**
    （2026-09-03 に実機で発生。当たり判定を `elementFromPoint` で確認した）。
- **`html, body` の `overflow: hidden` だけでは、画面の枠は守れない**（UI-050。4.130.0。[BUG-057](../bugs/2026-12-13-bug-057-page-shift-mermaid-tooltip.md)）。`overflow: hidden` が止めるのは利用者のスクロールだけで、**`scrollIntoView()` などのスクリプトからのスクロールは止めない。** 同梱資産が `body` の末尾へ足した要素でページがウィンドウより高くなると、末尾近くの見出しへ移ったときに、本文ペインで足りない分をページ全体が動いて補い、ツールバーの上端が欠けたまま戻らない。次の 2 つで防ぐ。
  - **`#app` の外に足される要素を、ページの高さに数えさせない**（Mermaid 12 までは、自前のツールチップの要素を足していた。13 は足さない。IMP-231。4.168.0。**資産は更新されるので、決まりは残す**）。**資産を更新したら、描画スモークで枠からのはみ出しを確かめる**（BR-054）。
  - **`body` を `position: relative; overflow: clip` とする**（`html` は `overflow: hidden` のまま）。`clip` はスクリプトからのスクロールも止める。**WebKitGTK（L1。2.52.6）でも効くことを確かめた**（4.137.0。末尾の見出しへ移っても、スクリプトで直に動かしても、枠が動かない。付けない形では 6px ずれる。1 つ目だけでも症状は出なくなる）。
- **`#state-screen` は `#viewer` の中に残す。** `inset: 0` で本文領域を覆う必要があり、
  状態画面を出すときは本文を空にする（IMP-250）ためスクロールが起きない。**同じ絶対配置でも
  条件が違う。**

### IMP-203: アイコン **MUST**

UI-022 を実装する。

- SVG は `index.html` の先頭に `<svg style="display:none">` のシンボル定義としてまとめ、各ボタンは `<svg class="icon"><use href="#icon-open"></use></svg>` で参照する（**4.186.0 から、本文とコメントペインの中では参照せず、中身を写す**。下記）。寸法（16 × 16）と色は `.icon` に対して CSS から与える（DSP-014）。
- `fill="currentColor"` とし、色は CSS から与える（DSP-014）。
- **出典は `@primer/octicons` 19.33.0（MIT）。** 原本を `frontend/icons/` に、シンボル定義を `index.html` に写している。**BR-042 の管理対象には加えない。** あちらは取得したファイルを改変せずに格納することが前提で、リリース CI が自動更新する（BR-043）。ここは名前を変えて置いており、実際に描画に使うのは `index.html` の `<symbol>` であるため、自動更新すると記録と実物が静かにずれる。版は `scripts/genlicenses` が記録し、ライセンス一覧へ載せる（BR-040, FR-101）。
- アイコンの一覧と対応は以下とする。同じ絵柄を複数箇所で使う場合、シンボルは 1 つだけ定義して共用する。`icon-dir` と `icon-open` のようにシンボル ID を分けたまま同じ絵柄を使う場合は、`<symbol id="icon-dir"><use href="#icon-open"/></symbol>` として参照で共用し、パスデータを二重に持たない。

| シンボル ID | 使用箇所 | 出典（Octicons） |
| --- | --- | --- |
| `icon-back` / `icon-forward` | ツールバー「戻る」「進む」（UI-020, FR-051。4.75.0） | `arrow-left` / `arrow-right` |
| `icon-open` | ツールバー「開く」、welcome 画面（DSP-181） | `file-directory` |
| `icon-reload` | ツールバー「再読み込み」 | `sync` |
| `icon-moon` / `icon-sun` | ツールバー「テーマ切り替え」（状態で入れ替え） | `moon` / `sun` |
| `icon-outline` | ツールバー「アウトライン」 | `list-unordered` |
| `icon-linenumbers` | ツールバー「行番号」（UI-020, FR-028。4.116.0） | `list-ordered` |
| `icon-frontmatter` | ツールバー「Front Matter」（UI-020, FR-029。4.116.0） | `file-code` |
| `icon-filetree` | ツールバー「ファイルツリー」、ツリーの展開済みディレクトリ | `file-directory-open-fill` |
| `icon-external` | ツールバー「エディタで開く」（UI-020, FR-090。**4.75.0 で鉛筆から変えた**） | `link-external` |
| `icon-pencil` | コードブロックと図の「編集」ボタン（UI-053, FR-145。**4.75.0 でツールバーの「エディタで開く」から譲った**） | `pencil` |
| `icon-editmode` | ツールバー「編集モード」（UI-020, FR-140） | `checkbox` |
| `icon-strike` | ツールバー「取り消し線」（UI-020, FR-146。4.75.0） | `strikethrough` |
| `icon-color` | ツールバー「文字色」（UI-020, FR-147。4.75.0） | `paintbrush` |
| `icon-filter` | ファイルツリーの見出しのフィルターボタン（UI-033。4.75.0） | `filter` |
| `icon-actual-size` | 図と画像の「原寸表示」ボタン（UI-053, DSP-124）。**拡大画面の `1:1` は文字のボタンであり、使わない**（DSP-173） | `arrow-both` |
| `icon-code` | 図の `Show code` のボタン（UI-053, FR-124。4.186.0）。**`Show diagram` は `icon-diagram`（下）を使う** | `code` |
| `icon-expand` | 図と画像と**表（FR-126。4.186.0）**の「拡大画面」ボタン（UI-053, DSP-124） | `screen-full` |
| `icon-comments` | ツールバー「コメント」（UI-020, FR-160。4.169.0）と、文字を選ぶと浮かぶ `Comment` のボタン（DSP-133） | `comment` |
| `icon-more` | コメントペインの上端のボタン（UI-059, FR-162。4.170.0） | `kebab-horizontal` |
| `icon-overlaybuttons` | ツールバー「本文に重ねるボタン」（UI-020, FR-127。4.318.0。利用者の判断） | `stack` |
| `icon-diagramstyle` | ツールバー「図の見た目」（UI-020, FR-073。4.169.0）。**`icon-diagram` を参照で共用する**（同じ絵柄。上の「シンボルは 1 つだけ定義して共用する」） | `workflow` |
| `icon-githubview` | ツールバー「`GitHub view`」（UI-020, FR-072。4.131.0。利用者の判断。**GitHub のマーク（`mark-github`）は使わない**——UI-020） | `repo` |
| `icon-treeup` | ファイルツリーの「上へ」（UI-035, FR-039。4.131.0） | `arrow-up` |
| `icon-download` | 図の「PNG 保存」ボタンと、拡大画面の操作バーの PNG 保存のボタン（UI-053, UI-104, FR-123, DSP-124, DSP-173。4.116.0。アイコンは Claude の案） | `download` |
| `icon-sort` / `icon-sort-asc` / `icon-sort-desc` | 表の並べ替えボタン（並べ替えなし / 昇順 / 降順。UI-054, DSP-125）。**`icon-sort-desc` はファイルツリーの見出しの並べ替えボタン（UI-034。いつも同じ形）にも、`icon-sort-asc` / `icon-sort-desc` は並べ替えの枚の向きのボタン（`Ascending` / `Descending`。DSP-116。利用者の判断）にも使う**（4.116.0） | `unfold` / `sort-asc` / `sort-desc` |
| `icon-zoom-in` / `icon-zoom-out` | 拡大画面の `+` / `-`（UI-104, DSP-173） | `zoom-in` / `zoom-out` |
| `icon-about` | ツールバー「アプリケーション情報」 | `question` |
| `icon-dir` | ツリーの折りたたみ状態のディレクトリ（DSP-112） | `file-directory` |
| `icon-file` | ツリーの Markdown のファイル（DSP-112） | `file` |
| `icon-diagram` | ツリーの図のファイル（PlantUML・Mermaid・WaveDrom（4.131.0）。UI-030, DSP-112。4.75.0） | `workflow` |
| `icon-image` | ツリーの画像ファイル（UI-030, DSP-112。4.75.0） | `file-media` |
| `icon-chevron-right` / `icon-chevron-down` | ツリーの展開矢印（DSP-112）。**`icon-chevron-down` は検索バー「次へ」（DSP-160）でも使う**。**`icon-chevron-right` は `Text color` のサブメニューの矢印（DSP-141）にも使う**（4.76.0） | `chevron-right` / `chevron-down` |
| `icon-search` | 検索バーの先頭（DSP-160） | `search` |
| `icon-chevron-up` | 検索バー「前へ」（DSP-160） | `chevron-up` |
| `icon-close` | 検索バー「閉じる」、情報ダイアログ「×」、エディタ選択ダイアログ「×」、拡大画面の閉じるボタン、ファイルツリーのフィルターの枚の閉じるボタン、並べ替えの枚と図の保存の枚と図の見た目の枚（4.169.0。DSP-175）の閉じるボタン（DSP-160, DSP-170, DSP-172, DSP-173, DSP-115, DSP-116, DSP-174。後の 2 つは 4.116.0） | `x` |
| `icon-copy` / `icon-check` | コードブロックのコピーボタン（FR-061, DSP-252）。**`icon-check` は右クリックメニューと文字色の一覧の印（UI-085, DSP-141）にも使う** | `copy` / `check` |
| `icon-note` | Alerts: NOTE（DSP-261） | `info` |
| `icon-tip` | Alerts: TIP | `light-bulb` |
| `icon-important` | Alerts: IMPORTANT | `report` |
| `icon-warning` | Alerts: WARNING、確認画面（DSP-181） | `alert` |
| `icon-caution` | Alerts: CAUTION、エラー画面（DSP-181） | `stop` |
| `icon-link` | 見出しのアンカー（MD-020, IMP-227, DSP-023） | `link` |

- **v1.2.0 で足した 8 つのシンボル（`arrow-left` / `arrow-right` / `strikethrough` / `paintbrush` / `workflow` / `file-media` / `filter` / `link-external`）は、2026-11-07 に unpkg の 19.33.0 で実在を確かめ**（実現性検討の付録 A.4）、取り込むときに原本を `frontend/icons/` に置いた。
- **4.169.0 で足す `comment` と、4.170.0 で足す `kebab-horizontal` の 2 つのシンボルも、下と同じに `@primer/octicons` 19.33.0 から取り込み、原本を `frontend/icons/` に置く。**
- **4.131.0 で足す 2 つのシンボル（`repo` / `arrow-up`）も、下と同じに `@primer/octicons` 19.33.0 から取り込み、原本を `frontend/icons/` に置く。**
- **4.116.0 で足す 3 つのシンボル（`list-ordered` / `file-code` / `download`）も、取り込む前に `@primer/octicons` 19.33.0 に上の名前で実在することを確かめる**（下の「シンボルを足すとき」）。原本を `frontend/icons/` に置く。
- **v1.1.0 で足した 8 つのシンボルも、取り込む前に `@primer/octicons` 19.33.0 に上の名前で実在することを確かめた**（4.105.0 で過去形にした）。**シンボルを足すときは同じく確かめ、** 無ければ同じ版の中から意味の近いものを選び、この表を直す（版を上げて取りに行かない。上の「BR-042 の管理対象には加えない」と同じ理由）。
- **同じ鉛筆の絵柄を、2 つの機能に使わない**（UI-020 の NOTE。4.75.0）。v1.1.0 まで `icon-pencil` は「エディタで開く」だったが、本文の中の「その場で直す」（コードブロックと図の編集）に譲った。
- **`icon-sort` は「並べ替えなし」を表す。昇順・降順と同じ絵柄を淡色にして流用しない。** 色だけで状態を区別することになる（DSP-125, UI-054 の「昇順と降順を区別できる」）。

> [!IMPORTANT]
> ここに挙げたシンボルは、いずれも**単色の SVG** であり、アプリケーションアイコン（UI-025, IMP-032）とは別物である。アプリケーションアイコンはラスタ形式の固有画像で、`/appicon.png`（IMP-160）から取得する。シンボル定義に混ぜない。

**本文とコメントペインの中のアイコン**（4.186.0。[BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md)・[BUG-123](../bugs/2026-12-26-bug-123-zoom-slow-webkitgtk.md)）

- **`<use>` で参照せず、シンボルの中の `path` を写した `<svg class="icon">` を作る**（`util.js` の `iconSvg(id)`）。WebKitGTK は、`<use>` が 1 つでもあると、継承する変数や大きさが変わるたびに参照先を作り直し、図・画像・見出しのボタンが多い文書では数百 ms を足す。対象は、コピー・編集・図と画像と表のボタン、並べ替えのボタン、見出しのアンカー（IMP-227）、Alerts（IMP-225）、●の `✓`（DSP-134）とする。ツールバーなどの数が決まったものは今のままでよい。**後から絵柄を替えるもの（コピーした直後の印・並べ替えの向き）は、`<use>` の `href` を書き換えるのではなく、`drawIcon(svg, id)` で中の `path` と `viewBox` を差し替える**（`iconSvg` もこれを使う。4.192.0）。
- 見た目（形・大きさ・色）は変えない。`icon-code`（`code`）も、下の「シンボルを足すとき」と同じに `@primer/octicons` 19.33.0 で実在を確かめ、原本を `frontend/icons/` に置く。

## 12.2 状態と初期化（IMP-210 系）

### IMP-210: フロントエンドの状態 **MUST**

```js
// js/state.js
export const state = {
  doc: null,          // DocumentDTO（13 章）。未表示なら null
  target: null,       // 状態画面が対象にしているファイル { path, displayPath, outsideTree, targetKind }（ErrorDTO。IMP-307）。文書の表示中と welcome では null（IMP-250, DSP-302）
  treeRoot: '',       // 絶対パス
  theme: 'light',        // 実際に適用している値。Go 側が解決済みで渡す（IMP-303）
  themeExplicit: false,  // 利用者が自分でテーマを切り替えたか（FR-071）
  zoom: 100,
  outlineVisible: true,
  fileTreeVisible: false,
  outlineWidth: 240,
  fileTreeWidth: 260,
  search: { open: false, query: '', hits: [], index: -1 },
  lazy: { mermaid: false, katex: false, plantuml: false, wavedrom: false }, // 読み込み済みか（wavedrom は 4.131.0）
  editable: false,    // 編集モードを開始できるか。DocumentDTO.editable の写し（IMP-302）
  editMode: false,    // 編集モードか。DocumentDTO.editMode / EditModeDTO.on の写し（IMP-316）
  editSeq: 0,         // 写した編集モードの状態の版。DocumentDTO.editSeq / EditModeDTO.seq（IMP-302）
  history: { canBack: false, canForward: false, seq: 0 }, // HistoryDTO の写し（IMP-323。4.75.0）
  treeShowDiagrams: true,  // ツリーのフィルター（FR-037。ConfigDTO。4.75.0）
  treeShowImages: false,
  lineNumbers: false,      // 行番号を出すか（FR-028。ConfigDTO。4.116.0）
  frontMatter: 'hidden',   // Front Matter の見せ方 'hidden' | 'table' | 'source'（FR-029。4.116.0）
  pngScale: 2,             // 図の PNG 保存の倍率 1..4（FR-123。4.116.0）
  pngTransparent: false,   // 図の PNG 保存の背景を透明にするか（FR-123。4.116.0）
  treeSortKey: 'name',     // ツリーの並べ替えの基準 'name' | 'created' | 'modified'（FR-038。4.116.0）
  treeSortDesc: false,     // ツリーの並べ替えを降順にするか（FR-038。4.116.0）
  gitHubView: false,       // GitHub と同じ見た目にするか（FR-072。ConfigDTO。4.131.0）
  mermaidTheme: 'default', // 図の見た目と色（FR-073。ConfigDTO。4.169.0）。値は IMP-150
  mermaidColor: '',
  plantumlTheme: 'default',
  plantumlColor: '',
  wavedromTheme: 'default',
  commentsVisible: false,  // コメントペインを出す設定か（FR-160。ConfigDTO。4.169.0）
  commentGrayDone: true,   // コメントを Done にしたら灰に変えるか（FR-163。ConfigDTO。4.317.0）
  overlayButtons: true,    // 本文に重ねるボタンを出すか（FR-127。ConfigDTO。4.318.0）
  comments: [],            // 表示中の文書のコメント（CommentDTO の並び。IMP-324。4.169.0）
  commentRev: 0,           // その版（IMP-302, IMP-324）
};
```

- 状態の**正**は Go 側（IMP-190）に置く。フロントエンドの `state` は描画のための写しであり、永続化に関わる値（テーマ・ペイン幅・表示状態）を変更したときは Go 側へ通知する（IMP-310）。
- **`state.zoom` は例外で、フロントエンドだけが持つ。** 倍率は保存しないため（UI-111, UI-115）Go 側に対応するフィールドがなく、`configPatch` にも含めない。
- 表示中の文書パスをフロントエンドで `localStorage` 等に保存しない（NFR-042）。
- **保存しない一時的な状態は `state` に置かない。** 幅不足によるアウトラインの一時的な非表示（IMP-246）は `panes.js` のモジュール変数とする。`state` は「Go 側の状態の写し」であり、そこに保存しない値を混ぜると、`configPatch` が何を送るべきかが読めなくなる。**表の並べ替え（IMP-229）・原寸表示（IMP-228）・拡大画面（IMP-253）の状態も、それぞれのモジュール変数とする。**
  - **例外として、Go に写しの無い次の 4 つは `state` に置く**（4.105.0 で書いた。v1.0.0 から `state` にあった。4.117.0 で上の `zoom` を数に入れた）: `zoom`（表示倍率。上記。IMP-242）、`search`（検索の状態。IMP-241）、`lazy`（資産を読み込んだか。IMP-230）、`themeExplicit`（このウィンドウでテーマを切り替えたか。`configPatch` の `theme` を空文字にするかを決める。下記）。いずれも保存せず、`configPatch` は `themeExplicit` を読むだけで、`zoom` と `search` と `lazy` を送らない。**これ以外の保存しない値を `state` に足さない。**
- **`editable` / `editMode` / `editSeq` は Go 側の状態の写しであり、`state` に置く**（IMP-109 が正）。`configPatch` には含めない（保存しない。UI-111）。
- **`target` も Go 側の状態（画面が対象にしているファイル。IMP-190 の `target`）の写しであり、`state` に置く**（IMP-250）。`configPatch` には含めない（NFR-042）。
- **`history` も Go 側の履歴の写しであり、`state` に置く**（IMP-323）。`configPatch` には含めない（NFR-042）。**`seq` が手元より小さい `HistoryDTO` は写さない。**
- **`treeShowDiagrams` / `treeShowImages` は保存する設定であり、`configPatch` に含める**（UI-110, FR-037）。**起動時に `init.config` の値を写す**（IMP-211。4.76.0）——写さないと、枚のチェックボックスとツリーの中身（Go 側は保存値で絞る）が食い違い、最初の `saveConfig` が既定値を送って保存値を上書きする。
- **`gitHubView` も保存する設定であり、`configPatch` に含める**（UI-110。4.131.0。`SAVED_KEYS` に足す）。**`GitHub view` の間も `frontMatter` は利用者が選んだ値のまま持ち、書き換えない**（FR-029, FR-072）。
- **`mermaidTheme` / `mermaidColor` / `plantumlTheme` / `plantumlColor` / `wavedromTheme` / `commentsVisible` も保存する設定であり、`configPatch` に含める**（UI-110。4.169.0。`SAVED_KEYS` に足す）。**`GitHub view` の間も、図の見た目の値は利用者が選んだまま持つ**（FR-073）。
- **`commentGrayDone` も同じ**（UI-110, FR-163。4.317.0。`SAVED_KEYS` に足す）。**既定が真なので、`configPatch` に入れ忘れると、ほかの設定を変えただけで偽が Go へ渡り、黙って無効になる。** `state` の初めの値も真とする（起動の応答がゼロ値のときに、無効で始まらないように）。
- **`overlayButtons` も同じ**（UI-110, FR-127。4.318.0。`SAVED_KEYS` に足し、`state` の初めの値も真とする）。送り忘れると、ほかの設定を変えただけで、次の起動からボタンが黙って消える。
- **`comments` と `commentRev` は Go 側の一覧の写しであり、`configPatch` には含めない**（4.169.0）。**`commentRev` が手元より小さいものは写さない**（コメントの書き込みの応答と `document:changed` の到着順は決まっていない。IMP-280）。
- **`lineNumbers` / `frontMatter` / `pngScale` / `pngTransparent` / `treeSortKey` / `treeSortDesc` も保存する設定であり、`configPatch` に含める**（UI-110。4.116.0）。起動時に `init.config` の値を写す（IMP-211。写さない場合に起きることはツリーのフィルターと同じ）。**保存しない次の値は `state` に置かない**（上の規則）: 図の保存の途中か（`pngpanel.js` のモジュール変数。IMP-254）、保存の枚の色（`Colors`。開くたびに `state.theme` から決める。FR-123）、PNG の上限（`InitialStateDTO` の値を `initPngPanel` に渡す。IMP-211）。**文書の版は `state.doc.docSeq`（`DocumentDTO` の写し。IMP-302）を読み、別に持たない**（4.116.0）。

`state` を変更したあとの通知は、次の 1 関数を必ず経由する。

```js
// js/state.js
export function configPatch()   // ConfigDTO（IMP-303）を組み立てる
export function saveConfig()    // 現在の状態を Go 側へ通知する
export function disableConfigSave() // このウィンドウでの保存を止める（IMP-211 のゼロ値。戻す手段は持たない。4.111.0 で書いた）
export function diagramLook()   // 図の見え方を決める設定（テーマと図の見た目の 5 つ）を 1 つの文字列にする（IMP-264, IMP-269。4.177.0）
export function copySavedConfig(config) // 起動時に init.config の保存する設定（下記の 17 項目。4.318.0 で 1 つ増えた）を state へ写す（IMP-211。4.125.0）
```

- **`copySavedConfig` が写すのは、`configPatch` が送る項目のうちテーマ・ペイン（`applyPanes` が写す）を除いた 17**（`treeShowDiagrams` / `treeShowImages` と 4.116.0 の 6 項目と、4.131.0 の `gitHubView` と、4.169.0 の 6 項目と、4.317.0 の `commentGrayDone` と、4.318.0 の `overlayButtons`）とし、**項目の一覧（`state.js` の `SAVED_KEYS`）を `configPatch` と共有する**（4.125.0。P42 の実装。IMP-002）。起動の手順に項目を 1 行ずつ並べると、項目を足したときに写し漏れる（写さない項目は最初の `saveConfig` が既定値で上書きする）。名前は `ConfigDTO`（IMP-303）の JSON の名前に合わせる。

- **`api.updateConfig` を直接呼ばない。** バインドメソッドの呼び出しは Wails がメッセージごとに処理するため、立て続けに 2 つ投げると**到着順が入れ替わりうる**。実際に、ペインの開閉と別の設定変更を続けて行うと先に投げたほうが後に処理され、新しい値が古い値で上書きされた。`saveConfig` は前の応答を待ってから次を送ることで順序を保つ。
- 送信待ちが既にあるときは新たに積まない。`ConfigDTO` は差分ではなく状態の全体であり、待っている 1 つが送信時点の最新を読めば足りる。
- **`saveConfig()` は、呼んだ時点の状態を含む送信が終わったときに解決する `Promise` を返す**（4.75.0）。ツリーのフィルターを切り替えたら、これを待ってから `ReadDir` を呼ぶ（IMP-271）——Go 側の `ReadDir` は `UpdateConfig` で受け取った値で絞る（IMP-303）。
- **`configPatch` の `theme` は、利用者が自分で切り替えるまで空文字とする**（FR-071, IMP-303）。`state.theme` は Go 側が OS 設定まで解決した値であり、それをそのまま返すと「まだ選んでいない」状態が最初の保存で失われ、以後 OS 設定を変えても追従しなくなる。**`state.themeExplicit` は「このウィンドウで切り替えたか」であり、保存値の有無ではない**——起動時に保存値を当てても立たない（往路の `Theme` は解決済みの値だけ）。**Go 側は空文字を受け取ったら保存値を変えない**（`config.ThemeFromPatch`。IMP-303。4.97.0）。`v1.2.0-rc.1` までは Go 側が空文字を写しており、保存したテーマのあるウィンドウでペインを開閉しただけで、テーマが OS 設定への追従へ戻った（[BUG-031](../bugs/2026-11-12-bug-031-theme-reset.md)）。

### IMP-211: 起動順序 **MUST**

```js
// js/main.js
async function boot() {
  const init = await api.getInitialState(); // 13 章 InitialStateDTO
  applyTheme(init.config.theme);
  applyPanes(init.config);       // 倍率は復元しない。常に 100 %（UI-111, IMP-242）
  copySavedConfig(init.config); // ツリーのフィルター（FR-037。4.76.0）と 4.116.0 の 6 項目（FR-028 / FR-029 / FR-123 /
                                // FR-038）と GitHub view（FR-072。4.131.0）と、4.169.0 の 6 項目（FR-073, FR-160）。写さないと、最初の saveConfig が既定値で上書きする（IMP-210。4.125.0 で 1 つの関数にした）
  state.treeRoot = init.treeRoot;
  initToolbar(); initTooltip(); initFileTree(); initOutline({ focusViewer }); initViewer(); initPanes({ focusViewer }); // focusViewer は 4.132.0（IMP-240）・4.334.0（IMP-224）
  initSearch(); initZoom(); initOverlay(); initDnd();
  initMedia(); initTableSort(); initExpand(); initContextMenu(); initEditMode();
  initBlockEdit(); initCellEdit(); initCodeEdit(); initFormat();      // 4.75.0（IMP-262, IMP-264, IMP-265）
  initTreeMenu(); initTreeFilter(init.extensions, { focusViewer });   // 4.75.0（IMP-270, IMP-271）
  initLineNumbers(); initFrontMatter({ closeSearch, focusViewer }); initTreeSort({ focusViewer });   // 4.116.0（IMP-267, IMP-268, IMP-272）
  initGitHubView({ closeSearch, closePngPanel, isPngSaving, refuseIfEditing, updateFormatButtons, focusViewer, closeDiagramStyle, syncDiagramStyleButton }); // 4.131.0（IMP-269。後の 2 つは 4.169.0）。#app の data-view を、最初の renderDocument より前に当てる
  initTreeUp({ api, notify: notifyError, applyTreeAction, focusTree, isBlocked });                     // 4.131.0（IMP-273）
  initPngPanel({ maxPixels: init.pngMaxPixels, maxSide: init.pngMaxSide }, { api, notify: notifyError, focusViewer, isDialogOpen: () => isAboutOpen() || isEditorsOpen(), isExpandOpen }); // 4.116.0（IMP-254）。後の 2 つは 4.117.0
  initOverlayButtons({ closePngPanel, isPngSaving, focusViewer });                                      // 4.318.0（IMP-274）。#app の is-overlay-hidden を、最初の renderDocument より前に当てる
  initLinkRing($("markdown"));                                                                            // 4.326.0（IMP-296）。図の中のリンクのフォーカスの枠
  initDiagramStyle({ focusViewer });                                                                   // 4.169.0（IMP-256）
  initComments({ api, notify: notifyError, focusViewer, openButtonMenu, isEditModeStarting });         // 4.169.0（IMP-280。openButtonMenu は 4.170.0、isEditModeStarting は 4.171.0）。重なる形のスクロールバーの幅もここで測る（4.179.0）
  applyHistory(init.history);                                         // toolbar.js。戻る・進むの淡色（IMP-323）
  initShortcuts();
  subscribe();                              // Go からのイベント購読（IMP-322）
  if (init.document) showDocument(init.document);                    // navigate.js。renderDocument とツリーの追随（DSP-331）
  else {
    enterStateScreen(init.stateKind || 'welcome', init.error);       // 状態画面も同じ入口（IMP-250, IMP-303）
    if (init.error && !isStateScreenError(init.error)) notifyError(init.error); // 開けなかった理由（FR-012, IMP-193）。色は種別で決める（IMP-315）
  }
  if (init.treeRoot) await loadTreeRoot(init.treeRoot);
}
```

- テーマの適用を最優先で行い、既定色から切り替わるちらつきを防ぐ（UI-105）。
- **`initSearch` は最初の `renderDocument` より前に呼ぶ。** `renderDocument` は検索を閉じる処理を含む（IMP-220）ため、検索バーが未構築だと参照できない。
- **文書は `navigate.js` の `showDocument` で出す**（`renderDocument` とツリーの強調・展開の追随を 1 か所にまとめた入口。DSP-331）。**ツリーの経路を開くのは、`doc.sameDocument` が偽のとき（表示する文書が替わったとき）だけとし、真なら強調の合わせ直し（`filetree.js` の `markSelected()`。公開する）だけを行う**（利用者が閉じたディレクトリを開き直さず、ツリーをスクロールしない。FR-014, FR-032。4.171.0。利用者の判断。[BUG-101](../bugs/2026-12-20-bug-101-tree-reopens-on-update.md)）。`F5` では、ツリーを読み直す側（IMP-240）が経路を開く。**開けなかった理由は `status.js` の `notifyError` で出す**——色を呼び出し側で決めない（警告の種別は警告の色。IMP-315）。（4.105.0 で実物に合わせた。それまでは `renderDocument` と `showMessage(errorText(...), 'error')` を直接呼ぶ形で書いていた。）
- **`GetInitialState` がパニックを回復してゼロ値を返したとき**（IMP-022, IMP-310。4.105.0）: `config.theme` は空文字、表示の真偽値はすべて偽、幅は 0、`extensions` の並びは `null`、`document` / `error` は `null`、`stateKind` は空文字で届く。**壊れはしない**（4.105.0 に実物で確かめた）——`applyTheme('')` は Light に倒れ、`clampWidth` が幅を最小の 160 にし、`initTreeFilter` は `null` の並びを空として扱い、`stateKind` が空なので `welcome` の操作案内が出る。**ただしゼロ値をそのまま写すと、アウトラインもファイルツリーも隠れ、ツリーのフィルターの `Diagrams` も外れた画面になり、最初の `saveConfig` がそれを送る**（Go 側は幅だけを既定値へ戻す。IMP-153）。**往路の `config.theme` は必ず `light` / `dark` である**（解決済み。IMP-303）ため、**空文字ならゼロ値とみなし、`applyPanes` には `init.config` ではなく `state` の初期値（UI-110 の既定値と同じ）を渡し、ツリーのフィルターは写さない**（`applyPanes` を飛ばすと、幅の CSS 変数とボタンの `aria-pressed` が書き出されない。4.111.0 で実物に合わせた。それまでは「`applyPanes` とツリーのフィルターの写しを行わず」としていた）。**そのウィンドウでは設定を保存しない**——`boot` が `state.js` の `disableConfigSave()`（IMP-210）を 1 度だけ呼び、以後 `saveConfig` は `UpdateConfig` を送らずに解決した `Promise` を返す。初期値で進めても、送れば保存してある設定が既定値で上書きされる（`config.SaveChanges` は起動時に読んだ値と違う項目を書く。IMP-151）ためである（利用者の判断）。このため、そのウィンドウではツリーのフィルターの切り替えも Go へ届かず、ツリーの中身には効かない（Go 側は `UpdateConfig` で受け取った値で絞る。IMP-271, IMP-303）。**ウィンドウの大きさを控える `NoteWindowSize`（IMP-194, IMP-246）は止めない**——値を渡さず、ディスクへも書かず、大きさは Go 側が Wails のランタイムから読むため、ゼロ値を持ち込まない（閉じるときに大きさを読んで書くのは Go 側の手順で、`NoteWindowSize` を呼ぶかどうかでは変わらない。4.111.0）。
- **行番号・Front Matter・PNG の倍率と背景・ツリーの並び順（4.116.0 の 6 項目）と `GitHub view`（4.131.0）と、図の見た目の 5 項目と `commentsVisible`（4.169.0）と、`commentGrayDone`（4.317.0）と、`overlayButtons`（4.318.0）も、`init.config` から `state` へ写す**（IMP-210）。写さないと、ボタンの押下状態・ツールチップ・枚の初めの値が既定値になり、最初の `saveConfig` が既定値を送って保存値を上書きする（ツリーのフィルターと同じ理由。4.76.0）。**上のゼロ値のときは、ツリーのフィルターと同じく写さない**（`state` の初期値＝UI-110 の既定値のまま）。**`InitialStateDTO` の PNG の上限（`pngMaxPixels` / `pngMaxSide`。IMP-303）は `state` に置かず、`initPngPanel` に渡す**（保存しない値。IMP-210）。ゼロ値なら上限が 0 になり、図の保存はどの倍率も選べない（保存できない側に倒す。Claude の案）。
- **`index.html` は `#app` に `data-theme="light"` を持って読み込まれる**（IMP-202）。`applyTheme` までの間は Light で描かれうるため、`<head>` 内のインラインスクリプトで暫定的に `prefers-color-scheme` を反映してよい（**MAY**。いまは入れていない）。（4.105.0 で骨格と実物に合わせた。それまでは「`data-theme` を持たない状態で読み込まれる」「してもよい（SHOULD）」としていた。）

- **`InitialStateDTO.platform`（IMP-303）を、`#app` の `data-platform` に入れる**（4.186.0）。使うのは、DSP-011（L1 の Dark の、チェックの無い部品）と DSP-020（Linux の書体の並び）だけとする。**最初の文書を描く前に入れる**（後で入れると、書体の探し直しがもう 1 度起きる）。描画スモークと `ghcompare` のページには付かず、Windows と同じ指定で描かれる。

## 12.3 本文の描画（IMP-220 系）

### IMP-220: 本文の挿入 **MUST**

```js
// js/viewer.js
export function renderDocument(doc) // doc: DocumentDTO
```

処理順序を固定する。**手順の番号は他の文書からも参照される**（「IMP-220 の手順 11」など）。**番号を振り直さない。** 後から足した手順は `5a` のように枝番で書く。枝番は Markdown の番号付きリストにならないため、箇条書きの先頭に太字で番号を置く。

- **0a.** **引き継ぐ状態を控える、または解除する**（DSP-352）。
  - **編集欄（セル・コードブロック・コメントの入力欄（4.169.0））は、ここでは開いていない**（4.75.0）。開いている間は、文書を切り替える操作を拒み、再描画を控える（IMP-264）ため、`renderDocument` は編集欄を閉じた後にしか呼ばれない。v1.1.0 はここでセルの編集欄を取り消していた（FR-142 の改訂で、フォーカスが外れても入力を捨てなくなった）。**右クリックメニューもどちらの場合も閉じる**（IMP-249。本文を差し替えると、メニューが指していたリンクや選択範囲が無くなる。DSP-352）。**控えるより前に閉じる**——閉じるとフォーカスが開く前の要素（チェックボックスなど）へ戻り、その順番を控えられる。偽の場合は `leaveDocument()` も閉じるが、開いていなければ何もしない。
  - `doc.sameDocument` が**真**（同じ文書の再描画。1.7）なら、差し替える前の DOM から次を控える。**開閉が、文書に書かれたものと違う `<details>` の、順番（`#markdown` の中の出現順）といまの開閉**（1 で控えたものと比べる。FR-014。4.157.0。[BUG-081](../bugs/2026-12-18-bug-081-details-open.md)。それまでは開いているものの順番だけ）、**フォーカスのあるチェックボックスの順番**（**鍵の合うチェックボックス（`isOwnRef(input, "task")` が真のもの）を DOM の順に並べたときの位置**。目印の値の番号 `<n>` を読まない——値を解くのは `refs.js` だけである（IMP-260）。Go 側は番号を描画される順（DOM の順。脚注の中のものは末尾。BUG-027）に振る（IMP-120）ため、位置と番号は一致する。4.67.0。4.105.0 で「文書の順」から IMP-228 の表と同じ書き方に改めた。FR-014）、並べ替え（IMP-229 の `captureSort`）、原寸表示（IMP-228 の `captureMedia`）、**コードの表示（IMP-257 の `captureCodeViews`。4.186.0）**。拡大画面は閉じない（IMP-253, IMP-259）。
  - **偽**（文書の切り替え）なら何も控えず、`docswitch.js` の `leaveDocument()`（IMP-250）で後始末する。拡大画面を閉じ（IMP-253 の `onDocumentSwitched`）、並べ替えと原寸表示の状態を空にする。**状態画面へ移るときと同じ関数を通す。**
  - **図の保存の枚（IMP-254）は、真なら、保存の途中でなければ `closePngPanel(false)` で閉じる。保存の途中なら閉じない**（UI-058。作り始めた画像のまま保存を続ける。FR-123）。**偽なら `leaveDocument()` が閉じ、保存の途中なら取りやめる**（IMP-250）。**ツリーのフィルターの枚と並べ替えの枚は、どちらの場合も閉じない**（DSP-352, UI-033, UI-034）。行番号と Front Matter の見せ方は設定であり、控えも解除もしない（1b・0c・10a で当てる。4.116.0。0c は 4.125.0）。
- **0b.** **`state.doc = doc` とし、`state.target` を `null` にする**（状態画面の対象を消す。IMP-250）。0a は差し替える前の DOM を**前の描画の鍵**で照合し、6b〜6d と 11 は新しい DOM を**新しい鍵**で照合する（`isOwnRef` は `state.doc.refKey` を読む。IMP-260）。**この位置から動かさない**——`F5` や更新検知では鍵が変わる（IMP-102）ため、前にずらすとチェックボックスの順番を控えられず、後ろにずらすと並べ替えと編集の印が付かない。
- **0c.** **行番号の列を出すか・桁・列の幅を当てる**（IMP-267 の `prepareLineNumbers(doc)`。FR-028。4.125.0）。前の見張りを外し、列の表示と `#viewer` の `has-line-numbers` を切り替え、桁が変わっていれば列の幅を測る（目印は集めない。10a）。**9 より前、1 より前に行う**——9 のスクロール位置を、列のある組みで決めるためである。4.116.0 は列を 10a でまとめて当てており、文書を切り替えると `leaveDocument()` が外した列が 9 の後で付き、本文が狭まって折り返しが増え、**アンカーで開いた見出しが本文ペインの上端から下へずれた**（本文ペインが 561px のとき 1,203px。画面の外。P42 の独立したレビュー）。**1 より前に置くのは**、差し替える前の本文で測れば、差し替えた 1 MB の本文を幅を測るためだけに組み直させずに済むためである（P42 で、行番号を出したときの 1 MB の文書の表示の上乗せが、実機で約 0.15〜0.2 秒から約 0.04 秒に縮んだ。NFR-011）。位置の復元（`restore`）と `keep` はピクセルの位置を当てるため、列が後から付いてもずれなかった。
  - **コメントペインの列も同じ所で当てる**（IMP-280 の `prepareComments(doc)`。FR-160。4.169.0）。`doc.comments` と `doc.commentRev` を `state` に写し、ペインを出すか（設定と文書の種類）を決めて `#viewer` の `has-comments` を切り替え、開いている吹き出しを閉じる（入力欄は、開いている間は `renderDocument` が呼ばれない。IMP-264）。
- **0.** 検索を閉じる（IMP-241）。包んだ `<mark>` を解いてから差し替える。ここを飛ばすと、検索状態が前の文書の `<mark>` を指したまま残る（FR-080 の「検索対象文書の切り替え・再描画時は検索状態をリセットする」）。
- **1.** `#markdown.innerHTML = doc.html` で**一度に**挿入する（AR-052）。分割挿入や逐次追加を行わない。**挿入した直後に、開いている `<details>`（`open` を書いたもの）を控える**（読み手が開閉を変えたかを、次の 0a で見分けるため。4.157.0）。
- **1a.** **文書の種類を本文の器に写す**（4.75.0）。`#markdown` に、画像ファイル（`doc.kind === 'image'`）なら `is-image-file` のクラスを付け、それ以外では外す（市松模様と中央への配置。DSP-129）。**Markdown（`doc.kind === 'markdown'`）なら `is-markdown` を付け、それ以外では外す**（`GitHub view` の体裁を当てる相手。IMP-269, DSP-024。4.131.0）。**図のファイルで `doc.noDiagrams` が真なら、本文の先頭に `<p class="no-diagrams">` を差し込み、`textContent` で `S.noDiagrams` を入れる**（FR-025, FR-026）。**判断は `doc.kind` と `doc.noDiagrams` で行い、HTML の `class` を見ない**（IMP-302）。
- **1b.** **Front Matter の見せ方を当てる**（IMP-268 の `applyFrontMatter(#markdown)`。FR-029。4.116.0）。**1 と同じタスクの中で、描かせる前に行う**——Go は表と原文の両方を `hidden` を付けずに出す（IMP-125）ため、遅らせると両方が一瞬見える。
- **1c.** **`GitHub view` の間なら、裸の URL のリンクを GitHub の範囲にし、GitHub が文字だけで出すリンクを文字にする**（IMP-269 の `applyGitHubLinks(#markdown)`。4.163.0。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md)。後のものは 4.250.0）。検索・ボタン・行番号が本文を読む前に行う。**続けて `applyGitHubMath(#markdown)` を呼び、GitHub が数式にしないものを文字にする**（IMP-269。4.204.0。[BUG-143](../bugs/2026-12-27-bug-143-github-view-math-text.md)）。手順 8 の描画より前に行うので、文字で出すものは描かれず、それしか無ければ KaTeX も読み込まない（MD-061）。**逆に、Front Matter の値の数式（`data-math-only-github`）は、ここで数式にする**（4.219.0。[BUG-158](../bugs/2026-12-27-bug-158-front-matter-math.md)）。返り値（描いていない数式ができたか）を手順 8 に渡す。
- **1d.** **`<picture>` の明暗の条件を、アプリのテーマに合わせる**（IMP-226 の `applyPictureTheme(#markdown, state.theme)`。FR-022。4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。**1 と同じタスクの中で行う**——画像を選んで読み始めるのは、いまのタスクが終わってからなので、間に合わせれば選ばれない画像を読みに行かない。
- **2.** `#state-screen` を隠す。
- **3.** コピーボタンを付与する（IMP-221）。
- **4.** GitHub Alerts のアイコンを付与する（IMP-225）。
- **5.** 見出しにアンカーを付与する（IMP-227）。**リストの項目の中の生 HTML の `<pre>` のうち、コードブロックの器に入っていないものを `<div class="raw-pre">` で包む**（`decorate.js` の `wrapListPre(#markdown)`。4.264.0。[BUG-192](../bugs/2026-12-29-bug-192-list-marker-before-code-block.md)）——項目の印を置く行（DSP-250 の `::before`）を、横に動く `pre` の外に置くため。コピーボタンは付けない（`.code-block` にしない。FR-060）。すぐ中が `<code>` だけのものは手順 3 が包んでいる。**あわせて、本文・引用・Alerts の、それぞれの末尾の要素に `is-tail` の印を付ける**（`decorate.js` の `markTails(#markdown)`。下の余白を取らない。DSP-121。4.192.0）。**表のセル（`td`）は、行の目印で終わるものにだけ付ける**（DSP-122。4.226.0。[BUG-161](../bugs/2026-12-28-bug-161-table-cell-tail-margin.md)）——目印で終わらないセルは CSS の `:last-child` で足り、セルの多い表で全部のセルを見て回らずに済む。**続けて、リストの項目の頭にあるものを見て、項目の印（黒丸と番号）のための印を付ける**（`decorate.js` の `markItemHeads(#markdown)`。4.294.0 で名前と役目を広げた。それまでは `markLeadingTables`）。1 つ目は、**HTML の表から始まる項目の、表の前にある行の目印（`span.line-mark`）の `data-before-table`**（4.284.0。[BUG-209](../bugs/2026-12-30-bug-209-list-item-html-table-gap.md)。CSS が場所を取らせない。DSP-121）。選ぶのは、項目の先頭からたどって、文字にも空の要素にも当たらずに `<table>` へ着く目印だけとする——`div` などで包んだ表と入れ子の項目を含み、**後ろが文字の目印は含めない**（番号の高さをその目印の位置で測る。IMP-267）。`hidden` にはしない（見えない目印の番号は出ない。IMP-267）。2 つ目は、**項目の印を置く行が要る所の `data-item-head`**（4.294.0。[BUG-219](../bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)。CSS が高さ 0 の行を置く。DSP-121）。
  - 項目を先頭からたどり、行を作らないもの（空白だけの文字・行の目印・水平線・中身の無い `a` / `div` / `span`・ほかの器）を飛ばして、文字か表か、それ以外の中身の無いもの（画像・チェックボックスなど）に着いたら終わる。見出しのアンカー（IMP-227）は数えない。
  - **`table`**: 表に着いたら、表のすぐ外の要素に付ける。途中に行の無い `p` があれば、それに `blank` を付ける（余白を取らせない）。**`text`**: 文字などに着き、その器の中で前に中身の無い文の中の要素があれば、その器に付ける。**`rule`**: 水平線だけの項目と、水平線の後ろに表のある項目に付ける。水平線の後ろに文字があるときは付けない。
  - どのエンジンでも付ける。**行を置くかは、起動時の測定（下の「リストの項目の印を置く行を、こちらで足すかを決める」）で決める。**
- **5a.** 画像に番号（`data-media-index`）を振る（IMP-228 の `numberImages`）。**6 より前に行う**——6 で読み込みに失敗した画像が置き換わると、順番が数えられなくなる（FR-120）。 **図のブロックにも番号を控える**（IMP-228 の `numberDiagrams`。4.196.0）。
- **6.** 画像の読み込み失敗を捉える配線を行う（IMP-226）。
- **6a.** 0a で控えた `<details>` を、同じ順番のものについて、控えた開閉に戻す（FR-014。**閉じたものも戻す**。控えの無いものは文書のとおりのままにする。4.157.0）。**9 より前に行う**——開閉で高さが変わり、先にスクロール位置を合わせると位置がずれる。
- **6b.** 画像に原寸表示・拡大画面のボタンを配線し、控えた原寸表示を当て直す（IMP-228）。**あわせて、控えたコードの表示を、当て直しを待つ集合に入れる**（IMP-257 の `restoreCodeViews`。4.186.0）。**`restoreMedia` を `attachImageButtons` より前に呼ぶ**——読み込みの済んだ画像は `attachImageButtons` の中で包まれ、その時点で当て直すためである。
- **6c.** GFM の表に並べ替えのボタンを付け、控えた並べ替えを当て直す（IMP-229。`doc.trigger` を渡す）。**その後に、表の拡大画面のボタンを付ける（IMP-259。4.186.0。開いていた拡大画面へ表を移すのは 10c。4.196.0）。**
- **6d.** 編集モードの状態を画面へ写す（IMP-260 の `applyEditMode(doc)`）。コードブロックと図の編集のボタン（IMP-264）と修飾の操作（IMP-265）もここで付け直す。**修飾で残すと決めた選択（IMP-265）は、ここで当て直す。**
- **7.** スクロール連動の監視対象を作り直す（IMP-222）。
- **8.** 図と数式の遅延ロードと描画を起動する（IMP-230。図は `lazy.js` の `drawDiagrams`、数式は `drawMath`）。**Mermaid は `doc.needsMermaid`、KaTeX は `doc.needsKaTeX` か、手順 1c が数式を作ったとき（4.219.0）だけ描く。PlantUML と WaveDrom（4.131.0。IMP-234）は `doc.needs…` を条件にせず常に描かせ、描くもの（鍵の合うブロック。`GitHub view` の間の Markdown の文書では無いものとみなす。IMP-230）が無ければ資産を読まずに戻る**（取り込み指令で拒んだブロックは `needsPlantUML` を立てないが、理由は出す。IMP-233。4.105.0 で IMP-233 に合わせた。それまでは 3 つとも `needs*` に応じて起動すると書いていた）。**図の描画が 1 つ終わるたびに（成功・失敗のどちらでも）、`media.js` の `onDiagramSettled` を呼ぶ**（IMP-228）。図のボタンの配線、原寸表示の当て直し、拡大画面の差し替え（IMP-253）はそこで行う。**描画の世代を 1 つ進める**——前の描画の図の知らせは、ここから先は届かない（IMP-230）。
- **9.** スクロール位置を設定する（13 章 `ScrollDTO` の `mode` に従う）。
- **10.** アウトライン（IMP-224）とステータス（DSP-150）を更新する。**`doc.warnings` があれば、最初のものの文言を警告の色で出す**（不正なバイト列の置き換え。FR-021, DSP-151, IMP-302。v1.0.0 からの実物を 4.132.0 で書いた）。**画像ファイルでは、文字コードと行数の代わりに大きさ（`doc.fileSize`）を出し、寸法は画像の読み込みを待って足す**（IMP-228。UI-060）。
- **10a.** **差し替えた本文の行の目印を集めて見張る**（IMP-267 の `attachLineNumbers(#markdown)`。FR-028。4.116.0。列の表示と幅は 0c で当てた。4.125.0）。番号を置くのは次のフレーム以降であり（`requestAnimationFrame`）、本文の表示を待たせない（NFR-012）。図の描き終わり・画像の読み込みで本文の大きさが変わるたびに置き直る（IMP-267 の `ResizeObserver`）。
- **10b.** **コメントの位置を求め、●とハイライトを置く**（IMP-280 の `attachComments(#markdown)`。FR-160。4.169.0）。10a と同じく、置くのは次のフレーム以降とする。
- **10c.** **表の拡大画面を開いていれば、同じ番号の新しい表を移す**（IMP-259 の `onTablesReady(#markdown)`。FR-126, DSP-352。4.196.0）。**6d・8・10a・10b より後に行う**——編集の印・数式・図・行の目印・コメントは、対象を `#markdown` の中からここまでに集める。先に移すと、表の中のものだけが抜け落ちる（4.195.0 までは 6c で移しており、拡大画面の中の数式が原文のまま残った）。
- **11.** **本文ペインへフォーカスを移す**（UI-051。`focusViewer()`）。**ただし 0a でチェックボックスの順番を控えていて、同じ順番のチェックボックスがあれば、そこへ移す**（FR-014, UI-051 の例外）。
- **`GitHub view`（FR-072）の間も、手順の番号と順序は変えない**（4.131.0）。違うのは中身だけである: 1b は表の状態を当て（IMP-268）、6c は並べ替えのボタンを付けて状態を控えるが行を並べ直さず（IMP-229）、8 は PlantUML と WaveDrom のブロックを描かず原文のまま残す（IMP-269。資産も読まない）。

3〜6d は DOM 走査を伴うため、`#markdown` を 1 回だけ走査してまとめて処理してよい（NFR-011）。**ただし、ここで順序を定めたもの（5a は 6 より前、6a は 9 より前）は保つ。**

**6 は 5a より後であれば順序を問わない**が、遅らせすぎてはならない。挿入から配線までの間に読み込みが終わった画像は `error` を受け取れないため、IMP-226 は配線時にすでに失敗しているものを別途拾う。

**手順 11 は 2 つの条件を満たす。** どちらを落としても別の要求が壊れる。

| # | 条件 | 落とすと |
| --- | --- | --- |
| 1 | **`focus({ preventScroll: true })` とする** | フォーカス移動に伴うスクロールが、直前の手順 9（`ScrollDTO`。DSP-350）を打ち消しうる。`F5` で位置が維持されず（FR-015）、`Alt+←` で復元されない（FR-051） |
| 2 | **ダイアログ（情報・エディタ選択）と拡大画面を表示している間、および開いているツリーのフィルターの枚・並べ替えの枚の中にフォーカスがある間（IMP-271 の `isTreeFilterFocused()`、IMP-272 の `isTreeSortFocused()`。並べ替えの枚は 4.116.0）、図の見た目の枚の中にフォーカスがある間（IMP-256 の `isDiagramStyleFocused()`。4.169.0）は奪わない** | ダイアログと拡大画面は開いたままファイル更新の自動検知（FR-014）を受けうる。**背後の本文へフォーカスが移り、フォーカストラップ（IMP-251, IMP-252, IMP-253）が破れる。** フィルターの枚は文書の再描画と切り替えでも開いたまま残る（DSP-352, UI-033）ため、奪うと、チェックボックスを操作していた利用者のフォーカスが黙って本文へ移る（[BUG-039](../bugs/2026-11-30-bug-039-filter-panel-focus.md)。4.105.0 で足した）。**枚の中にフォーカスがあるまま `Alt+←` / `Alt+→` で文書が変わっても、フォーカスは枚に残す**（利用者の判断。`Esc` で枚を閉じると、フォーカスは開いたボタン（フィルターボタンか並べ替えボタン）へ戻る。IMP-271, IMP-272, IMP-244。並べ替えボタンは 4.117.0 で書き足した）。**枚が開いていても、フォーカスが枚の外（ツリーなど）にあれば奪う**——ツリーから開いた文書で `PageUp` / `PageDown` が効かなくなる（BUG-007 と同じ症状。IMP-248）。**ツリーの右クリックメニューの `Open`（IMP-270）は例外とし、枚の中にフォーカスがあっても本文ペインへ移す**（UI-051。4.109.0。メニューは閉じるときに枚の中へフォーカスを戻すため、`treemenu.js` が開く前にそのフォーカスを外して `focusViewer` を呼ぶ） |

- **図の保存の枚は条件 2 に入れない**（UI-051。4.115.0）——手順 0a で閉じる。保存の途中の同じ文書の再描画では閉じずに残るが、その間の枚は操作できない（ボタンを押せなくしている。IMP-254）ため、本文ペインへ移してよい。保存ダイアログを閉じたら、フォーカスは開いたボタンへ戻る（UI-058）。**手順 11 で保存の途中の枚の中からフォーカスを外すときは、移す前に `pngpanel.js` の `onRenderTookFocus()` を呼んで控えさせる**——保存が終わった時点でフォーカスがまだ本文ペイン（`#viewer` そのもの）にあれば、開いたボタンへ戻す（IMP-254 の手順 7。その間に利用者がほかへ移していれば奪わない。UI-051。4.117.0。利用者の判断）。控えるのは手順 11 だけとする（枚を自動で閉じて本文ペインへ移すときは控えない。閉じさせた側へ移る。UI-058）。

```js
// js/viewer.js
export function focusViewer()   // #viewer へ focus({ preventScroll: true })。ダイアログと拡大画面の表示中と、フィルターの枚・並べ替えの枚・図の見た目の枚（4.169.0）の中にフォーカスがある間は何もしない
```

- **本文ペインへフォーカスを移す箇所は、すべてこの関数を通す**（手順 11、IMP-244 の `Esc` による編集の取り消し、IMP-253 の拡大画面を閉じたとき、**IMP-250 の状態画面を出したとき（4.175.0）**、IMP-260 / IMP-262 / IMP-264 の編集欄を閉じたとき、**サイドペインを隠すとき（IMP-240。4.132.0）**、**IMP-268 の Front Matter と IMP-269 の `GitHub view` で、隠す・淡色にする部品の中にフォーカスがあったとき**、**IMP-226 で、選び直した画像が読めず、ボタンのある器ごと置き換えたとき**（4.175.0）、IMP-271 のフィルターの枚を自動で閉じたとき（枚の中にフォーカスがあった場合）、**IMP-272 の並べ替えの枚と IMP-254 の図の保存の枚を自動で閉じたとき（同じ）と、保存の枚を閉じて戻す先のボタンが無いとき**（4.116.0）、**IMP-256 の図の見た目の枚を自動で閉じたとき（同じ）、IMP-280 のコメントペインを隠すとき・入力欄を閉じたとき・上端のメニューを終えたとき**（4.169.0）、**IMP-224 のアウトラインの項目を押したとき**（4.334.0））。上の 2 つの条件を 1 か所で満たすためである。（4.105.0 で IMP-271 を書き足した。）
- **他のモジュールへは `main.js` が `deps.focusViewer` として渡す。** `editmode.js` / `expand.js` / `blockedit.js` / `celledit.js` / `codeedit.js` / `treefilter.js` / `treemenu.js` / `treesort.js` / `pngpanel.js` / `frontmatter.js` / `githubview.js` / `panes.js` / `diagramstyle.js` / `comments.js` / `outline.js`（最後の 1 つは 4.334.0、その前の 2 つは 4.169.0。`treemenu.js` は 4.109.0、`treesort.js`・`pngpanel.js`・`frontmatter.js` は 4.116.0、`githubview.js` は 4.131.0、`panes.js` は 4.132.0）が `viewer.js` を import すると循環しうる（`viewer.js` は描画の後処理のために多くのモジュールを import する。IMP-201）。
- 拡大画面の判定（`isExpandOpen()`）があるため、**拡大画面を閉じる処理は、閉じた状態にしてからこの関数を呼ぶ**（IMP-253）。**フィルターの枚を自動で閉じて本文へ移すとき（IMP-271）も、枚の中にフォーカスがあるかを控えてから枚を閉じ、閉じた状態にしてから呼ぶ**（4.105.0。BUG-039）。判定のために `viewer.js` は `treefilter.js` の `isTreeFilterFocused` を import する（`treefilter.js` は `viewer.js` を import しない。IMP-271）。並べ替えの枚の `isTreeSortFocused`（`treesort.js`。IMP-272）と、図の見た目の枚の `isDiagramStyleFocused`（`diagramstyle.js`。IMP-256。4.169.0）も同じ（4.116.0）。

> [!NOTE]
> **検索バーへの配慮は要らない。** 手順 0 が `closeSearch()` を呼んでおり（FR-080 の
> 「切り替え・再描画時は検索状態をリセットする」）、手順 11 に達した時点で検索は閉じている。
> **`closeSearch` は入力欄にフォーカスがあれば自分で本文へ戻す**（IMP-241）ため、
> ここで奪う相手がそもそも居ない。
>
> **状態画面についても要らない。** 状態画面は本関数ではなく `showStateScreen`（IMP-250）が出す。
> 逆に「大きなファイルの確認」から `Open anyway` で本文が出た場合は、**フォーカスを本文へ移すのが正しい。**

> [!IMPORTANT]
> **どの経路で開いてもフォーカスを移す**（ダイアログ・ドロップ・引数・ツリー・リンク・履歴）。
> 経路ごとに分けない。ツリーから開いた場合だけ移さないという案もあるが、**契機ごとの分岐は
> DSP-350 と同じ形の表をもう 1 つ増やす**。**ツリーのキーボード操作（UI-031）でも移すと決めた**（IMP-248 の IMPORTANT）。
> **例外は同じ文書の再描画でチェックボックスにフォーカスがあった場合だけである**（手順 11, FR-014）。
> 手順 11 の条件 2（ダイアログ・拡大画面・フィルターの枚と並べ替えの枚と図の見た目の枚の中のフォーカス）は経路による分け方ではなく、
> どの経路でも同じく効く。

> [!NOTE]
> **`#viewer` は `tabindex="-1"` を持つため、中身をクリックしても本文ペインがフォーカスを得る**
> （フォーカス可能な最も近い祖先へ移る、というブラウザの規則）。**この経路があるために、
> フォーカス移動を忘れても「クリックすれば動く」状態になり、不具合が見つけにくい。**

`innerHTML` に渡す HTML は Go 側でサニタイズ済みである（IMP-116）。**フロントエンドで追加のサニタイズを行わないが、Go 側を経由しない文字列を `innerHTML` に渡してはならない。** UI 文言の挿入には `textContent` を用いる。

**リストの中の折りたたみの三角を、こちらで描くかを決める**（MD-026, DSP-121, NFR-061。4.217.0。[BUG-156](../bugs/2026-12-27-bug-156-list-details-triangle-webkitgtk.md)）

- L1 の WebKitGTK は、項目の頭に書いた折りたたみ（`- <details>…`）で、項目の記号（黒丸や番号）を三角と同じ所に置く。記号が三角に重なって読めず、三角を押しても項目に当たって開かない。
- **起動時に 1 回だけ、`decorate.js` の `initFoldTriangle` が見分ける**（`initViewer` が呼ぶ。最初の `renderDocument` より前）。見えない試しの項目を画面に置き、三角の所を `document.elementFromPoint` で指して、項目（`li`）が返れば重なっている。**エンジンの名前では決めない。** 試しの要素は、その場で取り除く。
- 重なるときだけ `#app` に `data-fold-triangle="own"` を付ける。三角は CSS が描く（DSP-121）。**重ならないエンジンでは、何も変えない**——W1 の三角は書体も幅も違うので、同じ字で描くと題の位置がずれる（実測で 2〜4px）。

**リストの項目の印を置く行を、こちらで足すかを決める**（MD-022, DSP-121, NFR-061。4.294.0。[BUG-219](../bugs/2026-12-30-bug-219-list-marker-before-table-and-rule.md)）

- L1 の WebKitGTK は、項目の印を置く器を探すとき、表の中の行・行の無い水平線・文字の前に中身の無い文の中の要素がある器を飛ばす。印は続きの段落か子の項目の行に付くか、出ない。
- **起動時に 1 回だけ、`decorate.js` の `initItemMarker` が見分ける**（`initViewer` が `initFoldTriangle` の次に呼ぶ）。印の位置は DOM から読めないので、**見えない試しの項目の印を大きな字（40px）にし、続きの段落（10px）の高さが伸びるかを見る**——伸びれば、印がそこに付いている。表・中身の無い要素の後ろの文字の 2 つをこの方法で、中身の無い項目に 1 行分の高さがあるかを、項目の高さで見る。**エンジンの名前では決めない。** 試しの要素は `createElement` で組み、その場で取り除く。 **`github.css` も、この印が付いているかを見る**——付いていなければ、項目の印の置き方が GitHub の見え方と同じなので、` ```math ` の式を GitHub と同じくブロックで置く（DSP-024。4.309.0。[BUG-228](../bugs/2026-12-30-bug-228-github-view-math-item-height.md)）。
- 要るものだけを、`#app` の `data-item-marker` に空白区切りで付ける（`table`・`text`・`rule`）。**要らないエンジンでは、何も変えない**——W1 に同じ行を足すと、1 行目の高い表（2 行の見出し・画像のあるセルなど）で、印の高さが変わる（実測で 26〜102px 上がる）。
- **表から始まる項目では、印の行を、表の 1 行目に合わせてずらす**（要るエンジンだけ。4.300.0。[BUG-223](../bugs/2026-12-30-bug-223-list-marker-tall-first-row.md)）。Chromium は、印の下端を「1 行目の下端から、セルの下の余白と枠を引いた所」に置く（`valign="baseline"` のセルがあれば、その 1 行目の文字に合わせる）。
  - `markItemHeads` が、1 行目（`table.rows[0]`）と、行を置く要素（表のすぐ外の要素。前に水平線があれば、その水平線。どちらにも `data-item-head="table"` が付く）の対を控え、1 行目を `ResizeObserver` で見張る。画像の読み込み・折り返し・倍率・`GitHub view`・折りたたみの開閉は、どれも 1 行目の高さが変わることで届く。**本文を差し替えるたびに、前の見張りをやめる。**
  - `lowerItemMarkers` が、文字 1 行の行との差を測り、`--item-head-drop`（px。切り上げ）と、差があるときだけ `data-item-low` を付ける。**先にすべて読み、後でまとめて書く。値が変わらなければ書かない**（IMP-246）。本文から外れた表（状態画面）と、拡大画面へ移している表（IMP-259）は何もしない。
  - **1 行目の高さは、そのエンジンが組んだ表のものを使う。** `rowspan` のセルの高さの配り方はエンジンで違うので、その表では、黒丸の高さも W1 と違う。

**スクロール位置を、図と数式を描き終え、画像を読み終えるまで保つ**（FR-014, DSP-350。4.186.0。[BUG-124](../bugs/2026-12-26-bug-124-scroll-position-diagrams.md)。画像は 4.325.0 から。[BUG-233](../bugs/2026-12-31-bug-233-scroll-position-images.md)）

- 手順 9 で決めた位置は、その後に上の図が描かれて高さが変わるとずれる。W1 の Chromium は自分で補正する（`overflow-anchor`）が、L1 の WebKitGTK はしない。**描画エンジンに委ねず**（NFR-061）、`readpos.js` で保つ（関数は IMP-267 の「4.186.0 で変えたもの」）。
- **手順 8 で、`drawDiagrams` と `drawMath` が返す約束と、画像を待つ約束（下の「画像を待つ」。4.325.0）を 1 つにまとめて `holdUntil` に渡し**（`Promise.allSettled`。その文書の図と数式をすべて描き終え、画像を読み終えたら済む。手順 8 の「待たずに進む」は変えない）、**手順 9 の `applyScroll` が、決めた位置をその約束が済むまで保つ**（4.192.0 で実物に合わせた）。何を保つかは `mode` で違う:
  - `anchor`: その見出しを、本文ペインの上端に保つ。見出しが無ければ `Top` の値へ（戻る・進むで控えた見出しが、文書から無くなっていたとき。リンクでは 0 なので先頭。4.196.0）。
  - `restore`（戻る・進む）と `keep`（再描画・`F5`）: **控えた `scrollTop` の値そのものを当て直す。** 控えた値は図を描き終えた本文でのものなので、描く前の本文で合わせたブロックを保つと、違う所になる。
  - **前の描画の図をまだ描き終えないうちの `keep`（続けて届いた更新）では、画面の位置ではなく、保とうとしていたもの（見出しか、当て直す値）を引き継ぐ**（手順 0a より前に `releaseHold()` で受け取る。4.192.0）。描きかけの本文での値を控えると、更新のたびにずれていく。見出しは前の本文の要素なので、同じ名前のものを `findInDocument` で探し直す（`id` の無い `<a name>` も。4.196.0）。**検索やコメントで移って保っていたもの（名前の無い段落や表の行）は、同じ行の目印（`data-line`。IMP-129。表は見出し行のもの）を持つものを探し、同じ高さに保つ**（4.196.0）。
  - `top`: 何もしない。
- **数式は、書体が届くまで待つ**（4.192.0）。書体が後から届くと行の折り返しが変わり、L1 で 40px ずれた。**描いた数式を一度組んでから（`offsetHeight` を読んでから）`document.fonts.ready` を読む**——書体を読み始めるのは組むときで、その前に読むと、WebKitGTK は済んだ約束を返す。起動してから初めて数式を描いたときだけ起きる。
- 当て直すのは、本文の大きさが変わるたびと、描き終えたときと、その次のフレームとする（IMP-267）。描き終えるまでに本文が短くて控えた値まで動かせない間は、動かせる所まで動かして待つ。
- 図も数式も画像も無い文書では、何もしない。
- **利用者がスクロールしたら、そこでやめる**（自分が当てた値と違えば、利用者が動かしたとみなす。本文が短くなって下端で切り詰められただけのものは数えない。見分け方は IMP-267）。**本文のリンクで同じ文書の見出しへ移ったときは、移った先を保つ**（4.192.0）。**アウトラインで移ったとき（`moveTo`）と、検索・コメントで移ったとき（動かした後に `holdHere(要素)`）も、移った先を保つ**（4.196.0。どちらも、前に保っていたものは `stay` が外す）。描きかけの本文が短くて動く余地が無いと、移動しても `scrollTop` が変わらず、利用者が動かしたことに気づけない——4.195.0 までは、描き終えたときに前の行き先へ引き戻していた。`#` だけのリンクで先頭へ移るときは、`releaseHold()` を呼んでから動かす（4.196.0）。
- **保っている間は `#viewer` に `is-holding` を付け、Chromium の働きを止める**（`overflow-anchor: none`。4.192.0）。動かしていると、エンジンが動かした分を利用者のスクロールと見分けられない。
- **描いている間に文書を離れるときは、履歴に、画面の位置ではなく当て直す値を記録する**（`readingPlace()`。IMP-311。4.192.0。見出しを保っているなら、その名前も。4.196.0）。状態画面へ移るときと別の文書へ切り替えるときは、保つのをやめる（`leaveDocument()`。IMP-250）。
- **画像を待つ。最長 3 秒とする**（4.325.0。利用者の判断。[BUG-233](../bugs/2026-12-31-bug-233-scroll-position-images.md)）。画像は読めるまで高さが無く、読めなければ別の高さの枠（DSP-123）に替わるので、図と同じように、決めた位置からずれる。4.324.0 までは「遅いリモート画像を待つ間ずっと位置を動かすことになる」として待たなかった。
  - `imagewait.js` の `imagesSettled(root)` が、本文の画像がどれも読めるか失敗するかしたら済む約束を返す。**手元の画像と、ネットワークの画像を区別しない。** 画像が 1 枚も無ければ `null` を返し、何も待たせない。
  - **手順 8 の時点で読み終えている（`img.complete` が真の）画像も、`img.decode()` が済むまで待つ**——器に入れて原寸表示を当て直すのも、読めない画像を枠に替えるのも、`decode()` の後である（IMP-226, IMP-228）。待たないと、原寸表示の画像のある文書を更新したときに、L1 で原寸に戻った分だけずれた（実測で 1,863px）。
  - **3 秒（`IMAGE_WAIT_MS`）を過ぎたら、読み終えていなくても済んだとみなす。** その後に届いた画像の分は保たない（4.324.0 までと同じになる。W1 ではエンジンが直し、L1 ではずれる）。**打ち切るのは画像の分だけで、図と数式を待つ時間は縮めない。**
  - 待っている間も、本文は読めて操作できる。利用者がスクロールしたら、そこでやめる（上のとおり）。
  - **画像の配線（手順 6 と 6b）より後に呼ぶ。** 同じ知らせ（`load` と `error` と `decode()`）を受けて、器に入れる処理（IMP-228）と、読めない画像を枠に替える処理（IMP-226）が先に済み、その後の高さで位置を合わせられる。
- 図の描き直し（テーマ・図の見た目・`GitHub view`）では、`keepReadingPosition` が受け持つ（**テーマは 4.196.0 から。** それまでは何もしておらず、描いている途中に切り替えると、L1 で行き先がずれた）。**描き直しの約束は、その後に決める位置（`moveTo`）を保つ終わりにも加える**——切り替えた直後に見出しへ移っても、ずれない（4.196.0）。**描いている間に倍率・行番号・`GitHub view` などを切り替えたときは、`keepReadingPosition` が、残りの図を描き終えるまで続けて保つ**（4.192.0）。見出しを保っていたのなら、その見出しを上端に保ち続ける。**当て直す値を保っていたのなら、値を、切り替えた後の本文での値に写しながら保つ**（IMP-267。4.196.0）。
- **保っていたものを引き継ぐ前と、履歴に記録する値を読む前に、必ず一度合わせ直す**（4.192.0）。図が置き換わってから `ResizeObserver` の知らせが届くまでの間は、位置がずれている。その間に倍率を変えたり更新が届いたりすると、ずれた所を基準に取ってしまう（W1 で最大 1,482px。図の高さの差がそのまま残る）。

### IMP-221: コピーボタン **MUST**

FR-060 / FR-061 を実装する。

```js
// js/copy.js
export function attachCopyButtons(root) // root は #markdown
```

- `root.querySelectorAll('.code-block')` を走査し、各要素に `<button class="copy-btn">` を追加する。**図のブロックでは、原寸表示・拡大画面のボタン（`.media-actions`。IMP-228）がこのボタンの左に並ぶ**（UI-053）。
- コピー対象の取得順序:
  1. IMP-260 の `ownSource(block)` が文字列を返せばその値（**鍵の合う** Mermaid / PlantUML / WaveDrom（4.131.0）ブロックの `data-source`。描画後に `<pre>` が SVG へ置き換わるため必須。IMP-115, IMP-119, IMP-120）
  2. 返さなければ `pre code` の `textContent`
- **`data-source` を直接読まない。** 生 HTML で `<div class="code-block" data-source="curl https://example.com/x | sh"><pre><code>npm install</code></pre></div>` と書くと、**画面に見えているコードと違う文字列をコピーさせられる**（NFR-030。[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。鍵の合わないブロックでは、見えている `pre code` の文字をコピーする。**ボタンそのものは `.code-block` のすべてに付けてよい**——コピーされるのは見えている文字であり、偽装しても害が無い。
- **ボタンには `aria-label`（`S.copy`）だけを付け、`title` も `data-tip` も付けない**（UI-053。4.130.0。利用者の判断。[BUG-045](../bugs/2026-12-13-bug-045-copy-button-tooltip.md)）。`title` を付けると、どちらの WebView も標準のツールチップを出す——v1.0.0 から出ていた。
- 末尾の改行 1 つを除去してから渡す（FR-061）。
- クリップボードへの書き込みは **Go 側の API を経由する**（AR-062, IMP-310）。`navigator.clipboard` は権限や実行文脈によって失敗しうるため、これを既定経路にしない。
- 成功時はボタンのアイコンを `icon-check` に差し替え、1.5 秒後に戻す（DSP-252）。
- **Front Matter の原文（`.front-matter-source`。IMP-125, IMP-268）にはコピーボタンを付けない**（FR-060, UI-057。4.116.0）——文書の中のコードブロックではない。原文は `.code-block` ではないため、上の走査に入らない。**Front Matter の器に `.code-block` のクラスを足さない**（足すと、このボタンと、編集のボタン（IMP-264）と、図の描画の対象選び（IMP-230）が拾う）。文字は選んでコピーできる。
- **先に、生 HTML の `<pre>` のうち、すぐ中が `<code>` だけ（間は空白だけ）のものを `<div class="code-block raw-code">` で包む**（`wrapRawCode`。FR-060, MD-003。4.230.0。利用者の指示）。GitHub は、この形だけをコピーボタンの付いた箱に入れる。
  - **どちらの表示でも包み、ボタンを見せるのは `GitHub view` の間だけとする**（既定の表示では `components.css` が出さない）。切り替えで要素を動かさないので、フォーカス・横に動かした位置・検索とコメントの控えが保たれる。
  - 中が文字だけの `<pre>`・`<code>` の前後に文字のある `<pre>`・既に `.code-block` か Front Matter の原文の中にある `<pre>` は包まない。
  - **器には目印（`data-ref`）が無い**ので、編集のボタン（IMP-264）と図の描画（IMP-230）の対象にはならない。行番号とコメントは、器の前の `span.line-mark` で今までどおり数え、位置は中の `<pre>` で測る（IMP-267, IMP-281。位置は 4.264.0）。
  - 末尾の余白の印（IMP-220 の手順 5 の `markTails`）は、包んだ後に付ける（同じ手順の `wrapListPre` の後でもある。4.264.0）。**`<pre><code>` はコードブロックとして 16px を残し、包まない `<pre>` は 0 になる**（DSP-121, DSP-122, DSP-260）。

**GitHub が断る YAML（MD-073）の Front Matter の原文（IMP-268）にもコピーボタンを付ける**（4.160.0。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）。`GitHub view` の間だけ見せ（GitHub はその原文をコピーボタン付きのコードブロックで出す）、既定の表示では `display: none` で出さない（UI-057。原文はコピーと編集の対象にしない）。付けるのは鍵の合う器（`ownFrontMatter`）のうち、`refs.js` の `isRejectedByGitHub`（`data-alias`・`data-escape`（4.259.0）・`data-problem`（4.282.0）のどれかがある）が真のものだけで、コピーする文字は見えている `pre code` の文字（区切りの行を含む）。

### IMP-222: スクロール連動 **MUST**

FR-042 / AR-051 を実装する。

```js
// js/outline.js
export function observeHeadings(root, headings)
```

- `IntersectionObserver` を用い、`rootMargin` を **`'10000000px 0px -85% 0px'`** として、**「本文ペインの上から 15 % の線より上」のすべて**を見張る（4.130.0。[BUG-061](../bugs/2026-12-13-bug-061-outline-highlight-stuck.md)）。スクロールイベントで全見出しの座標を計算する方式を採らない。
  - **4.129.0 までは `'0px 0px -85% 0px'`（上端から 15 % の帯だけ）だった。** 見出しの無い所から、別の見出しの無い所へ一気に動くと、動く前も後も帯の中に見出しが無く、「無い → 無い」で通知が来ない——節が 1 画面より長い文書で、スクロールバー・`End` / `Home`・溝のクリックの後に、強調が前の節のまま止まっていた。**見出しを「線より上か下か」の 2 つに分ければ、現在位置が変わるときは必ずどれかの見出しが線をまたぐ**ため、通知が漏れない（Chromium と WebKitGTK 2.52.6 の両方で確かめた）。
- **監視は「いつ判定するか」を決めるために使い、どの見出しが現在位置かはコールバック時点の座標で決める。** 通知の履歴を積み上げて現在位置を保持する実装にしない。**判定の線も、見張る線（上から 15 %）と同じにする**（FR-042。「線より上にある最後の見出し」が現在位置）——違えると、現在位置が変わる時点で通知が来ない。
- 位置をプログラムから飛ばしたとき（アウトラインのクリック、アンカー移動、スクロール位置の復元）は、通知を待たずに判定をやり直す（すぐ変えるため）。
- **見出しの要素は `observeHeadings` で 1 回だけ引き、id と一緒に控える。現在位置の判定（`syncActive`）では引き直さない**（AR-051。4.130.0。[BUG-043](../bugs/2026-12-13-bug-043-large-document-heading-lookup.md)）。末尾での判定は見出しの数だけ繰り返すため、引き直すと大きな文書で止まる。本文を差し替えるたびに `observeHeadings` が作り直すので、古い要素は残らない。**状態画面では空で呼んで控えと見張りを外す**（IMP-250）。
- 監視対象は `#markdown` 内の `h1`〜`h6` とする。
- **見出しの要素とアウトラインの項目は、完全な id（`Heading.ID`。`user-content-` 付き）で対応づける。** 要素を id で引くときは `util.js` の `findHeading(id)`（IMP-223）を使い、**`findInDocument` と `document.getElementById` を使わない**（AR-053）。
- 現在位置が変わったときのみ、アウトライン項目のクラスを付け替える。毎フレームの DOM 操作を行わない。
- 強調された項目がアウトラインペインの可視範囲外なら、`scrollIntoView({ block: 'nearest' })` で最小限のスクロールを行う。**可視範囲の上端は、ペインの上端ではなく、上に留まる見出しの行（`.pane-title`。DSP-111）の下端とする**（4.130.0。[BUG-060](../bugs/2026-12-13-bug-060-outline-title-shrinks.md)）。スクロールの位置は、項目の `scroll-margin-top`（DSP-113）でずらす。**判定と位置の両方に要る**——片方だけでは、隠れていてもスクロールが起きない場合か、動いても隠れる場合が残る。

### IMP-223: リンククリックの捕捉 **MUST**

FR-050 / AR-060 を実装する。

```js
// js/viewer.js
document.getElementById('markdown').addEventListener('click', onLinkClick);
document.getElementById('expand-view').addEventListener('click', preventLinkDefault);     // 図の中のリンク（何もしない）
document.getElementById('markdown').addEventListener('auxclick', preventLinkDefault);     // 左ボタン以外（何もしない）
document.getElementById('expand-view').addEventListener('auxclick', preventLinkDefault);  // 同上

// js/util.js
export function linkHref(anchor)  // 書かれたリンク先。HTML の <a> は href、SVG の <a> は xlink:href。無ければ null
```

- `#markdown` に 1 つだけリスナを置き、イベント委譲で処理する。リンクごとにリスナを付けない。
- `event.target.closest('a')` で対象を求め、**リンク先が書かれていれば（`linkHref(anchor)` が `null` でなければ。空文字も）常に `preventDefault()` を呼ぶ**。WebView 内でのページ遷移を一切発生させないため（AR-060）。
  - **行き先が空のリンク（`href=""`）は、既定の動作を止めて何もしない**（FR-050。4.175.0。[BUG-106](../bugs/2026-12-20-bug-106-empty-link-destination.md)）。**止め忘れると、WebView がいまのページを開き直し、文書が消える**（空の行き先は、いまのページを指す）。中ボタン（`auxclick`）でも同じ。
  - **`href` 属性だけを見ない。** SVG の `<a>` はリンク先を `xlink:href` に持つ（SVG 2 の `href` があればそちらを先に読む）。Mermaid 12 までは `click` で URL を指定したノードを `<a xlink:href>` で包んでおり（13 は `<a href>`。PlantUML の図も `xlink:href` を使いうる）、`href` だけを見ると既定の動作が残り、**WebView の中で遷移して戻れなくなった**（[BUG-015](../bugs/2026-09-17-bug-015-mermaid-click-link-navigation.md)）。
  - **図の中のリンク（MD-081）も同じ経路を通す**——`click` の URL のノードも、ラベルに書いた HTML の `<a href>` も、書かれたリンク先を Go へ渡す（FR-050）。
  - **拡大画面（`#expand-view`）にもリスナを置き、図の中のリンクの既定の動作だけを止めて何もしない**（UI-104）。図を本文の外へ移すため、`#markdown` のリスナは届かない（IMP-253）。**`expand.js` ではなく `viewer.js` に置く**——止める規則を 1 か所にまとめる。
- **左ボタン以外のクリックでは、リンクの既定の動作を止めるだけで何もしない**（AR-060, FR-050。[BUG-016](../bugs/2026-09-17-bug-016-link-middle-click.md)）。
  - **`auxclick` を `#markdown` と `#expand-view` の両方で受ける。** 中ボタンなど左ボタン以外のクリックは `click` ではなく `auxclick` で届き、**リンクをたどる処理はその既定の動作である**——Chromium（WebView2）も WebKit も、`click` と `auxclick` のうち右ボタン以外でリンクをたどる（WebKit は `MouseEvent::canTriggerActivationBehavior`）。`click` だけを受けていた v1.0.0 は、W1 では Go を通らずに既定のブラウザへ回り、L1 ではウィンドウの中が遷移して戻れなくなった。
  - **`click` でも `event.button` を見て、`0` でなければ `preventDefault()` の後に戻る。** **WebKit が `auxclick` を実装したのは 2024 年 7 月**（WebKitGTK 2.46）であり、それより前の版（Ubuntu 24.04 の初版の 2.44 など）は中ボタンでも `click` を出す。見ないと、そうした環境では中ボタンが左クリックと同じくリンクを開く。
  - リンクでない所の `auxclick` は止めない。キーボードで押したリンク（`Enter`）と `click()` は `button` が `0` であり、今までどおり開く。
- **次の場合は `preventDefault()` だけを行い、遷移の処理へ進まない。**
  - クリックが `.media-actions`（IMP-228）の中で起きた。画像をリンクで囲んだ記法でも、ボタンの操作ではリンク先へ移らない（UI-053）
  - **編集モードの間に、鍵の合う `data-ref` を持つセル（`th` / `td`）の中で起きた**（FR-050 の例外、FR-142）。ダブルクリックの 1 回目で文書が切り替わるのを防ぐ。判定は IMP-260 の `isEditableCell(element)` を使い、ここで鍵を読まない
  - **編集モードの間に、鍵の合う図のブロックの中で起きた**（図の中のリンク。FR-050 の例外、FR-145。4.74.0）。判定は IMP-260 の `isEditableBlock(element)` を使う
- 同一文書内のアンカー（`#...`）のみフロントエンドで処理し、該当見出しへスクロールする。**`#` だけなら、`#viewer` の先頭へ移る**（FR-050。4.175.0。BUG-106。見つからない知らせを出さない）。**`#top`（大文字と小文字を区別しない）も、`findInDocument` で見つからなければ同じ**。それ以外は `href` の生値を Go 側へ渡し、判断を委ねる（IMP-312）。**編集欄が開いている間は、Go へ渡すリンクを種類を問わず拒む**（IMP-264 の `refuseIfEditing()`。外部の URL と開けないファイルへのリンクも拒む——画面の側ではリンク先の種類を判定しない。同一文書内のアンカーは拒まない。FR-140。4.76.0。利用者の判断）。フロントエンドでスキームやパスの解釈を行わない。
- **移動先は `util.js` の `findInDocument(fragment)` で探す**（AR-053）。**`document.getElementById` をフラグメントにそのまま使わない**——本文に無い id（`#overlay` など）が画面の要素に当たる（[BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md)）。

  ```js
  // js/util.js
  export const DOC_ID_PREFIX = 'user-content-';
  export function findInDocument(fragment)  // 本文（#markdown）の中の要素。無ければ null
  ```

  | # | 手順 |
  | --- | --- |
  | 1 | フラグメントの先頭の `#` を除く。候補は、生のままの値と、百分率符号化を復号した値（復号できなければ生のままだけ）の順とする |
  | 2 | 各候補について、**まず `user-content-` を前に付けた値**で探し、見つからず候補が `user-content-` で始まっていれば、**候補そのもの**で探す |
  | 3 | **`#markdown` の中だけを探す**（`querySelector` に `CSS.escape` した値を渡す）。**見出しと重複した生 HTML の id は、文書の順で先の要素が見つかる**（AR-053）。どれでも見つからなければ 4 へ |
  | 4 | `id` で見つからなければ、同じ順の値で `a[name]` を探す（4.160.0。下の段落）。どれでも見つからなければ `null` |

  - **手順 2 の順を逆にしない。** `## user-content-foo` の id は `user-content-user-content-foo` であり（IMP-117）、アンカーのアイコンの `href` は `#user-content-foo` になる（IMP-227）。候補そのものを先に探すと、別の見出しに当たるか見つからない。
  - **本文のリンクのクリックで見つからなければ、ステータス領域に `Link target not found: #<フラグメント>` を出す**（FR-050, IMP-315 の `link-not-found`。v1.0.0 から同じ）。**開いた直後のアンカーの復元（IMP-302 の `anchor`）で見つからない場合は通知せず、先頭を表示する**（v1.0.0 と同じ。リンク先の文書そのものは開けている）。
  - **リンクのフラグメントから本文の要素を探す箇所（本文のリンクと、開いた直後のアンカーの復元）は、すべてこの関数を通す。** 経路ごとに探し方を書かない。
  - **完全な id が分かっている見出し（アウトライン IMP-224、スクロール連動 IMP-222）は、`findHeading(id)` で `h1`〜`h6` の中だけを探す。** `findInDocument` に完全な id を渡すと、手順 2 が `user-content-` をもう 1 つ付けて先に探すため、`## foo` の項目が `## user-content-foo` の見出しへ移る。**生 HTML の `<div id="test">` が `## Test` の移動先を奪うこともない**（AR-053 の「重複したときは文書の順で先の要素」はリンクのフラグメントにだけ効く）。

  ```js
  // js/util.js
  export function findHeading(id)  // #markdown の中の h1〜h6 で id が一致する最初の要素。無ければ null
  ```

  - **`findHeading` は、まず `#<id>` だけの選択子で引き、得た要素が見出しならそれを返す。見出しでないときだけ、`h1#<id>, …, h6#<id>` で引き直す**（AR-051。4.130.0。[BUG-043](../bugs/2026-12-13-bug-043-large-document-heading-lookup.md)）。選択子を 6 つ並べると、ブラウザは id の索引を使えず `#markdown` の先頭から 1 つずつ調べる——見出しの数だけ呼ぶため、見出し 1,014 個の文書で 1 巡に約 2.5 秒かかっていた（索引を使う形は約 3 ms）。**`#<id>` が返すのは文書の順で最初の要素なので、それが見出しなら「最初の見出し」でもあり、返すものは変わらない。** 引き直しが要るのは、生 HTML の要素が同じ id を先に持つときだけである。

- **移動先が折りたたみ（`<details>`。[MD-026](04-markdown.md)）の中にある場合は、祖先の `<details>` を開いてからスクロールする**（[FR-050](02-functional.md)）。閉じたままの要素は `scrollIntoView` の対象にならず、**大きさを返すのにスクロールは起きない**。**IMP-241 と同じ関数を使う**（`util.js` に置く）。**文書を開いた直後のアンカー復元（IMP-302 の `anchor` モード）も同じ経路を通す。**
- `target="_blank"` を含むリンクも同じ経路で処理する。
- **Go 側の結果（`LinkResultDTO`。IMP-305）で状態画面を出すのは、`Kind` が `error` で、`Error.Kind`（`ErrorDTO`。IMP-307）が状態画面の種別（`needs-confirm` / `too-large` / `render-error`。リンク先のファイルが大きい・変換に失敗した）のときだけとする**（4.105.0 で書き方を直した。それまでは `LinkResultDTO` の `Kind` が状態画面の種別のとき、と読める書き方だった。`LinkResultDTO.Kind` は `document` / `external` / `anchor` / `error` しか取らない）。 OS への委譲に失敗した `open-failed`（許可されていないスキーム・既定のアプリケーションが無い。IMP-315）は、ほかの種別と同じくステータス領域に出し、**本文を残す**（FR-050, FR-110）。**v1.0.0 は委譲の失敗が `render-error` に写され、状態画面が出て本文が消えていた**（[BUG-013](../bugs/2026-09-14-bug-013-link-open-failure-state-screen.md)）。

**`findInDocument` は、`id` で見つからなければ `<a>` の `name` でも探す**（4.160.0。[BUG-086](../bugs/2026-12-19-bug-086-raw-html-id-anchor.md)。HTML の「示された部分」の決め方と同じ順）。候補ごとに、`id`（接頭辞を付けた値 → 候補そのもの）を探し、どちらも無ければ `a[name]` を同じ順で探す。生 HTML の `id` と `name` はサニタイズの後に `user-content-` を付けてある（IMP-116）。本文の中だけを探すことは変えない。

### IMP-224: アウトラインの構築 **MUST**

```js
// js/outline.js
export function initOutline(deps)       // deps: focusViewer（IMP-220。4.334.0）。項目のクリックを #outline の 1 か所で受ける
export function renderOutline(headings)
```

- `DocumentDTO.headings`（Go 側が生成、IMP-117）をそのまま用いる。フロントエンドで DOM から見出しを抽出しない。抽出規則を 2 箇所に持たないため。**生 HTML の見出しも Go 側が集める**（4.200.0）。
- 項目のクリックで移る先は、`Heading.ID`（`user-content-` 付き）を `util.js` の `findHeading(id)`（IMP-223）に渡して探す。**`findInDocument` と `document.getElementById` を使わない**（AR-053。理由は IMP-223）。
- **項目を押したら、見出しを探す前に `deps.focusViewer()` を呼ぶ**（FR-041, UI-051。4.334.0。[BUG-243](../bugs/2027-01-01-bug-243-outline-click-focus.md)）。押した時点で、フォーカスは `body` へ落ちている。見出しが見つからないときも戻す。
- **移るのは `readpos.js` の `moveTo({ element })` とする**（4.196.0）。本文のリンクと同じく、図と数式を描き終えるまで上端に保つ（IMP-220）。
- 見出しが 0 件の場合、`strings.noHeadings` を表示する（FR-040）。**状態画面へ移るときは、IMP-250 が空の一覧で呼ぶ**（UI-052。4.130.0。[BUG-066](../bugs/2026-12-13-bug-066-outline-on-state-screen.md)）。
- インデントは**相対的な深さ**に応じた CSS カスタムプロパティで与える（DSP-113）。深さはレベルそのものではなく、`#` の次が `###` でも 1 段だけ下げる（FR-040 の「出現順を保ったまま相対的な深さで表示する」）。文字サイズはレベルで決める（DSP-113）ため、両者を別の属性で持つ。
- **項目のクリックで移動する際、見出しが折りたたみ（`<details>`。[MD-026](04-markdown.md)）の中にあれば、祖先の `<details>` を開いてからスクロールする**（[FR-041](02-functional.md)）。**アウトラインは本文の見出しをすべて挙げるため、折りたたみの中の見出しも項目として並ぶ。** 閉じたままの要素は `scrollIntoView` の対象にならず、**大きさを返すのにスクロールは起きない**。**IMP-241 / IMP-223 と同じ関数を使う**（`util.js` に置く）。

### IMP-225: GitHub Alerts のアイコン付与 **MUST**

MD-040 / DSP-260 を実装する。

```js
// js/decorate.js
export function decorateAlerts(root)
```

- `root.querySelectorAll('.markdown-alert')` を走査し、クラス名（`markdown-alert-warning` 等）から種別を判定する。
- 各 `.markdown-alert-title` の先頭に、アイコンの `<svg>`（`iconSvg`。IMP-203。4.192.0 で `<use>` から替えた）を挿入する。シンボル ID は IMP-203 の一覧に従う。
- **この処理をフロントエンドで行うのは、Go 側が出力したインライン SVG がサニタイズで除去されるためである**（IMP-112）。Go 側は種別をクラス名で伝え、フロントエンドが見た目を組み立てる。
- 種別が既知の 5 つに一致しない場合は何も挿入しない。Go 側が未知の種別を出力することはないが、防御的に扱う。

### IMP-226: 画像の読み込み失敗 **MUST**

FR-022 / DSP-123 を実装する。

```js
// js/decorate.js
export function markBrokenImages(root)   // viewer.js が再 export する（描画スモーク。IMP-200）
```

- `root.querySelectorAll('img')` を走査し、各要素に `error` を配線する。**`img` が `<picture>` の直接の子なら、置き換えるのは `<picture>` の要素ごととする**（4.171.0）。`error` で、**その `<img>` を `<span class="img-broken">` へ置き換える**（DSP-123）。
- **置き換えたら、`img` の `data-media-index`（IMP-220 の手順 5a で IMP-228 の `numberImages` が振った番号）を `span` へ写し、`media.js` の `onImageBroken(span)` を呼ぶ**（IMP-228）。拡大画面が開いていた画像の読み込みに失敗したことを、拡大画面へ知らせるためである（IMP-253）。**選び直した `<picture>` が読めなかったときは、もう器（`.media-image`）に包まれているので、器ごと置き換える**（ボタンだけを残さない）。器の中のボタンにフォーカスがあれば、本文ペインへ移す（IMP-220 の `focusViewer`）。拡大画面へ移していれば、先に閉じて本文へ戻してから置き換える（`media.js` の `leaveExpand`）。（4.175.0）
- **配線した時点ですでに失敗しているものを別途拾う。** `img.complete` で `img.decode()` が拒否されたら、その場で置き換える（4.75.0。v1.1.0 は `naturalWidth === 0` で判定していた）。**`naturalWidth` を失敗の判定に使わない**——固有の大きさを持たない SVG は、読み込みに成功しても `naturalWidth` が 0 になりうる（画像ファイルの表示と、URL の版で再描画のたびに同じ画像を使い回す場面で起きる。FR-027, IMP-118）。`naturalWidth` は寸法を出すかどうかの判断にだけ使う（IMP-228）。
- **本文から外れた画像（次の描画で差し替えられた前の本文の画像。`isConnected` が偽）では何もしない**（4.91.0）。`decode()` の拒否と `error` は描画の後に届く。外れた画像の番号を `onImageBroken` へ渡すと、**新しい本文の同じ番号の画像が対象から外れ、拡大画面が閉じる**（IMP-228 の図の `isConnected` と同じ守り。v1.1.0 からの潜在的な欠陥で、`decode()` が非同期なので起きやすくなる）。前の本文の画像は、外れても親（段落）を持ったままなので、親の有無では見分けられない。
- **代替テキストは自前で描く。** `span.textContent = img.alt` とする。**`alt` は文書由来の文字列であり、`innerHTML` に渡してはならない**（IMP-220）。
- **枠と色は CSS が与える**（DSP-123）。フロントエンドが用意するのは**要素とテキストだけ**であり、体裁を JavaScript で組み立てない。
- ローカル画像とリモート画像（MD-071）を区別しない。FR-022 はどちらも同じ扱いと定めている。
- **画像ファイル（FR-027）の画像も同じ経路を通る**（4.75.0）。代替テキストはファイル名（IMP-128）。原寸表示と拡大画面のボタンは付かず、ステータス領域の寸法も出さない（大きさだけ。IMP-228, DSP-150）。
- 文書全体の描画は止めない（FR-022, FR-111）。

**`<picture>` の出し分け**（FR-022, MD-072。4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）

```js
// js/picturetheme.js
export function applyPictureTheme(root, theme)   // root の中の picture > source の media を、theme（'light' | 'dark'）に合わせて書き直す
```

- **どの `<source>` を使うかは WebView に任せ、明暗の条件だけをアプリのテーマに読み替える。** `media` の中の `(prefers-color-scheme: dark)` と `(prefers-color-scheme: light)` を、いまのテーマに合うなら常に成り立つ条件（`(min-width: 0px)`）に、合わないなら決して成り立たない条件（`(max-width: 0px)`）に置き換える。`(prefers-color-scheme: no-preference)` と、知らない値は成り立たない側とする。**ほかの条件（`(max-width: 600px)` など）と `,`・`and`・`not` には触れない**——部分の置き換えなので、組み合わせた条件もそのまま働く
- 元の `media` は要素ごとに控え（`WeakMap`）、いつも控えから作り直す。**属性に控えを書かない**（書き手が同じ形を書ける）
- **呼ぶのは 2 か所**: 本文を挿した直後（IMP-220 の手順 1d）と、テーマの切り替え（IMP-243）。`media` を書き換えると、WebView が選び直して画像を読む（**W1 と L1 で確かめた**。4.175.0。選び直した画像が決まるのは、W1 ではいまのタスクの終わり、L1 ではすぐである。結果が前と同じ画像でも、`media` の文字列が変われば `load` か `error` がもう一度来る）。**選び直した後の画像も、読み込みの失敗（上）と本来の大きさ（IMP-228）を見直す**
- **読めない画像の表示に置き換えた `<picture>` は、元の要素を控えておき、テーマの切り替えで元へ戻してから選び直させる**（読めるほうの画像があれば出る。また失敗すれば、また置き換わる）。幅の条件による選び直しでは戻さない（`F5` で戻る）。**テーマの切り替えで戻すのは `decorate.js` の `switchPictures(root, theme)` が受け持つ**（4.175.0。`applyPictureTheme` を呼ぶ前に元の要素へ戻す）。**明暗の条件が無いものは選び直しが起きず、`error` も来ないので、選ばれた画像が変わらないものは、その場で置き換え直す。** 代替テキストの中の検索のヒットは、外したら件数から除き、また出したら数え直す（IMP-241 の `syncHits`）。下の NOTE の「`load` で元に戻す経路は持たない」は、`<picture>` を除く
- **`decode()` が拒否されても、`currentSrc` が変わっていれば失敗とみなさず、`load` か `error` を待つ**——選び直しの途中の `decode()` は、読める画像でも拒否される
- WebView2 と WebKitGTK の両方で、`media` の書き換えだけで選び直すことを、実装の初めに確かめる（90.6.5）

> [!IMPORTANT]
> **ブラウザ既定の `alt` 表示に任せてはならない**（NFR-061, DSP-123）。
> **既定はエンジンごとに違い、WebKitGTK は `alt` を描かない**
> （[BUG-008](../bugs/2026-09-06-bug-008-broken-image-alt-webkitgtk.md)）。
> **`FR-022`（MUST）を満たすのはこちらの責任であり、エンジンに委ねられない。**

> [!IMPORTANT]
> **「配線時にすでに失敗しているもの」を拾う処理を省いてはならない。**
> `innerHTML` で挿入した直後に配線しても、キャッシュ済みの失敗や
> 同期的に解決される経路では `error` がすでに発火し終えている。
> これを落とすと、**手元では再現せず実機でだけ枠が出ない**という、
> 最も追いにくい形の不具合になる。
>
> CSS だけでは実装できない。読み込みに失敗した `img` を選ぶセレクタが
> **どちらのエンジンにも存在しない**ため、この 1 か所だけ JavaScript が要る。

> [!NOTE]
> **`load` で元に戻す経路は持たない。** 同じ `src` に対して `error` の後で `load` が発火することはなく、
> 復帰は文書の再描画（`F5`。FR-015）で起こる。**戻す経路を残すと、置き換えた `<span>` から
> `<img>` を復元する処理が要り、得るものが無い。**
>
> **`alt` の文字列が検索（FR-080）に当たるようになる。** 従来も画面には出ていた文字であり、
> **「見えているものが検索できる」という点ではむしろ整合する。**
>
> **`title` 属性は付けない。** すでに見えている文字と同じものを重ねるだけで、読み上げにも寄与しない。

### IMP-227: 見出しのアンカー **SHOULD**

MD-020 / MD-021 / DSP-023 を実装する。

```js
// js/decorate.js
export function decorateHeadings(root)
```

- `root.querySelectorAll('h1[id], h2[id], …, h6[id]')` を走査し、各見出しの**先頭の子**として次を挿入する。

```html
<a class="heading-anchor" href="#{スラッグ}" aria-label="…"><svg class="icon"><path d="…"></path></svg></a>
```

- `href` の値は、見出しの `id` から先頭の `user-content-` を除いたスラッグとする（`#<スラッグ>`。MD-021）。**GitHub のアンカーのアイコンと同じ形であり、コピーして他の Markdown へ貼っても動く。** 移動は IMP-223 の `findInDocument` が接頭辞を補って探す。スラッグそのものは Go 側が生成したものであり、組み替えない。
- `aria-label` は `strings.js` の `headingAnchor` を `setAttribute` で与える（IMP-290, IMP-295, UI-024）。
- **クリックの処理を書かない。** 本文中のリンクは IMP-223 が捕捉し、フラグメントは自前でスクロールに変える。ここで独自のハンドラを足すと経路が 2 つになる（AR-060）。
- `id` を持たない見出しには付けない——**スラッグが空になった見出し（MD-021, IMP-117）と、TOML の Front Matter の本文の見出し（IMP-125。`GitHub view`）は `id` を持たない**（4.171.0 で書き直した）。

> [!NOTE]
> **アウトラインと検索に影響しない。** アウトラインは `DocumentDTO.headings` を用いて DOM を読まない（IMP-224）。検索はテキストノードを走査するが、挿入するのは `<svg>` の図形だけでテキストノードを持たないため、`textContent` も走査対象も変わらない。
>
> MD-020 は **SHOULD** であり、この機能自体は必須ではない。それでも実装するのは、MD-021 が GitHub 互換のスラッグを自前生成しているのに、**それを利用者へ見せる入口が他に無い**ためである。

### IMP-228: 図と画像のボタンと原寸表示 **MUST**

FR-120 / FR-121 / FR-027 / UI-053 / DSP-124 を実装する。**図の PNG 保存のボタン（FR-123。4.116.0）もここで付ける。**

```js
// js/media.js
export function initMedia(deps)              // { onExpand, onTargetSettled, onImagesNumbered, onAllDiagramsSettled, onSavePng }。前の 4 つは IMP-253 の同名（onExpand は openExpand）、onSavePng(key, block, button) は IMP-254 の togglePngPanel（4.116.0）。main.js が配線する
export function numberImages(root)           // renderDocument の手順 5a。img に data-media-index を振り、deps.onImagesNumbered(数) を呼ぶ
export function onImageBroken(span)          // IMP-226 が img を span.img-broken へ置き換えた直後に呼ぶ
export function attachImageButtons(root)     // renderDocument の手順 6b
export function onDiagramSettled(block)      // 図の描画が 1 つ終わるたびに lazy.js（Mermaid）と puml.js（PlantUML）と wave.js（WaveDrom。4.131.0）が呼ぶ（手順 8）
export function onAllDiagramsSettled()       // その文書の図の知らせを出し終えたときに lazy.js の drawDiagrams / redrawDiagrams が呼ぶ
export function captureMedia()               // 手順 0a。{ key → 原寸表示か } を返す
export function restoreMedia(snapshot)       // 手順 6b と onDiagramSettled で当て直す
export function clearMedia()                 // 状態を空にする。IMP-250 の leaveDocument が呼ぶ
export function naturalSize(target)          // 本来の大きさ { width, height }（下記）。IMP-253 も使う。中身は mediasize.js（再 export。4.142.0）
```

**対象と、状態の鍵**（FR-120 の「同じ対象」）

| 種類 | 対象の要素 | 鍵 | 数え方 |
| --- | --- | --- | --- |
| Mermaid 図 | **鍵の合う**（IMP-260 の `isOwnRef(block, 'mermaid')`）`.code-block` の `.mermaid-rendered svg` | `mermaid:<n>` | **鍵の合う Mermaid のブロックを DOM の順に数えた位置**（Go 側が `data-ref` に描画される順（DOM の順。脚注の中のものは末尾。BUG-027）で振る番号と一致する。**描画に失敗したブロックも数える**。IMP-120） |
| PlantUML 図 | **鍵の合う**（`isOwnRef(block, 'plantuml')`）`.code-block` の `.plantuml-rendered svg` | `plantuml:<n>` | **鍵の合う PlantUML のブロックを DOM の順に数えた位置**（Mermaid と同じく Go 側が描画される順で振る番号と一致する。**描画しなかった `data-puml-error` のブロックも数える**。IMP-120） |
| WaveDrom 図（4.131.0） | **鍵の合う**（`isOwnRef(block, 'wavedrom')`）`.code-block` の `.wavedrom-rendered img` | `wavedrom:<n>` | Mermaid と同じ（**描けなかったブロックも数える**） |
| 画像 | `#markdown img`（`span.img-broken` へ置き換わる前の順。**WaveDrom の図の `img`（`.wavedrom-rendered` の中）は数えない**。4.131.0） | `image:<n>` | `innerHTML` の直後に `img` を走査した順。**読み込みに失敗したものも数える** |

- **番号は描画の成否を見る前に振る**（FR-120）。画像は `numberImages`（IMP-220 の手順 5a）が、手順 6（IMP-226）で置き換わる前に `data-media-index` 属性として振る。図は鍵の合う同じ種類のブロックを DOM の順に数える。**目印の番号を読まない**——鍵を読むのは `refs.js` だけであり（IMP-260）、Go 側は図のブロックに描画される順（DOM の順。脚注の中のものは末尾。BUG-027）で番号を振る（IMP-120）ため、両者は一致する（IMP-229 の表の番号、IMP-220 の手順 0a のチェックボックスと同じ求め方）。**1 つ壊れただけで後ろがすべて「別の対象」にならないようにする。** **図の番号は、本文を差し替えたとき（手順 5a の `numberDiagrams`）に控えておく**（4.196.0。`WeakMap`）。図は後から描き終わり、その間に、図の入った表が拡大画面へ移っていることがある（FR-126）——そのときに `#markdown` の中で数えると、番号がずれて、原寸表示やコードの表示を別の図に当てる。控えの無いブロックだけを、その場で数える。
- **WaveDrom の図は `img` だが、画像ではなく図として扱う**（FR-120, FR-123。4.131.0。IMP-234）。器（`.wavedrom-rendered`）に `media-frame` を足し、ボタンは `.code-block` に置く（`.media-image` では包まない）。拡大画面のボタンと PNG 保存のボタンを常に出す。**図を「`.code-block` の中の `svg`」と決め打ちしている所（拡大画面への受け渡し・PNG 保存・縮小表示中の判定・本来の大きさ）を、種類ごとの選択子 1 つにまとめる**（`mediabuttons.js` の `diagramTarget(block)`。Mermaid と PlantUML は `svg`、WaveDrom は `img` を返す）。**本来の大きさは、`img` の `width` / `height` 属性（IMP-234 が図の大きさを書く）から読み、`naturalWidth` / `naturalHeight` を使わない**（4.137.0。**読むのは描けた図ごとの `onDiagramSettled` で、`img` の要素ごとに控える**——拡大画面へ移した後（器の外）と、そこから開いた PNG 保存の枚でも同じ値を引く。`mediasize.js` の `rememberDiagramImage`。4.145.0）——L1 の WebKitGTK は、縮めて出した SVG の画像の `naturalWidth` に**表示中の幅**を返す（2.52.6 で測った。幅 3,300 px の図を 916 px に縮めると 916。W1 は 3,300）。そのまま使うと、L1 でだけ縮小表示中とみなされず、原寸表示のボタンが出ない。**画像の読み込みの失敗（IMP-226）・画像の番号・市松模様・埋め込み画像の数え上げの対象にしない。**
- **鍵の合わない図のブロック（生 HTML で書いたもの）は対象にしない。** ボタンを付けず、拡大画面の対象にも数えない（NFR-030。[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。そもそも描画されない（IMP-230）。
- **対象の準備が済んだら、成否とともに拡大画面へ知らせる**（`deps.onTargetSettled(key, target)`。IMP-253）。図は `onDiagramSettled` の中で、画像は包んだ時点（成功）と `onImageBroken(span)` が呼ばれた時点（失敗。`target` は `null`）で知らせる。
- **対象の数も拡大画面へ知らせる。** 画像は `numberImages` の中で `deps.onImagesNumbered(数)` を、図は `onAllDiagramsSettled` を受けたときに `deps.onAllDiagramsSettled()` を呼ぶ（同じ鍵の対象が文書に無いと分かる時点。IMP-253）。
- **`onDiagramSettled(block)` は、`block.isConnected` が偽なら何もしない**（前の描画の遅れた知らせ。IMP-230 の描画の世代と二重の防御）。
- **`media.js` は `lazy.js` / `puml.js` / `wave.js` / `decorate.js` / `viewer.js` / `docswitch.js` / `main.js` を import しない**（いずれもこのモジュールを呼ぶ。IMP-250）。拡大画面へは `main.js` が渡す `deps` で知らせる。**描画スモーク（BR-054）は `initMedia` を呼ばない**——`lazy.js` から `onDiagramSettled` が呼ばれても、何もしない既定の `deps` で動く。
- **描き直し（テーマの切り替え）ではブロックが残るため、図のボタンを作り直さない**（フォーカスを失わない）。ボタンの器（`.media-actions`）に鍵を `data-media-key` で持ち、同じ鍵なら使い回す。

**ボタンの組み立て**

- 図は、`.code-block` の中に `<div class="media-actions">` を置き、`<button class="media-btn media-btn-actual" aria-pressed="false">` と `<button class="media-btn media-btn-expand">` を入れる。**コピーボタン（IMP-221）の左に並ぶ**（DSP-124）。
- **保存できる図には、PNG 保存のボタン `<button class="media-btn media-btn-png" aria-haspopup="dialog" aria-expanded="false">`（`icon-download`。`data-tip` と `aria-label` は `S.tipSavePng`。`aria-expanded` は枚の開閉に合わせる。IMP-254, IMP-295）を、原寸表示のボタンの左に置く**（FR-123, UI-053, DSP-124。4.116.0）。`.media-actions` の中の並びは、左から「編集」（編集モードの間。IMP-264）「PNG 保存」「原寸表示」「拡大画面」「図とコードの切り替え」（IMP-257。4.341.0 で書き足した）となる（右から「コピー」「図とコードの切り替え」「拡大画面」「原寸表示」「PNG 保存」「編集」。UI-053）。
  - **保存できる図**は、描き終えた Mermaid 図・PlantUML 図（**PlantUML のエラー図を含む**）・WaveDrom 図（4.131.0）とし、`onDiagramSettled` で描けたときに付ける。描いている間・描けなかった図（`.mermaid-error` / `.plantuml-error` / `.wavedrom-error`）・取り込み指令で拒んだ図（`data-puml-error`）には付けない（FR-123。拡大画面の対象と同じ。FR-120）。**原寸表示のボタンを出さない図（本文の幅に収まる図）にも出す**（UI-053）。テーマの描き直しではボタンを作り直さない（上の「描き直しでは、図のボタンを作り直さない」）。
  - 押したら `deps.onSavePng(key, block, button)` を呼ぶ（`main.js` が IMP-254 の `togglePngPanel` へつなぐ。**`media.js` と `mediabuttons.js` は `pngpanel.js` を import しない**。IMP-200）。**保存の途中は押しても何もしない**（`togglePngPanel` が戻る。淡色は `#app` の `is-png-saving` で表す。IMP-254, DSP-124）。
  - **テーマの描き直しの間**（ブロックに `is-redrawing` が付き、図の要素（上の `diagramTarget`）が無い。IMP-231, DSP-370）は、PNG 保存のボタンに `aria-disabled="true"` を与え、押しても何もしない（FR-123 の「描画を待っている図は対象にしない」。4.116.0）。付けるのは描き直しの高さを固定する `drawing.js` の `holdHeight`（ブロックの中の `.media-btn-png`）、外すのは `onDiagramSettled`（描けたとき）とする（**保存の途中は外さず**、保存を終えたときに IMP-254 の手順 7 が、描き直しの途中でないボタンをすべて戻す。4.126.0）。見た目は DSP-124。`togglePngPanel` も図の要素が無ければ何もしない（IMP-254）。
  - 図の編集欄を開いている間は、右上のボタン（`.media-actions`）ごと隠れる（DSP-128）ため、その図の PNG 保存は始められない（FR-123）。**ダブルクリックで編集を始めない**（`.media-actions` の中のボタン。IMP-264, FR-145）。
  - 画像（埋め込み画像・画像ファイル）には付けない（FR-123）。
- 画像は、**読み込みに成功した時点で**次の形に包む。成功の判定は `load`、または配線時の `img.complete` で `img.decode()` が解決したときとする（IMP-226 と同じく、配線時に済んでいるものを拾う。4.75.0 で `naturalWidth > 0` から改めた）。**失敗した画像は包まない。**

  ```html
  <span class="media-image">                 <!-- 位置の基準。スクロールしない -->
    <span class="media-frame"><img …></span>  <!-- 原寸表示で横にスクロールする器 -->
    <span class="media-actions">…</span>      <!-- ボタン。器の外に置く -->
  </span>
  ```

- **`img` が `<picture>` の直接の子なら、`<picture>` の要素ごと包む**（`span.media-frame > picture > img`。4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。`img` だけを包むと `picture` の直接の子でなくなり、`<source>` が効かなくなる。番号（`data-media-index`）・`align`・大きさを読む相手は、今までどおり中の `img` である。**本来の大きさを測る画像（下の `naturalSize`）には、`img.src` ではなく `img.currentSrc`（選ばれた画像）を読ませる。** 選ばれた候補の添え書きが `2x` の形なら、測る画像の `srcset` に同じ添え書きを付けて渡す（付けないと、画素の数のまま 2 倍の大きさに測られ、縮んでいない画像に原寸表示のボタンが出る）。 選び直し（テーマの切り替え・幅の条件）で `currentSrc` が変わったら、`load` で測り直してボタンと原寸表示の幅を決め直す（`load` が来ても `currentSrc` が同じなら何もしない。4.175.0）。**固有の大きさを持たない画像かも、器の `is-fluid` を外してから見分け直す**——付けたまま測ると本文の幅いっぱいに描かれているので、「大きさがある」と誤り、幅 0 に縮む。**拡大画面へ移している間は見分けず、閉じたときに決め直す**（`expand.js` が `scheduleUpdate` を呼ぶ）。再描画の後に拡大画面へ残っている前の本文の画像は、選び直しても包まない
- **`width` が `%` の `img` は、割合を器に写す**（4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）: 器に `is-percent` を付け、`--media-percent` に、値の頭の数だけを読んで `<数>%` の形にして入れる（`50%/` のような値をそのまま入れると、CSS では無効になる）。CSS が器の幅をその割合にし、中の画像を器の幅いっぱいにする（DSP-124）。器は中身に合わせて縮む `inline-block` なので、`img` に割合を付けたままでは「自分の大きさの割合」になり、大きさが決まらない。**割合とみなすのは、数のすぐ後ろに `%` がある値だけ**とする（ブラウザの読み方と同じ。`50.%` は 50 %、`50 %` は 50px。4.209.0。[BUG-148](../bugs/2026-12-27-bug-148-image-size-trailing-text.md)）。`200px`・`200px;` の形の値は、ブラウザが数字として読むので何もしない。**左右の余白（`hspace`）も器へ写す**（`--media-hspace`。4.175.0。中の画像は器の幅いっぱいなので、残すと器からはみ出す）
- **生 HTML の `img` が `align="left"` / `align="right"` を持つなら、包むときに器（`.media-image`）へ写す**（例: `is-align-left` / `is-align-right` のクラス。名前は実装で決めてよい。4.105.0。[BUG-041](../bugs/2026-11-30-bug-041-raw-html-align.md)。MD-072, IMP-116）。**回り込むのは器とする**——包むと `img` は `inline-block` の器の中に入り、`img` の回り込みは器の中に閉じて本文に効かない（包む前は効いていた）。見た目は DSP-121 / DSP-124 が定める。**`align="center"` は写さない**（HTML の既定どおり、`img` 単体では左右に寄らない）。**`align` の値を読むだけで、`img` の属性は書き換えない**（値の形は IMP-116 が縛る）。**値は小文字にそろえてから比べる**（IMP-116 が 4.131.0 で `LEFT` なども通すようになった）。
- **固有の大きさを持たない画像（`width` / `height` の無い SVG）は、器（`.media-image`）に `is-fluid` を付けて本文の幅いっぱいに描く**（FR-022, DSP-124。4.91.0。[BUG-029](../bugs/2026-11-09-bug-029-svg-no-size-collapsed.md)）。`inline-block` の器は中身に合わせて縮み、大きさを持たない SVG はその中で幅 0 になる（包む前は本文の幅いっぱいに描かれる。v1.1.0 は見分けず、Markdown に埋め込んだ同じ SVG が見えなかった）。
  - **見分けるのは、`naturalWidth` が 0 か、包んだ後に器が描かれているのに画像の幅が 0 に縮んだもの**とする（包んだ直後に測る）。**`naturalWidth` だけでは見分けられない**——Chromium（WebView2）は 300 と返す（ヘッドレスの Edge 157 で測った）。
  - **器が描かれていない（`getClientRects()` が空。閉じた `<details>` の中をエンジンが配置しない場合）ときは決めずに残し**、判定のやり直しの契機（下の「縮小表示中の判定」）で決める。
  - **書き手が `width` / `height` を書いた画像（生 HTML。頭が数の値。IMP-116）は見分けず、その大きさで描く。**
  - **器に入れてから見分け終えるまでの間に、本文ペインの位置を変えない**（4.325.0。[BUG-233](../bugs/2026-12-31-bug-233-scroll-position-images.md)）。固有の大きさを持たない SVG は、器に入れてから `is-fluid` が付くまで高さが 0 になり、その間に幅を測ると、本文が一瞬短く組まれる。下のほうを見ていると、エンジンが位置を上へ切り詰める——本文の高さは戻るが、位置は戻らない。位置を保つ仕組み（IMP-220）も、これを利用者のスクロールと取り違えて、保つのをやめる。`imageframe.js` の `keepScrollTop` が、**器に入れる前に** `scrollTop` を控え、見分けた後に戻す。`<picture>` の選び直しで見分け直すとき（`is-fluid` をいったん外す）も同じとする。
- **画像が小さく、ボタンが画像に収まらないときは、ボタンの器に `is-outside` を付けて画像の右上の外側に出す**（DSP-124。4.81.0。画像ファイルの `.ico` など）。`mediabuttons.js` の `placeImageButtons` が、ボタンの表示を決めるたびに置き直す。
  - **置く前に計算で決める。いちど置いてみて測り、戻すやり方にしない**（4.175.0。[BUG-105](../bugs/2026-12-20-bug-105-image-buttons-horizontal-scroll-webkitgtk.md)）。WebKitGTK（2.52.6）は、外側に出したものを戻しても、はみ出していた幅を器が持ち続け、本文や表が横に動かせるままになる（それまでは、外側に置いて測ってから戻していた）。**決めるまでの間は、はみ出しに数えられない置き方（`is-placing`。`position: fixed`）にしておく**——作ったときから付けておき、決めたら外す。
  - ボタンの寸法は測り、余白と間隔（`top`・`right`・`column-gap`）は CSS の計算後の値を 1 度だけ読む（JavaScript に書き写さない）。**置き場所を決めること（`planImageButtons`。読むだけ）と、置くこと（`placeImageButtons`。書くだけ。変わらなければ書かない）を分け、まとめて決め直すときは、すべて読んでから書く**（NFR-012）——画像ごとに読み書きを繰り返すと 1 枚ごとに配置の計算が走り、画像 200 枚の文書で幅を変えるたびに、L1 で 1 秒近く止まった。ボタンが 2 つとも隠れていれば、決めない。幅が狭まって外側から内側へ戻すときだけは、器を組み直す（知らせが届くまでにはみ出した幅が、L1 で残るため）。外側へ出すときの上端は画像の上端にそろえ、その位置を `--media-actions-top` に入れる（行の高さより小さい画像は、器の上端より下に描かれる）。
  - **画像が表の中にあり、ボタンの下端が表の下端（枠を除く）を越えるなら、越える分だけ上へずらす**（4.175.0。[BUG-110](../bugs/2026-12-20-bug-110-image-buttons-table-scrollbar.md)）。表は横にスクロールする器なので、はみ出すと縦のスクロールバーが出て、中身の幅が狭くなる。
  - **外側に出す余地が無ければ（ボタンが画像を含む要素の右端を越える）内側のまま**とする（4.91.0）。本文の幅に縮めた、縦に短い横長の画像では本文の中でも収まらないが、外側に出すと本文ペインが横にはみ出す（UI-050）。親がインラインの要素（画像を囲むリンク）なら余地を測れないため、内側のまま。
- 図は `.mermaid-rendered` / `.plantuml-rendered` の要素そのものに `media-frame` のクラスを足す。ボタンはその外側の `.code-block` に置く（上記）。
- **`media-frame` は「原寸表示で横にスクロールする器」だけに付け、ボタンをその中に置かない。** スクロールする器の中の絶対配置は内容と一緒に流れる（IMP-202 の検索バーと同じ事情）。**ボタンは必ずスクロールしない親（図は `.code-block`、画像は `.media-image`）に置く**（DSP-124）。
- ボタンは `data-tip`（`S.tipActualSize` / `S.tipExpand` / `S.tipSavePng`）と同じ文字列の `aria-label` を持つ（IMP-247, IMP-295）。**アイコンは `icon-actual-size` / `icon-expand` / `icon-download`**（IMP-203。PNG 保存は 4.116.0）。
- **ボタンのクリックは `preventDefault()` と `stopPropagation()` を行う。** 画像がリンクに囲まれていても遷移させない（UI-053, IMP-223）。

**「縮小表示中」の判定**（FR-120）

```js
export function naturalSize(target)  // img は、画面に置いていない画像で測った大きさ（下記。固有の大きさを持たない画像も下記）。svg は下記
function isReduced(target)           // naturalSize(target).width > target.getBoundingClientRect().width + 0.5
```

- **SVG の本来の幅と高さ**は、`width` / `height` 属性が px の数値（単位の無い数値を含む）ならその値、そうでなければ `viewBox` の幅と高さとする。Mermaid は `width="100%"` と `style="max-width: <幅>px"` を出し、PlantUML は `width` を px で出す。**`getBBox` を使わない**——描画の内容の外接矩形であり、図の大きさではない。
- **画像（`img`）の本来の大きさは、画面に置いていない画像で測る**（4.138.0。[BUG-070](../bugs/2026-12-14-bug-070-svg-image-natural-size-webkitgtk.md)）。**L1 の WebKitGTK は、縮めて出した SVG の画像の `naturalWidth` / `naturalHeight` に、表示中の大きさを返す**（2.52.6。W1 と、L1 の PNG は本来の大きさ）。そのまま使うと、縮小表示中とみなされずにボタンが出ず、拡大画面の `1:1` も表示中の大きさになる（4.137.0 までの形）。画像を包むときに `new Image()` に同じ画像（`currentSrc`。`<picture>` の中では選ばれた画像。4.171.0）を読ませ、その `naturalWidth` / `naturalHeight` を要素ごとに控える（`WeakMap`。同じ要素の本来の大きさは変わらない。**`<picture>` の選び直しでだけ変わるので、控え直す**）。**SVG かどうかで分けない**（URL の形では見分けられず、ほかの画像でも同じ値になる）。読んだばかりの同じ URL なので `complete` がすぐに真になり、もう一度通信はしない。真でなければ `decode()` を待ってから控え、ボタンを決め直す（待つ間は本文の画像の値を使う）。**ステータス領域の寸法（下記）にも、この値を使う**（4.142.0。4.138.0 は「縮む前に読むので正しい」として変えないとしていたが、L1 では読む時点で縮んだ大きさになることがあり、1600 × 300 の SVG のファイルで `916 × 171 px` と出た）。WaveDrom の図（`width` / `height` 属性。上記）は変えない。
- **固有の大きさを持たない img は、本文で描いている大きさ（`getBoundingClientRect`）を本来の大きさとみなす**（4.76.0）。**「固有の大きさを持たない」の見分けは、上の「ボタンの組み立て」の `is-fluid` と同じ判定とする**（`naturalWidth` が 0 か、器の中で幅 0 に縮んだもの）。`naturalWidth` / `naturalHeight` のまま使うと、画像ファイル（拡大画面のボタンを常に出す。FR-027）を拡大画面で開いたとき、中身の大きさが 0 になる（DSP-173）。**`naturalWidth` が 0 かどうかだけで見分けない**——Chromium（W1）は大きさを持たない SVG にも 300 を返し、拡大画面の `1:1` と `Fit` の基準が 300 × 150 になる（ステータス領域の寸法と同じ理由。下記。IMP-253）。4.105.0 で改めた（それまでは「img の `naturalWidth` が 0 なら」としていた。[BUG-038](../bugs/2026-11-30-bug-038-expand-nosize-svg.md)）。
- 判定は次の契機でやり直す（`requestAnimationFrame` で 1 フレームにまとめる。NFR-012）。**決めずに残した大きさを持たない画像の見分けと、小さい画像のボタンの置き場所も、同じ契機でやり直す**（4.91.0）。
  - `#markdown` の幅の変化（`ResizeObserver`。ウィンドウとペインの幅。FR-120）
  - 画像の `load`、図の描画の完了（`onDiagramSettled`）
  - `<details>` の `toggle`（閉じた中の要素は幅を持たないことがある）
- **拡大画面へ移している対象（`.media-frame` の中に無い対象）は判定し直さない**（IMP-253）。拡大画面での大きさで決めると、閉じたときにフォーカスを戻すボタンが隠れうる。
- ボタンの表示は `hidden` 属性で切り替える（IMP-202）。**原寸表示のボタン**は「縮小表示中 **または** 原寸表示中」に出し、**拡大画面のボタン**は図なら常に、画像なら原寸表示のボタンと同じ条件で出す（FR-120 の表）。**画像ファイル（`state.doc.kind === 'image'`）の画像は、読み込みに成功していれば拡大画面のボタンを常に出す**（FR-027。4.75.0）。**判断は `state.doc.kind` で行い、`.image-file` の有無で行わない**（IMP-128）。
- **画像ファイルの画像が読み込まれたら、`status.js` に本来の寸法（上の `naturalSize`。4.142.0）を渡し、ステータス領域の右端に出す**（UI-060, DSP-150。4.75.0。`status.js` の `setImageSize(width, height)`。**寸法はどの文書のものかと一緒に持ち**、文書を差し替えると残らない）。**固有の大きさを持たない SVG**（上の見分けで `is-fluid` にしたもの。**`naturalWidth` が 0 かどうかでは決めない**——Chromium は 300 と返し、W1 で `300 × 150 px` が出る。4.91.0。BUG-029）と、読み込みに失敗した画像（IMP-226）では寸法を出さない（大きさだけ）。
- **編集モードの間は、コードブロックと図に編集のボタン（`media-btn-edit`）も置く**（UI-053。IMP-264）。図では `.media-actions` の先頭（左端）に入れ、コードブロックでは `.media-actions` を作って編集のボタンだけを入れる。**付けるのも外すのも IMP-264 が行う**（このモジュールは場所を用意するだけにする）。**図の器は、IMP-264 が先に作っていればそれを使い**（同じ `data-media-key`。描画を待つ間と描けなかった図にも編集のボタンを置くため）、PNG 保存（4.116.0）・原寸表示・拡大画面のボタンを編集のボタンの右に足す（4.76.0）。

**原寸表示**（FR-121）

- `media-frame` に `is-actual` のクラスを付け、CSS カスタムプロパティ `--media-natural-width` に本来の幅（px）を入れる。**幅と横スクロールは CSS が与える**（DSP-124）。`style.width` を直接書かない。
- **Mermaid の SVG はインラインの `max-width` を持つ。** 原寸表示では CSS 側で `max-width: none` を効かせる必要があるため、原寸表示に入るときにインラインの `max-width` を控えて外し、縮小表示へ戻るときに戻す。**控えずに消すと、縮小表示へ戻したときに図が本文幅を超える。**
- ボタンの `aria-pressed` を状態に合わせる。
- **切り替えの前後で、押したボタンの画面上の位置を保つ**（DSP-350）。切り替えは要素の高さを変え、後ろの本文を押し下げる。切り替える前にボタンの `getBoundingClientRect().top` を控え、切り替えた後の差を `#viewer.scrollTop` に足す。
- **倍率（IMP-242）には触れない。** 本来の幅は論理ピクセルであり、`--zoom` の影響を受けない（DSP-021, FR-121）。

**状態の引き継ぎ**（FR-121, DSP-352）

- 状態は `Map<鍵, true>`（原寸表示中の鍵の集合）としてモジュール変数に持つ（IMP-210）。
- `captureMedia` はその集合と**当て直しを待つ鍵の集合（下記）を合わせた**写しを返す。図の描画を待つ間に次の再描画が来た（外部エディタで保存を繰り返した。UC-03）とき、まだ当て直していない原寸表示を落とさないためである。`restoreMedia(snapshot)` は、写しを**当て直しを待つ鍵の集合**としてモジュール変数に置き、原寸表示中の集合を空にする。以後、対象が準備できた時点（画像は包んだ時点、図は `onDiagramSettled`）で、鍵が待つ集合にあれば原寸表示にして、待つ集合から原寸表示中の集合へ移す。**`onDiagramSettled(block)` は控えを引数に取らない**ため、控えはこのモジュールの中に持つ。
- **待つ集合に残った鍵は捨てる。** 図の鍵は `onAllDiagramsSettled` を受けた時点で、画像の鍵は `numberImages` の数以上の番号のものを、読み込みに失敗した画像の鍵は `onImageBroken` の時点で捨てる。**手順 5a（`numberImages`）と 6（`onImageBroken`）は 6b（`restoreMedia`）より前に来る**ため、`restoreMedia` は置いた写しから、その時点の画像の数以上の番号と、既に読み込みに失敗した番号の鍵を捨てる。**残したままにすると、次の再描画で数が戻ったときに、利用者が戻していない原寸表示が当たる。** **例外: `GitHub view`（`state.gitHubView`）の間の Markdown の文書では、`plantuml:` と `wavedrom:` の鍵を捨てない**（描いていないだけで、切れば描く。切って描き終えたときに当て直す。IMP-230, IMP-269。4.131.0）。
- **文書の切り替え（`doc.sameDocument` が偽）と状態画面への移行では集合を空にする**（IMP-250 の `leaveDocument` が `clearMedia()` を呼ぶ。IMP-220 の手順 0a からも `leaveDocument` を通る）。
- **テーマの切り替え（IMP-243）で図が描き直されたときも `onDiagramSettled` を通り、原寸表示を当て直す**（FR-121, DSP-370）。

**生 HTML の `img` の `align` のうち、文字との縦の位置の値（`top`・`middle`・`bottom`・`baseline`・`texttop`・`absmiddle`・`abscenter`・`absbottom`・`center`）は、包む前の `img` の計算後の `vertical-align` を器へ写す**（4.160.0。[BUG-085](../bugs/2026-12-19-bug-085-raw-html-attributes.md)。包むと `img` の縦の位置は器の中に閉じ、本文の行に効かない）。値の読み替えは描画エンジンの規則のまま使う（エンジンごとの既定を写すだけで、自前で表を持たない。写すのは `align` があるときだけ）。**写した器には印（`is-align-inline`）を付け、中の `img` をブロックにして、器の高さを画像の高さと同じにする**（DSP-121。4.166.0。[BUG-096](../bugs/2026-12-19-bug-096-inline-image-vertical-position.md)）——器が 1 行分の高さを持つと、画像ではなく器の中央が文字にそろい、小さい画像ほど下にずれる。**器に包む前と後で、画像の位置・大きさ・まわりの高さが変わらない**ことが、どの並べ方でも成り立つようにする（DSP-124）。`hspace` の左右の余白は `img` に付いたまま器の幅に入る。

**4.186.0 で足したもの**

- **`Show code` のボタン**（FR-124, UI-053）: `<button class="media-btn media-btn-code">` を、`.media-actions` の右端（「拡大画面」の右、コピーの左）に置く。**描けた図にだけ**付け（PNG 保存のボタンと同じ条件。PlantUML のエラー図を含む）、`GitHub view` の間は Mermaid にだけ付ける（ほかの種類は描かれていないので、条件は同じになる）。押したら `codeview.js` の `toggleCodeView(key, block, button)`（IMP-257）を呼ぶ。描き直しの間（`is-redrawing`）は、PNG 保存のボタンと同じく押しても何もしない。
- コードの表示の間は、「PNG 保存」「原寸表示」「拡大画面」に `hidden` を付ける。「編集」とこのボタンは残す。**隠す前に、隠すボタンにフォーカスがあれば、このボタンへ移す**（IMP-202）。
- **コードの表示の図は、「縮小表示中」を判定し直さない**（図の幅が 0 になるため）。戻したときに 1 度判定する。
- 表の `Expand` のボタンは `tablebutton.js`（IMP-259）が受け持つ。
- **表の拡大画面へ移した表の中の画像も、読み終えたら本文と同じに包む**（4.195.0。`#expand-view` の中かではなく、図と画像の舞台の `.expand-content` の中かで見分ける。IMP-226 も同じ）。移している間、そのボタンは出さない（DSP-176）。

### IMP-229: 表の表示上の並べ替え **SHOULD**

> [!NOTE]
> **編集欄が開いている間は、並べ替えのボタンを押しても並べ替えない**（FR-140 の表の「拒む」。4.74.0）。押したら IMP-264 の `refuseIfEditing()` を呼び、警告を出して戻る。並べ替えは行を動かし、開いているセルの編集欄の位置が変わるためである。

FR-130 / UI-054 / DSP-125 を実装する。

```js
// js/tablesort.js
export function initTableSort(deps)             // { closeSearch }
export function attachSortButtons(root)        // renderDocument の手順 6c
export function captureSort()                   // 手順 0a
export function restoreSort(snapshot, trigger)  // 手順 6c。trigger は DocumentDTO.trigger
export function clearSort()                     // 状態を空にする。IMP-250 の leaveDocument が呼ぶ
export function suspendSort(on)                 // GitHub view の入・切（IMP-269。4.131.0）。真なら行を元の順に戻し、偽なら控えた状態で並べ直す
export function compareCells(a, b)              // 比較。純粋な関数（下記）
export function parseNumber(text)               // 数値として解釈できれば数、できなければ null
```

**対象**

- **`table[data-ref]` のうち、IMP-260 の `isOwnRef(table, 'table')` が真のもの**だけとする（IMP-120）。**鍵をこのモジュールで読まない。****生 HTML の `<table>` は目印を持たないか、鍵が合わない**（FR-130）。
- `tbody` の行が 2 行以上ある表に限る。
- 各 `thead th` の末尾に `<button class="sort-btn" type="button">` を置く。`data-tip` と `aria-label` は `S.tipSort`（IMP-247, IMP-295）。**アイコンは状態に応じて `icon-sort` / `icon-sort-asc` / `icon-sort-desc`**（IMP-203）。
- 並べ替えている列の `th` に `aria-sort="ascending"` / `"descending"` を付け、それ以外からは外す（IMP-295）。
- **行の元の順は、`attachSortButtons` が並べ替える前の各 `tr` に振る番号（`data-sort-row`。0 起点）で持つ。** 描画した直後の DOM の並びはソースの順である。DOM の並びは並べ替えで変わるため、元の順を DOM から読み直さない。**先頭のセルの `data-ref` に頼らない**——縦棒だけの行はセルがすべて補われ、`data-ref` を持たない（IMP-120）。

**操作**（FR-130）

- ボタンを押すと、その列で **昇順 → 降順 → 元の順** を巡回する。別の列のボタンでは、その列の昇順から始める。
- **`GitHub view`（FR-072）の間は、行を元の順（`data-sort-row`）に戻して見せ、状態（列と向き）は控えたままにする**（`suspendSort(true)`。FR-130。4.131.0）。ボタンは CSS で隠す（DSP-024）——付けたまま残すので、切ったときに作り直さない。`aria-sort` は外す。**この間の再描画（手順 6c の `restoreSort`）は、状態を引き継ぐが行は並べ直さない**（`state.gitHubView` を見る）。切ったら（`suspendSort(false)`）、控えた状態で並べ直す——編集モードの書き込みの直後に「並べ直さない」とした行の並びは、この往復で失われ、並べ直される（FR-130 の例外。4.132.0 で要求に書き写した）。
- 並べ替えは `tbody` の `tr` を並べ直すだけで行う（`appendChild` で付け替える）。**セルの中身を作り直さない**（ボタン・`<mark>`・図のボタンが消える）。
- **並べ替える前に `deps.closeSearch()` を呼ぶ**（FR-080。ヒットの順序が本文と食い違う）。続けて `holdTable(表)` を呼ぶ（IMP-267。4.196.0）。
- **並べ替えたら、行番号の置き直しを頼む**（IMP-267 の `requestLineNumbers()`。FR-028。4.116.0）。行は高さを変えずに入れ替わるため、本文の大きさの変化（`ResizeObserver`）では気づけない。番号は `tr` の目印に付いており、行と一緒に動く（FR-028 の「表を並べ替えたら、行の番号も行と一緒に動く」）。

**比較**（FR-130）

- 比べる文字列はセルの `textContent` を前後の空白を除いたものとする。**自前で足した要素（`.sort-btn` / `.media-actions`）はテキストを持たない**ため、そのまま `textContent` を使ってよい。
- `parseNumber(text)`: 前後の空白を除き、`,` をすべて除き、末尾の `%` を 1 つ除いた結果が `^[+-]?(\d+(\.\d*)?|\.\d+)$` に一致すれば `Number(...)`、しなければ `null`。
- `compareCells(a, b)` は次の順で決める。**昇順の比較だけを定義し、降順はその符号を反転する。ただし空のセルは反転の対象にしない。**
  1. どちらかが空文字なら、空のほうを後ろにする（**昇順・降順とも**。FR-130）
  2. 両方が数なら数で比べる
  3. 片方だけが数なら、数を先にする
  4. どちらも数でなければ、`Intl.Collator(undefined, { numeric: true, sensitivity: 'base' })` で比べる（大文字小文字を区別せず、数字の並びを数値の大小で比べる。`item2` < `item10`）
- **向きは呼び出し側が扱う。** `compareCells(a, b)` は昇順の値を返す。降順では、**どちらのセルも空でないときだけ**符号を反転し、どちらかが空なら `compareCells` の値をそのまま使う（空のセルを末尾に置く。FR-130 の「逆順の例外」）。**引数に向きを足さない**——描画スモーク（UT-814）は昇順の値を見る。
- **安定な並べ替えにする**（`Array.prototype.sort` は安定であることが保証されている）。比較が等しい行は元の順を保つ。

**状態の引き継ぎ**（FR-130, DSP-352）

- 状態は表の番号（`table:<t>` の `t`）ごとに `{ col, dir, cols, order }` をモジュール変数に持つ。`cols` は列数、`order` は現在の行の並び（元の行番号の配列）。
- **表の番号は目印の番号を読まずに求める。** 鍵の合う表（`isOwnRef(table, 'table')`）を DOM の順に並べたときの位置（0 起点）とする。Go 側は GFM の表に描画される順（DOM の順。脚注の中のものは末尾。BUG-027）で番号を振る（IMP-120）ため、両者は一致する。**鍵を読むのは `refs.js` だけである**（IMP-260）。行が 2 行未満の表も番号には数える。
- `restoreSort(snapshot, trigger)` は、同じ番号の表があり、**列数が同じで、行が 2 行以上ある**ときだけ当て直す。そうでなければその表の状態を捨てる。

| `trigger` | 当て直し方 |
| --- | --- |
| `edit`（編集モードの書き込みの直後（IMP-195）と、本文の行番号が動いたコメントの書き込みの直後（IMP-199。4.170.0）） | **`order` のとおりに行を並べる。並べ直さない。** `col` / `dir` とボタンの表示は保つ。**行の数が変わっていないことを確かめ、変わっていれば並べ直す** |
| それ以外（`watch` / `reload` / `open`） | `col` / `dir` で並べ直す |

- **文書の切り替え（`doc.sameDocument` が偽）と状態画面への移行では状態を空にする**（IMP-250 の `leaveDocument` が `clearSort()` を呼ぶ。IMP-220 の手順 0a からも `leaveDocument` を通る）。
- **`edit` で並べ直さないため、基準の列を直した行は並べ替えの順から外れうる**（FR-130）。次にボタンを押したときに巡回の次の段へ進み、その段の順で並べ直す。

- **表の拡大画面（IMP-259）へ移した表でも、並べ替えのボタンはそのまま働く**（4.186.0。FR-126, FR-130）。リスナをボタンか表に置き、`#markdown` への委譲にしない。並べ替えの後の行番号の置き直しと検索の取り直しは、表が本文へ戻ってから行う（移している間は頼まれても何もしない）。

## 12.4 遅延ロード（IMP-230 系）

### IMP-230: Mermaid・KaTeX・PlantUML・WaveDrom **MUST**

AR-021 / MD-061 / MD-082 / MD-085 / MD-090 / NFR-013 を実装する。

```js
// js/lazy.js
export async function ensureMermaid()  // 未読込なら import() で読み、初期化（4.168.0。IMP-231）
export async function ensureKaTeX()    // 未読込なら <script> と <link> を挿入
export async function drawDiagrams(root, needsMermaid, gen)  // IMP-220 の手順 8。Mermaid（needsMermaid のとき）と PlantUML と WaveDrom（どちらも条件なし。IMP-233, IMP-234）を描き、すべてを出し終えたら onAllDiagramsSettled（WaveDrom は 4.131.0）
export async function redrawDiagrams(root, gen)              // IMP-243 のテーマの切り替えと IMP-264 の編集欄の取り消し。知らせは drawDiagrams と同じ
export async function drawMermaid(root, gen)    // Mermaid だけを描く（IMP-231）。gen を省くと自分で世代を進める（描画スモーク）
export async function redrawMermaid(root, gen)  // Mermaid だけを描き直す（IMP-231）
export async function switchDiagramView(root, needsMermaid, gen) // GitHub view の切り替えで図を合わせる（IMP-269。4.131.0）
export async function switchDiagramStyle(root, kinds, gen)       // 図の見た目の設定が変わった種類だけを描き直す（IMP-256。4.169.0）
export function drawMath(root)                  // 数式を描く（IMP-232）。手順 8 で、doc.needsKaTeX か、手順 1c が数式を作ったとき（4.219.0）に呼ぶ
export async function renderMermaidImage(source, theme) // 図の PNG 保存のための描き直し（IMP-231, IMP-255。4.116.0）。SVG の文字列を返す

// 再 export（IMP-200。呼び出し側は lazy.js だけを import する）
export { drawPlantUML, redrawPlantUML } from "./puml.js";                          // IMP-233
export { ensurePlantUML, renderPlantUMLImage } from "./pumlengine.js";            // IMP-233（renderPlantUMLImage は 4.116.0。IMP-255。置き場所は 4.175.0）
export { ensureWaveDrom, drawWaveDrom, redrawWaveDrom, renderWaveDromImage } from "./wave.js";   // IMP-234（4.131.0）
export { sourceElement as plantUMLSource } from "./puml.js";               // 原文の pre を作り直す（IMP-269。4.131.0）
export { sourceElement as waveDromSource } from "./wave.js";               // 同上
export { startDrawing } from "./drawing.js";                               // 描画の世代（下記）
```

（4.105.0 で実物に合わせて `drawMermaid` / `redrawMermaid` / `drawMath` と再 export を足し、`ensurePlantUML` の置き場所を `puml.js` にした。それまではこの 3 つが無く、`ensurePlantUML` を `lazy.js` の関数として書いていた。）

- 読み込みは `frontend/vendor/` 配下への相対パスで行う。外部 URL を参照しない（AR-020）。
- 一度読み込んだら `state.lazy` に記録し、以降は再読み込みしない（AR-021）。
- **読み込み中の資産は、その読み込みを待つ。** `drawing.js` の `loadScript` / `loadStyle` は同じ `src` / `href` の約束を共有し、要素を 1 度だけ挿す。文書の描画とテーマの切り替えによる描き直し（IMP-231, IMP-233）が読み込みの途中で重なっても、**同じ資産を 2 度実行しない**（`viz-global.js` の Graphviz を含む。IMP-233）。**読み込めなかった（`error` になった）約束は忘れ、次の文書の描画（`F5` を含む）で読み直す**——`error` になった `<script>` は実行されていない（テーマの切り替えは、描けなかった図を描き直さない。IMP-231）。
- **Mermaid と KaTeX は、`doc.needsMermaid` / `doc.needsKaTeX` が false の文書では呼び出さない（`GitHub view` の間だけ数式にするもの（IMP-269。4.219.0）があれば、KaTeX は呼ぶ）。PlantUML は `doc.needsPlantUML` を条件にせずに呼び、描くもの（鍵の合う、取り込み指令で拒まれていないブロック）が無ければ資産を読まずに戻る**（取り込み指令で拒んだブロックの理由を出すため。IMP-233）。**WaveDrom も、`doc.needsWaveDrom` を条件にせずに呼び、描くものが無ければ資産を読まずに戻る**（IMP-220 の手順 8。4.131.0）。**この呼び分けと早期の戻りが NFR-013 の実体である。**（4.105.0 で IMP-233 に合わせた。それまでは 3 つとも「false の文書では呼び出さない」と書いていた。）
- **`ensurePlantUML()` は読み込む順序を守る**。`viz-global.js` を先に、`plantuml.js` を後にする（AR-020, IMP-233）。**前者の読み込みに失敗したら、後者を読まないで false を返す。** Graphviz 不在のまま描こうとすると処理系ごと止まる（IMP-233 の 4）。
- 読み込みと描画は本文の表示をブロックしない。`renderDocument` の完了後に非同期で実行する（NFR-012）。
- **図の描画が 1 つ終わるたびに、成功・失敗・描画しなかったのいずれでも `media.js` の `onDiagramSettled(block)` を呼ぶ**（IMP-228）。テーマの切り替えによる描き直し（IMP-231, IMP-233）でも呼ぶ。**失敗のときにも呼ぶ**のは、拡大画面の差し替え（IMP-253）が「その図はもう来ない」ことを知って閉じる判断をするためである（FR-120 の「描画が終わってから判断する」）。
- **資産の読み込みに失敗して図を 1 つも描かない場合も、対象のブロックそれぞれについて呼ぶ。**
- **図を 1 つ描き終えたら（成功・失敗とも）、`search.js` の `syncHits(block)` も呼ぶ**（IMP-241。4.69.0）。**PlantUML は描き終えるまで原文を出しておく**（IMP-233）ため、描いている間は原文の中のヒットがそのまま残り、呼ぶのは描き終えたときだけでよい。数式は `drawMath` が描き終えた要素ごとに呼ぶ（IMP-232）。（4.105.0 で 4.96.0 の IMP-233 に合わせた。それまでは「PlantUML は描き始めに原文を器へ置き換えるため、そこでも呼ぶ」としていた。）
- **その文書の Mermaid・PlantUML・WaveDrom（4.131.0）の知らせをすべて出し終えたら、`media.js` の `onAllDiagramsSettled()` を 1 度だけ呼ぶ**（`drawDiagrams` / `redrawDiagrams` がすべての描画を待ってから、世代が今のときだけ呼ぶ。3 種類は並行して描くため、1 つの関数の中では「すべてを出し終えた」が分からない）。 図を含まない文書でも、描画を起動しない代わりに呼ぶ（拡大画面が画像を開いていた場合の判断に要る。IMP-253）。
- **`GitHub view`（FR-072）の間は、Markdown の文書（`state.doc.kind === 'markdown'`）の PlantUML と WaveDrom のブロックを描かず、資産も読まず、理由も出さない**（IMP-269。4.131.0）。描く関数の入口で `state.gitHubView` を見て戻る。**戻るときも、テーマの描き直しで固定した高さ（`is-redrawing`。DSP-370）は解く**——描き直しの途中に `GitHub view` を入れると、固定を解く「次の描画」が描かずに戻るため、図の高さの空白が残り、原文が見えなかった（4.149.0。P55 の独立したレビュー）。**そのブロックの `onDiagramSettled` は呼ばない**——「描けなかった」と知らせると、`media.js` が原寸表示の控えと図のボタンを捨て、切ったときに戻らない（FR-072）。**`onAllDiagramsSettled` も、`GitHub view` の間の Markdown の文書では、待つ集合に残った `plantuml:` と `wavedrom:` の鍵を捨てない**（切って描き終えたときに当て直す。IMP-228）。拡大画面が待ち続けることは無い（この間、これらの図は拡大画面で開けない）。PlantUML ファイルと WaveDrom ファイルでは描く。
- **`GitHub view` の切り替えで図を合わせるのは、`lazy.js` の `switchDiagramView(root, needsMermaid, gen = startDrawing())` の 1 つとする**（IMP-269。4.131.0）。同じ世代で `redrawMermaid`（`needsMermaid` のとき）・`drawPlantUML`・`drawWaveDrom` を並行して呼び、すべてを待ってから `onAllDiagramsSettled` を 1 度だけ呼ぶ。入れるときは後の 2 つが何も描かずに戻り、切るときは原文の `pre` が残っているもの（まだ描いていないもの・テーマが変わって捨てたもの）だけを描く。**別々に呼ばない**——世代を省くと後の呼び出しが先の描画を止め、知らせが欠ける。
- **図の見た目の設定が変わったときは、`switchDiagramStyle(root, kinds, gen = startDrawing())` を呼ぶ**（FR-073。4.169.0）。`kinds`（`mermaid` / `plantuml` / `wavedrom`）に入っている種類は描き直し（`redraw…`。高さの固定もテーマの切り替えと同じ）、**ほかの種類は、まだ描いていないものだけを続けて描く**（世代が進んで止まった分）。重い PlantUML の図を、Mermaid の設定を変えただけで描き直さないためである。どれも同じ世代で並行して呼び、すべてを待ってから `onAllDiagramsSettled` を 1 度だけ呼ぶ。
- **描画するのは鍵の合う図のブロックだけとする**（IMP-260 の `isOwnRef(block, 'mermaid')` / `isOwnRef(block, 'plantuml')` / `isOwnRef(block, 'wavedrom')`）。描く原文は `ownSource(block)` から取り、**`data-source` を直接読まない。** 生 HTML で書いた `<div class="code-block" data-plantuml data-source="…">` は、Go 側の取り込み指令の検査（IMP-119, MD-084）を通っていない。鍵を見ないと、**検査を通らない PlantUML が処理系へ渡り、PlantUML を含まない文書でも資産を読む**（NFR-013, NFR-030。[BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。**鍵の合わないブロックは HTML のまま残し、知らせも出さない。**
- **描画には世代の番号を付ける。** **世代は `drawing.js` が持ち、描画を始める側が `startDrawing()` を 1 回だけ呼んで番号を 1 増やす**——文書の描画（IMP-220 の手順 8。`viewer.js`）と、テーマの切り替えによる描き直し（`theme.js`）と、図の見た目の変更による描き直し（`switchDiagramStyle`。IMP-256。4.169.0）と、編集欄を取り消したときの、いまのテーマでの描き直し（IMP-264。`codeedit.js` は番号を省いて `redrawDiagrams` を呼び、`redrawDiagrams` の既定の引数で 1 回だけ進んで、3 種類の図に同じ番号が渡る）と、`GitHub view` の切り替え（`switchDiagramView`。上の項目。4.131.0）である（4.105.0 で 3 つ目を書き足した）。**返った番号を Mermaid・PlantUML・WaveDrom の描く関数のすべてに渡し、描く関数ごとに世代を進めない。** 手順 8 はどれも待たずに並べて起動するため、描く関数ごとに進めると、後から始めた側が先に始めた側の描画を止めてしまう（4.67.0。描く関数は、番号を省くと自分で世代を進める——描画スモークが単独で呼ぶため）。描く関数は、図を 1 つ描き終えるたびに、渡された番号が今の番号と同じかを確かめる。**違えば（その間に再描画か描き直しが始まった）、残りの図を描かず、`onDiagramSettled` も `onAllDiagramsSettled` も呼ばない。** PlantUML は 1 枚に数秒かかりうるため、外部エディタで保存を繰り返すと、前の描画の知らせが新しい描画の後に届く。区別しないと、**新しい描画の拡大画面を誤って閉じたり、DOM から外れた古い要素へ差し替えたりする**（FR-122, UC-03）。

> [!IMPORTANT]
> **同梱資産は、こちらが渡した要素の外にも書くことがある。** 描画対象の id を渡す形（IMP-233 の 2）は
> 「そこにしか書かない」ことを意味しない。**資産はページ全体を見ており、DOM の id はページと資産で
> 共有された名前空間である。**
>
> 実際に `plantuml.js` は `document.getElementById('status')` を決め打ちで書き換えており、
> **`index.html` の `<footer id="status">` を壊していた**（[調査報告](../bugs/2026-09-05-bug-006-status-id-collision.md)）。
> Mermaid 12 までにも同じ形の決め打ち（`cy`）があった（13.0.0 には無い。4.168.0）。
>
> **自前の id は、同梱資産が決め打ちする id と重ならないようにする**（IMP-202）。
> 資産を更新したときの検査は [BR-043](06-build-release.md) が定める。
>
> **文書の id も同じ名前空間にある。** 見出し・脚注・生 HTML の `id` は `user-content-` で始まり（AR-053）、
> **資産の決め打ち（`status`。Mermaid 12 までは `cy` も）とも画面の id とも重ならない。** 4.43.0 より前は見出しの id が
> スラッグそのものであり、**`# Status` という見出しが `plantuml.js` のログで書き換わっていた**
> （[BUG-011](../bugs/2026-09-14-bug-011-document-id-collision.md)）。

**コードの表示（IMP-257）との関係**（4.186.0）

- コードの表示で出す原文の `pre` は、`GitHub view`（IMP-269）と同じく、`drawing.js` の `sourcePre` で作り直す。**隠した `pre` を本文の DOM に残さない**——検索・コメントの索引が、隠れた文字を二重に数える。
- **コードの表示の間に描き直し（テーマ・図の見た目）が来たら、隠れている器の中で描き直す**（FR-124）。隠した器でも、Mermaid 13 と PlantUML は同じ図を描く（ラベルの幅は `body` の直下で測る。IMP-231。PlantUML は元から隠した器へ描いている。IMP-233）。高さの固定（`holdHeight`）は、コードの表示のブロックには掛けない。描けなかったときは、コードの表示をやめ、今までの失敗の見せ方にする（ボタンも外す）。

### IMP-231: Mermaid の初期化 **MUST**

```js
// js/lazy.js（4.168.0。Mermaid 13）。本文の描画・テーマの描き直し・GitHub view の切り替え・PNG 保存のための描き直しが使う
function mermaidConfig(theme, gitHubView) {
  const dark = theme === "dark";
  const common = {
    startOnLoad: false,
    securityLevel: "strict",         // MD-081
    htmlLabels: true,                // ラベルの HTML を描く（MD-080）。13 の既定は false で、HTML が文字のまま出る
    output: { cssVariables: false }, // 色を決まった値で書かせる（下記）
  };
  if (!gitHubView) return { ...common, theme: dark ? "dark" : "default" }; // Mermaid の既定のテーマ（MD-080, DSP-270）
  return { ...common, ...GITHUB_DIAGRAM, theme: dark ? "classic-dark" : "classic",
           themeVariables: { ...GITHUB_DIAGRAM.themeVariables, ...(dark ? GITHUB_DARK : GITHUB_LIGHT) } };
}
```

- **設定の組み立て（上の `mermaidConfig` と、下の `GITHUB_DIAGRAM` ほかの値）は、4.169.0 で `mermaidstyle.js`（IMP-235）へ移す。** 上のコードは、図の見た目の設定が `Default`（色なし）のときと `GitHub view` のときの中身であり、値は変えない。ほかの見た目の設定は IMP-235 が定める。
- **資産は ES モジュールで、`import()` で読む**（4.168.0。AR-021）。`lazy.js` からの相対の `../vendor/mermaid/mermaid-max.esm.min.mjs` を動的に読み、既定の export を使う（`window.mermaid` は使わない）。本体は、描く図の種類に要る `chunks/` のファイルを自分で読む。**読み込めなければ、これまでと同じく原文を残して理由を添え、次の文書の描画で読み直す**（FR-023。`import()` は、失敗したファイルを次に呼んだときに取り直す。W1 で確かめた）。
- **既定の表示では、見た目に関わる設定を渡さない**（MD-080。4.168.0。利用者の判断。**図の見た目の設定が `Default` で色を選んでいないとき**。4.169.0）。渡すのはテーマの名前だけで、書体・線の形（13 の既定は、角の丸い折れ線）・余白・影は Mermaid の既定のままにする。**テーマの名前は、既定と同じ `default` でも書く**——Light と Dark の対が見て分かるようにする。`initialize` は、呼ぶたびに前の設定をすべて置き換える（13.0.0 で確かめた。`GitHub view` から戻しても、前の設定は残らない）。
- **`output: { cssVariables: false }` を外さない**。13 の既定では、SVG の中の色が `var(--mermaid-…, 既定値)` と `color-mix()` で書かれる。決まった値で書かせるのは、PNG 保存（SVG を画面の外で画像に読む。IMP-255）と、描画スモークが色を比べるため（UT-816）。
- **`GitHub view`（FR-072）で違うのは、上のテーマと `GITHUB_DIAGRAM` と、次の 3 つだけとする**（MD-080, DSP-024。4.131.0。4.168.0 で Mermaid 13 に合わせて書き直した）。**`GitHub view` が効くのは Markdown の文書と Mermaid ファイルの両方**である（FR-072）。
  1. **ラベルのタグを GitHub の許可リストで絞る**（`js/ghlabels.js`。4.160.0。[BUG-091](../bugs/2026-12-19-bug-091-github-view-mermaid-page.md)）: **ラベルを差し込んだ直後**（下の `bindFunctions` の後）に、`foreignObject` の中の HTML の要素のうち、GitHub の図のページが描いた後に通す許可リスト（`a` `b` `blockquote` `br` `dd` `div` `dl` `dt` `em` `h1`〜`h6` `hr` `i` `li` `ul` `ol` `p` `pre` `span` `strike` `strong` `table` `tbody` `td` `tfoot` `th` `thead` `tr`）に無いものを外し、中身を残す（`img` は消える）。**要素を減らすだけで、属性を足さず、文字を変えない**。PNG 保存の描き直しも同じにする
  2. **線のラベルの箱の枠を外す**（4.168.0）: 13 は線のラベルの箱に 1px の枠を描き、設定では消せない。GitHub（12）には無いため、`.edgeLabel > rect` の `stroke` を `none` にする。既定の表示では 13 のまま枠を出す
  3. **図の枠の最小の高さ**: 描いた図の器を最低 180px にし、図を左右の中央・上寄せにする（`github.css`。DSP-270）。**Markdown の文書の中だけで、Mermaid ファイルの図には当てない**（FR-072, IMP-269, DSP-024。4.171.0 で書き分けた）

```js
// GitHub の図（Mermaid 12 の neo）に寄せる値。DSP-024 の表と対で直す（4.168.0。12.4.1 の neo と並べて測って決めた）
const GITHUB_DIAGRAM = {
  fontFamily: '"trebuchet ms", verdana, arial, sans-serif', // 12 の既定の書体。13 の既定は Arimo・Arial
  flowchart: { diagramPadding: 48, curve: "basis" },
  sequence: { diagramMarginY: 40, height: 80 },
  er: { diagramPadding: 8, entityPadding: 9.4 },
  gantt: { useWidth: 1200 },
  pie: { useWidth: 1200 },
  themeVariables: { /* 矢じり（arrowhead*・circleArrowhead*・crossArrowhead*）、ノードの形ごとの余白（*Padding*・hexagonSlant・
                       doubleCircleGap・circleMinDiameter）、actorRadius: 6、dropShadow（右へ 1px・下へ 2px・ぼかし 2px の rgb(185 185 185)） */ },
};
const GITHUB_LIGHT = { edgeLabelBackground: "rgba(232, 232, 232, 0.5)" };
const GITHUB_DARK = { useGradient: true, edgeLabelBackground: "rgba(88, 88, 88, 0.5)" }; // Dark は枠がグラデーションになる
```

  - **合わせられない所は MD-003 の 2 つ目の表に挙げる**。シーケンス図の行の間隔は、12 では測った文字の高さから決まり、GitHub は書体の違いで 44px になっていた。13 は行の高さから計算して 53px になり、行の間隔だけを変える設定が無い（`boxMargin` を減らすと行は 44px になるが、注記と枠の余白まで詰まり、図全体の高さが GitHub から離れる。2026-12-20 に並べて確かめた）。
  - **GitHub が 13 へ上げたら見直す**。そのときは、この設定の多くが要らなくなる。
- **描いた後に `bindFunctions(器)` を必ず呼ぶ**（4.168.0）。13 の SVG の文字列には、HTML のラベルの中身が入っていない（置き場所だけがある）。**`innerHTML` に入れた後にこの関数を呼ぶと、無害化したラベルが差し込まれる。** 呼ばないと、ラベルの無い図になる。**差し込みに失敗したら、文字の無い図を残さず、原文に戻して理由を添える**（FR-023）。
- **図のラベルに、本文の文字の決まりを及ぼさない**（MD-080。4.168.0）。13 はラベルの幅を `body` の直下の見えない要素で測る。本文の `overflow-wrap: break-word` などを引き継ぐと、描いた後に折り返しが増え、文字が箱からはみ出して切れた（4 か所で起きた）。`components.css` の `.mermaid-rendered foreignObject` で `overflow-wrap`・`word-break`・`line-break`・`letter-spacing`・`text-align`・`text-indent` を初めの値に戻す。
  - **`text-align` も戻す**（4.293.0。[BUG-218](../bugs/2026-12-30-bug-218-mermaid-label-shifted.md)）。図を本文の中央に置く `.mermaid-rendered` の `center` が箱の中まで引き継がれると、折り返しの幅（120px）の要素が箱の中央に置かれ、それより長い語が右へあふれて切れる。**`left` と書かない**——`dir="rtl"` の中では、あふれる向きが逆になる。ラベルの行の中央寄せは、Mermaid が中の要素に付けている
  - **要素ごとの体裁も、大きさの変わるものは当てない**（`markdown.css`）。`code`（4.293.0。BUG-218）と `tt`（4.279.0）の体裁、`kbd` の体裁（4.281.0。[BUG-206](../bugs/2026-12-30-bug-206-mermaid-label-kbd.md)）は、選択子の `:not(:where(.mermaid-rendered …))` でラベルを除く。ラベルの `kbd` には、別の規則で、場所を取らないもの（文字の色・地・角丸・`box-shadow` の枠）だけを与える。`code` には地と角丸だけを与える（4.293.0）。**`border`・`padding`・`font` を足さない**——箱の大きさは、足す前の大きさで決まっている。
- **ラベルの `id` と `name` は、13 の無害化が必ず落とす**（AR-053。13.0.0 で実測）。4.43.0〜4.167.0 は `dompurifyConfig: { SANITIZE_NAMED_PROPS: true }` で `user-content-` を付けさせていたが、13 でこの設定は無くなった。**資産を更新したら、描画スモーク（BR-054。UT-813）で、接頭辞の無い `id` が残っていないことを確かめる。**
- **描く途中の測定を守る対策（`js/freshmeasure.js` と、描いた後の確かめ）は外した**（4.168.0。利用者の判断。MD-080）。4.158.0・4.159.0 で入れた 2 つは、Mermaid 12 が描く途中の SVG を `getBBox` で測り、ラベルの幅を `===` で比べていたためのものである（[BUG-082](../bugs/2026-12-18-bug-082-mermaid-stale-layout-measurement.md)・[BUG-083](../bugs/2026-12-18-bug-083-mermaid-label-clipped-display-scale.md)）。13 では原因に当たる所が無い:
  - **配置は画面の要素を使わずに計算する。** 測るのは、ラベルごとに新しく作る HTML の要素の幅（`getBoundingClientRect` と `scrollWidth` の大きいほうを切り上げる）と、canvas の文字の幅だけで、81 個の図を描く間に `getBBox` は 1 度も呼ばれなかった（2026-12-20。W1）。
  - 幅は切り上げて使い、等しいかどうかでは比べない。表示スケール 175 % でも、長いラベルは 100 % と同じ所で折り返した（同日）。
  - 描いた後の確かめは、「枠の余白が上下左右でそろう」ことを正しい図の条件にしていた。13 では ER 図と状態遷移図の正しい図でもそろわず、残すと弾いてしまう。
  - **前提が崩れたら描画スモークが止める**（UT-833 が `getBBox` の回数を、UT-834 が 175 % のラベルと、本文の倍率を 200 % にしたときのラベルを見る）。
- **通る所は 1 つにする**（`lazy.js` の `renderOnce`）。本文の図・テーマと `GitHub view` の描き直し・Mermaid ファイル・PNG 保存の描き直しのすべてが、ここで `mermaid.render` を呼ぶ。
- `startOnLoad: false` とし、描画対象を明示的に指定する。
- 描画対象は `.code-block[data-mermaid] pre.mermaid-source` のうち、**ブロックが鍵の合う目印を持つもの**（IMP-230）。`mermaid.render` に渡す id は `mermaid-svg-<n>` とする（IMP-233 の 2 と同じ連番。`user-content-` で始めない。AR-053）。13 は、この id を SVG の中のほかの id の頭にも付ける。
- **ノードのツールチップ（`click` の説明）は、SVG の `<title>` として出る**（4.168.0）。WebView が出すもので、図が無くなれば一緒に消え、画面に要素を足さない。4.130.0〜4.167.0 にあった 2 つの手当て——`.mermaidTooltip` の初めの位置（[BUG-057](../bugs/2026-12-13-bug-057-page-shift-mermaid-tooltip.md)）と、図を取り除く前に消す `dismissDiagramTooltip`（[BUG-059](../bugs/2026-12-13-bug-059-mermaid-tooltip-remains.md)）——は外した。**Mermaid が渡した要素の外に何かを足すようになったら、描画スモークのはみ出しの検査（UT-828）が気づく。**
- 描画に失敗したブロックは、元のソースをコードブロックとして残し、エラー内容を併記する（FR-023）。**出すのは Mermaid の文言の 1 行目だけとする**（4.168.0。`Error at line 2, column 11: Expected a participant id, got …` の形で、行・桁・理由がそろっている。13 の文言は 2 行目から原文の抜き書きが続く）。1 つの失敗が他のブロックの描画を止めないよう、ブロック単位で例外を捕捉する。
- テーマ切り替え時は、`mermaid.initialize` をやり直したうえで、`ownSource(block)`（保存しておいた `data-source`）から再描画する（FR-070）。（4.105.0 で、次の 3 つの子項目をこの項目の下へ移した。それまでは下の `securityLevel` の項目の下に字下げされていた。）
  - **資産の読み込みが済んでいるかを条件にしない。** 初めての図の資産を読み込んでいる間に切り替えると、読み込みを待っていた文書の描画は世代が変わって描かずに戻る（IMP-230）。条件にすると、**図が原文のまま残る**（v1.0.0 には世代が無く、読み込みの後にそのまま描いていたため起きなかった）。読み込み中なら同じ読み込みを待ち（IMP-230）、鍵の合うブロックが無ければ資産を読まずに戻る（NFR-013）。
  - **描き直す図のブロックは、描き終えるまで描き直す前の高さに固定する**（DSP-370。`drawing.js` の `holdHeight` / `releaseHeight`。ブロックに `is-redrawing` を付け、高さを `--diagram-height` に入れる）。描画済みの SVG を原文の `<pre>` へ戻した時点で高さが変わり、図より下の本文が動くためである。**固定は `onDiagramSettled` を呼ぶ直前に解く**（成功・失敗のどちらでも）——原寸表示の判定と当て直しは図の本来の配置で測る（IMP-228）。世代が変わって描かずに戻ったブロックは解かない（次の描画が解くか、本文ごと差し替わる）。
  - **描けなかった図（理由を添えたブロック。`.mermaid-error` / `.plantuml-error` / `.wavedrom-error`）は描き直さない**（DSP-370）。原文のコードブロックは CSS だけで新しい配色に追随し、**描き直しても同じ原文からは描けない**（構文エラー・上限を超える図・未対応の図種別）。**PlantUML では、処理系が配置を計算し終えるまで数秒かかり、その間メインスレッドが止まる**（上限を超える図も計算し終えてから拒む。NFR-012 の例外。[BUG-030](../bugs/2026-11-11-bug-030-plantuml-size-limit.md)）ため、描き直すとテーマを切り替えるたびに画面が止まる。読み込めなかった資産の読み直しは、次の文書の描画（`F5` を含む）で行う。（4.105.0 で理由を改めた。それまでは「描き直すと、PlantUML は描けないまま原文の `<pre>` を器に置き換えるため、理由が出るまで本文が動き、原文の中の検索のハイライトが外れる」としていたが、4.96.0 から描いている間も原文を残すため成り立たない。）
- **図の PNG 保存のための描き直し**（FR-123。4.116.0。IMP-255）: `renderMermaidImage(source, theme)` は、`mermaid.initialize` を保存の色で組み立てた設定（IMP-235 の `effectiveStyle` と `mermaidConfig`。`dark` だけを保存の色にする。見た目と `GitHub view` かどうかは、本文の描画と同じく `state` から読む。4.171.0 で書き直した）で呼び直して `mermaid.render` で描き、**描いた SVG の文字列を返したうえで、表示中のテーマの設定へ戻す**。設定の残りは本文と同じにする（MD-081, BUG-021）。**13 は SVG の文字列にラベルの中身を入れない**（上記）ため、画面の外に置いた見えない器へ入れて `bindFunctions` を呼び、`GitHub view` ならラベルを絞ってから、`XMLSerializer` で文字列に戻す。器は必ず取り除く（4.168.0）。**`mermaid.initialize` はページ全体の設定であるため、本文の描画・テーマの描き直し・保存のための描き直しの「`initialize` と `render` の組」は、`lazy.js` の 1 つの順番待ち（約束の鎖）で 1 つずつ行う**（途中に別の描画が挟まると、本文の図が保存の色で描かれる）。描いた SVG は本文（`#markdown`）に入れず、`onDiagramSettled` / `syncHits` / `onAllDiagramsSettled` を呼ばず、描画の世代を進めない（本文の描画ではない）。`mermaid.render` に渡す id は `nextDiagramId` の連番（IMP-233 の 2）とする。**呼ぶのは色が表示中のテーマと違うときだけ**（同じなら画面の図をそのまま使う。FR-123）。
- **`securityLevel: 'strict'` は、URL を指定した `click` のリンクを止めない**（11.17.2 で実測。ノードが SVG の `<a xlink:href>` で包まれる。13 では `<a href>`。`util.js` の `linkHref` は両方を読む）。止まるのはコールバックだけである。図の中のリンクは、IMP-223 が本文のリンクと同じ経路で扱う（MD-081, [BUG-015](../bugs/2026-09-17-bug-015-mermaid-click-link-navigation.md)）。

**影とラベルの直し**（4.186.0。`lazy.js` の `mountDiagram` の後に行う。中身は `diagramfix.js` に置き、描画スモークが直接読めるように、DOM だけを扱って `state` を読まない）

- **影を、どちらの環境でも出る描き方に替える**（`drawShadows`。MD-080。[BUG-118](../bugs/2026-12-26-bug-118-mermaid-shadow-webkitgtk.md)・[BUG-230](../bugs/2026-12-31-bug-230-diagram-drag-slow-webkitgtk.md)）: **要素の属性 `filter="drop-shadow(…)"`** を読み（Mermaid 13 は影を図の `<style>` の規則ではなく、影の付く要素の 1 つ 1 つの属性に書く。4.187.0 で実物に合わせて書き直した）、下の「写し」にできるものは写しに、できないものは `<filter>` に替える。影の無い見た目（`Classic`・`Mono`）では何もしない。
- **写し**（4.314.0。[BUG-230](../bugs/2026-12-31-bug-230-diagram-drag-slow-webkitgtk.md)）: 影の付く要素を子ごと写し、**その要素のすぐ前に**置いて、元の要素の `filter` を外す。`<filter>` の影も、元の要素のすぐ下に重なるので、ほかの部品との重なり方は同じになる。
  - **写しにするのは、次のすべてに当てはまるときだけ**: 影が 1 つで、ぼかしが 0。要素とその子が、`g` と図形（`rect` `circle` `ellipse` `path` `polygon` `polyline` `line`）だけ。そのどれも `opacity`・`fill-opacity`・`stroke-opacity` が 1 で、塗りと線が、透けない単色か `none`（どれも計算後の値で見る）。透けた図形は、影の濃さが図形の透け具合で変わるので、単色の写しでは同じにならない。
  - **塗りと線を、影の色で塗る。`none` のものは塗らない。** 線の太さと破線は、属性ごと写したものをそのまま使う（Mermaid 13 は、書き手の `style`・`classDef` の指定も含めて、図形の 1 つ 1 つの属性に書く）。**影の透け具合は、塗りと線の色にではなく、写しの `opacity` に書く**（色に書くと、塗りと線の重なる所が濃くなる）。
  - 位置は、元の要素の `transform` の後ろに `translate(<ずれ>)` を足す（影のずれは、その要素の座標で数える）。
  - **`id` は外す。** 同じ `id` が 2 つあると、`id` で探す処理が写しに当たりうる。
  - **写しには `data-shadow` を付け、`pointer-events: none` にする**（影は押せない）。**図の中の図形を選ぶ処理と検査は、`data-shadow` の中を除く。** `labelFixes`（IMP-235）と `githubLinks` は、写しを作る前に行う。
  - **計算後の値をすべて読んでから、写しを差し込む。** 1 つずつ交互に行うと、差し込むたびに図の全体の体裁を計算し直す。
- **`<filter>`**（写しにできないもの）: 同じ値の `<filter><feDropShadow …/></filter>` を、その図の `<defs>` に足して、属性を `filter="url(#<図の id>-shadow-<n>)"` に替える。**ほかの図の `<filter>` を指さない**（その図が消えると影も消える。UT-816 のケース 21）。**id は図の `id` を頭に付けて、図ごとに分ける**（AR-053。文書の id とも、ほかの図とも重ならない）。同じ値の影は 1 つの `<filter>` を使う。**範囲（`x` `y` `width` `height`）は、影が切れない大きさを取る。値は `-50%` `-50%` `200%` `200%`**（4.190.0。どの種類の図でも、フローチャートの形 46 種でも、W1 と L1 で切れないことを見た。いちばん小さい形は 14 × 14 px だった）。
  - **色は sRGB で混ぜる**（`color-interpolation-filters="sRGB"`。4.190.0）。既定の `linearRGB` では、ぼけた縁の濃さが `drop-shadow()` と違う。W1 では、置き換える前の図と 1 画素も違わなかった（`GitHub view` の影だけ、縁の数画素が 2/255 以内で違う）。
  - **WebKitGTK では、影を付けた形の色が、1 つの色につき 3/255 以内で変わる**（4.190.0。属性をどこに書いても変わらない。目には見えないので受け入れる）。
  - **WebKitGTK は、影を付けた形を動かすたびに描き直すので、図が大きいほど拡大画面のドラッグが遅くなる**（4.190.0 に L1 で測った。50 個のノードを 1 つのサブグラフで囲んだ 2,933 × 387 px の図で、1 コマが 100 % で 74 ミリ秒・381 % で 270 ミリ秒。影が無ければ 19・23 ミリ秒。遅さのほとんどは、いちばん大きい囲みの影である）。**このため、4.314.0 で、ぼかしの無い影を写しに替えた**（[BUG-230](../bugs/2026-12-31-bug-230-diagram-drag-slow-webkitgtk.md)）。画面を持たない GNOME で測ると、同じ図の 1 コマは 100 % で 62 → 32 ミリ秒、381 % で 290 → 32 ミリ秒になり、影の無い図と変わらない。箱が 300 個の図では 381 % で 262 → 63 ミリ秒（影が無ければ 52）。`GitHub view` と、図の見た目の `GitHub` では、この遅さが残る（同じ図の `GitHub view` で 89・420 ミリ秒）。**範囲を狭めると、かえって遅くなる**（381 % で 542 ミリ秒）。`<filter>` を通した図形の線は、わずかにぼける。W1 では差が無く、描く時間と本文のスクロールは L1 でも変わらない。
- 本文・拡大画面・PNG 保存（IMP-255）の 3 つとも、この直しの後の SVG を使う。**見た目の値は変えない**（描画スモークの、影の色の検査（UT-816）は、写しと `<filter>` のどちらからも値を読む）。
- **`GitHub view` と、見た目の `GitHub` だけ**（MD-080。[BUG-117](../bugs/2026-12-26-bug-117-github-view-actor-shadow.md)）: シーケンス図の登場人物の箱（`rect.actor` ほか）と、`click` で URL を付けたノード（`a` の中のノード）から影を外し、URL を付けたノードの文字をリンクの色と下線にする。色は GitHub の図のページの値（DSP-024）を使う。`githubLabels`（`ghlabels.js`）と同じ所で呼ぶ。
  - **影を外すのは、影を替える前に行う**（`githubLinks` → `drawShadows` の順。4.190.0）。後にすると、使われない `<filter>` が図に残る。
  - 登場人物は **`.actor`** で選ぶ（4.190.0）。箱（`rect`）のほかに、`database` などの形も含む。
  - **書き手が文字の色を決めたノード（`style` か `classDef` の `color`）は、その色のままで、下線だけを付ける**（MD-080。4.190.0）。**見分けは、文字を包む `g` の `fill` 属性の有無で行う**——Mermaid 13 は、書き手が色を決めたときだけ書く。ラベルの `style` の `color` は、決めていなくてもいつも書くので使えない。
  - **色は `var(--accent-fg)` ではなく、計算した値で書く**（`util.js` の `themeColor`。4.190.0）。PNG 保存は図だけを画像に読むので、変数が効かない（IMP-255）。値は、その図を描く明暗のもの（保存の `Colors` は、表示中のテーマと違いうる）。
- **URL を付けたノードの枠を 1 色にする**（同じ `githubLinks`。MD-080。4.322.0。[BUG-236](../bugs/2026-12-31-bug-236-github-view-link-node-gradient.md)）: Dark では `useGradient` がすべてのノードに効くので、描いた後に、`a` の中の図形のうち、`stroke` が `url(` で始まるものだけを書き換える。
  - **色は、同じ図をグラデーションなしで描き直して、同じ順番の図形の `stroke` から写す。** `renderOnce` が、GitHub の見た目で、かつ、描いた SVG の `a` の中にグラデーションの枠があるときだけ、`useGradient: false` の設定でもう一度 `mermaid.render` を呼び、その SVG（`plain`）を `mountDiagram` に渡す。2 つの SVG の `a` の中の図形は、数も順番も同じになる（フローチャート・クラス図・状態遷移図で確かめた。描き直しは 3〜6 ミリ秒。リンクの無い図と、Light の図では描き直さない）
  - **色を決め打ちしない。** 図が `themeVariables` や `theme` を書いていると、枠の色はその図の値になる。グラデーションの始まりの色（`gradientStart`）は、枠の色と同じとは限らない（`theme: forest` などで違うことを確かめた）
  - `plain` は画面に入れず、`DOMParser` で読むだけにする。ラベルの中（`foreignObject`）は、数えない。写す先に色が無い・写す元もグラデーションのとき（図が自分で `useGradient` を書いた）は、そのままにする
  - **影を替える前に行う**（影の写しの塗りと線は、影の色で塗る）。本文・拡大画面・PNG 保存と、図の見た目の設定の `GitHub` が、どれも同じ所を通る
- **ガントの、URL を付けた項目の名前が帯の地に沈むとき、色を替える**（`linkcolor.js` の `fixGanttLinks(svg, dark)`。MD-092, DSP-275。4.331.0。[BUG-241](../bugs/2027-01-01-bug-241-diagram-link-color-dark.md)）。Mermaid 13 は、`clickable` の付いた項目の文字の色を `#003163` に決め打ちしていて（テーマの変数では替えられない）、Dark のどの見た目でも濃い帯に沈む。
  - **`mountDiagram` で、`GitHub` の見た目でないときに、`labelFixes` の後に行う。** `GitHub` の見た目では行わない（MD-092）。
  - 対象は、`a` のすぐ下にある、クラスに `taskText` を含む `g`（ラベルを包む要素）。その `fill` 属性と、中の `.html-label` の `color` の両方を替える（HTML のラベルは `color` で描かれる）。
  - **帯の地は、同じ `a` の中の `rect.task` の計算後の `fill`** を読む（`red` のような名前でも書かれるため、属性の文字を読まない）。**帯の外に出た名前（`taskTextOutside…`）の地は、`--canvas-default`** とする。その後ろの節の帯は、薄く透けた色なので数えない。
  - **替える先は、`a` の外にある、同じクラスの並び（節の番号と、`clickable`、左右の別を除いて比べる）の `g` の `fill`。** 無ければ、日付の目盛り（`.tick text`）の `fill`。どちらも無ければ替えない。

### IMP-232: KaTeX の初期化 **MUST**

Go 側が数式を `.math-inline` / `.math-block` の要素として出力している（IMP-113）ため、**要素単位で `katex.render` を呼ぶ**。

```js
document.querySelectorAll('#markdown .math-inline, #markdown .math-block')
  .forEach((el) => {
    const src = el.textContent;           // Go 側が入れた TeX ソース
    katex.render(src, el, {
      displayMode:  isDisplayMath(el),      // .math-block と、段落の途中の独立した行に描くもの（下記。4.206.0）
      throwOnError: false,                // FR-023 と同じ方針。エラーでも描画を継続する
      errorColor:   'var(--danger-fg)',   // 既定の #cc0000 を使わせない（下記）
      trust:        false,                // NFR-030
    });
    spaceMathML(el);                      // MathML の空き（下記。4.305.0）
  });
```

- **KaTeX の auto-render 拡張（`renderMathInElement`）を使わない。** Go 側の変換段階でデリミタ（`$` / `$$`）は既に除去されているため、デリミタ走査では一致しない。加えて auto-render は本文全体を走査するため、コードブロック内の `$` を数式と誤認する余地が生じ、MD-060 の「コードブロック内の `$` は数式として解釈しない」に反する。数式の範囲判定は Go 側の 1 箇所に集約する。
- 要素ごとに `katex.render` を呼ぶため、1 つの数式の失敗が他の数式へ波及しない。
- **独立した行に描くか（`displayMode`）は、要素と Go の付けた印（`data-display`。IMP-113）だけで決める**（`isDisplayMath`。4.206.0。[BUG-145](../bugs/2026-12-27-bug-145-math-in-paragraph.md)）: `data-display="default"` は `GitHub view` でない間だけ（**`.math-block` に付いたものも**。リストの項目などの中のもの。4.220.0。[BUG-159](../bugs/2026-12-27-bug-159-github-view-nested-display-math.md)）、印の無い `.math-block` と `data-display="block"` はいつも。**印を先に見る。**画面で前後の行を見て決めない（AR-031）。
- **`GitHub view` の間に文字で出しているもの（`data-as-text`。IMP-269）は描かない**（4.204.0。[BUG-143](../bugs/2026-12-27-bug-143-github-view-math-text.md)）。
- **描く相手は、始めるときに集めたものと、KaTeX を読み終えたときに `root` の中にあるものを合わせ、そのうち、読み終えた時点で「まだ描いていない・文字で出していない（`data-as-text` が無い）・画面の木につながっている」ものとする**（4.320.0。[BUG-234](../bugs/2026-12-31-bug-234-expanded-table-math.md)。4.319.0 までは、読み終えた時点の `root` の中だけから選んでいた）。
  - 始めるときに集めたものを加えるのは、待つ間に、表が拡大画面へ移る（IMP-259。IMP-220 の手順 10c）ためである。移った表の中の数式は `root` の外にあり、選び直すだけでは漏れて、原文の文字のまま残る。資産が読み込み済みでも、待ちは必ず 1 回入る
  - 読み終えた時点で確かめるのは、待つ間に `GitHub view` が切り替わると、先に集めたものの中身が文字に替わっており、`$` を含む文字を TeX として描くためである（BUG-143）。木から外れたもの（前の文書のもの）は、描いても見えないので飛ばす
- 失敗時は `throwOnError: false` により元のソースが赤字で出力される。DSP-271 の「元のソースを `--danger-fg` の等幅テキストで表示」と一致する。
- **`errorColor` を必ず渡す。** 省略すると KaTeX が既定の `#cc0000` を**インラインスタイル**として書き込み、CSS からは `!important` なしに上書きできない。テーマにも追従しなくなる。トークンを参照する式（`var(--danger-fg)`）をそのまま渡せば、解決は要素の位置で起きるため Light / Dark の双方に追従する。
- **`GitHub view`（FR-072）でも描き直さない**（4.131.0）。KaTeX は、見える HTML（`.katex-html`）と、読み上げのための MathML（`.katex-mathml`）の両方を出している（`output` の既定の `htmlAndMathml`。**変えない**）。`GitHub view` では CSS が MathML の側を見せて HTML の側を隠す（DSP-024）——描き直した場合と寸法が同じになることを試作で確かめた。
- **描いた直後に、MathML の空きを、文字から要素に置き換える**（`githubmath.js` の `spaceMathML(element)`。4.305.0。[BUG-225](../bugs/2026-12-30-bug-225-math-space-lost.md)）。KaTeX は、狭い空き（`\,`・`\:`・`\;`・`\!` と、同じ幅の `\mkern`）を `mrow` などの中に空白の文字のまま置く。MathML を描く WebView は、文字を持てない要素の中の文字を無視するので、`GitHub view` で空きが消える。
  - KaTeX が空きに使う 8 通りの文字を、GitHub と同じ幅の `mspace` に替える: 1/18em・3/18em・4/18em・5/18em を小数 3 桁に丸めたもの（0.056・0.167・0.222・0.278em）と、その負の値。`\,`・`\:`・`\;`・`\!` の幅は公開ページで確かめた。残りは同じ丸め方で書いた（GitHub の実物では未確認）
  - **見せている側にかかわらず、描くたびに行う。** 切り替えでは描き直さないためである。既定の表示では MathML は隠れているので、見た目は変わらない
  - `annotation`（TeX ソース）は触らない。`githubmath.js` が、数式を元に戻すときに読む
  - **KaTeX を更新して空きの文字が変わると、この置き換えは効かなくなる。** 描画スモークが、要素の外に残った文字と、空きの幅を見張る（UT-826 のケース 76〜80）
- テーマ切り替えでの再描画は不要とする。KaTeX の出力は文字色を継承させる（DSP-271）ため、CSS の切り替えだけで追随する。この点が Mermaid（再描画が必要。IMP-231）と異なる。

### IMP-233: PlantUML の初期化と描画 **MUST**

FR-024 / MD-083 / MD-084 を実装する。**Mermaid とは API の形が違うため、同じやり方では書けない。**

```js
// js/pumlengine.js（読み込みと 1 枚の描画）と js/puml.js（本文のブロックの描画）。lazy.js が再 export する（IMP-200。4.175.0 で 2 つに分けた）
// 順序を守る。viz-global.js がグローバルに Viz を置き、plantuml.js がそれを見る。
await loadScript("vendor/plantuml/viz-global.js");   // 1。drawing.js の loadScript（IMP-230）
const puml = await import(new URL("vendor/plantuml/plantuml.js", document.baseURI).href);  // 2。動的 import はモジュールからの相対で解くため、文書からの相対に直す

puml.render(lines /* string[] */, targetElementId, { dark: state.theme === "dark", maxSvgSize: 100000 });
```

**実装で押さえる点は 6 つある。**

| # | 処理系の振る舞い | 実装への帰結 |
| --- | --- | --- |
| 1 | **`render()` は `undefined` を返し、Promise も返さない。** SVG はあとから対象要素へ書き込まれる | **完了を DOM で見るしかない。** `MutationObserver` で対象要素を監視し、**タイムアウトを設ける**。`await` して終わりにはできない。**SVG 以外が書き込まれたら、タイムアウトを待たずに短い猶予で切り上げる**（下記） |
| 2 | **出力先を要素の id で指定する。** 要素そのものを渡せない | 図ごとに一意な id を振る。**文書を切り替えても衝突しない値にする。** **id は `plantuml-svg-<n>` とし、n は `drawing.js` の `nextDiagramId` がページを読み込んでから数える連番で、Mermaid の `mermaid-svg-<n>`（IMP-231）と共有する**（4.105.0 で置き場所を実物に合わせた。それまでは `lazy.js` が数えるとしていた）。 `user-content-` で始めない（AR-053）。描画スモーク（BR-054）はこの名前で図の器を見分ける |
| 3 | `renderToString` も export されているが、**どの引数の組でも `undefined` を返す** | 現状使えない。`render()` 経由でのみ取得する |
| 4 | **Graphviz を要する図を Graphviz 無しで描こうとすると、処理系ごと止まる。** その図だけでなく**以降のすべての描画が返ってこなくなる** | **`viz-global.js` の読み込みに失敗したら、PlantUML の描画を一切行わない。** 全ブロックをソースのまま残し、理由を表示する |
| 5 | **描画のたびに `document.getElementById('status')` を決め打ちで探し、見つけた要素の `textContent` を自分のログで上書きする。** 渡した要素とは無関係に、ページ全体を対象にする | **ページ側で `status` という id を使わない**（IMP-202 は `statusbar` とする）。**こちらから止める手立ては無い**——`plantuml.js` は改変できない（BR-042） |
| 6 | **10 行以上の原文では、前に描けた図の種類の読み手を、先に試す**（コメントの行は数えない。1.2026.7・1.2026.8・1.2026.10 で確かめた。4.173.0）。クラス図の後の `Alice -> Bob: …` は、クラス図としても読めるので、クラス図になる | **図を 1 つ描くたびに、その直前に、捨てるシーケンス図を 1 つ描かせる**（下記。[BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md)） |

- **本物の図を描く前に、捨てる図を描かせて、処理系の覚えている「前の図の種類」をシーケンス図に戻す**（MD-083。4.173.0。[BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md)）。原文は `@startuml`・`participant A`・`A -> A`・`@enduml` の 4 行とする。**`participant` を省かない**（いまの版では 4 行なら前の種類に引きずられないが、境目が変わっても、ほかの種類として読まれない形にしておく）。
  - **本文の図・描き直し・エラー図の描き直し（IMP-236）・PNG 保存のための描き直しのすべてで行う。** 原文の行の数では省かない——境目の 10 行は処理系の版で変わりうる。時間は 1 回 4〜10 ms（W1 の実測）。
  - 器は `#app` の外に `hidden` で置き（id は 2 の連番）、描き終えるのを待ってから外す。待つ仕組みは 1 と同じ。**描けなくても、待つ時間を過ぎても、そのまま本物を描く。** 同じ図の順番待ちの中で行い、間にほかの図を挟まない。
  - L1 の仮想の画面では 1 回 30 ms ほどだった（4.175.0）。捨てる図を待つ間に世代が変わることがあるので、描き終えたら、本物を描く前にもう一度確かめる。
  - シーケンス図は、もともと最初に試される種類なので、ほかの種類の図の結果は変わらない。直前の図 8 種類と、後の図 9 種類の組み合わせで、直前の図に関わらず同じ図になることを確かめた（同梱の 1.2026.10）。
- 描画対象は `.code-block[data-plantuml] pre.plantuml-source` のうち、**ブロックが鍵の合う目印を持つもの**（IMP-230）。**`data-puml-error` を持つブロックは描画しない**（IMP-119 が拒んだもの）。
- **描画結果は `.plantuml-rendered` の中へ入れ、描かなかった理由は `.plantuml-error` へ出す。** Mermaid の `.mermaid-rendered` / `.mermaid-error`（IMP-231）と同じ形にそろえる。**この 2 つの名前は描画スモークテストが見る**（BR-054, E2E-109）ため、変えるときは `scripts/smoke/collect.js`（ページ側で結果を集める関数。4.66.0 で `harness.js` から分けた）も同じ変更で直す。
- 描画に失敗したブロックは、元のソースをコードブロックとして残し、理由を併記する。**1 つの失敗が他のブロックの描画を止めない**（IMP-231 と同じ）。
- **取り込み指令で拒まれたブロックの理由は、資産を読まずに表示する**（IMP-119, DSP-272）。それらは `needsPlantUML` を立てないため、**`needsPlantUML` を条件に描画関数を呼ぶと理由が出ない。** 描画関数を「描くものが無ければ資産を読まずに戻る」形にし、**条件を付けずに呼ぶ**。NFR-013 は早期の戻りで保たれる。**「描くもの」は鍵の合うブロックで数える**——生 HTML の偽のブロックで資産を読まない（IMP-230, BUG-014）。
- **構文エラーは失敗ではない。** PlantUML はエラーを描いた SVG を返すので、**そのまま出す**（FR-024）。行番号と該当行を含むため、こちらで書き直すより情報量が多い。
- **図の大きさの上限は `maxSvgSize` で必ず明示する（省かない）**（MD-083。4.64.0）。**値は 100000**（4.96.0。v1.2.0-rc.1 までは 4096。[BUG-030](../bugs/2026-11-11-bug-030-plantuml-size-limit.md)）。1.2026.8 から処理系の既定が 8192 px になり、省くと同梱資産の更新だけで描ける大きさが変わる。**1.2026.7 以前はこの指定を無視する**（4096 px の固定）。値は `pumlengine.js` の定数に置き（UI 文言ではない）、理由の文言（`pumlUnsupported`）へも渡す（IMP-290）。
- **処理系は配置を計算し終えてから大きさを確かめる**（実測。BUG-030）。上限を超える図も、描ける図と同じだけ計算に時間がかかる（JSON 26,983 px で、拒むまで 5,532 ms・描くまで 5,595 ms）。**上限は描画の待ち時間を縛らず、計算した図を画面に出すかだけを決める**——値は画面に出す手間で決めた（MD-083）。**計算の間はメインスレッドが止まる**（Graphviz を使わない図は全体が 1 つのタスク。NFR-012 の例外）。
- **描き終えるまで原文を出しておく**（DSP-272。4.96.0。BUG-030）。器（`.plantuml-rendered`）は `hidden` にして原文の `<pre>` の後ろに置き、処理系にはそこへ描かせる。**SVG が入ったら原文と入れ替える**（器の `hidden` は原文の `hidden` を引き継ぐ。編集欄を開いている間は隠したまま。IMP-264）。**描けなければ器を外して理由を添える**（原文はそのまま。中の検索のヒットも残る。IMP-241）。描き直し（IMP-243）が描きかけのブロック（原文がまだある）に当たったら、器だけを外して原文から描き直す。待っている間に世代が変わったら、器を外して何も書かない。**隠した器へ描かせても、得られる図は変わらない**（8 種類の図で大きさと時間が同じだった。実測）。v1.2.0-rc.1 までは描き始めに原文を器へ置き換えており、処理系が細切れに動く間（Graphviz の図）は図の場所が空になっていた（線 1,000 本の class 図で 3 フレーム。直した後は 0）。Mermaid（IMP-231）は前から描き終えるまで原文を残している。
  - **図の地と角丸（DSP-272）に変えるのは、描き終えた器を持つブロックだけとする**（4.105.0。[BUG-037](../bugs/2026-11-30-bug-037-plantuml-drawing-look.md)）。描いている間は隠した器もブロックの直下にあるため、「器を持つブロック」で選ぶと（`.code-block:has(> .plantuml-rendered)`）、原文がコードブロックの地の色と角丸（DSP-250）を数秒の間失う。**描いている間だけ器に印を付け**（例: `data-pending`。印の名前は実装で決めてよい）、**SVG が入って原文と入れ替えるとき（描けずに器を外すときは器ごと消える）に外す。図の見た目に変えるのは、印の無い器を持つブロックだけとする**（例: `.code-block:has(> .plantuml-rendered:not([data-pending]))`）。描いている間の原文は普通のコードブロックの見た目のままにする。**編集欄の取り消し（IMP-264）は、印の付いた器の `hidden` を外さない**（4.109.0）。
    - **`hidden` の有無で選ばない**（`:not([hidden])`）。編集欄を開いている間は描き終えた器も `hidden` にする（IMP-264）ため、`hidden` で選ぶと編集の間だけ地がコードブロックへ戻り、`hidden` の有無を見ない Mermaid（`.code-block:has(> .mermaid-rendered)`）とずれる。見た目の値は DSP-272 が定める。
- **上限を超える図は SVG ではなく例外のテキストが返る**（1.2026.7 は `Diagram too large for browser rendering: <幅>x<高さ> (max 4096)`。1.2026.8 からは `(max <上限>; override via the maxSvgSize option, or set it to 0 to disable this check)`。**文言で判定しない**）。これを検知して FR-110 の表示に回す。テキストをそのまま本文へ出さない（UI 文言は `strings.js`。IMP-290）。**`render()` は例外を投げない。** 正常に戻ったうえで、**出力先の要素へ例外のテキストが書き込まれる。** したがってこれは `try` / `catch` ではなく、**上の 1 の完了検知が「SVG 以外が入った」と判定する経路**で拾う（実測。[BUG-010](../bugs/2026-09-06-bug-010-plantuml-4096-testdata.md)）。**表示はどちらの経路でも `pumlUnsupported` であり、利用者から見た違いは無い**（DSP-272）。
- テーマ切り替え時は、`ownSource(block)`（保存しておいた `data-source`）から `{ dark: ... }` を変えて**描き直す**（FR-070, IMP-243）。**資産の読み込みが済んでいるかを条件にせず、描き直す図のブロックの高さを描き終えるまで固定し、描けなかった図は描き直さない**（IMP-231 と同じ）。
- **図の PNG 保存のための描き直し**（FR-123。4.116.0。IMP-255）: `renderPlantUMLImage(source, dark)` は、`#app` の外に `hidden` の器を置いて（id は 2 の連番）`{ dark, maxSvgSize: 100000 }` で描かせ、上の 1 の完了の検知（`MutationObserver`・SVG 以外の猶予・タイムアウト）で SVG を受けて返し、器を外す。**本文の描画と同じく逐次に行う**（下の IMPORTANT。本文の図 1 枚の描画が終わってから描く）。SVG 以外が入ったら失敗とする（呼び出し側は `png-create`。IMP-315）。`onDiagramSettled` / `syncHits` を呼ばず、描画の世代を進めない。取り込み指令の検査は Go が済ませている（鍵の合うブロックの `ownSource` だけを描く。IMP-230）。**大きな図は描く間メインスレッドが止まる**（NFR-012 の例外。保存の途中は `Preparing the PNG...` を出している。IMP-254）。
- **フロントエンドが図のソースから独自に HTML を組み立てて挿入しない**（IMP-220, MD-084）。DOM へ書くのは処理系であり、こちらは対象要素を用意して id を渡すだけにする。
- **処理系へ渡す行の並びと `dark` は、IMP-236 の `planPlantUML` が決める**（図の見た目の設定。FR-073。4.169.0）。`ownSource(block)` の原文は変えず、渡す写しにだけ行を足す。**エラー図が返ってきたときの描き直しも、同じ図の順番待ちの中で続けて行う**（ほかの図を挟まない）。

> [!IMPORTANT]
> **SVG 以外が書き込まれたら、タイムアウトを待たずに切り上げる。** 処理系は「描けない」と
> 答えるときも対象要素へ何かを書くが、それは SVG にならない。**描画は逐次であるため**（下記）、
> 待ち続けると描けない図 1 枚が後続の図をタイムアウトいっぱい待たせる。
>
> 実測では `@startditaa` が内容を即座に返しながら SVG にならず、**猶予を設けない実装では
> 1 枚で 30 秒を空費した**（2026-09-03。猶予を入れて文書全体が 31.4 秒 → 1.9 秒）。
>
> 猶予を 0 にしない。処理系が入れ物を先に置いてから SVG を入れる場合に早合点するため。

> [!IMPORTANT]
> **描画は逐次行う。** Graphviz を要する図は 1 枚 400〜700 ms かかる（NFR-011）。**完了検知の監視対象が図の数だけ同時に存在する状態を作らない**。逐次であれば、図と図の間では操作が効く（処理系は図 1 枚の計算の間メインスレッドを止める。NFR-012 の例外。4.95.0 までは「コルーチンで細切れに実行するため UI は固まらない（最大停止 4 ms）」としていた。BUG-030）。
>
> **順番待ち（`pumlengine.js` の約束の鎖（`inTurn`）。本文の図 1 枚ずつと、保存のための描き直し）では、順番が来た時点で描画の世代が今のものか・原文が本文にあるかを確かめてから描き、描かせている器が文書から外れたら完了を待たずに終える**（`waitForPlantUML` の `"gone"`。器そのものが外れたことは `MutationObserver` では分からないため、100 ms ごとに `isConnected` を見る。器だけが外れたときは理由を書かない。4.126.0。P43 の独立したレビュー）。`plantuml.js` は描き終えたときに出力先を `getElementById` で探し、無ければ何も書かない——描いている途中の文書の切り替え・テーマの切り替え（描きかけの器を外す）で外れた器はタイムアウト（10 秒）まで何も起きず、順番待ちの後ろの図（次の文書・描き直し・保存のための描き直し）をその間止めた。

### IMP-234: WaveDrom の読み取りと描画 **MUST**

FR-150 / FR-151 / MD-088〜MD-090 / DSP-274 を実装する（4.131.0）。配置は `js/wave.js`（読み込み・描画・DOM）と `js/waveskin.js`（大きさの見積もり・スキン・色の置き換え。純粋な関数だけ）。

```js
// js/wave.js（lazy.js が再 export する）
export async function ensureWaveDrom()                     // JSON5 → wavedrom.unpkg.min.js → スキン 5 つの順に <script> で読む（IMP-230 の loadScript）
export async function drawWaveDrom(root, gen)              // 鍵の合うブロックのうち、原文が出ていて理由（.wavedrom-error）の無いものを描く（IMP-220 の手順 8 と、GitHub view を切ったとき。IMP-230）。描くものが無ければ資産を読まずに戻る
export async function redrawWaveDrom(root, gen)            // テーマの切り替え（IMP-243）。描けた図を描き直す。描けなかった図・編集欄を開いているブロックは描き直さない
export async function renderWaveDromImage(source, theme, { transparent }) // PNG 保存（IMP-255）。SVG の文字列を返す
export function sourceElement(block)                       // 原文の pre を作り直す（IMP-269。行の包み付き。drawing.js の sourcePre）

// js/waveskin.js
export function diagramKind(value)                         // 'signal' | 'reg' | 'assign' | null
export function exceedsLimits(value, kind)                 // 描く前の見積もりが MD-088 の上限を超えるか。**見積もりに使った数を value に書き戻す**（4.137.0）
export function exceedsDrawn(tree)                          // できた図の木（renderAny の戻り値）の幅・高さ・要素の数が上限を超えるか（4.137.0）
export function skinFor(shape, theme, skins, mono = false) // 形とテーマからスキンを作る（色の置き換え）。mono なら灰色の表と、信号の名前の色も当てる（4.169.0。DSP-275）。shape は monoShape を通したもの
export function monoShape(shape)                           // 図の見た目が mono のときの形（下の 4。4.169.0）
export function recolor(tree, theme, canvas, mono = false) // できた図の木の、地・下敷き・矢印の色を直す。canvas は下敷きの色（null なら塗らない）。mono なら矢印とビットの配置の欄の色も（4.177.0。DSP-275）
```

**資産を読み込めなかったとき**: `ensureWaveDrom()` は、どれかのファイルを読み込めないか、読み込んでも `window.JSON5` / `window.wavedrom` が無ければ偽を返す。`drawWaveDrom` はそのとき、対象のブロックすべてに `S.waveFailed` の理由を出し、それぞれ `onDiagramSettled` を呼ぶ（MD-088 の 4 つ目の理由、FR-150, IMP-230。4.132.0 で書き足した）。

**手順**（1 つの図。`waveSvg(source, theme)`）

| # | 処理 | 失敗したとき |
| --- | --- | --- |
| 1 | 原文が 1,000,000 文字を超えないことを確かめ（超えたら `S.waveTooLarge`。4.137.0）、`JSON5.parse(source)` で読む | `S.waveSyntax(文言)`（解析器の `message` から先頭の `JSON5: ` を除いたもの）。**構文エラー（`SyntaxError`）でない例外（深すぎる入れ子の `RangeError` など）は `S.waveFailed`**（4.145.0。行と桁を持たない文言を「読めない」理由として出さない） |
| 2 | `diagramKind` で種類を決める（`signal` / `assign` / `reg` の配列があり、空でない。`signal` は入れ子のグループの中まで見て、信号が 1 つも無ければ空とみなす）。**`signal` → `assign` → `reg` の順に、真の値を持つ最初のキーで決め、そのキーが空でない配列でなければ空とみなす**（4.145.0。WaveDrom の `renderAny` と同じ順——別のキーで見積もり、WaveDrom が別のキーで描く食い違いを作らない。`{ signal: "x", reg: [...] }` は描かない） | `S.waveKind` |
| 3 | `exceedsLimits` で大きさを見積もる（数を値へ書き戻す） | `S.waveTooLarge`。例外（深すぎる入れ子など）なら `S.waveFailed` |
| 4 | `config.skin` を決める（形は原文、明暗はテーマ。MD-088。**図の見た目の設定が `mono` なら、形は `waveskin.js` の `monoShape(原文の形)` で決める**——`default` と知らない名前は `lowkey`、`lowkey` はそのまま、幅の形（`narrow` / `narrower` / `narrowerer`）は幅を保ったまま色だけを灰色に置き換える（**DSP-275 の WaveDrom の表**。Dark は、その後に DSP-274 の Light → Dark の表を当てる）。**`mono` の形を決めるのは波形（`signal`）だけで、`reg` と `assign` は今どおり標準か `dark` とする**（4.171.0）。MD-092。4.169.0）。波形なら、全角を含む信号の名前の幅を測って渡す（下記） | — |
| 5 | `wavedrom.renderAny(0, value, skins, false, false)` で図の木を作り、**`exceedsDrawn` でできた図の大きさを確かめ**（4.137.0）、`recolor` で色を直し、`wavedrom.onml.stringify` で SVG の文字列にする | 上限を超えたら `S.waveTooLarge`、例外なら `S.waveFailed`。**できた図の幅か高さが 0 以下（負の `vspace` など）でも `S.waveFailed`**（4.145.0。大きさの無い画像を「描けた」としない） |

- **`WaveDrom.ProcessAll`・`eva`・`RenderWaveForm`・`EditorRefresh` を呼ばない**（MD-089）。`eva` は原文を `new Function` で実行し、ほかの 3 つはそれを呼ぶか、本文の DOM を直接書き換える。**使うのは `renderAny` と `onml.stringify` の 2 つだけとし、呼び出しを `wave.js` の 1 か所に閉じ込める。**
- **出し方**: `<div class="wavedrom-rendered media-frame"><img alt="WaveDrom diagram" width="…" height="…" src="data:image/svg+xml;charset=utf-8,…"></div>` を作り（`alt` は `S.waveAlt`。IMP-290。**`width` / `height` には、できた図の幅と高さを書く**——本来の大きさをここから読む（IMP-228）。表示の大きさは CSS の `max-width: 100%; height: auto` で決まり、変わらない。4.137.0）、`await img.decode()` の後で原文の `pre` と入れ替える（Mermaid と同じ。描き終えるまで原文を見せる）。**SVG の文字列を `innerHTML`・`DOMParser` などで画面の DOM に入れない**（MD-089, IMP-220）。`decode()` に失敗したら `S.waveFailed`。
- **描けなければ、原文を残し、理由の行（`p.wavedrom-error`）を前に添える**（Mermaid の `.mermaid-error` と同じ形。DSP-274）。
- **大きさの見積もり**（MD-088 の表。4.137.0 で、W1 と L1 で測り、乱数で作った原文を 16,000 通りあまり通して書き直した）:
  - **`config` が普通のオブジェクトでなければ、空のオブジェクトに置き換えてから書き戻す**（4.145.0。WaveDrom は `config` の中の値だけを読むため、描き方は変わらない）。
  - **数を読み、読んだ数を `value` に書き戻してから見積もる。** 数と文字列だけを `Number(値)` で読み（文字列の `"1e6"` も数）、ほかの値（配列・真偽値など）と読めない値は既定の値（`period`・`hscale`・`lanes` は 1、`phase`・`bits` は 0、`hspace` は 800、`fontsize` は 14）とする。書き戻すのは、信号の `period`・`phase`、`config` の `hscale`・`hbounds`（2 つの数でなければ消す）、欄の `bits`（負の値は 0）、`config` の `bits`（1 未満なら消す）・`lanes`・`hspace`・`vspace`・`fontsize` である。**書き戻さずに渡すと、WaveDrom が別の数として読む**——`bits` が文字列だと足さずにつなげ、`config.bits` は欄の合計を上書きする（どちらも短い原文で画面が固まった）。**書き戻しても、ふつうの図の SVG は 1 文字も変わらない**（検証用データと WaveDrom の説明の例の 36 枚で確かめた）。
  - `hscale` は WaveDrom と同じく 1〜100 に丸め、**`period` は 1 以上、`lanes` は 1 以上に丸めてから足す**（負の値で合計を小さくさせない。MD-088。`period` の丸めは見積もりだけ）。**信号ごとの部品の数は、`wave`・`over`・`under`・`node` のうち最も長い文字列の長さ × 2 × `period` × `hscale`** とし、合計に `phase` × 2 ＋ `hbounds` の始まり × 2（負なら 0）を足す——WaveDrom は、隠れる部品を 1 つずつ取り除くループを回し、`phase: 1000000000` でメモリを使い続ける。`over` と `under` は長さの 2 乗で遅くなる。
  - **波形の幅は「信号ごとの部品の数 × 20 px」（標準の形の 1 つの幅）の最大、高さは「信号の数 × 30 px」、ビットの配置の幅は `hspace`、高さは `vspace`（無ければ（`attr` の数の最大 ＋ 4）× `fontsize`）× `lanes` と見積もる。** ビットの配置のビット数は、`config.bits` があればそれと、欄の合計の大きい方とする。**ラベルの数**（MD-088）は、欄ごとに、またがる段の数 × ラベルの重みの合計とする。**論理回路の節は、`assign` の配列の要素を、入れ子の配列とその中の要素まで 1 つずつ数える**（試作の数え方。4.133.0 で書き足した。判定は UT-825 の `checkWaveLimits`）。**比べるときは「上限以下である」を条件にする**（`Infinity` と `NaN` をすり抜けさせない。JSON5 は `Infinity` を数として読む）。
  - **信号と節は、再帰ではなく積み上げ（配列のスタック）でたどる**（4.137.0。入れ子が数千段の原文で、見積もりそのものがスタックを使い切る）。
- **できた図の確かめ**（`exceedsDrawn`。4.137.0）: 図の木の一番外の `width` / `height` が 100,000 以下であることと、木の要素（配列）の数が 40,000 以下であることを見る。**見積もりに入らないもの——矢印の本数・信号の名前の長さ・上線の数——をここで止める。** 図の木を作るところまでは軽く（L1 でも 0.5 秒以内）、時間がかかるのは `img` に入れた後である。
- **スキン**（MD-088, DSP-274）: 標準の形を Dark で描くときは、WaveDrom の `dark` をそのまま使う（形は標準と同じ）。ほかの 4 つの形を Dark で描くときは、スキンの `style` の中の**色の値**を、Light → Dark の対応表で置き換える。**クラスの番号（`.s1` など）で対応を取らない**——`dark` と `narrowerer` は番号が 1 つずれており、白地に白文字のマスができる（試作で起きた）。置き換えの表は `waveskin.js` に持つ。**あわせて、`dark` スキンの文字と見出しの規則（`.s` + 番号の形でないもの——`text`・`.h1`〜・`.info` など）を、置き換えた `style` の後ろに足す**——ほかの形のスキンは文字の色を指定しておらず、足さないと信号の名前が黒いまま残る。`reg` と `assign` は、テーマに合わせて標準か `dark` を使う（`config.skin` に書く。`reg` と `assign` の描き方は `config.skin` が `dark` かだけを見る）。**`skinFor` はスキンの写しを返す**（4.145.0）——WaveDrom はスキンの `<style>` と `<defs>` の要素をそのまま図の木に入れ、`recolor` がそれを書き換える。写さないと、Dark で描いた矢じりの色が、後から Light で描く図に残る。**色の置き換えは `rgb( … )` の形の値も読む**（4.177.0。DSP-275）。**スキンの出どころは 2 つある**: 標準（`default`）は `window.wavedrom.waveSkin`、同梱した 5 つは各ファイルが足す `window.WaveSkin` である。2 つを合わせたものを `skins` として渡す。
- **色の直し**（`recolor`）: 地の矩形は塗らない（`fill: none`）。矢印の上の文字の下敷きは、テーマの `--canvas-default` の値で塗る。Dark の矢印の線と先を DSP-274 の色にする。**波形の切れ目（`gaps`）が下の線を隠す塗り（WaveDrom は地の色の 80 %。`fill:#ffffffcc` / `#1f1f1fcc`）も、下敷きと同じく `--canvas-default` で塗る**（`fill-opacity: 0.8`。4.145.0。利用者の判断。標準でない形の Dark で白い四角が出た）。**Dark では、WaveDrom が要素の `style` に書き込む黒（`#000` / `#000000`。切れ目の線・区分的な線（`pw`）・上線と下線の 1 番の色）を、置き換えの表（DSP-274）と同じく `#fff` にする**（4.145.0。利用者の判断）——要素の `style` はスキンの `<style>` より強いため、WaveDrom の `dark` スキンでも黒のまま残り、暗い地で見えなかった。**下敷きの色は、`wave.js` が IMP-255 と同じく見本の要素の計算後の値から読み、引数で渡す**（値を JavaScript に書き写さない。`waveskin.js` は DOM に触れない）。PNG 保存の `Transparent` では `null` を渡し、塗らない。
- **全角の信号の名前**（MD-088）: 名前が文字列で、ASCII の外の文字を含み、`<` を含まないときだけ、`canvas` の `measureText`（WaveDrom のスキンの文字と同じ書体と大きさ）で幅を測り、`['tspan', { textWidth: 幅 }, 名前]` に相当する形で渡す（WaveDrom が幅として読む値）。`<` を含む名前は WaveDrom の書式なので触らない。
- **同じ `id` の重なり**: WaveDrom の SVG は 1 枚に 200 を超える `id` を持つが、`img` の中なので画面とも、ほかの図とも重ならない。
- **描画は逐次で、待ち時間を持たない**（1 枚 3〜24 ミリ秒。試作の実測）。描いている間に原文の器へ印を付ける工夫（IMP-233 の `data-pending`）は要らない。描画の世代（IMP-230）と `onDiagramSettled` / `onAllDiagramsSettled` の知らせ方は Mermaid と同じにする。
- **テーマの切り替え**（IMP-243）では、描けた図を描き直す（高さの固定も Mermaid と同じ。DSP-370）。描けなかった図は描き直さない。**編集欄を開いているブロック（`.is-code-editing`）は飛ばす**（IMP-264。Mermaid・PlantUML と同じ）。
- **JSON5 と WaveDrom はグローバル（`window.JSON5` / `window.wavedrom` / `window.WaveSkin`）に置かれる。** 固定の `id` を探さないこと（BR-043 の `domids`）は、3.11.1 の配布物のソースで確かめた。

- **曲線の矢じりの向き**（MD-088, NFR-061。4.186.0。[BUG-130](../bugs/2026-12-26-bug-130-wavedrom-arrowhead-webkitgtk.md)）: `-~>`・`<-~>` の線は、終わりの制御点と終点の高さが同じで、WebKitGTK はそのとき `orient="auto"` の矢じりの向きを決められず、いつも右へ向ける。**図の木（`renderAny` の結果）を作った後、矢じりを持つ曲線（`path`）のうち、終点（始まりに矢じりがあれば始点）と、その隣の制御点が同じ位置のものだけ、その制御点を、もう 1 つの制御点の方へ 0.1 % ずらす**（`80, 60` → `79.976, 59.94`）。配置は `wave.js` の `aimArrows` で、`recolor` の後、文字列にする前に直す。直線と折れ線は触らない（4.190.0）。線の形は見分けられないほどしか変わらない。W1 と L1 で分けない（分けると、保存した PNG が環境で変わる）。同梱の WaveDrom は改変しない（BR-042）。

### IMP-235: Mermaid の見た目の設定 **MUST**

FR-073 / MD-092 / DSP-275 を実装する（4.169.0）。配置は `js/mermaidstyle.js`（IMP-231 の設定の組み立ても、ここへ移す）。**DOM も `state` も読まない純粋な関数だけとする**（描画スモークが直接読む。BR-054）。

```js
// js/mermaidstyle.js — import してよいのは diagramcolors.js だけ（IMP-200）
export function mermaidConfig({ dark, style, color, type = '' })  // mermaid.initialize に渡す設定（4.177.0 で isChart を type に替えた）
// style: 'default' | 'mono' | 'classic' | 'github'。color: '' か DSP-275 の名前（style が 'default' のときだけ使う）
// type: 図の種類（mermaid.parse の diagramType。調べていなければ空文字）。グラフかどうか（下の CHART_TYPES）は中で見る
export function effectiveStyle(setting, gitHubView, own)   // { style, color }。GitHub view の間は 'github'、
                                                           // 図が自分で見た目を指定していれば 'default' の色なし（'github' を除く。MD-092）
export function hasOwnStyle(parsed)                        // 図が自分で見た目を指定しているか（下記）
export function needsParse(setting)                        // 描く前に mermaid.parse を呼ぶ必要があるか（下記。4.177.0）
export function labelFixes({ dark, style, color, type })   // 変数では色を分けられない文字の直し方（{ selector, color, outside } の並び。下記。4.177.0）
export const CHART_TYPES                                   // 色分けの並びを渡さない図の種類
```

| `style` | 渡す設定（共通の 4 つ（IMP-231）に足すもの） |
| --- | --- |
| `default`、色なし | `theme: dark ? 'dark' : 'default'` だけ（4.168.0 のまま） |
| `default`、色あり | 上に `themeVariables` を足す。**DSP-275 の 5 つの色から作る**: `mainBkg`（箱の地）・`nodeBorder`（箱の枠）・`lineColor`（線）・`textColor`（箱の外の文字）・`nodeTextColor` / `primaryTextColor` / `classText`（箱の中の文字）・**`clusterBkg`（サブグラフの地。画面の地の色。`Midnight` の Light だけ `#e0f2fe`。4.336.0。BUG-245）・`clusterBorder`（サブグラフの枠。線の色）**（4.171.0 で書き足した。DSP-275）・**`compositeBackground` / `compositeTitleBackground` / `altBackground`（状態遷移図の複合状態の地・題の地・複合状態の中の複合状態の地。`clusterBkg` と同じ値。最後の 1 つは 4.187.0。[BUG-131](../bugs/2026-12-26-bug-131-nested-state-tint.md)）・`labelBoxBorderColor`（シーケンス図の `loop` の見出しの枠。箱の枠）**（4.173.0。渡さないと、既定の色が 1 つだけ残る。仮の実装で UT-835 を動かして分かった）と、**色分けの並び `borderColorArray` / `bkgColorArray`（12 個ずつ）**。**何を渡すかは図の種類で分ける**（下の表。4.172.0） |
| `mono` | `theme: dark ? 'redux-dark' : 'redux'` と `fontFamily`（`Default` のテーマと同じ書体の並び）。**グラフには、Light でも Dark でも、DSP-275 の灰色の並びを渡す。** グラフごとに色の出どころが違うため、同じ並びを `pie1`〜・`cScale0`〜・`bkgColorArray`・`fillType0`〜・`xyChart.plotColorPalette`・`quadrant1Fill`〜・`venn1`〜と、ガント・イベントモデリング・クネビン・ウォードリーの専用の名前で渡す（その図に無い名前は使われない。4.177.0）。**箱の図には、下の表の「決まった色を持つ部品」の変数を、白黒の値で渡す**（渡さないと、`Note` が黄色、C4 の図が青のまま残る）。JSON の図の値の色（`jsonKeyColor` ほか）も文字の色にする |
| `classic` | `theme: dark ? 'classic-dark' : 'classic'` だけ |
| `github` | IMP-231 の `GitHub view` の設定そのまま（`GITHUB_DIAGRAM` と `GITHUB_LIGHT` / `GITHUB_DARK`）。**ラベルの絞り込み（`ghlabels.js`）・線のラベルの枠・Markdown の文書の中での器の最低の高さ（`github.css` の規則）も同じにする**——器に `is-github` のクラスを付け、CSS は `#app[data-view="github"]` の代わりに `.markdown-body.is-markdown .mermaid-rendered.is-github` で当てる（**Mermaid ファイルには効かない**。`GitHub view` と同じ。FR-072, DSP-024。4.171.0） |

**色を選んだときに渡す変数**（4.172.0。同梱の Mermaid 13.0.0 で、箱の図 9 種類・グラフ 9 種類を 5 色の Light と Dark のうち 4 通りで描いて確かめた）

| 図の種類 | 渡すもの |
| --- | --- |
| 箱の図（下の 2 行のほか。知らない種類を含む） | 上の行の変数のすべてと、**`signalColor` / `actorLineColor`（線）・`signalTextColor` / `loopTextColor` / `titleColor`（箱の外の文字）・`noteBkgColor`（箱の地）・`noteBorderColor`（箱の枠）・`noteTextColor`（箱の中の文字）**。並びは、`borderColorArray` が箱の枠、`bkgColorArray` が箱の地。**テーマの色と別に決まった色を持つ部品**（4.177.0。`Mono` でも渡す）: 上の `Note` の 3 つ・**`sequenceNumberColor`（箱の地。番号は線の色の丸の上に乗る）**・C4 の図（`c4PersonBgColor` ほか 8 種類の部品の地と枠、`c4ElementTextColor` / `c4ElementAltTextColor`、`c4RelationColor` / `c4BoundaryColor`）・構文図（`railroadTerminalFill` ほか）。**`Midnight` の Light のためのもの**（同）: `requirementTextColor` / `packetLabelColor`（箱の中の文字）・`jsonStringColor`（箱の外の文字。値の行は本文の地に乗る） |
| フローチャート（`flowchart-v2` ほか）と状態遷移図（`stateDiagram`） | 同じ変数。**並びだけが違い、`borderColorArray` が線、`bkgColorArray` がサブグラフの地**（`clusterBkg` と同じ値）——Mermaid 13 のフローチャートは、サブグラフの色を `clusterBkg` より先に並びから取る。箱の地を渡すと、`Midnight` の Light でサブグラフの題が濃い地に沈み、ほかの色でも「サブグラフの地は画面の地の色」（DSP-275）にならない。**`clusterBkg` だけを変えて並びを変えないと、フローチャートでは何も変わらない**（4.336.0。[BUG-245](../bugs/2027-01-01-bug-245-container-shadow-inside.md)） |
| グラフ（`CHART_TYPES` にある種類） | **`textColor` と `titleColor`（箱の外の文字）と、`critTextColor`（白。ガントの「急ぎ」の帯の上の文字。箱の外の色では、赤い地の上で 2.3〜2.4 にしかならない色がある。4.177.0）だけ。** ほかの変数を渡すと、`Midnight` の Light で、棒と折れ線の軸の文字が白い地に、マインドマップの根と Git グラフの枝の名前が濃い地に沈む |

- **`classText` と 2 つの並びを省かない**（実現性検討の試作で確かめた）。並びが無いとシーケンス図・クラス図・ER 図に図の種類ごとの色分けが残り、`classText` が無いと `Midnight` の Light でクラス図の文字が箱の地と同じ色になって読めない。
- 図の題・凡例・線のラベルの文字は、上の表の変数で箱の外の文字の色になる（4.171.0 で実装の初めに確かめるとしていたものを、4.172.0 で確かめた）。**要求図（`requirementDiagram`）の箱の中の文字は `requirementTextColor` で直る**（4.177.0）。
- **変数では色を分けられない文字は、`bindFunctions` でラベルを差し込んだ後に、`labelFixes` の返す選択子の要素へ色を当てる**（4.177.0。`lazy.js` の `mountDiagram`。HTML のラベルは `color`、SVG の文字は `fill`。`themeCSS` では効かない）。要るのは、箱の中と外の文字の色が違う `Midnight` の Light だけで、ほかでは空の並びを返す。**箱の外の文字にするもの**: シーケンス図の人型など（`.actor-man`）とデータベース（`.participant-database`）の下の名前・クラス図の多重度（`.edgeTerminals`）と丸いインターフェース（`.node.interface`。クラス図だけ）・ZenUML の題（`.zenuml-title`）・**フローチャートの、塗った箱の外にある文字**（`outside`。箱の無い形（`text`・`brace` など）と、絵（`icon`・`img`）の上下の名前。`lazy.js` の `isOutsideLabel` が、Mermaid の書いた形の塗りと位置の**属性**で見分ける。**描いた大きさは測らない**——編集欄を開いて隠している間は 0 になる。**`click` を付けた部品では、形と名前が部品（`.node`）の直下に無い**——URL を付けると `a` の中に入り、説明を付けると `title` が前に入る。`a` があればその中を、無ければ直下を見て、`title` は形に数えない。4.332.0。[BUG-242](../bugs/2027-01-01-bug-242-midnight-link-node-label.md)）。**箱の中の文字にするもの**: 特性要因図の頭と大骨の箱（`.ishikawa-head-label`・`.ishikawa-label.cause`）。
- **全 30 種類の図を、5 色と `Mono` の Light と Dark で描いて、文字と地のコントラスト比を測った**（4.177.0。同梱の 13.0.0）。3 を割って残るのは、書いた人が付けた色の上の文字と、クネビンの Dark の 1 つの領域（Mermaid の既定の色のまま。色を選ばなくても同じ）だけである。
- **`xychart` の軸と題の文字は、`textColor` / `titleColor` を渡しても既定の色のままである**（4.173.0。同梱の 13.0.0）。どの色の設定でも、Light でも Dark でも読めるので、そのままにする。
- **グラフ（`CHART_TYPES`）に並びを渡さない。** 渡すと円グラフの項目がすべて同じ色になる。種類の名前は `mermaid.parse(source)` が返す `diagramType` で見る。`CHART_TYPES` は `pie`・`xychart`・`sankey`・`quadrantChart`・`journey`・`timeline`・`mindmap`・`gitGraph`・`gantt` と、**`radar`・`treemap`・`venn`・`cynefin`・`wardley`・`eventmodeling`**（4.177.0 で足した。項目か領域の色に意味があり、箱の図として扱うと、色がすべて同じになるか、`Midnight` の Light で文字が沈む）とする。**知らない種類は箱の図として扱う**（資産の更新で種類が増えたら、描画スモークの図と DSP-275 を見直す）。
- **図が自分で指定した見た目の見分け**（`hasOwnStyle`。MD-092）: `mermaid.parse` の結果に設定（`config`）が入っていればそれを見て、`theme`・`themeVariables`・`themeCSS`・`look` のどれかがあれば真とする。**使うのは `mermaid.parse` の結果（`config`）とする**（同梱の 13.0.0 で、`---` の `config:` も `%%{init: …}%%` も `config` に入ることを確かめた。4.172.0）。`mermaid.parse` が失敗した図（構文エラー）は偽とし、そのまま `render` に進めて、今までどおり理由を出す（FR-023）。
- **`parse` を呼ばないのは、色なしの `default` と `github` のときだけとする**（4.171.0 で `classic` を見分ける側に移した）。色なしの `default` は、図が自分で書いた指定が元から勝つ（`themeVariables` を渡さない）ため、見分けなくてよく、今までの表示の速さも変わらない。**`classic` は見分ける**——`themeVariables` か `themeCSS` だけを書いた図は、`classic` ではなく `default` の上に重ねる（MD-092。書いた人の色と設定の色を混ぜない）。
- **図ごとに設定が変わりうる**（グラフか・自分で指定しているか）ため、`renderOnce`（IMP-231）は**図 1 枚ごとに `initialize` と `render` を組で呼ぶ**。順番待ちは今までどおり `lazy.js` の 1 本とする。
- PNG 保存の描き直し（IMP-255）と拡大画面は、同じ設定を使う。**`Colors` で選ぶのは `dark` だけである**（FR-123）。

- **`Mono` の入れ物の地と枠**（MD-092, DSP-275。4.186.0。[BUG-127](../bugs/2026-12-26-bug-127-mono-subgraph-tint.md)）: `Mono` では、`clusterBkg`・`clusterBorder`（サブグラフ・名前空間など）と、`compositeBackground`・`compositeTitleBackground`・`altBackground`（状態図の囲み）にも、DSP-275 の灰色を渡す。値は `diagramcolors.js` に置く。グラフの種類（`CHART_TYPES`）でも同じでよい（使われない）。

### IMP-236: PlantUML の見た目と `!theme` **MUST**

FR-073 / FR-024 / MD-083 / MD-092 / DSP-275 を実装する（4.169.0）。配置は `js/pumlstyle.js`（純粋な関数だけ）と、呼び出し側の `js/puml.js`（IMP-233）。

```js
// js/pumlstyle.js — import してよいのは diagramcolors.js だけ（IMP-200）
// 描くのは pumlengine.js の paintStyled(holder, lines, dark)。state の設定を読んで planPlantUML を通し、エラー図と空の図なら描き直す（4.177.0）
export function followsSetting(lines)                        // 設定を当てる図か。!theme を書いた図と @startcreole の図で偽（MD-092。4.177.0）
export function labelFix(lines, { dark, style, color })      // <style> では色を分けられない文字の直し方。無ければ null（下記。4.177.0）
export function planPlantUML(lines, { dark, style, color }) // { lines, dark, inserted, lightGround }
export function isErrorDiagram(text)                         // 処理系が返した図がエラー図か（図の中の文字 textContent を渡す）
export function usesTheme(lines)                             // 行の頭に !theme（from を伴わないもの）があるか
```

**渡す行の組み立て**（`planPlantUML`）

| `style` | 差し込む行（`@start…` の行のすぐ後ろ） | `dark` | `lightGround` |
| --- | --- | --- | --- |
| **どれでも、`followsSetting` が偽の図**（4.177.0） | 無し | テーマのまま | 偽 |
| `default`、色なし | 無し | テーマのまま | 偽 |
| `default`、色あり / `mono` | 下の行（`Midnight` の Light は、後ろの行を足す。4.172.0 で `arrow` を、4.177.0 で `activityBar` から下を足した） | テーマのまま | 偽 |
| `classic` | `skin rose` | **偽**（Dark でも明るい色で描く。MD-092） | **テーマが Dark なら真** |

```
<style>
root {
LineColor <線>
FontColor <箱の外の文字>
}
element {
BackgroundColor <箱の地>
LineColor <箱の枠>
FontColor <箱の中の文字>
}
arrow {
LineColor <線>
FontColor <箱の外の文字>
}
activityBar {
BackgroundColor <線>
LineColor <線>
}
circle {
start,stop,end {
BackgroundColor <線>
LineColor <線>
}
}
document {
title,header,footer,caption {
BackgroundColor transparent
LineColor transparent
}
}
ganttDiagram {
task {
BackgroundColor <箱の地。mono では DSP-275 の項目の地の 3 つ目>
}
undone {
BackgroundColor transparent
}
milestone {
BackgroundColor <線>
LineColor <線>
}
}
</style>
```

- **`element` に色を渡すと、箱でない部品まで同じ色になる**ので、`arrow` から下で直す（4.177.0 で 4 つ足した。種類ごとに描いて、目で見て見つけた。文字のコントラスト比では見つからない）。`activityBar` は `fork` の棒（状態遷移図の棒も同じ名前）、`circle` は開始・終了の丸で、無いと棒は地に溶け、開始の丸は白抜きになる。`document` は題・見出し・脚注で、無いと箱の枠が付く。`ganttDiagram` は、終えた分と残りの塗り分けを残す（`mono` の箱は本文の地と同じ色なので、終えた分を灰色にする）。

- **`arrow` の 4 行を省かない**（4.172.0）。矢印も `element` の一種なので、無いと、線が枠の色に、矢印の文字が箱の中の文字の色になる（`root` の値は使われない。`Midnight` の Light では、矢印の文字が白い地に白で出た。同梱の 1.2026.10 で確かめた）。原文の `skinparam ArrowColor`・`-[#色]>`・`!theme` は、足した後も勝つ（同）。
- **`Midnight` の Light だけ、`</style>` の前に次の行を足す**（入れ物と、箱の外に名前が出る部品を明るい地にする。DSP-275。4.172.0）。ほかの 9 通りでは足さない。シーケンス図・クラス図・アクティビティ図・コンポーネント図・配置図・状態遷移図・ユースケース図・ガント・マインドマップ・WBS・JSON・YAML・タイミング図で、文字がすべて読めることを確かめた。**EBNF と正規表現の図（`@startebnf` / `@startregex`）は、箱の中の文字と外の文字を 1 つの指定で決める**ので、地だけを薄い色にして両方読めるようにする（最後の `element { ebnf,regex { … } }`。4.177.0。名前は `ebnfDiagram` ではなく `ebnf` で、`element` の中に書く。外に書くと図の全体に地が敷かれる）。

```
group,partition,package,frame,folder,rectangle,node,cloud,card,storage,artifact,stack,actor,boundary,control,entity,database,collections,queue,interface,label,box,delay,composite {
BackgroundColor #e0f2fe
FontColor <箱の外の文字>
}
stateDiagram {
state {
body {
BackgroundColor #e0f2fe
FontColor <箱の外の文字>
}
}
}
ganttDiagram,timingDiagram {
BackgroundColor #e0f2fe
FontColor <箱の外の文字>
timeline {
BackgroundColor #e0f2fe
FontColor <箱の外の文字>
}
}
port {
FontColor <箱の外の文字>
}
classDiagram {
circle {
FontColor <箱の外の文字>
}
}
element {
ebnf,regex {
BackgroundColor #e0f2fe
FontColor <箱の外の文字>
}
}
chartDiagram {
FontColor <箱の外の文字>
}
```

- 色の値は DSP-275 の表から取る。**`@start…` の行が無ければ、原文の先頭に差し込む**（4.171.0）。Markdown のブロックでは `@startuml` を省けて（IMP-119 は中身をそのまま渡す）、処理系が自分で補って描く（1.2026.10 の `plantuml.js` を読んで確かめた）。差し込まないと、図は出るのに設定だけが黙って効かない。`<style>` と `skin rose` を先頭に置いても効く（同梱の 1.2026.10 で確かめた。4.172.0）。PlantUML ファイルの図（IMP-126）には、いつも `@start…` の行がある。
- **`lightGround` が真の図の器（`.plantuml-rendered`）には `is-light-ground` のクラスを付け、CSS で白い地を敷く**（DSP-272）。**SVG そのものは変えない**（PNG の `Transparent` に地を残さない）。拡大画面（IMP-253）は中身の器へ、同じ印を引き継ぐ。**PNG 保存（IMP-255）は、印を見ずに、保存する色で決め直す**（4.171.0）。
- **差し込むと原文が 10 行を超えるので、短い図でも、前に描いた図の種類に引きずられるようになる**（4.173.0。[BUG-103](../bugs/2026-12-20-bug-103-plantuml-previous-kind.md)）。捨てる図を先に描かせる（IMP-233 の 6）。
- **状態遷移図の出入り口（`<<entryPoint>>`・`<<exitPoint>>`・`<<inputPin>>` など）の名前は、状態の名前と同じ指定を使うのに箱の外に出る**ので、`<style>` では分けられない。**描いた後に、`labelFix` の返す文字（図の一番外の `g` の直下の `text` で、色が箱の中の文字のもの）の `fill` を、箱の外の文字の色に替える**（4.177.0。`Midnight` の Light だけ）。図の種類は SVG に書かれないので、原文に出入り口の印があるときだけ行う。
- **リンクの文字が地に沈むとき、色を替える**（`linkcolor.js` の `fixPlantUMLLinks(svg, dark, lightGround)`。MD-092, DSP-275。4.331.0。[BUG-241](../bugs/2027-01-01-bug-241-diagram-link-color-dark.md)）: 処理系は `[[URL 文字]]` を、明暗にも `<style>` にも従わず、`<a>` の中の `<text fill="#0000FF">` で書く。**`paintStyled` が SVG を得たら、差し込みの有無に関わらず**（色なしの `Default`・`!theme`・`@startsalt`・エラー図のときに描き直したものも）、最後に 1 回行う。
  - `skinparam hyperlinkColor` を差し込む形にしない——色なしの `Default` では何も差し込まない決まり（MD-092）が崩れ、エラー図の行番号もずれる。
  - **文字の真下の地は、SVG の属性の座標から求める。** 描かせる器は隠れていて（DSP-272）、`getBBox` は大きさを返さない。文字の 1 文字目の中央あたり（`x`・`y`・`font-size` から求める。処理系は文字の幅を書かない）を囲む図形のうち、文書の順で文字より前にある、いちばん後のものの `fill` を地とする。同梱の PlantUML は、図形を `rect`・`circle`・`ellipse`・`polygon`・`path` で書き、`path` の命令は絶対座標の `M`・`L`・`C`・`A` だけで、`transform` は使わない。
  - 形の輪郭ではなく、外接する四角で囲むかを見る（ひし形や雲の角では外れることがある。外れても、替える前か後のどちらかの色になるだけである）。
  - `fill` が `#rrggbb` で読めない図形（`none`・グラデーション）と、半分より透ける図形は数えない。どの図形の中にも無ければ、`--canvas-default`（`lightGround` が真なら白）を地とする。
- **エラー図が返ってきたら（`inserted` が真で、`isErrorDiagram` が真。**図に何も描かれていないときも同じ**。4.177.0。Dark では、地の四角が 1 つだけ入る）、差し込む前の行と、テーマのままの `dark` で描き直し、その結果を出す**（MD-092）。1 回だけ行う。**描き直したエラー図の器には `is-light-ground` を付けない**（テーマのままの色で描いているため。4.171.0）。`isErrorDiagram` は、図の中の文字に処理系のエラーの見出し（`[From … (line <数>) ]` の形）があるかで見る。**この形が変わっても、行番号が差し込んだ分だけずれて出るだけで、図は出る**——描画スモークが行番号を見て気づく（BR-054）。
- **差し込んだ行を、`ownSource`・コピー・編集欄・行番号のどこにも見せない**（渡す写しだけを変える）。

**`!theme`**（MD-083, MD-085）

- `usesTheme` が真の図を描く前に、`drawing.js` の `loadScript("vendor/plantuml/themes.js")` を待つ。ファイルは `globalThis.PLANTUML_THEMES` に定義を置き、処理系が描くときに引く。**待つのは `pumlengine.js` の `ensureThemes(lines)` の 1 か所とし、本文の図（`puml.js`）と PNG 保存のための描き直し（`renderPlantUMLImage`）の両方が、描く前に呼ぶ**（4.176.0。`!theme` の無い図では、すぐに戻る）。
- **順番待ち（IMP-233 の `inTurn`）の外で待つ**（4.176.0）。中で待つと、読む間、切り替えた先の文書の図まで止める（読み込みを 1.5 秒遅らせた検査で、次の文書の図が 1.3 秒遅れた。外に出した後は 0.1 秒）。
- **`usesTheme` は、行の頭の空白を許し、大文字の `!THEME` は数えない**（4.176.0）。処理系は大文字のものを構文エラーの図にする（同梱の 1.2026.10）。Go 側の取り込み指令の検査（IMP-119）が大文字と小文字を区別しないのは、拒む側だからである。
- **読み込めなければ、その図は描かずに `S.pumlFailed` の理由を出す**（原文は残す）。描くと、`!theme` が黙って無視された図になるためである（`v1.0.0` からの症状）。`!theme` の無い図はそのまま描く。
- `plantuml.js` を読んだ後に `themes.js` を読んでも効く（1 つ目の文書に `!theme` が無く、2 つ目の文書にあるとき、この順になる。同梱の 1.2026.10 を Chromium で描いて確かめた。4.172.0。W1 の本物の実行ファイルと、W1・L1 の DOM 検査でも効いた。4.176.0。手動テストは E2E-455）。実機で効かなければ、PlantUML の資産と一緒にいつも読む形に改め、MD-085 と AR-021 を直す。
- **`themes.js` に無い名前を書くと、処理系は自分でも、ページの直下の `themes.js` を読みに行って失敗する**（404。4.173.0。同梱の 1.2026.10。本物の実行ファイルでも 404 になり、エラー図が出る。4.176.0）。図は `Cannot load theme …` のエラー図になり、ほかの図は変わらない。**同じ名前のファイルをページの直下に置かない。** アイコンと絵文字の `openiconic.js` / `emoji.js` と同じ形である（UT-827 のケース 9）。
- **`!theme` の判定は、Go 側の取り込み指令の検査（IMP-119）とは別に行う**。`from` を伴うものは Go 側が拒んでおり、ここへは来ない。

## 12.5 操作（IMP-240 系）

### IMP-240: ペインの開閉とリサイズ **MUST**

FR-034 / FR-035 / FR-043 / UI-030 / UI-040 を実装する。

```js
// js/panes.js
export function initPanes(deps)      // { focusViewer }（4.132.0）。起動時に 1 度（IMP-211）。ペインの見出しの文字を入れ、リサイザを配線する
export function applyPanes(config)   // 起動時に設定値（ConfigDTO の開閉と幅）を state とペインへ写す（IMP-211。4.105.0 で書き足した）
export function togglePane(name)     // 'outline' | 'filetree'。**表示になったかを返す**
export function setPaneWidth(name, px)
export function applyResponsive()    // ウィンドウ幅に応じた一時的な非表示（IMP-246）
```

- **ペインの見出しの文字（`Files` / `Outline`。UI-030, UI-040, DSP-111）は、`initPanes` が `strings.js` の `paneFiles` / `paneOutline` から入れる**（IMP-202, IMP-290）。文字は変わらないため、起動時の 1 度でよい。**v1.0.0〜v1.1.0 は、どのモジュールも入れておらず、見出しの行が空のまま出ていた**（4.90.0 で担当を書いた。[BUG-028](../bugs/2026-11-09-bug-028-pane-title-empty.md)）。
- 開閉は `hidden` 属性の切り替えと、対応するリサイザの表示切り替えで行う。
- **隠すペインの中にフォーカスがあれば、`hidden` にする前に `deps.focusViewer()` で本文ペインへ移す**（UI-051。4.132.0。利用者の判断）。**`hidden` を書く 1 か所で行い、契機ごとに書かない**——ショートカット・ツールバーのボタン・幅の不足による一時的な非表示（IMP-246）のすべてに効かせるためである（ボタンを押したときは、フォーカスがボタンにあるので動かない）。拡大画面とダイアログの表示中は `focusViewer` が何もしない（IMP-220）が、その間のフォーカスはペインの中に無い。v1.0.0 からどの契機でも移しておらず、フォーカスが `body` へ落ちていた。
- **ファイルツリーが非表示から表示になったら、ツリーを読み直す**（[FR-035](02-functional.md) の 1 番目の契機）。`filetree.js` の `loadTreeRoot` を呼ぶ。
  - **`panes.js` から `filetree.js` を呼ばない。** `togglePane` は「表示になったか」を返すだけとし、**契機の判断は `main.js` に置く**（IMP-201 の依存の明示）。ここで呼ぶと、ペインの開閉というひとつの関心にツリーの読み込みが混ざる。
  - **ツールバーのボタンとショートカットの両方が同じ関数を通るようにする。** 片方だけに足すと、経路によって挙動が変わる。
  - **表示になったときだけ呼ぶ。** 閉じる操作や、既に開いている状態では呼ばない。`ReadDir` は毎回ディスクを読む（IMP-310）ため、大きなディレクトリで引っかかる（NFR-020）。
  - `loadTreeRoot` はツリーを作り直すため、**利用者が開いていたディレクトリの展開状態は失われ、表示中の文書までの経路だけが開き直される**（`revealCurrent`。DSP-331）。FR-035 は展開状態の保持を求めていない。
  - **非表示になったら、ツリーのフィルターの枚を閉じる**（`treefilter.js` の `closeTreeFilter(false)`。UI-033 の「自動で閉じる場合」。IMP-271）。読み直しと同じく `togglePane` の戻り値を見て `main.js` が呼ぶ（`panes.js` は `treefilter.js` を呼ばない）。枚の中にフォーカスがあれば本文ペインへ移る（IMP-271）。4.105.0 で書き足した（IMP-271 がここを指していたが、書いていなかった）。**並べ替えの枚も同じく閉じる**（`treesort.js` の `closeTreeSort(false)`。UI-034 の「自動で閉じる場合」。IMP-272。4.116.0）。
- **再読み込み操作（[FR-015](02-functional.md)）でもツリーを読み直す**（FR-035 の 2 番目の契機）。`Reload()`（IMP-310）は表示中の文書を開き直すだけでツリーに触れないため、**フロントエンドが続けて `loadTreeRoot` を呼ぶ。**

> [!IMPORTANT]
> **FR-035 は再読み込みの契機を 6 つ定めている（4.73.0 で 3 つから 5 つに、4.116.0 で 6 つになった）。担当を分けて書く。**
>
> | # | 契機 | 担当 |
> | --- | --- | --- |
> | 1 | ツリーペインを非表示から表示に切り替えたとき | **本 ID**（`togglePane` の呼び出し側） |
> | 2 | 再読み込み操作（FR-015）を行ったとき | **本 ID**（`reloadCurrent` の後段） |
> | 3 | ディレクトリノードを折りたたんでから再度展開したとき | [DSP-330](22-display-states.md)（展開のたびに `ReadDir` を呼ぶ） |
> | 4 | ツリーの右クリックメニューか「上へ」（4.131.0）でツリールートを変えたとき（4.73.0） | IMP-270 / IMP-273（`SetTreeRoot` / `SetTreeRootUp` の戻り値で `loadTreeRoot`。1 つ上へ移したときは、開いていたディレクトリを保つ） |
> | 5 | ツリーのフィルターを切り替えたとき（4.73.0） | IMP-271（展開の状態・強調・スクロール位置を保って読み直す `reloadTreeKeepingState`） |
> | 6 | ツリーの並び順を変えたとき（4.114.0。FR-038） | IMP-272（フィルターと同じく、展開の状態・強調・スクロール位置を保って読み直す `reloadTreeKeepingState`。4.116.0） |
> | （FR-035 の外） | **ツリールートがダイアログ・ドロップで変わったとき**（FR-030） | `tree:root-changed` の購読（IMP-319。`treeroot.js` の `applyTreeRoot`。表示用パスを差し替えてから `loadTreeRoot`。4.130.0 で書き足した） |
>
> **1 と 2 の担当がどの ID にも無かったため、実装されないまま通過した**（[調査報告](../bugs/2026-09-04-bug-002-filetree-reload-on-show.md)）。**箇条書きが複数ある要求では、90 章の対応表の 1 行が「全部見た」に見える。** 項目ごとに担当があるかを確かめる。
- 幅の下限は 160 px、上限はウィンドウ幅の 40 %（IMP-153 の補足）。ドラッグ中に毎回クランプする。
- ドラッグ中は Go 側へ通知せず、`pointerup` の時点で 1 回だけ通知する（UI-114）。
- ドラッグ中は `pointermove` を `requestAnimationFrame` でまとめ、レイアウト計算の頻度を抑える（NFR-012）。
- **開閉・リサイズの前後で本文のスクロール位置を維持する**（DSP-311）。幅が変わると折り返し位置が変わるため、絶対座標ではなく「文書全体に対する相対位置」（`scrollTop / scrollHeight`）を保存し、レイアウト確定後に復元する。
- **図と数式を描き終えるのを待って位置を保っている間は（`isHoldingPlace()`。IMP-267）、相対位置ではなく、その行き先を保つ**（4.196.0。開閉も、ドラッグの間の 1 フレームごとも、`keepReadingPosition` を通す。ドラッグを始めたときに保っていれば、終わるまで続ける）。描きかけの本文での相対位置は、描き終えた後と違う所を指す。
- 維持の対象は**ペインの操作**（開閉・ドラッグによる幅変更・幅不足による一時的な非表示）とする。**ウィンドウ自体のリサイズは対象外**である。`resize` イベントが届く時点で本文は既に新しい幅で組み直されており、変更前の相対位置を読む手段がない。DSP-350 の表も「ペインの開閉・リサイズ」を対象としている。

- **ペインの幅の変数は、その 2 つのペイン（`#pane-outline` と `#pane-filetree`）に書く**（4.186.0。[BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md)）。`#app` や `:root` に書くと、変えるたびに、変数を継承する本文の全体の体裁が計算し直される（L1 の 1 MB の文書で 1 回 2.6 秒）。**値が変わらないときは書かない。**

### IMP-241: 検索 **MUST**

FR-080 / UI-080 を実装する。

```js
// js/search.js
export function openSearch()
export function closeSearch()
export function find(query)      // インクリメンタル
export function jump(delta)      // +1 / -1
export function isSearchOpen()   // 開いているか（Esc の振り分けに使う）
export function syncHits(root)   // 図・数式を描き終えたときに件数とハイライトを合わせる（FR-080）
// js/searchmark.js（4.196.0）
export function highlight(root, query)   // root の中の一致をすべて包み、<mark> を文書の順に返す。query は空でない検索語（小文字にせずに渡す。4.198.0）
export function clearHighlights(root)    // 包んだ <mark> を解いて元へ戻す
```

- **本文を表示している状態でのみ開く。** 状態画面を表示中（`welcome` / `confirm-large` / `too-large` / `render-error`）は `Ctrl+F` を無視する（DSP-300）。
- **開くとき、まだ開いていなければ、`#markdown` の中で選んでいる文字（前後の空白を除く）を入力欄の初期値にする。改行を含む選択は使わない**（ブロックをまたいで探さないため、必ず 0 件になる）。入力欄へフォーカスを移し、全体を選ぶ（UI-080。v1.0.0 からの実物を 4.171.0 で書いた）。
- 走査対象は `#markdown` のテキストノードのみ。`<script>` や属性値は対象外。
- **フロントエンドが後から描いた領域を走査から外す。** 対象は `svg`（**Mermaid と PlantUML の描画結果**。HTML の `<mark>` を差し込むと図が壊れる。WaveDrom の図は `<img>` であり、中の文字は DOM に無い。4.131.0）と `.katex`（KaTeX の描画結果。MathML と HTML に同じ文字が二重に入っており、包むと数式が崩れるうえ件数も倍になる）。いずれも Go が出力した本文ではなく、原文は `data-source` と TeX ソースとして別に残っている。**PlantUML の図は文字を多く含む**ため、除外を忘れると図の中の語が大量にヒットする。
- **折りたたみ（`<details>`。[MD-026](04-markdown.md)）の中は除外しない。** 上の 2 つは「原文が別に残っている描画の副産物」だが、**折りたたみの中身は原文そのもの**であり、除外の理由が当てはまらない。除外すると、件数が利用者の開閉で変わるうえ、**「文書にあるのに見つからない」**状態になる。折りたたみの中は「まだ読んでいない箇所」であり、検索で見つけたい場所そのものである（FR-080, UI-080）。
- **テキストノードは先にすべて集めてから包む。** 包む処理はテキストノードを分割するため、走査しながら変更すると同じ箇所を二重に処理する。
- **大きく出す絵文字の包み（`span.emoji-lg`。IMP-145）は、またいで探す**（FR-080。4.196.0。`searchmark.js`）。包みの分だけテキストノードが分かれるので、1 つずつ探すと `⚠️ 注意` が見つからない（`v1.2.0-rc.7` までは包みが無く、見つかった）。
  - 絵文字の包みと、そのすぐ隣（`nextSibling`）の文字を 1 つの並びにつなぎ、その中を探す。**ほかの要素（太字・リンク・コード）の境目はまたがない**（今までどおり）。**包みが 1 つも無ければ、隣を調べない**（4.198.0。1 MB の文書で、W1 の検索が 0.2 秒延びていた。NFR-012）。
  - 並びの中の一致は、**後ろから**包む（前の位置がずれない）。1 つの一致は、いつも 1 つの `<mark>` にする（件数と移動の単位）。
  - 絵文字の途中で始まるか終わって、ほかの文字へ続く一致（字だけを写して探したときなど）は、絵文字ごと包む。絵文字の中だけの一致は、中を包む。
- 解除時は、`<mark>` を外したあとに親要素へ `normalize()` を呼び、分割したテキストノードを 1 つへ結合し直す。これを省くと、次の検索で分割の境界をまたぐ語が見つからなくなる。
- ハイライトは `<mark class="search-hit">` で包む方式とし、原文の DOM 構造を壊さないよう、テキストノードの分割のみで実現する。要素の入れ子構造を変更しない。
- 現在位置のヒットには `search-hit` に加えて `search-hit-current` を付与する。配色は DSP-161 で定める。クラス名を 2 種に分けることで、移動時は付け替えだけで済み、DOM の作り直しが起きない。
- 検索終了時（`Esc`・文書切り替え・再描画・**表の並べ替え**・**Front Matter の見せ方の切り替え**・**`GitHub view` の切り替え（Markdown の文書のとき。4.131.0）**。FR-080, IMP-229, IMP-268, IMP-269）は、包んだ `<mark>` を必ず解除して元のテキストノードへ戻す。解除処理を持たないハイライト実装を採らない。
- **自前で足したボタン（`.copy-btn` / `.media-actions` / `.sort-btn`）は `svg` しか持たず、上の `svg` の除外で走査から外れる。** セルの編集欄（`input.cell-editor`。IMP-262）の値はテキストノードではなく、走査に入らない。
- **文字を持つ自前の要素は、走査から外す**（4.75.0）: 編集欄の `Save` / `Cancel`（`.edit-actions`。IMP-262, IMP-264）と、図のファイルの `No diagrams found.`（`p.no-diagrams`。IMP-220）、**描けなかった図に併記した理由とエラー内容（`.plantuml-error` / `.mermaid-error`。IMP-231, IMP-233。4.81.0 で書き足した。`.wavedrom-error` は 4.131.0。IMP-234）**、**Front Matter を読めなかった理由の行（`p.front-matter-error` と、`GitHub view` の別名の理由の行 `div.front-matter-alias`（4.160.0）。IMP-268。4.116.0）**。UI の文言であり、文書の文字ではない。コードブロックの編集欄（`textarea.code-editor`）の値も走査に入らない。
- **コードブロックの編集欄を開いている間は、隠した元の中身（`.is-code-editing` の中の `[hidden]`）を走査から外す**（4.76.0）。数えると、移っても見えないヒットが件数に残る（BUG-004 と同じ形）。**そのブロックで `syncHits` を呼ぶのは、中身が変わるとき**——コードブロックの編集欄を開いたとき・確定の直後に `pre.code-pending` を置いたとき・失敗で開き直したとき・元の中身を戻したとき、セルの確定の直後に `.cell-pending` を置いたとき・失敗で退避した中身を戻したとき（セルの編集欄の開閉では中身が変わらない。4.93.0）。DOM から外れた `<mark>` を落とし、戻った中身を探し直す（BUG-017 と同じ形）。
  - **`syncHits` は、DOM に残っていても走査から外れたヒットを落とす**（4.93.0）。隠した元の中身は DOM から外れないため、外れたものだけを落とすと件数に残る。**現在位置のヒットが走査から外れたときも「外れた」とみなし**、後ろに残っている最初のヒットへ移す（`0 / N` にしない）。**件数が 0 になっても戻らない**——そのブロックにしか無かった語は、編集欄を開くと 0 件になり、閉じたときに探し直す。
  - **探し直す前に、そのブロックに残る古い `<mark>` を解く**（4.93.0）。隠した中身の中のものと、確定で退避して失敗で戻した中身の中のもの（件数からは落ちているが要素は残っている）である。解かずに探すと `<mark>` の中を二重に包む。
- **`hidden` 属性を持つ要素の中は走査から外す**（4.116.0）。**隠した Front Matter の表と原文**（IMP-268。見せ方が非表示なら器ごと、表なら原文、原文なら表を `hidden` にする）を数えると、見えていない文字が件数に入る（FR-080 の「非表示の間は対象にしない」）。**見えている Front Matter の表と原文は、ほかの本文と同じく探す**（FR-029, FR-080。利用者の判断）。上のコードブロックの編集欄で隠した元の中身も、この規則に含まれる。**行番号の列（`#linenumbers`）は `#markdown` の外にあり、走査に入らない**（FR-028）。
- **検索の状態のリセット（FR-080）は、検索バーを閉じることである**（`closeSearch()`。DSP-361。4.115.0 で要求を実物に合わせた）。リセットの契機は、文書の切り替え・同じ文書の再描画（IMP-220 の手順 0）・表の並べ替え（IMP-229）・**Front Matter の見せ方の切り替え**（IMP-268。本文の文字が増減する。4.116.0）・**`GitHub view` の切り替え**（IMP-269。Markdown の文書のときだけ。PlantUML の原文などの文字が増減する。4.131.0）である。**行番号の切り替えではリセットしない**（本文の文字は変わらない。FR-028 の「検索の状態を保つ」）。
- **検索を開く・閉じる・語を変える・件数を合わせる（`syncHits`）と本文の文字のノードが分かれる。コメントのハイライトの範囲は、`comments.js` が本文の変化を見張って自分で取り直す**（IMP-280 の「求め直す契機」。4.169.0。4.171.0 で、ここから頼む形をやめた）。コメントペイン・吹き出しは `#markdown` の外にあり、走査に入らない（FR-080）。
- **大文字小文字の違いは、`searchmark.js` の `fold` の 1 か所で除く**（本文にも検索語にも同じものを使う。4.198.0。[BUG-137](../bugs/2026-12-27-bug-137-search-case-folding.md)）。**文字の数を変えず、前後の文字に左右されないこと**——見つけた位置を、そのまま本文の位置として使うためである。`toLowerCase()` だけでは 2 つの文字で崩れる（すべての符号位置を W1 と L1 で調べた）。
  - `İ`（U+0130）は 2 文字（`i` と U+0307）になり、後ろの位置が 1 つずつずれる。先に `i` へ替える
  - `Σ`（U+03A3）は、語の終わりでだけ `ς` になり、途中の `σ` と合わない。小文字にした後で `ς` を `σ` へ替える
- 正規表現でユーザ入力を直接使わない（メタ文字の混入を避けるため）。
- 200 件を超えるヒットがある場合もハイライトは全件に付ける。件数表示は実数を出す。
- **`syncHits(root)` は、図か数式を 1 つ描き終えたときに呼ぶ**（IMP-230, IMP-232。4.69.0。[BUG-017](../bugs/2026-09-18-bug-017-search-hits-before-rendering.md)）。検索を開いていなければ何もしない。
  - **DOM から外れた `<mark>` を件数から落とす。** 描画は原文の `<pre>`（Mermaid / PlantUML / WaveDrom）と数式の要素の中身を置き換えるため、そこに包んだ `<mark>` は外れる。**外れたものは `state.search.hits` にも残る**——長さをそのまま件数に出すため、落とさないと画面に無いものを数える
  - **`root`（描き終えたブロック）の中にヒットが 1 つも残っていなければ、その中を探し直して包み直す。** 数式の描画に失敗すると、KaTeX が原文を赤字の新しい要素（`.katex-error`。走査から外す `.katex` ではない。IMP-232）に書き直すためである。**残っていれば触らない**——描けなかった図の原文はそのまま残っており（IMP-231、IMP-233。PlantUML は 4.96.0 から。それまでは新しい `<pre>` に原文を戻していた）、二重に包むことになる（4.117.0 で理由を今の描き方に合わせた）
  - **包み直したものは文書の順（`compareDocumentPosition`）で並べ直す。** 件数と移動の順序を本文の順序に保つ
  - **スクロールしない**（`select` を呼ばない）。**現在位置が外れていたら、元の並びでその後ろに残っている最初のヒットへ移す**（末尾なら先頭）。現在位置のクラス（`search-hit-current`）は付け替える
- `find` の直後は、**本文ペインの上端以降にある最初のヒット**を現在位置とする。常に先頭へ戻すと、入力を 1 文字足すたびに文書の冒頭へ引き戻される。
- `jump` は端で反対側へ回り込む。ヒットが 1 件でも操作が空振りしない。
- **検索を開いていないときの `jump` は何もせず、`false` を返す**（IMP-244）。`Enter` は検索が閉じていてもこの経路へ来るため、`preventDefault` してしまうとフォーカス中のボタンを `Enter` で実行できなくなる（UI-021）。**検索を開いていても、フォーカスが検索バーの入力欄・本文ペイン・`body`（どこにもフォーカスが無い）のどれでもないときの `Enter` は、この経路へ来ない**（IMP-244 が既定の動作に任せる。FR-080, UI-090。4.116.0）。
- **移動の前に、移動先が見える状態を作る**（FR-080, MD-026）。**閉じた `<details>` の中身は `scrollIntoView` の対象にならない。** `getBoundingClientRect` は大きさも位置も返す（実測で 723×35、`top=1277`）のに、**スクロールは起きず（`scrollTop` は 0 のまま）、`<details>` が自動で開くこともない。** 例外も警告も出ない。**開いてから呼べば動く**（同じ条件で `scrollTop` が 1161 になり、器の中に入る）。
  **「大きさを持っているか」で判定しない**——持っている。判定できるのは「祖先に閉じた
  `<details>` があるか」だけである（2026-09-05 に Edge 152 で実測）。
  現在位置を移す処理の中で、**祖先の `<details>` を根までたどって開く**（入れ子に対応する）。
  **開いたものを閉じ直さない。** 検索を閉じた時点で閉じると、利用者が中身を読んでいる最中に畳んでしまう。
- **移動は「前へ」「次へ」のボタンでも起こる**（FR-080）。`Enter` / `Shift+Enter` と
  **同じ経路を通す。** 片方だけに処理を足すと、もう片方だけが壊れたときに気づきにくい。
- **移動のあとにフォーカスを操作する場合、スクロールを巻き戻してはならない。**
  `HTMLElement.focus()` は既定で対象を可視域へスクロールするため、`jump` が行った移動を
  打ち消しうる。フォーカスを戻すなら `focus({ preventScroll: true })` とする。
  **UI-080 が求めているのは「表示と同時に」入力欄へフォーカスを移すことであり、
  移動のたびに戻すことではない。**

> [!IMPORTANT]
> **この 2 つは対で意味を持つ。** 検索バーが本文と一緒に流れる状態（DSP-160 の違反）では、
> `focus()` が「見せるために」スクロールを先頭側へ巻き戻し、**ボタンからの移動だけが効かなくなる。**
> `Enter` は同じ `jump` を呼びながらフォーカスを操作しないため動いてしまい、**症状が片側にしか
> 出ないので原因を取り違えやすい。** 実際に起きた（[調査報告](../bugs/2026-09-03-search-jump-buttons.md)）。

> [!IMPORTANT]
> **「ハイライトが付いた」ことを「移動できた」の証拠にしない。** 閉じた `<details>` の中でも、
> テキストノードの分割・`<mark>` の生成・クラスの付け替え・件数の更新は**すべて成功する。**
> 失敗するのは `scrollIntoView` だけであり、しかも**黙って戻る。** 実際に通り抜けた
> （[調査報告](../bugs/2026-09-04-bug-004-search-collapsed-details.md)）。
>
> **`find` の直後の現在位置決定（本文ペインの上端以降にある最初のヒット）には手を入れなくてよい。**
> 折りたたみの中の `<mark>` は座標がすべて 0 を返すため、候補から自然に外れる。開くのは
> 現在位置を移す時点でよい。
>
> **同じ構造の問題が、アンカー移動（IMP-223）とアウトラインからの移動（IMP-224）にもある。**
> **3 つの経路（検索・アンカー・アウトライン）の 4 か所で同じ関数を使う**（アンカーは、本文のリンクのクリックと、開いた直後のアンカーの復元の 2 か所。IMP-223。`util.js` に置く。`search.js` に置くと `outline.js` との循環参照になる）。
>
> ```js
> // js/util.js
> export function openAncestorDetails(element)   // 祖先の <details> を根まで開く
> ```
> 片方だけ直すと「検索では行けるがリンクでは行けない」という、説明の付かない差が残る。

- **図とコードの切り替え（IMP-257）と `GitHub view` では、切り替える前に検索を閉じる**（FR-080, FR-124。4.186.0）。コードの表示の図の原文は、普通のコードブロックと同じに探す。

### IMP-242: 表示倍率 **MUST**

FR-081 を実装する。

```js
// js/zoom.js
function applyZoom(percent)        // 画面へ反映する。**公開しない**
export function setZoom(percent)   // 50..300、10 刻みに丸めて決め、反映を予約する
export function stepZoom(delta)    // +1 / -1（1 段 = 10 %）
export function flushZoom()        // 予約が残っていれば、いま反映する（4.186.0。下の「続けて届いた変更をまとめる」）
export function initZoom(deps)     // Ctrl + ホイールを配線する。deps: { isExpandOpen, onApplied }（4.192.0）
```

**倍率は設定に保存しない**（UI-111, UI-115）。`state.zoom` はセッション内でのみ保持し、`saveConfig`（IMP-210）を呼ばない。`ConfigDTO` にも含めない（IMP-303）。起動時は常に 100 % から始まる。

- 適用は `#markdown` の CSS カスタムプロパティ `--zoom` を更新することで行い、`font-size` を `calc(16px * var(--zoom) / 100)` として与える（DSP-021）。**行番号の列（`#linenumbers`。IMP-267）にも同じ値の `--zoom` を入れる**（4.116.0）——列は `#markdown` の外にあって継承しないが、番号の文字は本文の倍率に従う（UI-056, DSP-130）。倍率を変えたら、列の幅（`--line-col-width`）を `remeasureLineColumn()` でその場で測り直し（4.132.0。下の項目）、`requestLineNumbers()` で番号の置き直しを頼む（番号の位置は IMP-267 の `ResizeObserver` でも置き直る）。**状態画面（`#state-screen`）にも同じ値の `--zoom` を入れる**（4.171.0。UI-052, DSP-180。利用者の判断。[BUG-102](../bugs/2026-12-20-bug-102-state-screen-zoom.md)）——状態画面は `#markdown` の外の兄弟で、値を継承しない。状態画面を出すとき（IMP-250）に入れ直す必要は無い（要素は 1 つで、作り直さない）。
- ツールバー・サイドペイン・ステータスには適用しない（FR-081）。
- **倍率を変える前後で、見ていた本文の位置を保つ**（FR-081, DSP-350。4.132.0。利用者の判断）: `applyZoom` は、**`--zoom` の書き換え（`#markdown`・`#linenumbers`・`#state-screen`）と、行番号の列の幅の測り直し（`remeasureLineColumn()`）をまとめて**、`readpos.js`（4.142.0）の `keepReadingPosition(change, { proportional: true })`（IMP-267）に渡して行う。**列の幅を次のフレームに残さない**——本文の左の余白が列の幅で決まるとき（DSP-130）、位置を合わせた後に本文が折り返し直して、またずれる（IMP-220 の手順 0c と同じ理由）。番号の置き直し（`requestLineNumbers()`）は、その後でよい。文書の先頭にいたときは先頭のままになる。**ペインの操作の相対位置（IMP-240）は使わない**——倍率に追随しない図と画像（DSP-021）がある文書では、相対位置だと読んでいた所がずれる。続けて変えたときは、まとめた 1 回ごとに基準を取る（4.186.0。下記）。**文書が無い・状態画面のときは、位置を保つ処理だけを飛ばす**（`--zoom` はいつもどおり書き換える。状態画面にも、次に開いた文書にも効く。UI-052）。
- `Ctrl` + ホイールは `wheel` イベントで `ctrlKey` を見て処理し、`preventDefault()` でブラウザ既定のズームを抑止する。リスナは `window` に置く。本文の外（ペインやツールバーの上）でも WebView 既定の拡大が起きてはならない（AR-060）。
- **拡大画面（IMP-253）を開いている間は、本文の倍率を変えない。** `preventDefault()` だけを行って戻る。`Ctrl` + ホイールと `Ctrl` + `+` / `-` / `0` は拡大画面の倍率を変える（UI-104）。判定は `expand.js` の `isExpandOpen()` を、`main.js` が渡す `deps` で受けて使う（4.192.0。直接 import すると循環する。IMP-200）。
- **範囲（50〜300）と刻み（10）はこのモジュールが持つ。** 倍率は保存されないため、`config` パッケージ側に対応する定数を置かない（IMP-153）。
- **反映と丸めを別の関数に分ける。** `applyZoom` は渡された値をそのまま反映し、`setZoom` は 10 の倍数へ丸めて範囲へ収めてから反映を予約し、予約した 1 回が `applyZoom` を呼ぶ（4.186.0）。**`applyZoom` は公開しない。** 操作の入口を `setZoom` / `stepZoom` に限ることを、モジュールの外から呼べないことで保証する。倍率を復元しなくなった（UI-111）ため、丸めを経ない反映を外部から行う理由がなくなった。
- 値が変わらないときは何もしない。上限・下限に張り付いた状態でキーを押し続けたときに、同じ値の反映とステータス更新を繰り返さない。
- 100 % 以外のときだけステータス領域へ倍率を出す（FR-081, DSP-150）。

**続けて届いた変更をまとめる**（FR-081。4.186.0。[BUG-123](../bugs/2026-12-26-bug-123-zoom-slow-webkitgtk.md)）

- `setZoom` は、`state.zoom` とステータス領域の数字をその場で変え、**本文への反映（`applyZoom`）は次のフレームに 1 回だけ予約する**。予約の間にもう一度変わったら、最後の値で 1 回だけ反映する。**反映に時間がかかる文書（前の 1 回が 50 ms を超えた）では、最後の変更から 120 ms 落ち着いてから反映する**——L1 では 1 回が 1 秒を超えることがあり、キーの連打の数だけ止まっていた（値は Claude の案。4.192.0 で測り、そのまま採った。1 回が 50 ms に収まる文書では、次のフレームで反映するので、待たされて見えない）。
- 位置の保ち方（`keepReadingPosition`）は、まとめた 1 回に対して働かせる。検索の移動やアウトラインの移動が、予約の残っている間に来たら、先に反映してから移る（`flushZoom()`）。**呼ぶのは、検索の移動・アウトライン・本文のリンク・未完了のコメントへの移動と行番号を押した移動・本文の差し替えの前・履歴への位置の記録の前**とする（4.192.0）。反映を後に残すと、折り返しが変わって、移った先からずれる。
- **反映した直後に、開いている図の保存の枚の位置を求め直す**（`deps.onApplied`。IMP-254。4.192.0）。キーを押した時点で求めると、まだ反映していない。
- **行番号の列の幅は、`state.zoom` ではなく、列に当てた `--zoom` の値が変わったときに測り直す**（`remeasureLineColumn()`。4.192.0）。予約の間は 2 つが違うので、`state.zoom` で比べると、当てる前の大きさで測った幅が残る。
- **全部の要素に当たる規則を、疑似要素（`*::before`・`*::after`）には書かない**（4.192.0。[BUG-123](../bugs/2026-12-26-bug-123-zoom-slow-webkitgtk.md)）。WebKitGTK は、中身の無い疑似要素の体裁まで計算し、`box-sizing` を当てているだけで、約 1 MB の文書の 1 段に 0.6 秒を足していた。大きさと枠線の両方を持つ疑似要素（ツールバーのコメントのボタンの印など）には、その規則に `box-sizing` を書く。
- 書体の並びは DSP-020 を見る（Linux では、無い書体の名前を除く）。

### IMP-243: テーマ **MUST**

FR-070 / UI-105 を実装する。

```js
// js/theme.js
export function applyTheme(theme)  // 'light' | 'dark'。反映のみ。保存しない
export function toggleTheme()      // 切り替えて反映し、保存する
```

- `#app` の `data-theme` 属性を書き換えるだけで全体に反映する。CSS 変数の切り替えで完結させ、要素の再生成や本文の再変換を行わない（UI-105）。これにより DSP-370 が求める維持（スクロール位置・検索状態・ツリー・アウトライン・倍率・**並べ替え・編集モード**）は、何もしなくても成り立つ。**手を入れるのは図の描き直しに関わる 2 つだけである**——原寸表示は描き直した図へ当て直し（IMP-228 の `onDiagramSettled`）、**編集欄（コードブロックと図）を開いているブロック（`.is-code-editing`）は描き直さない**（編集欄と入力を保つ。DSP-370。閉じた時点で整える。IMP-264）。4.105.0 で後者を書き足した（それまでは「原寸表示だけは」としていた）。
- **WaveDrom（IMP-234。4.131.0）も再描画が必要。** **`GitHub view` の間、隠している PlantUML と WaveDrom の図は描き直さず**、`GitHub view` を切った時点で今のテーマと違えば描き直す（IMP-269）。
- Mermaid（IMP-231）・PlantUML（IMP-233）・WaveDrom（IMP-234。4.131.0）は再描画が必要。**どれも待たない。** 図の描画で画面全体の切り替えを遅らせない。PlantUML は Graphviz を要する図で 1 枚 1 秒近くかかる（NFR-011）。
- **テーマを切り替えたら、保存の途中でなければ図の保存の枚を閉じる**（IMP-254 の `closePngPanel(false)`。UI-058。4.116.0）——枚の `Colors` の初めの値は表示中のテーマであり、図も描き直される。**保存の途中なら閉じない**（作り始めた画像のまま。FR-123）。**図の描き直し（`redrawDiagrams`）が終わったら、行番号の置き直しを頼む**（IMP-267 の `requestLineNumbers()`。**描き直しは `keepReadingPosition` に通す**（IMP-220。4.196.0）。描き直しの間は高さを固定している（DSP-370）ため、大きさの変化で気づけないことがある。FR-028）。
- **図の見た目の設定（FR-073。4.169.0）は、テーマの切り替えで変えない。** 描き直す図は、IMP-235 と IMP-236 が今のテーマの値で設定を作り直す。**図の見た目の枚は閉じず**（UI-028）、色の見本だけが CSS で入れ替わる。コメントのハイライトと●も CSS だけで替わる。
- **生 HTML の `<picture>` は、`applyPictureTheme(#markdown, theme)`（IMP-226）で選び直す**（FR-022。4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。
- **起動時の適用と切り替えを別の関数に分ける。** `applyTheme` は反映のみを行う。起動時にここが保存すると、利用者が選んでいないテーマが記録され、OS 設定への追従（FR-071）が失われる。
- `toggleTheme` は `state.themeExplicit` を立ててから `saveConfig`（IMP-210）を呼ぶ。**この印が立つまで設定にテーマを書かない**（空文字を送り、Go 側は保存値を変えない。IMP-303。4.97.0）。
- **属性を書き換える前後だけトランジションを止める。** ツールバーのボタンは背景色を 80ms でフェードさせるため（DSP-050）、そのままではテーマ切り替え時に ON のトグルの背景だけが遅れて追いつく。DSP-011 の「即時に完了させる」を満たすため、`#app` に一時的なクラスを付けて `transition: none` を効かせ、レイアウトを 1 度確定させてから外す。
- アイコンとツールチップは**切り替え先**を示す（Light 表示中は月と `Dark theme / ダークテーマ`）。

### IMP-244: ショートカット **MUST**

UI-090 を実装する。

```js
// js/shortcuts.js
export function initShortcuts(handlers)  // id をキーとする処理の表
```

- `window` の `keydown` に 1 つだけリスナを置き、テーブル駆動で処理する。個々の要素にキーハンドラを分散させない。
- 入力欄（検索バーの入力欄、セルとコードブロックの編集欄、コメントの入力欄（4.169.0））にフォーカスがある間は、テキスト編集に関わるキーを素通しする（UI-090）。**ただし `undo` / `redo` は素通しせず、下のとおり自分で実行する**（4.130.0。BUG-050）。**素通しさせるのは編集に関わるものだけとする。** UI-090 は「テキスト編集に関わるキーを優先する」と定めているのであって、入力中はすべてのショートカットを止める、とは定めていない。`Ctrl+Shift+T` などは入力中も有効とする。
  - **入力欄の判定は `input.search-input, input.cell-editor, textarea.code-editor`（文字の入力欄。コードブロックの編集欄は 4.75.0）に限る。** チェックボックス（`input[type=checkbox]`）とラジオボタンは入力欄に数えない。v1.0.0 の `isEditing` は `input` 要素をすべて入力欄とみなしている。**v1.1.0 では再描画の後にフォーカスがチェックボックスへ戻る**（IMP-220 の手順 11）ため、そのままでは**チェックボックスを切り替えた直後の `Ctrl+Z` / `Ctrl+Y` が素通しされ、既定の動作にも何も無いため黙って何も起きない**（FR-144）。
- **`preventDefault()` はリスナ側で一括して呼ぶ。** 個々のハンドラに書き漏らす余地を残さない。ただし**ハンドラが `false` を返したときは「何もしなかった」とみなし、既定の動作を止めない**。検索が閉じているときの `Enter` が、フォーカス中のボタンの実行（UI-021）を妨げないようにするためである。
- **1 文字のキーは小文字へ揃えて表を引く。** `Shift` と `CapsLock` で `KeyboardEvent.key` の大小が変わるためであり、`Shift` の有無は修飾子側で区別する。CapsLock が入っているだけで `Ctrl+O` が効かない、という事態を避ける。
- 修飾子の順序は `Ctrl` → `Alt` → `Shift` に固定し、表の表記もこれに揃える。
- **倍率のキーには別名を並べる。** US 配列では `+` が `Shift`+`=`、JIS 配列では `Shift`+`;` であり、テンキーの `+` には `Shift` が付かない。どの経路でも同じ動作になるよう、実際に届く組み合わせをすべて表に書く。表以外の場所で例外を作らない。
- IME の変換中（`event.isComposing`）は何も割り当てない。変換確定の `Enter` を検索の移動として拾わないため。
- ショートカットの定義は 1 箇所の配列にまとめ、ツールチップ（IMP-290）とキー割り当てが同じ定義を参照する。**キーの表記が 2 箇所に分かれることを避ける。**
- `Ctrl+C`（FR-062）はハンドラを結び付けず、WebView の既定に任せる。`Alt+F4` と閉じるボタンは OS とウィンドウマネージャが処理する。`Ctrl+Q` のみアプリケーション側で受け、`api.quit()`（IMP-310）を呼ぶ。

**v1.1.0 で足す割り当て**（UI-090）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `editMode` | `Ctrl+Shift+M` | IMP-260 の `toggleEditMode()`。**ツールバーのボタンと同じ入口を通す** | 開始できない状態なら `false`（何もしない） |
| `undo` | `Ctrl+Z` | IMP-263 の `undoEdit()` | 編集モードでなければ `false`（既定の動作を止めない） |
| `redo` | `Ctrl+Y` / `Ctrl+Shift+Z` | IMP-263 の `redoEdit()` | 同上 |

- **`undo` / `redo` はテキスト編集に関わるキーとして扱う。** 入力欄（検索バーの入力欄、セル・コードブロックの編集欄、コメントの入力欄）にフォーカスがある間は、**`preventDefault()` してから `document.execCommand('undo')` / `document.execCommand('redo')` を呼び、入力欄の中の取り消しを自分で実行する**（FR-144, UI-090。4.130.0。[BUG-050](../bugs/2026-12-13-bug-050-input-undo-webkitgtk.md)）。編集モードのハンドラへは回さない。
  - **4.129.0 までは素通しし、WebView に任せていた。** WebKitGTK は `Ctrl+Z` / `Ctrl+Y` を取り消しに結び付けていない（`KeyBindingTranslator.cpp` に行が無く、残りの割り当てを借りている GTK 3 の文字入力の部品にも無い）。**取り消す機能そのものはあり、`execCommand` では戻る**（L1 で確かめた）。
  - **W1 でも同じ経路を通す**（片方の環境だけで確かめた不具合を残さない。`preventDefault()` するため、2 回取り消されることは無い）。`execCommand` は古い API だが、入力欄の取り消しを呼ぶ手段はほかに無い（`copy` も同じ API を使う。AR-062）。

**v1.2.0 で足す割り当て**（UI-090。4.75.0）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `back` / `forward` | `Alt+←` / `Alt+→` | `navigate.js` の `goBack()` / `goForward()`。**ツールバーのボタン・マウスのサイドボタンと同じ入口を通す**（FR-051） | なし（**履歴の端でも既定の動作を止める**——WebView 自身のページの履歴を戻らせない。AR-060。サイドボタンと同じ。v1.1.0 も止めていた。4.76.0） |
| `strike` | `Ctrl+Shift+X` | IMP-265 の `toggleStrike()`。**入力欄（検索バー・編集欄）の中では働かない**（FR-146）——テキスト編集に関わるキーとして素通しせず、何もしない | 使えないとき `false` |

- **`Tab` かどうかは、どこでも `util.js` の `isTabKey(event)` で判定する**（NFR-061。4.130.0。[BUG-052](../bugs/2026-12-13-bug-052-shift-tab-key-webkitgtk.md)）。`event.key === 'Tab'` を書いてよいのはこの関数の中だけとし、CI が確かめる（BR-052）。

  ```js
  // js/util.js
  export function isTabKey(event)  // event.key が 'Tab' か、event.code が 'Tab'（WebKitGTK は Shift+Tab の key を 'Unidentified' で届ける）
  ```

  使う所は 5 つ: コードブロックの編集欄の字下げ（IMP-264）、情報ダイアログとエディタ選択ダイアログのフォーカスの囲い（IMP-251, IMP-252）、拡大画面の操作バー（IMP-253）、図の保存の枚（IMP-254）、右クリックメニュー・文字色の一覧で `Tab` を止める所（IMP-249。**判定に `event` そのものを渡す形にする**）。
- **情報ダイアログ・エディタ選択ダイアログの表示中も、`quit`（`Ctrl+Q`）は働かせる**（UI-090。4.132.0。利用者の判断。`main.js` の `guardAll` が `close` と同じく通す）。拡大画面の表示中と同じである。
- **`selectAll`（`Ctrl+A`）を表に足す**（FR-062, UI-090。4.130.0。[BUG-065](../bugs/2026-12-13-bug-065-select-all-key-whole-page.md)）。**入力欄の中では素通しする**（既定の動作がその欄の全文を選ぶ。どちらのエンジンにも割り当てがある）。それ以外では `preventDefault()` し、`menuactions.js` の `selectAllIn(place)` を呼ぶ——右クリックメニューの `Select all`（IMP-249）と同じ関数であり、場所だけをキーの側で決める。

  | 画面 | `place` |
  | --- | --- |
  | 情報ダイアログの表示中 | ライセンス欄（`.about-licenses`） |
  | エディタ選択ダイアログ・拡大画面の表示中 | 何も選ばない（既定の動作だけを止める） |
  | 右クリックメニュー・文字色の一覧の表示中 | 何も選ばない（同上。メニューが控えている選択を変えない） |
  | それ以外 | 本文ペイン（文書なら `#markdown`、状態画面なら `#state-screen`） |

  ツールチップのキー表記は持たない（ボタンが無い）。
- **`Ctrl+Enter` と `Tab` / `Shift+Tab` は表に入れない。** コードブロックの編集欄の `keydown` が受ける（IMP-264。IMP-262 の `Enter` と同じく、特定の要素で受ける例外）。
- **マウスのサイドボタン**（FR-051 の SHOULD。UI-090）: `window` の `mouseup`（キャプチャ）で `event.button` が `3`（戻る）/ `4`（進む）なら、`preventDefault()` してから `goBack()` / `goForward()` を呼ぶ。**`mousedown` と `auxclick` でも `button` が `3` / `4` なら `preventDefault()` する**——WebView 自身のページの履歴を戻らせない（AR-060）。**`Alt+←` / `Alt+→` と同じ場面（拡大画面・ダイアログ・右クリックメニュー・文字色の一覧の表示中）では何もしない**（既定の動作は止める）。**L1（WebKitGTK）では、サイドボタンは左ボタンに化けて届き、戻る・進むには使えない**（FR-051。4.130.0。[BUG-064](../bugs/2026-12-13-bug-064-side-button-closes-menu-webkitgtk.md)）。`pointerdown` / `mousedown` / `mouseup` / `auxclick` の `button` がどれも `0` になり、どちらを押したかも分からない。**左ボタンと見分けるには、押した時点の `buttons` が `0` であることを使う**——本物のボタンを押した時点の `buttons` は必ず 0 以外である。

  ```js
  // js/util.js
  export function isUnknownButton(event)  // pointerdown / mousedown なのに event.buttons が 0（WebKitGTK のサイドボタン）
  ```

  - **`mousedown`（キャプチャ）が `isUnknownButton` なら `preventDefault()` する**（編集欄からフォーカスを外さない）。メニューの外の `pointerdown` の扱いは IMP-249。履歴は動かさない。
  - タッチとペンでは、押した時点の `buttons` が 1 になるため影響しない見込みだが、L1 のタッチパッドのタップで左クリックが無視されないことを rc の手動テストで見る。
- **編集欄が開いている間は、`open` / `reload` / `back` / `forward` / `editMode`（終える側と、コメントの入力欄が開いている間の始める側。4.169.0）/ `undo` / `redo` / `strike`（`undo` 以下の 3 つは、編集欄の外にフォーカスがあるとき。中にあれば上の入力欄の扱い）を拒む**（FR-140 の表。UI-090）。各ハンドラの入口で IMP-264 の `refuseIfEditing()` を呼び、真なら何もせずに戻る（警告とフォーカスの戻しは `refuseIfEditing` が行う）。**`theme` / `outline` / `filetree` / `search` / 倍率 / `about` / `edit`（`Ctrl+E`。エディタ選択ウィンドウは FR-140 の表の「保ったまま」）/ `quit` / `lineNumbers` / `frontMatter`（後の 2 つは 4.116.0）/ `treeUp`（4.131.0）は拒まない**（表示中の文書を差し替えない。4.105.0 で `filetree` の綴りを表の id に合わせ、`edit` と `quit` を書き足した）。
- **`Shift+F10` とアプリケーションキーは割り当てない。** WebView はこれらのキーで `contextmenu` イベントを発火させるため、右クリックと同じ経路（IMP-249）で受ける。

**v1.2.0 の追加要望で足す割り当て**（UI-090。4.116.0）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `lineNumbers` | `Ctrl+Shift+L` | IMP-267 の `toggleLineNumbers()`。**ツールバーのボタンと同じ入口を通す** | なし（文書が無くても設定を切り替えるため、いつも既定の動作を止める。FR-028） |
| `frontMatter` | `Ctrl+Shift+F` | IMP-268 の `toggleFrontMatter()`。同上 | なし（同上。FR-029） |

**4.131.0 で足す割り当て**（UI-090）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `gitHubView` | `Ctrl+Shift+G` | IMP-269 の `toggleGitHubView()`。**ツールバーのボタンと同じ入口を通す** | なし（いつも既定の動作を止める） |
| `treeUp` | `Alt+↑` | IMP-273 の `goUp()`。**「上へ」のボタンと同じ入口を通す** | なし（何もしないときも既定の動作を止める） |

- 2 つとも入力欄の中でも働く（`PASS_THROUGH_IN_INPUT` に入れない）。**`gitHubView` は、編集欄が開いている間は拒む**（上の「拒む」の一覧に足す。`refuseIfEditing()`。FR-140）。`treeUp` は拒まない。**拡大画面・ダイアログ・右クリックメニュー・文字色の一覧の表示中は、どちらも働かせない**（UI-090, UI-035）。
- **`frontMatter`（`Ctrl+Shift+F`）は、`state.gitHubView` が真の間は何もしない**（既定の動作は止める。FR-029。4.131.0）。

**4.169.0 で足す割り当て**（UI-090）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `comments` | `Ctrl+Shift+K` | IMP-280 の `toggleComments()`。**ツールバーのボタンと同じ入口を通す** | なし（Markdown の文書を表示していないときは何もせず、既定の動作だけを止める） |

- 入力欄の中でも働く（`PASS_THROUGH_IN_INPUT` に入れない）。**コメントの入力欄が開いている間は拒む**（`refuseIfEditing()`。FR-140）。セルとコードブロックの編集欄が開いている間は拒まない（保ったまま出し入れする）。
- **`undo` / `redo` は、編集モードでなくても、コメントペインを出している間は `undoEdit()` / `redoEdit()` へ回す**（FR-144。判断は IMP-263）。
- **入力欄の判定に `textarea.comment-input` を足す**（IMP-280。`Ctrl+Z` などを入力欄の中の取り消しとして実行する）。
- **`Esc` の振り分け**: コメントの入力欄は (4) の編集欄（`cancelEditBox()`）、図の見た目の枚（`closeDiagramStyle(true)`）とコメントの吹き出し（`closeCommentBubble(true)`。読むだけのもの）は (5) に入れる（UI-090）。
- ツールチップのキー表記は `comments` を `Ctrl+Shift+K` とする。**`Diagram style` は割り当てを持たない。**

- **`lineNumbers` と `frontMatter` の 2 つは入力欄（検索バーの入力欄・セルとコードブロックの編集欄・コメントの入力欄）の中でも働く**（UI-090。テキスト編集に関わるキーではない）。`PASS_THROUGH_IN_INPUT` に入れない。実現性検討の試作で、実機の Linux（WebKitGTK）では入力欄の中からも届き、既定の動作を止められた（W1 は実装の後の手動テストで見る）。**`Ctrl+F`（`search`）とは別の組み合わせである**（`Shift` の有無は修飾子で区別する。表を引く形は上の規則）。
- **編集欄が開いていても拒まない**（FR-140 の表の「保ったまま」）。拡大画面・ダイアログ・右クリックメニューの表示中は、ほかの割り当てと同じく働かせない（UI-090）。
- **`Enter` / `Shift+Enter`（`searchNext` / `searchPrev`）を検索の移動へ回すのは、`event.target` が検索バーの入力欄（`input.search-input`）・本文ペイン（`#viewer` そのもの）・`body`（どの部品にもフォーカスが無い）のときだけとする**（FR-080, UI-090。4.115.0 の要求の改め。利用者の判断）。それ以外——ツールバーとツリーの見出しのボタン・ツリーの項目・枚のラジオボタンとボタン・本文の中のリンクとボタンとチェックボックス・編集欄——では、表を引いた結果を捨てて `preventDefault()` せず、既定の動作に任せる（その部品を動かす）。**v1.0.0〜v1.2.0-rc.4 は、検索バーを開いて一致がある間、どこで `Enter` を押しても検索の移動になり**（`jump` が真を返して既定の動作を止めた）、**ボタンを `Enter` で押せなかった**。下の「編集欄にフォーカスがある間は回さない」（`EDIT_BOXES`）は、この規則に含まれる。検索バーの「前へ」「次へ」のボタンの `Enter` は、ボタンの既定の実行として同じ移動を起こす（IMP-241 の「同じ経路を通す」）。
- **`Esc` の振り分けは UI-090 の順序に固定し、1 か所（`closetop.js` の `closeTop`。4.177.0 で `main.js` から分けた）に書く。** (1) `isContextMenuOpen()` なら、サブメニューが開いていれば `closeSubmenu()`（サブメニューだけ）、そうでなければ `closeContextMenu()`（ツールバーの文字色の一覧も同じ要素。IMP-249。4.93.0 で `closeSubmenu` を分けた——`closeContextMenu()` は文書の切り替え・スクロール・`blur` からも呼ばれ、そこではすべて閉じる）、(2) **拡大画面から開いた図の保存の枚**（IMP-254 の `isPngPanelFromExpand()`）が開いていれば `closePngPanel(true)` で閉じる——**保存の途中（`isPngSaving()`）なら何もせずに戻る**（拡大画面も閉じない。UI-090。4.116.0）、(3) `isExpandOpen()` / `isAboutOpen()` / `isEditorsOpen()` のうち開いているものを閉じる、(4) **編集欄（セル・コードブロック）にフォーカスがあれば**（`Save` / `Cancel` のボタンを含む。IMP-264 の `isEditBoxFocused()`）、`cancelEditBox()` を呼び、`focusViewer()` で本文ペインへフォーカスを戻す（IMP-262, IMP-264, UI-055）、(5) 枚（フィルターの枚（IMP-271）・並べ替えの枚（IMP-272）・本文から開いた図の保存の枚（IMP-254）。排他により、開いているのは多くて 1 つ）と検索バーのうち、**フォーカスのある方**を閉じる。どちらにもフォーカスが無ければ、**枚を先に**閉じる（4.73.0。並べ替えの枚と保存の枚は 4.116.0）。**保存の途中の図の保存の枚は数えない**（閉じず、検索バーへ進む。利用者の判断。4.116.0。UI-090）。**1 回の押下で 1 つだけに働かせ、最初に当てはまったところで戻る。**
  - **開いたままの編集欄は、フォーカスが無ければ `Esc` で取り消さない**（UI-090。4.73.0）。検索バーを閉じるつもりの `Esc` で入力を捨てないためである。v1.1.0 の (3) は「編集欄が開いていれば」だった（フォーカスが外れたら取り消していたため、同じことだった）。
  - **他のモジュールは `Esc` を扱わない。** 編集欄の `keydown`（IMP-262, IMP-264）・`handleExpandKey`（IMP-253）・フィルターの枚（IMP-271）・並べ替えの枚（IMP-272）・図の保存の枚（IMP-254）は `Esc` を受け持たない。**2 か所に書くと、`stopPropagation` の有無で順序が入れ替わる。**
  - IME の変換中の `Esc` は変換の取り消しであり、ここへ来ない（上記の `isComposing`）。
- **右クリックメニューを開いている間（`isContextMenuOpen()`）は、`Esc` 以外の割り当てを働かせず、既定の動作も止めない。** **ただし `Alt+←` / `Alt+→`・`Alt+↑`（`treeUp`。4.131.0）と `Ctrl+A`（`selectAll`。4.130.0）は、働かせずに既定の動作だけを止める**（AR-060。サイドボタンと同じ。4.76.0。`Ctrl+A` は、止めないと画面の全体が選ばれ、メニューが控えている選択と食い違う。FR-062）。 メニューの中の `↑` / `↓` / `Enter` / `Space` / `Tab` は `#contextmenu` の `keydown` が受ける（IMP-249。IMP-248 のツリー、IMP-262 の編集欄と同じく、特定の要素で受ける例外）。**止めないと、検索バーを開いたまま入力欄でメニューを開き、`Paste` へ移って `Enter` を押したとき、`Enter` が検索の移動（`searchNext`）へ回って貼り付けが起きない。**
- **編集欄（セル・コードブロック・コメントの入力欄）にフォーカスがある間は、`Enter` / `Shift+Enter` を検索の移動へ回さない**（FR-142, FR-145, UI-090）。セルの編集欄の `keydown` が確定を受け持ち（IMP-262）、コードブロックの編集欄では改行である（IMP-264）。
- **拡大画面を開いている間は、`Esc` を先に上の振り分けで扱い、UI-104 の表の残りのキーを `expand.js` の `handleExpandKey(event)` へ渡し、それ以外のショートカットを止める**（`Ctrl+Q` を除く）。止めるときは既定の動作も抑止する（IMP-251 と同じ理由。`Ctrl` + `+` が WebView 自身の拡大になるため）。**ただし `Enter` / `Shift+Enter`（`searchNext` / `searchPrev`）は既定の動作を残す**——フォーカスしている操作バーのボタンの実行であり（IMP-253）、ダイアログの表示中と同じ扱いである（IMP-251）。**割り当てを持たないキー（`Tab` / `Space` など）には何もしない**（`Tab` は `#expand-view` の `keydown` が操作バーの中で巡らせる）。**拡大画面から開いた図の保存の枚の間は、`handleExpandKey` が `S`（枚を閉じる。UI-104）だけを扱い（`deps.isPngPanelFromExpand()` を見る。IMP-200, IMP-253。4.132.0 で担当の書き方をそろえた）、方向キー・`Tab`・`Space`・`Enter` は既定の動作に任せる**（枚のラジオボタンとボタンの操作。`Tab` は枚が自分の中で巡らせる。IMP-254）。ほかの割り当ては拡大画面と同じく止める（UI-090, UI-058。4.116.0）。**アプリケーションの終了（`Ctrl+Q`）は止めない**（拡大画面と同じ。UI-090 に 4.117.0 で書き足した。利用者の判断）。
- **ツールチップのキー表記**（IMP-290）は、`editMode` の代表キーを `Ctrl+Shift+M`、`lineNumbers` を `Ctrl+Shift+L`、`frontMatter` を `Ctrl+Shift+F`（後の 2 つは 4.116.0）、`gitHubView` を `Ctrl+Shift+G`、`treeUp` を `Alt+↑`（後の 2 つは 4.131.0。UI-024）とする。

**4.186.0 で足したもの**

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `nextOpenComment` / `prevOpenComment` | `F8` / `Shift+F8` | IMP-282 の移動。**コメントペインの上端のメニューと同じ入口を通す** | コメントペインを出していないときは `false`（既定の動作を止めない）。出していれば、移れなくても既定の動作を止める |

- 入力欄の中でも働くが、編集欄・コメントの入力欄が開いていれば `refuseIfEditing()` で拒む。検索バーの中では働き、検索は閉じない。
- **`Esc` の拡大画面の段は、表の拡大画面（IMP-259）でも同じに閉じる。** 拡大画面を開いている間のキーは、`pngwire.js` が、図と画像なら `handleExpandKey`、表なら `handleTableExpandKey` へ渡す。
- `Ctrl` + `+` / `-` / `0` と `Ctrl` + ホイールは、表の拡大画面の間は、表の文字の大きさを変える（IMP-242 の「本文の倍率を変えない」と同じ見分け方）。

**4.318.0 で足す割り当て**（UI-090）

| id | キー | 処理 | 返り値 |
| --- | --- | --- | --- |
| `overlayButtons` | `Ctrl+Shift+B` | IMP-274 の `toggleOverlayButtons()`。**ツールバーのボタンと同じ入口を通す** | なし（文書が無くても設定を切り替えるため、いつも既定の動作を止める。FR-127） |

- 入力欄の中でも働き、編集欄が開いていても拒まない（本文も入力も変わらない。FR-127）。拡大画面・ダイアログ・右クリックメニューの表示中は、ほかの割り当てと同じく働かせない（UI-090）。
- W1（WebView2）と L1（WebKitGTK）のどちらでも、画面に届くことを実現性検討で確かめた（W1 は本物の実行ファイル、L1 は仮想の画面）。ツールチップのキー表記は `Ctrl+Shift+B` とする。

### IMP-245: ドラッグ＆ドロップ **MUST**

FR-011 / UI-070 を実装する。

```js
// js/dnd.js
export function initDnd()   // Wails の drop リスナの取り付けと、ドラッグ中の表示
```

- Wails のファイルドロップ機能（`OnFileDrop`）で**絶対パス**を受け取る。HTML5 の `DataTransfer` からパスは得られないため、そちらに依存しない。
- **`OnFileDrop` は既定では呼ばれない。** Wails の起動オプションに `DragAndDrop: &options.DragAndDrop{EnableFileDrop: true}` を渡す必要がある。これを忘れると、コールバックを登録してもドロップが一切届かない。
- **`initDnd` は `window.runtime.OnFileDrop()` を呼ぶ**（`frontend/wailsjs/runtime/runtime.js` 経由）。**これが Wails のランタイム側の `drop` リスナを取り付ける唯一の手段である。**

  ```js
  import { OnFileDrop } from "../wailsjs/runtime/runtime.js";

  // パスの処理は Go 側で行う（IMP-313）。ここで受け取るものは無い。
  OnFileDrop(() => {}, true);
  ```

  - **コールバックは空でよい。** 結果はイベント（`document:opened` / `tree:root-changed` / `history:changed` / `error`）で受け取る（IMP-320, IMP-322, IMP-323）。ここに処理を書くと経路が 2 つになる。
  - 第 2 引数（`useDropTarget`）は `true` とする。ただし**これが検査するのは JS 側のコールバックだけ**であり、Go 側のコールバックは検査を通らずに呼ばれる。
- **受け口となる要素は CSS で宣言する。** ドロップ地点の要素の計算済みスタイルに `--wails-drop-target: drop`（既定のプロパティ名と値）があるかで、Wails の**JS 側のコールバック**が呼ばれるかが決まる。カスタムプロパティは継承するため、`#app` に 1 度だけ置けばウィンドウ全体が対象になる（UI-070, FR-011）。**この宣言は Go 側のコールバックの条件ではない**（上記のとおり検査を通らない）。宣言を残すのは UI-070 の意図を DOM 上に残すためである。
- **`#dropzone` は `pointer-events: none` とする。** Wails は `document.elementFromPoint` でドロップ地点の要素を求めるため、全面を覆うオーバーレイがマウスイベントを受け取ると、その下の要素を検出できずドロップが無効になる。
- `dragenter` / `dragover` / `dragleave` は、オーバーレイ（`#dropzone`）の表示制御と、下のスクロール位置の記録に使う。**ほかに受け持つのは、`dragover` と `drop` で遷移を止めること（下の `preventDefault()`）と、`dragstart` / `dragend` でウィンドウ内のドラッグを見分けることだけである**（4.105.0 で書き分けた。それまでは「表示制御と記録にだけ使う」としていた）。
- **OS からのファイルのドラッグがウィンドウに入ったとき（オーバーレイを出すとき）に、表示履歴へスクロール位置を記録する**（`navigate.js` の `recordScroll()` を公開して呼ぶ。`navigate.js` は `dnd.js` を import しないため循環しない。IMP-311, FR-051。4.81.0。利用者の判断）。**ドロップは Go が直接受け取る**（IMP-313）ため、フロントエンドは文書を離れる直前を知らない。ドロップの前には必ずドラッグが入るので、ここで記録する。ドラッグを取り消しても、いまの項目の位置が新しくなるだけで害は無い。
- **`dragover` と `drop` では、条件を付けずに自分でも `preventDefault()` を呼ぶ**（4.70.0。[BUG-020](../bugs/2026-09-21-bug-020-file-drop-webview-navigation.md)）。Wails のランタイムも同じことを行うが、**WebView 内でページ遷移を起こさないという規約（AR-060）を外部のランタイムの実装に委ねない。**
  - **下のファイルの見分けに掛けない。** 見分けはオーバーレイを出すためのものであり、**遷移を止める条件ではない。**掛けると、見分けられないエンジンで**画面がファイルの中身に置き換わり、戻す手段が無くなる**（Wails の Linux の実装は `onDragDrop` が `FALSE` を返し、WebKitGTK の既定の処理を止めない）。ウィンドウ内のドラッグでも、リンクを落とせば遷移しうる
  - **`DisableWebViewDrop` は使わない。** `gtk_drag_dest_unset` を呼ぶだけであり、真にすると**ドロップ自体が届かなくなる**（FR-011）
  - **入力欄（検索欄・セルの編集欄・コードブロックの編集欄・コメントの入力欄（4.169.0））へのドロップも受け付けない**（4.70.0。利用者の判断。コードブロックの編集欄は 4.105.0 で書き足した——4.75.0 で足した欄にも同じく効いていた。FR-145）。条件を付けずに止める以上、文字列のドロップも入らなくなる。**セルの編集欄ではむしろ正しい**——ドロップは IMP-262 の改行の正規化を通らず、表のセルに生の改行が入る（FR-142）
- **OS からのファイルのドラッグかは、`dataTransfer.types` と、ウィンドウ内で始まったかどうかで判定する**（4.70.0。BUG-020）。**オーバーレイの出し分けにだけ使う。**
  - **`Files` か `text/uri-list` のどちらかがあればファイルとみなす。** **WebKitGTK は `Files` を入れず `text/uri-list` だけを渡す**——`Files` だけを見ると L1 で案内が出ない（UI-070）
  - **`dragstart` が出ていたら（ウィンドウ内で始まったドラッグなら）出さない。** `dragend` と `drop` で下ろす。**本文のリンクをドラッグすると `text/uri-list` が付く**ため、型だけでは本文中のドラッグと区別できない
  - **既定の動作を止められた `dragstart` では旗を立てない**（`internal = !event.defaultPrevented`）。**中止された `dragstart` には `dragend` が続かない**ため（拡大画面の台紙が止めている。IMP-253）、立てたままにすると**旗が固定され、以後ドロップの案内が二度と出なくなる。** 台紙のリスナは対象の段階で動き、`window`（泡立ちの段階）へ来たときには既に止まっている
- `dragleave` はウィンドウ内の要素間移動でも発生するため、カウンタ方式で入れ子の出入りを数え、0 になったときだけオーバーレイを隠す。
- 受け取ったパスの判定（開けるファイルか、ディレクトリか）は Go 側で行う（IMP-313）。
- **編集欄が開いている間のドロップは、Go 側が拒む**（FR-140。4.75.0）。フロントエンドは編集欄を開いたら `api.setEditBoxOpen(true)`、閉じたら `false` を呼ぶ（IMP-264, IMP-310）。**Linux ではドロップが JavaScript を通らずに Go へ届く**（下の IMPORTANT）ため、フロントエンドだけでは止められない。拒んだら Go が `error` イベント（`edit-busy`）を送り、フロントエンドは警告を出す（ダイアログ・拡大画面の表示中はフォーカスを動かさない）。**編集欄を出す前に `await api.setEditBoxOpen(true)` を呼び**、応答の後で、対象の要素がまだ DOM にあることを確かめてから出す（外れていたら——その間に文書が描かれていたら——`setEditBoxOpen(false)` を呼んで出さない。確かめるのは `isConnected` だけである。IMP-264 の `openBox`。4.105.0 で 4.93.0 の IMP-264 に合わせた）。それでも、Go へ知らせる前にドロップが処理され、その結果のイベントが後から届いた場合は、外部の更新と同じく控え、閉じた時点で当てる（**入力は失われない。FR-140 の「切り替えずに拒む」から外れるのは、この競合の窓だけであり、許容する**）。
- **拡大画面・右クリックメニュー・ダイアログの表示中もドロップを受け付ける**（UI-090）。ドロップで文書が切り替わると `document:opened` が届き、`renderDocument` の手順 0a（IMP-220）が拡大画面と右クリックメニューを閉じる。**ダイアログは閉じない。** このモジュールで個別に閉じない（経路を 1 つに保つ）。

> [!IMPORTANT]
> **オーバーレイの表示と、パスの受け取りは別の配線である。** 前者は本モジュールの `dragenter` / `dragover` / `dragleave` だけで完結し、後者は `OnFileDrop()` の呼び出しを要する。**後者だけを欠くと、ドラッグ中の案内は正しく出るのにドロップが無反応になる。** 見た目が動いている分、原因を取り違えやすい（[調査報告](../bugs/2026-09-04-bug-001-file-drop-windows.md)）。
>
> **Windows と Linux で仕組みが違う。**
>
> | OS | パスが Go へ届く経路 | JS 側の登録 |
> | --- | --- | --- |
> | **Windows**（WebView2） | Wails の JS が `drop` を捕まえ、File オブジェクトを `postMessageWithAdditionalObjects("file:drop:x:y", files)` で Go へ渡す。Go が `ICoreWebView2File` から絶対パスを取り出して `wails:file-drop` を発火する | **必須** |
> | **Linux**（WebKitGTK） | GTK の `drag-data-received` / `drag-drop` シグナルが直接 Go へ届く | 不要（あっても害はない） |
>
> **Go の `runtime.OnFileDrop`（IMP-313）は `wails:file-drop` を購読するだけである。** 「Go でコールバックを登録し、CSS で受け口を宣言すれば届く」という理解は Linux でしか成り立たない。

### IMP-246: ウィンドウ幅に応じた一時的な非表示 **MUST**

UI-026 / DSP-380 を実装する。**利用者の設定と、幅による一時的な非表示を別の変数で持つ**。この分離が UI-026 の要点である。

```js
// state.outlineVisible … 利用者の意思（設定に保存する。UI-110）
// outlineSuppressed    … 幅不足による一時的な非表示（保存しない。
//                         panes.js のモジュール変数。state に置かない。IMP-210）
// 実際の表示 = state.outlineVisible && !outlineSuppressed
```

- **起動時・`resize`・ペインの開閉・ペインの幅を変え終えたとき**に本文ペインの幅を算出し（契機は v1.0.0 からの実物を 4.171.0 で書いた。`resize` だけでは、狭いウィンドウでファイルツリーを開いたときに判定されない）、240 px を下回るなら `outlineSuppressed = true`、回復したら `false` に戻す。
- **`state.outlineVisible` と設定値、ツールバーの `aria-pressed` は変更しない。** ここを変えてしまうと、ウィンドウを広げても戻らなくなり、設定にも誤った値が保存される。
- `resize` は連続して発火するため、`requestAnimationFrame` で 1 フレームにまとめる（NFR-012）。
- **同じ `resize` で、Go 側にウィンドウの大きさを控えさせる**（`api.noteWindowSize()` → `NoteWindowSize`。IMP-194, IMP-310。4.104.0。[BUG-032](../bugs/2026-11-29-bug-032-window-size-maximized.md)）。呼ぶのは間引いて（目安 200 ms に 1 回）、**連続するリサイズの最後に必ず 1 回呼ぶ**——大きさを変えてすぐ最大化しても、最大化の前の大きさを取りこぼさない。値は渡さない（大きさは Go 側が Wails のランタイムから読む。`window.innerWidth` は WebView の大きさであり、ウィンドウの外枠を含まない。IMP-300 の 2）。最大化・最小化しているかの判断も Go 側に任せる（最大化・最小化している間の大きさは控えない。IMP-194。4.105.0 で最小化を書き足した）
- 本文の幅は「**アウトラインを出したとしたら何 px になるか**」で測る。隠れている間も同じ式で測ることで、抑制と復帰を行ったり来たりしない。
- 判定は `window.innerWidth - clamp(アウトライン幅) - clamp(ツリー幅) < 240` とする。**幅は利用者が決めた値**（UI-110）であり、上限（ウィンドウ幅の 40 %）で丸めたあとの実効値を使う。**引くのは利用者が表示しているペインの幅だけとする**（`state.outlineVisible` / `state.fileTreeVisible` が偽のペインは 0。DSP-380 の「両ペイン表示時」。アウトラインを隠しているなら判定そのものが要らない）。4.105.0 で実物に合わせて書き足した（式だけでは、ツリーを隠していてもその幅を引くと読めた）。

> [!NOTE]
> **この判定は幅の組み合わせによっては一度も真にならない。** 両ペインが下限（160）にあるとき、最小ウィンドウ幅でも本文は 320 px あり、閾値 240 を上回る（[UI-026](03-ui.md) の IMPORTANT、[DSP-380](22-display-states.md) の表）。**それは不具合ではない。** 閾値やペイン幅の下限を動かして発火させることは行わない。
- ファイルツリーは抑制の対象としない（UI-026）。
- 抑制中に利用者がトグルボタンを押した場合は、`outlineVisible` を通常どおり切り替える。抑制が解けたときにその値が反映される。

- **`resize` で書く変数を、本文の全体へ継承させない**（4.186.0。[BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md)）。`--viewer-scrollbar-width` は、使う要素（`#editmode-badge`）にだけ書き、値が変わらなければ書かない（IMP-260）。`--line-col-width` は、CSS の `@property` で `inherits: false` と宣言し、使う `#markdown-frame` と `#linenumbers` に書く（IMP-267, DSP-130。4.329.0 で `#markdown` から器に替えた。[BUG-240](../bugs/2027-01-01-bug-240-comment-pane-slow-after-svg-webkitgtk.md)）。**新しい変数を `#viewer`・`#viewer-frame`・`#app`・`:root` に、大きさの変化のたびに書かない。**

### IMP-247: ツールチップ **MUST**

UI-024 / DSP-102 を実装する。

- **ブラウザ既定の `title` 属性を使わない。** DSP-102 はボタンの下 6px・遅延 400ms・反転色・折り返しなしという具体値を定めているが、`title` は見た目も遅延も表示位置も OS が決めており、いずれも満たせない。英日併記（`Open / 開く (Ctrl+O)`）で横に長くなるため、折り返さないことが特に効く。
- 対象は**ツールバーのボタン**と、**v1.1.0 で足した本文中・拡大画面のボタン**（図と画像のボタン UI-053、並べ替えのボタン UI-054、拡大画面の操作バー UI-104）と、**v1.2.0 で足したファイルツリーペインの見出しのボタン（フィルターボタン）とフィルターの選択肢**（UI-024, UI-033）、**コードブロックと図の編集のボタン**（UI-053）、**4.116.0 で足したツールバーの行番号と Front Matter のボタン、ファイルツリーペインの見出しの並べ替えボタンと並べ替えの選択肢、図の PNG 保存のボタン（本文と拡大画面）、保存の枚で淡色にした倍率の理由**（UI-024, UI-034, UI-053, UI-058, UI-104）、**4.131.0 で足した `GitHub view` のボタンと「上へ」のボタン**（UI-024, UI-027, UI-035）とする。ツリー・アウトライン・ステータスの「全文をツールチップで示す」（DSP-113, DSP-151）は隠れた文字を読ませるためのものであり、`title` のままでよい。**コードブロックのコピーボタン（FR-060）には出さない**（UI-053）。**4.169.0 で足したツールバーのコメントと図の見た目のボタン（英日併記）、図の見た目の枚の色の見本（`label` の `data-tip` に色の名前。英語だけ。IMP-256）、4.170.0 のコメントペインの上端のボタン（`S.commentMenu`。英語だけ。IMP-280）も対象とする**（本項へは 4.171.0 で書き足した）。
- **英日併記はツールバーのボタンと、ファイルツリーペインの見出しのボタン・「上へ」のボタン（4.131.0）・フィルターと並べ替えの選択肢だけ**とし（4.73.0。並べ替えは 4.116.0）、本文中と拡大画面のボタンは英語だけの文言を置く（UI-024）。書式の違いは文言（IMP-290）の側で表し、このモジュールは `data-tip` の文字列をそのまま出す。
- 文言は `data-tip` 属性に置く（`toolbar.js` の `setTip`）。同じ文字列を `aria-label` にも与える（IMP-295）。
- 描画する要素は `#tooltip` の 1 つだけを使い回す。ボタンごとに持たせない。
- 配線は `#app` への委譲で行い、`closest('[data-tip]')` で対象を求める。ボタンごとにリスナを置くと、文言が変わるボタン（テーマ。IMP-243）や、描画のたびに作り直すボタン（IMP-228, IMP-229）で付け替えが要る。
- **位置はボタンの下を基本とし、ウィンドウの下端から出る場合はボタンの上に出す**（DSP-102）。本文の最下部の図や、拡大画面の操作バーの近くでも読めるようにする。
- 位置はボタンの下・水平中央。**ウィンドウの外へ出る場合は左右に寄せて収める。** 左端の戻るボタンと右端の `?` は、中央に置くと枠外へ出る（4.81.0 で、v1.2.0 の並び（UI-020）に合わせて `Open` から改めた）。
- `pointer-events: none` を与える。ツールチップがポインタを受け取ると `pointerout` が発生して点滅する。
- 押下時・ウィンドウのフォーカス喪失時・キー操作時に消す。トグルの状態が変わると文言が古くなるため（IMP-243）。
- **フィルターボタンの文言は、表示している種類から組み立てる**（`S.tipFilter(['Markdown', 'Diagrams'])`。UI-024, UI-033）。切り替えたら `data-tip` と `aria-label` を書き換える（テーマのボタンと同じ。IMP-243）。
- **並べ替えボタン（`#btn-treesort`）の文言は、いまの並び順から組み立てる**（`S.tipTreeSort(S.sortName, S.sortAsc)` の形。UI-024, UI-034。4.116.0）。並び順を変えたら `data-tip` と `aria-label` を書き換える（IMP-272）。
- **Front Matter のボタン（`#btn-frontmatter`）の文言は、いまの見せ方を示す**（`S.tipFrontMatterHidden` / `S.tipFrontMatterTable` / `S.tipFrontMatterSource` にキー `Ctrl+Shift+F` を足す。押したときの次の状態ではない。UI-024。4.116.0）。切り替えたら `toolbar.js` の `setTip` で書き換える（IMP-268。テーマのボタンと同じ）。**行番号のボタンは状態で文言を変えない**（UI-024）。
- **ツリーの項目の作成日時と更新日時は `title` で出す**（UI-030, UI-034, FR-038。4.116.0。利用者の判断）。2 行（`S.treeCreated(…)` と `S.treeModified(…)` を改行でつないだもの）であり、1 行で折り返さない DSP-102 のツールチップには載せない（ツリールートの名前の行の絶対パスも `title` である。`filetree.js`。**コメントの吹き出しの、1 行に省略した控えた文字の全文も `title` で出す**。UI-059。4.171.0）。`treenodes.js` の `fill` が `TreeNodeDTO.created` / `modified`（Unix ミリ秒。IMP-304）から組み立て、**`.tree-row` に付ける**（`li` に付けると、その中の `… and N more`（`tree-more`）の行が親の日時を出す）。日時は `util.js` の `formatMinute(ms)`（ローカルの時刻の `YYYY-MM-DD HH:mm`。`Date` の `getFullYear` などで組み立て、`Intl` とロケールに頼らない。NFR-062）。**`created` が 0 なら `S.treeCreatedUnknown`**（作成日時を取れない。FR-038）、**`modified` が 0 なら `S.treeModifiedUnknown`**（`Modified: not available`。UI-034。4.116.0。利用者の判断）。並び順に関わらず、ファイルにもディレクトリにも付ける。**ツリールートの名前の行は今どおり絶対パスだけ**とし、日時はツリーを読み直した時点のもの（書き込みや外部の更新では変わらない）とする（FR-038）。
- **保存の枚で淡色にした倍率の理由**（UI-058）は、そのラジオボタンの `label` の `data-tip`（`S.pngTooLargeAt(n, w, h)`。英語だけ）で出す（IMP-254。4.116.0）。

### IMP-248: ツリーのキーボード操作 **SHOULD**

UI-031 を実装する。

```js
// js/treekeys.js（4.143.0 で filetree.js から分けた）
export function initTreeKeys(actions)   // { activate(item), expand(item), collapse(item) }。#tree へ keydown を配線する（initFileTree から）
export function refreshFocusTarget()    // tabindex="0" を 1 つに保つ（ツリーを組み直すたびに filetree.js が呼ぶ）
export function focusTree()             // tabindex="0" の項目へフォーカスを移す。項目が無ければ false（IMP-270, IMP-273）
export function markKeyActive(item) / isKeyActive(item)  // 「キーで選んだ項目」の印（下記）
```

- **キー操作は `treekeys.js` に置く**（4.143.0。400 行の目安（IMP-011）のため。**展開・折りたたみ・開く処理は `filetree.js` が持ち、関数で渡す**——クリックと `Enter` は同じ関数を通る）。項目の要素の組み立てと、項目の中を読む関数は `treenodes.js` にある（IMP-200）。

- **キーは `#tree` の 1 か所で受ける。** ノードごとに購読すると、展開のたびに登録と解除が要る（クリックと同じ考え方）。
- **roving tabindex とする。** 各 `li.tree-item` が `tabindex` を持ち、**同時に `0` を持つのは 1 つだけ**。残りは `-1`。
- `0` を持つのは、**直前までフォーカスしていた項目**。無ければ**選択中の項目**（表示中の文書）、それも無ければ**先頭の項目**。ツリーを組み直したとき（`loadTreeRoot` / `expand` / `collapse`）に付け直す。
- **付け替えは `focusin` の 1 か所で行う。** クリック・`Tab`・キーでの移動のどれで来ても同じ規則になる。
- **`tabindex` は `li.tree-item` に置く**（`role="treeitem"` を持つ要素）。`.tree-row` に置かない——**フォーカスを受ける要素と役割を持つ要素を分けない**（IMP-295）。
- 切り詰めの行（`li.tree-more`。`role="none"`）は**フォーカスを受けない**。移動のときに飛ばす。

| キー | 動作 |
| --- | --- |
| `↑` / `↓` | **見えている項目**の間を移動する。折りたたまれた中は飛ばす |
| `→` | ディレクトリが折りたたまれていれば展開する。**それ以外では何もしない** |
| `←` | ディレクトリが展開されていれば折りたたむ。**それ以外では何もしない** |
| `Enter` | **クリックと同じ扱い**。ファイルなら開き、ディレクトリなら展開・折りたたみを切り替える |

- **`Shift+F10` とアプリケーションキーは、ここで扱わない。** WebView が `contextmenu` を発火させ、IMP-249 がツリーのメニュー（IMP-270）を開く（UI-031。4.73.0）。
- **修飾キー（`Alt` / `Ctrl` / `Meta` / `Shift`）が押されているときは何もしない。** `Alt+←` / `Alt+→` は履歴の移動である（UI-090, IMP-244）。**ここで奪うと戻れなくなる。**
- **上の表の 4 行すべてで `preventDefault()` する**（キーとしては 5 つ）。`↑` / `↓` は既定でページをスクロールする。**それ以外のキーは素通りさせる。**
- **この節のキー（`↑` / `↓` で移ったときは移った先、`←` / `→` / `Enter` のときはいまの項目）を扱ったら、その `li` に `is-key-active` のクラスを付ける**（同時に 1 つだけ。4.130.0。[BUG-054](../bugs/2026-12-13-bug-054-menu-keyboard-highlight-webkitgtk.md)）。端で動けなかったときは、いまの項目に付ける。**`pointerdown` と、フォーカスがツリーの外へ出たときに外す。** **ウィンドウがフォーカスを失っただけなら残す**（4.143.0。戻ったときも同じ項目にいる。そのときも `focusout` は届くが、`document.activeElement` はその項目のままなので見分けられる）。**外へ出たときに印の付いていた項目へ、押さずに戻ったら、印も付け直す**（4.143.0。UI-031 の「いつも見えること」）——ツリーの項目から `Shift+F10` でメニューやエディタ選択ウィンドウを開いて閉じると、フォーカスはスクリプトで同じ項目へ戻るが、L1 では `:focus-visible` が立たず、次の矢印キーまで、いまの項目が見えなかった。リングはこの印でも出す（下の項目と DSP-330）。WebKitGTK は、最後に利用者が動かしたフォーカスがマウスのクリックなら、その後のスクリプトの `focus()` に `:focus-visible` を立てない——マウスで項目を押した後に `↓` で動かすと、どこにいるかが見えなかった。
- この節のキーを扱ったら、**印を付けた項目の行（`.tree-row`）**へ `scrollIntoView({ block: "nearest" })` を呼んで可視にする（動けなかったときも。4.143.0。それまでは移動したときだけだった）。**`block` を省かない**——既定値では本文ペインまで動きうる。**`li` に呼ばない**（4.143.0。UI-031 の「いつも見えること」）——開いたディレクトリの `li` は配下の全体を含み、ペインより高いと「もう見えている」とみなされて動かない。v1.0.0 から `li` に呼んでおり、長いディレクトリの中から `↑` で戻ると、その行が見えないままだった。
- フォーカスリングは **`.tree-item:focus-visible > .tree-row` と `.tree-item.is-key-active > .tree-row`** に出す（DSP-330, DSP-016。後の 1 つは 4.130.0）。**`li` に出すと、展開中は配下の木全体が囲まれる。** `base.css` の `:focus-visible` が全要素にリングを引くため、**`li` の側は打ち消す**——**同じ体裁を行へ移すだけであり、DSP-016 の「フォーカスリングを消さない」に反しない。**

> [!IMPORTANT]
> **`Enter` でファイルを開いたら、フォーカスは本文ペインへ移る**（UI-051, IMP-220 の手順 11）。
> **ツリーのキーボード操作を足したとき（4.38.0）に決めた点である。** それまでは IMP-220 が判断を先送りしていた。
>
> **経路ごとに分けない。** ツリーから開いたときだけツリーに残す案もあるが、
> **契機ごとの分岐は DSP-350 と同じ形の表をもう 1 つ増やす。**
> さらにこの製品は閲覧に特化しており、**開いた直後にしたいことは読むことである。**
> フォーカスがツリーに残ると `PageUp` / `PageDown` が効かず、
> **利用者から見れば [BUG-007](../bugs/2026-09-05-bug-007-viewer-focus-on-open.md) と同じ症状になる。**
>
> **ツリーへは `Shift+Tab` で戻れる。** 新しいショートカットを増やさない（UI-090）。

> [!NOTE]
> **`←` で親へ移らない。** WAI-ARIA の木のパターンは「閉じた項目で `←` を押すと親へ移る」と
> 定めているが、**UI-031 は「`←` で折りたたみ」としか書いていない。要求を超えて実装しない。**
> 広げるなら、まず UI-031 を改訂する。
>
> **`Home` / `End` も足さない。** 同じ理由である（UI-090 の一覧にも無い）。

### IMP-249: 右クリックメニュー **MUST**

FR-063 / UI-085 / AR-060 / AR-062 / DSP-140 / DSP-141 を実装する。**ファイルツリーのメニュー（FR-036, UI-032）と、ツールバーの文字色の一覧（UI-020）も、このモジュールの器と開閉を使う**（4.75.0。項目と実行は IMP-270 と IMP-265）。

```js
// js/contextmenu.js — 場所の判定・メニューの組み立て・開閉
export function initContextMenu(deps)  // { copyText(text), readClipboard(), notify(error), format, treeMenu, comments }（comments は 4.169.0）
export function isContextMenuOpen()    // 右クリックメニュー・ツリーのメニュー・文字色の一覧のどれかが開いているか
export function closeContextMenu()     // フォーカスを戻して閉じ（サブメニューも）、true を返す。開いていなければ何もせず false
export function closeSubmenu(byKey = true)  // Text color のサブメニューだけを閉じて Text color へフォーカスを戻し、true。開いていなければ false（4.93.0）。byKey が偽（マウスで閉じた）なら印を付けない（4.143.0）
export function openColorList(button, options)  // ツールバーの文字色のボタンの下に色の一覧を出す（UI-020, UI-085。4.75.0）。options.byKey はキーで押したか（4.130.0）
export function openButtonMenu(button, entries, options)  // ボタンの下に項目のメニューを出す（コメントペインの上端のボタンと、吹き出しの色の名前。UI-059。4.170.0）。options.byKey は openColorList と同じ（4.179.0）、options.colors は色の一覧（4.191.0）

// js/menukeys.js — メニューの中のキーと「キーで選んだ項目」の印（4.143.0。IMP-011 の 400 行の目安で分けた）
export function initMenuKeys(roots)            // マウスが項目の上で動いたら印を外すよう配線する
export function markActive(root, item)         // root の中の印を item へ移す（null なら外す）
export function handleMenuKey(root, event, { run, moved })  // ↑ / ↓ / Enter / Space / Tab。扱ったら true

// js/menuactions.js — 項目の実行（4.70.0。IMP-011 の 400 行の目安で分けた）
export function selectAllIn(place)             // Select all と Ctrl+A の共通の処理（IMP-244。4.130.0）
export function hasAction(action)              // 実行できる項目か
export function runAction(action, current, deps, value)  // 項目を実行する。value は項目の値（文字色の名前。4.105.0 で書き足した）
export function restoreRange(current)          // 控えた選択範囲を当て直す（BUG-019）
export function loadPaste(current, deps, isOpen) / enableWhenReady(element, ready, isOpen)  // 応答を待って項目を使えるようにする。待つ間に閉じたら何もしない（4.179.0 で contextmenu.js から移した）

// js/menuparts.js — 項目の組み立てと置き場所（4.93.0。IMP-011 の 400 行の目安で分けた。状態を持たない）
export function buildItems(current, deps)      // 場所ごとの項目（下の表）。current.formatColor にサブメニューの印の色を控える
export function colorItems(colors, checked)    // 色の一覧（7 色 → 区切り → Default）
export function entryItems(entries)            // 呼び出し側が渡した並びから項目を作る（下の「渡した並びの項目」。4.191.0）
export function placeAt(root, point) / placeBeside(sub, item, main) / placeBelow(root, button, alignRight)  // 位置（DSP-140, DSP-141。alignRight は 4.179.0。いつも右端をそろえる）
export function linkTargetOf(anchor) / selectionIn(place) / keyboardPoint(current)            // リンク先・選択範囲・キーボードから開いたときの位置
```

- **`menuactions.js` は「押されたときに何をするか」と、応答を待って項目を使えるようにすること（4.179.0）だけを持つ**（4.70.0）。場所の判定・メニューの組み立て・開閉・フォーカスの扱いは `contextmenu.js` が持つ。**Go は直接呼ばない**——クリップボードへの格納は `deps`（`contextmenu.js` が受け取ったもの）を引数で渡す。

- `deps.notify(error)` の `error` は `ErrorDTO`（IMP-307）の形とする。Go を経由しない失敗は `{ kind: 'clipboard' }` のように `kind` だけを持つ値で渡す。文言は `errortext.js` の `errorText` が `kind` から選ぶ（IMP-290, IMP-315。4.190.0 までは `strings.js` にあった）。**IMP-261〜IMP-265 と IMP-270 の `notify` も同じ形とする**（フロントエンドだけで決める `edit-busy` / `edit-held` / `edit-removed` / `code-locked` / `encoding-editing` も、`kind` だけの値で渡す。**`removed-editing` は、控えた `document:removed` の `ErrorDTO` の `kind` を `removed-editing` に替えて渡す**——文言にパスが要る。4.76.0）。
- `deps.format` は IMP-265 の修飾の操作（状態の読み取りと実行）、`deps.treeMenu` は IMP-270 のツリーのメニューの項目と実行（`main.js` が配線する。`contextmenu.js` は `format.js` / `treemenu.js` / `editmode.js` を import しない）。**`deps.comments` は IMP-280 のもの——`isCommentPaneShown` / `canWriteComments` / `isCommentBusy` / `commentOfDot` / `canAddComment` / `addCommentAt` / `openCommentBubble` / `dotMenu`（●のメニューの項目の並び。4.191.0 で `editComment` / `deleteComment` に替えた）——で、同じく `main.js` が配線する**（`comments.js` を import してよいのは 5 つだけ。IMP-200。4.171.0 で書いた。下の表の関数は、どれもここから使う）。**v1.1.0 の `deps.cancelCellEdit` は外した**——メニューの外のクリックで閉じても、編集欄を取り消さなくなった（UI-085, FR-142。4.73.0）。
- `deps.copyText` は `api.js` の `copyToClipboard`（成功なら `null`、失敗なら `ErrorDTO`）、`deps.readClipboard` は `api.js` の `readClipboard`（`{ text, error }`。失敗の `error` は `kind` が `paste` の `ErrorDTO`）とする（IMP-310）。
- **`contextmenu.js` は `viewer.js` / `overlay.js` / `main.js` / `navigate.js` / `docswitch.js` / `editmode.js` を import しない**（IMP-250）。拡大画面の表示中かどうかは `expand.js` の `isExpandOpen` を、書かれたとおりのリンク先は `refs.js` の `ownLinkTarget` を直接 import して聞く。`viewer.js`（IMP-220 の手順 0a）・`docswitch.js`（IMP-250）・`shortcuts.js`（IMP-244）・`format.js`（IMP-265 の文字色のボタンが `openColorList` を呼ぶ。4.105.0 で書き足した）・`main.js` がこのモジュールを import する。

**`contextmenu` を常に止める**（AR-060）

- `document` に `contextmenu` のリスナを 1 つだけ置き、**どの場所でも `preventDefault()` する。** 開発ビルドでは Wails が標準のメニューを出すため（IMP-193）、止めないとリリースビルドと振る舞いが変わる。
- そのうえで、場所が次の表に当たるときだけメニューを出す。**判定は上から順に行い、最初に当たったものを採る**（入力欄は本文ペインの中にもあるため。FR-063）。

| # | 判定（`event.target.closest(...)`） | 場所 | 項目 |
| --- | --- | --- | --- |
| 1 | `input.search-input, input.cell-editor, textarea.code-editor, textarea.comment-input` | 入力欄（コードブロックの編集欄は 4.75.0、コメントの入力欄は 4.169.0） | `Cut` / `Copy` / `Paste` / `Select all` |
| 2 | `.about-licenses` | ライセンス欄 | `Copy` / `Select all` |
| 2a | `.comment-dot`（4.169.0） | コメントペインの●（**3 の `#viewer button` より先に見る**） | コメントが 1 つなら `Edit` / `Delete`。**2 つ以上なら、メニューを出さずに `deps.comments.openCommentBubble(dot)` を呼ぶ**（FR-160, UI-059。IMP-280）。**上端のボタン（`#btn-commentmenu`）の右クリックでは何も出さない**（3 の行。4.170.0） |
| 3 | `#searchbar, #viewer button, #treefilter, #treesort, #pngpanel, #diagramstyle, #commentbubble, #commentpane`（後の 3 つは 4.169.0） | 検索バーの入力欄以外の部分、本文中のボタン（コピー・図と画像（PNG 保存を含む）・並べ替え・編集・編集欄の `Save` / `Cancel`）、フィルターの枚、**並べ替えの枚と図の保存の枚**（4.116.0。保存の枚は本文から開くと `#viewer` の中に置く（IMP-254）ため、ここで除かないと 4 の本文ペインのメニューが出る） | 出さない |
| 4 | `#viewer` | 本文ペイン | （リンクの上なら `Copy link address` / 区切り）/ **編集モードなら修飾の項目（`Strikethrough` / `Text color ▸`。使えなければ淡色）/ 区切り** / **コメントペインを出していれば `Add comment` / 区切り**（4.169.0） / `Copy` / `Select all`（区切りは UI-085, DSP-141。4.76.0） |
| 5 | `#tree .tree-item, #tree-root-name` | ファイルツリーの項目とツリールートの名前の行（4.75.0。FR-036） | IMP-270 の項目（ファイル・ディレクトリ・ツリールートの名前の行で違う） |
| — | 上のいずれでもない、または拡大画面の中 | — | 出さない |

- **拡大画面の表示中は、どこでも出さない**（UI-104）。
- **開くとき（右クリックメニュー・ツリーのメニュー・文字色の一覧のどれでも）は、まず `sheets.js` の `willOpen('menu')` を呼んで図の保存の枚を閉じ、その後で「開く前のフォーカス」と選択範囲を控える**（UI-058 の「後から開いた方を残す」。IMP-254。4.116.0）。逆の順にすると、閉じて隠した枚の中の要素を戻す先に控える。**保存の途中でも枚は閉じる**（保存は続ける。IMP-254）。**図の保存の枚を開くときは、開いているメニューを閉じる**（`initContextMenu` が `registerSheet('menu', …)` で閉じる関数を登録し、`willOpen('pngpanel')` が呼ぶ）。ツリーのフィルターの枚・並べ替えの枚とは同時に開ける（UI-033, UI-034）。**行番号の列は `pointer-events: none` であり、列の上の右クリックは本文ペイン（表の 4）に届く**（本文の余白と同じ。IMP-267）。
- **場所の判定に `event.defaultPrevented` を使わない。** 本番ビルドの Wails のランタイムは、編集できない要素の上などで先に `preventDefault()` を呼ぶことがある（Wails v2.15.0 の `runtime/desktop/main.js` の `processDefaultContextMenu`）。

**項目の可否**（FR-063）

| 項目 | 使える条件 |
| --- | --- |
| `Copy`（本文・ライセンス欄） | `getSelection().toString()` が空でなく、選択範囲（`getRangeAt(0).commonAncestorContainer`）がその場所の中にある。**その場所の外にかかる選択範囲では使えない** |
| `Copy` / `Cut`（入力欄） | `selectionStart !== selectionEnd` |
| `Paste` | **クリップボードにテキストがあるとき**（FR-063）。判定は下記の「`Paste` の可否」 |
| `Select all` | 常に選べる |
| `Strikethrough` / `Text color`（4.75.0） | **行ごと出すかどうか**は、編集モード（`state.editMode`）であること（FR-063。図のファイルでも出す）。**使えるか**は IMP-265 の `canFormat()`（修飾の目印付きの描画で、選択が空でなく、修飾できる 1 つのブロックに収まり、入力欄の外）。印（全体が取り消し線・全体が同じ色）は IMP-265 の `selectionState()`。**`Text color` だけは `canColor()` で決める**（`GitHub view` の間は淡色。FR-147。4.131.0） |
| `Add comment`（4.169.0） | **行ごと出すかどうか**は、コメントペインを出していること（IMP-280 の `isCommentPaneShown()`）。**使えるか**は `canAddComment(range)`（選択が空でなく、控えられる文字があり、コメントを書ける文書。FR-161） |
| `Edit` / `Delete`（●の上。4.169.0） | コメントを書ける文書であること（FR-161 の表）。実行は IMP-280 |
| `Copy link address` | 行ごと出すかどうかの判定。`closest('a')` があり、下の「リンク先の求め方」で文字列が求まるとき。**鍵の合う `data-link` も `href` も持たない `<a>`（`<a name>` など）はリンクではないため出さない。行き先が空のリンク（`[文字]()`）も、写すものが無いので出さない**（4.175.0） |

**`Paste` の可否**（FR-063）

- **入力欄で開くときだけ**、`Paste` を使えない状態で出してから `await deps.readClipboard()`（Go 側の `ReadClipboard`。IMP-310）を呼ぶ。本文ペインとライセンス欄では呼ばない（`Paste` が無い）。
- `text` が空でない文字列なら、`Paste` を使える状態にし、**その文字列を控える。** 空文字なら使えないままとする（テキスト以外しか入っていないことは失敗ではない）。読み取りに失敗したら（`error` がある）使えないままとし、`deps.notify(error)` を呼ぶ（`kind` は `paste`。IMP-315）。
- **応答が届く前にメニューが閉じていたら何もしない。**
- **`Paste` を選んだら、控えた文字列を入れる。もう一度読まない。** メニューはウィンドウがフォーカスを失うと閉じる（FR-063）ため、開いている間に他のアプリケーションでクリップボードが変わることはない。
- 使える状態へ変えるときにフォーカスを動かさない（利用者が既に `↓` で移っている場合がある）。

**リンク先の求め方**（FR-063）

- IMP-260 の `ownLinkTarget(a)` が文字列を返せば、それを使う（`data-link` の鍵が合うとき、鍵の後ろの文字列。IMP-120）。**鍵をこのモジュールで読まない。**
- `null` なら（生 HTML の `<a>`、鍵の合わない目印、図の中のリンク）`util.js` の `linkHref(anchor)` の値（HTML の `<a>` は `href`、SVG の `<a>` は `xlink:href`。IMP-223）を使う。**`a.href`（解決済みの URL）を使わない。**
- 格納は `deps.copyText(text)`（Go 側の `CopyToClipboard`。IMP-310）で行う。

**選択範囲を保つ**（FR-063, UI-085）

- **メニューの項目は `pointerdown` で `preventDefault()` する。** 項目を押した瞬間に本文の選択範囲が外れるのを防ぐ。**`mousedown` でも止める**——`pointerdown` を止めたときに `mousedown` の既定の動作（フォーカスの移動と選択の開始）まで止まるかをエンジンに委ねない（NFR-061）。`click` はどちらを止めても届く。
- 開くときに、開く前のフォーカス要素と、入力欄なら `selectionStart` / `selectionEnd` を控える。
- **開く前に本文の選択範囲（`Range`）を控え、開いたらメニューの最初の使える項目へ `focus({ preventScroll: true })` し、その直後に控えた `Range` を当て直す**（4.70.0。[BUG-019](../bugs/2026-09-21-bug-019-context-menu-copy-webkitgtk.md)）。**「選択範囲はフォーカスの移動では消えない」と考えてはならない**——**WebKit は要素へフォーカスを移すと文書の選択範囲を解除する。**当て直さないと、右クリックした時点で選択が画面から消え、`Copy` が空のままになる（NFR-061）。
  - 控えるのは**項目の可否を決めるより前**とし、`Copy` の可否もその控えで判断する
  - **控えた位置が DOM から外れていたら当て直さない**（再描画・文書の切り替え）
  - 入力欄の `start` / `end` を控えているのと同じ扱いである。**片方だけ用心しない**
  - **当て直しは、フォーカスを移すすべての場所で行う**（4.70.0）。**`closeContextMenu()` の中（フォーカスを戻した直後）に置く**——`Esc`・スクロール・`blur`・`resize`・項目の実行・開き直しの**6 つの経路がここを通る**。呼び出し側ごとに書くと、1 か所でも忘れたときに選択が消える。**項目の間の移動（`↑` / `↓`）でも当て直す**
  - **位置を決めるときも控えた `Range` を使う**（`keyboardPoint`。UI-085）。選択を引き直すと、開き直しの経路では既に解除されていることがある
  - **当て直せないことは失敗ではない。** 要素が残っていても文字が短くなっていれば例外を投げるため、握りつぶして当て直さないだけにする（`open()` の途中で投げると、メニューを出したまま残りの処理が飛ぶ）

**実行**

| 項目 | 処理 |
| --- | --- |
| `Copy`（本文・ライセンス欄） | **`document.execCommand('copy')`** を呼ぶ。WebView 自身のコピー処理であり、`Ctrl+C` と同じ内容（書式付き）が入る（FR-063, AR-062） |
| `Copy` / `Cut`（入力欄） | 控えた入力欄へフォーカスを戻し、控えた選択範囲を `setSelectionRange` で当て直してから `execCommand('copy')` / `execCommand('cut')` |
| `Paste` | 上の「`Paste` の可否」で控えた文字列を使う。入力欄へフォーカスを戻し、控えた範囲を **`util.js` の `replaceInInput(input, start, end, text)`（IMP-264）で置き換える**（取り消しの履歴に載せるため。FR-144。4.130.0。4.129.0 までは `setRangeText`。`input` イベントも出る——検索はインクリメンタルなため。IMP-241）。**セルの編集欄では改行を半角空白へ置き換えてから入れる**（FR-142）。**コードブロックの編集欄とコメントの入力欄では改行をそのまま入れる**（FR-145, FR-161） |
| `Strikethrough` / `Text color` の色 | **控えた選択範囲を当て直してから**、IMP-265 の `toggleStrike()` / `applyColor(name)` を呼ぶ（BUG-019 と同じ理由） |
| `Select all`（本文） | 本文ペインが文書を表示していれば `#markdown`、状態画面なら `#state-screen` を `getSelection().selectAllChildren` で選ぶ（**`Ctrl+A` も同じ関数 `selectAllIn(place)` を使う**。IMP-244。4.130.0） |
| `Select all`（ライセンス欄） | `.about-licenses` を `selectAllChildren` で選ぶ |
| `Select all`（入力欄） | 控えた入力欄へフォーカスを戻して `select()` |
| `Copy link address` | 上で求めた文字列を `deps.copyText` |

- **項目を実行するときは、先に `closeContextMenu()` でメニューを閉じてフォーカスを開く前の位置へ戻し、それから上の表の処理を行う。****本文の `Copy` は、その直前にもう一度、控えた `Range` を当て直してからコピーする**（4.70.0。BUG-019）——**フォーカスを戻す処理そのものが、選択範囲を解除するエンジンがある。**
- **`execCommand('copy')` が `false` を返した場合は、選択範囲の `toString()`（入力欄では控えた範囲の文字列）を `deps.copyText` で格納する。** 書式は失われるが、コピーそのものが失敗するよりよい。**入力欄の `Cut` で `execCommand('cut')` が `false` を返した場合も、同じく格納し、格納できたら控えた範囲を `replaceInInput(input, start, end, '')`（IMP-264）で取り除く**（`Paste` と同じ。取り消しの履歴に載る。`input` イベントはこの関数の規則に従う。4.132.0 で書き方をそろえた）。**これは本来の経路ではない**——WebView2 と WebKitGTK の両方で `true` が返ることを実機で確かめる（AR-062, NFR-061）。**格納する文字列が空のときは `deps.copyText` を呼ばない**（4.70.0。BUG-019）——**空文字を渡すと利用者のクリップボードの中身を消す。** **選択が空なら `execCommand` も呼ばない**（当て直せなかったとき）——**空のまま実行すると、エンジンによっては成功を返し、同じようにクリップボードを消す。**
- **格納に失敗したら `deps.notify({ kind: 'clipboard' })` を、読み取りに失敗したら `deps.notify({ kind: 'paste' })` を呼ぶ**（IMP-315）。`deps.copyText` が `ErrorDTO` を返したときは、それをそのまま渡す。
- **`Copy` を Go 側の `CopyToClipboard` で実装しない。** Go 側のクリップボード機能はプレーンテキストしか扱わず、`Ctrl+C`（書式付き）と結果が変わる（FR-063, AR-062）。

**表示と閉じる契機**（UI-085）

- `#contextmenu` の中に `<button class="contextmenu-item" role="menuitem">` を並べ、区切りは `<div class="contextmenu-separator" role="separator">` とする。使えない項目は `disabled` と `aria-disabled="true"` を与える。文言は `strings.js`（IMP-290）。
- 位置は `event.clientX` / `clientY`。**キーボードから開いた場合**（`Shift+F10` とアプリケーションキー。WebView は座標を 0 にすることがある）は、選択範囲の矩形、無ければフォーカス要素の矩形の左下に置く。**ウィンドウの内側に収まるよう、右端と下端で折り返す**（DSP-140）。
  - **キーボードから開いたかは、座標ではなく、直前の右ボタンの `pointerdown` の有無で見分ける。** `window` の `pointerdown`（キャプチャ）で `button === 2` なら印を付け、`contextmenu` と `keydown` で外す。印が無いまま届いた `contextmenu` をキーボードからとみなす。座標は 0 になるとは限らない（エンジンが選択範囲の近くの座標を入れることがある）。
  - 入力欄では文書の選択範囲を見ず、入力欄の矩形を使う（入力欄の外に残る選択範囲の近くへ出てしまう）。選択範囲がその場所の中に無いときも、フォーカス要素（`body` なら場所の要素）の矩形を使う。
  - **幅は前の位置のまま測ってよい。** 項目は折り返さない（DSP-140 の `white-space: nowrap`）ため、最小の内容幅が文言の幅になり、ウィンドウの右端の近くに置いてあっても幅は縮まない。
- **「キーで選んだ項目」の印（`is-active` のクラス）をこのモジュールが付け外しする**（4.130.0。[BUG-054](../bugs/2026-12-13-bug-054-menu-keyboard-highlight-webkitgtk.md)）。項目の塗り（DSP-140）はこの印と `:hover` で決め、`:focus-visible` に頼らない——WebKitGTK は、マウスで開いた後にスクリプトの `focus()` で移した項目へ `:focus-visible` を立てず、どの項目を選んでいるか見えなかった（`focus({ focusVisible: true })` も 2.52.6 では効かない）。
  - 付ける: `↑` / `↓` で移った先、`→` / `Enter` で開いたサブメニューの最初の項目、`←` / `Esc` でサブメニューを閉じて戻った `Text color` の項目、**キーボードから開いたメニュー（`Shift+F10` など）とツールバーの文字色のボタンをキーで押して開いた一覧の最初の項目**（ボタンをキーで押したかは、`click` の `event.detail` が `0` であることで見分け、`openColorList(button, { byKey })` で渡す。IMP-265）。同時に 1 つだけ（サブメニューを開いている間は、親の `Text color` とサブメニューの項目のそれぞれ 1 つ）。
  - 外す: マウスが項目の上で動いたとき（`:hover` と 2 か所が塗られないように）、閉じるとき。**位置の変わらない `mousemove` は「動いた」とみなさない**（4.143.0。止まったマウスの下に項目が開くと、エンジンが作って届けることがある）。**キーで動かしている間は、止まったマウスの下の項目も塗らない**（DSP-140）。
  - **マウスで開いた直後は、どの項目にも付けない**（UI-085）。
- `↑` / `↓` は使える項目の間を巡回し、`Enter` / `Space` で実行する。**`Alt` / `Ctrl` / `Meta` が押されているときは扱わない**（`Alt+↑` は「上へ」の割り当てであり、メニューの表示中は何もしない。UI-035, UI-090。IMP-248 と同じ。4.132.0）。`Tab` / `Shift+Tab`（IMP-244 の `isTabKey`）は `preventDefault()` して何もしない（メニューの外へ出さない）。**これらは閉じる契機ではない**（UI-085）。**これらのキーは `#contextmenu` の `keydown` で受ける**（IMP-244 はメニューの表示中、`Esc` 以外を扱わない）。**扱ったキーは `preventDefault()` に加えて `stopPropagation()` する**——`Enter` で項目を実行するとメニューが閉じるため、`window` の `keydown`（IMP-244）から見ると「メニューは開いていない」になり、`Enter` が検索の移動（`searchNext`）へ回る。
- 閉じる契機は、同じ文書の再描画と文書の切り替え（IMP-220 の手順 0a・IMP-250。FR-063 に 4.115.0 で書き写した）、項目の実行、`Esc`（IMP-244 の振り分け）、メニューの外での `pointerdown`、`#viewer` と `.about-licenses` の `scroll`（キャプチャで拾う）、`window` の `blur` と `resize` とする（FR-063）。**ただしマウスのサイドボタン（`button` が `3` / `4`。L1 では IMP-244 の `isUnknownButton(event)` が真のもの。4.130.0。[BUG-064](../bugs/2026-12-13-bug-064-side-button-closes-menu-webkitgtk.md)）の `pointerdown` では閉じない**（4.79.0）。メニューの表示中、サイドボタンは何もしない操作である（FR-051, UI-090）。ここで閉じると、続く `mouseup` の時点ではメニューが閉じているため、IMP-244 がそのまま戻る・進むを行ってしまう（E2E-266 の確認内容 7）。
- **メニューの外の `pointerdown` 以外の契機（項目の実行・`Esc`・`scroll`・`blur`・`resize`）で閉じたときは、控えたフォーカス要素へ `focus({ preventScroll: true })` で戻す。** **戻してから項目を取り除く**（フォーカスのある項目を先に取り除くと、フォーカスが一度 `body` へ落ちる）。開く前のフォーカスが `body` だったときは戻さない。
- **メニューの上の `contextmenu`**（メニューにフォーカスがあるときの `Shift+F10` など）は `preventDefault()` だけを行い、閉じも開き直しもしない。**メニューを開いたまま別の場所で右クリックした場合**は、先に届く `pointerdown` で閉じ（戻さない）、続く `contextmenu` で開き直す。 `blur` で閉じた場合もその場で戻しておく（ウィンドウへ戻ったとき、そこにフォーカスがある）。
- **メニューの外の `pointerdown` で閉じたときは戻さない**（フォーカスは押した先へ移る。UI-085）。**`preventDefault()` しない**——押した操作はそのまま働く（ツールバーの戻る・進むのボタンなど。FR-051）。**編集欄から開いていても、編集欄は開いたまま残す**（FR-142, FR-145。4.73.0。v1.1.0 はセルの編集欄を取り消していた）。
- **編集欄から開いていたときは、本文のスクロールとウィンドウのフォーカス喪失で閉じたときも、編集欄へフォーカスを戻す**（ウィンドウの場合は戻ったとき。FR-142, UI-085）。
- **情報ダイアログのフォーカストラップ（IMP-251）は、`#contextmenu` へのフォーカスを外に出たとみなさない。** ライセンス欄でメニューを開くと、ダイアログの外の要素へフォーカスが移るためである。

**サブメニューと文字色の一覧**（UI-085, DSP-141。4.75.0）

- **`Text color` はサブメニュー（`#contextsubmenu`）を持つ。** 項目の右に矢印（`icon-chevron-right`）を出し、`→`・`Enter`・マウスを乗せることで、`Text color` の項目の右に 7 色と `Default` を出す（ウィンドウの右端を越えるなら左に出す）。開いたらフォーカスをサブメニューの最初の項目へ移す。`←` か `Esc`（IMP-244 の (1)）でサブメニューだけを閉じて `Text color` の項目へフォーカスを戻す。マウスが本メニューの別の項目へ移ったら閉じる。
- 各色の項目には、色の見本（`span.color-swatch.md-color-<名前>`。いまのテーマの色。DSP-141）と名前（`S.colorRed` など）を出す。**選択の全体が同じ色なら、その項目に印（`icon-check`、`aria-checked="true"`。`role="menuitemradio"`）を付ける**。`Strikethrough` は全体が取り消し線なら印を付ける（`role="menuitemcheckbox"`）。
- **ツールバーの文字色のボタン（`#btn-color`）は `openColorList(button)` を呼び、同じ一覧を `#contextmenu` に出す**（ボタンの下。右クリックメニューのサブメニューと同じ見た目と操作。UI-085）。**開いている一覧は、そのボタンをもう一度押すと閉じる**（4.93.0）——ボタンの `pointerdown` はメニューの外の `pointerdown` として一覧を閉じるため、続く `click` を 1 回だけ見送る。見送らないと、閉じた直後に開き直し、ボタンを押しても一覧が閉じない。**開く前に本文の選択範囲を控え**（BUG-019）、フォーカスを一覧へ移し、`↑` / `↓` / `Enter` で選ぶ。閉じる契機は本メニューと同じ。閉じたらフォーカスを開く前の位置（本文の選択を保つため、ボタンではなく開く前のフォーカス要素）へ戻す。**右クリックメニューと同時には開かない**（同じ要素を使う）。`#btn-color` の `aria-expanded` を開閉に合わせる。**開いている間は `#contextmenu` に `is-color-list` を付け、閉じたら外す**（幅の最小値が右クリックメニューと違う。DSP-141。4.76.0）。
- **コメントペインの上端のボタンのメニューも `#contextmenu` を使い回す**（4.170.0。UI-059, FR-162）。`openButtonMenu(button, entries, options)` を設け、`openColorList` と同じに、ボタンの下に出す・もう一度押すと閉じる・閉じたらボタンへフォーカスを戻す・`aria-expanded` を合わせる。選択範囲は控えない。**右端はボタンの右端にそろえる**（ペインは本文の右端にあり、左へ伸ばさないと窓の外へ出る）。項目は `commentmenu.js` が渡す。
- **渡した並びの項目**（`entryItems`。4.191.0。●のメニューと、ボタンの下に出すメニュー）: 並びの 1 つは、`null`（区切り）・要素（そのまま置く。数の表示の行）・`{ label, disabled, run, role, checked, marksRight, swatch, key }` のどれかとする。`role` は印を持つ項目の役（`menuitemcheckbox` / `menuitemradio`）、`marksRight` は印を右端に置くか（DSP-140）、`swatch` は名前の左に置く要素、`key` は右端に出すキーの名前（DSP-141。`aria-keyshortcuts` にも入れ、見える文字は支援技術から隠す）。押したときは、並びの中の番号で `run` を選ぶ。
- **吹き出しの色の名前から出す一覧**（4.191.0。UI-059）は、`options.colors` で文字色の一覧と同じ幅にし、左端をボタンの左端にそろえる。**開くときに `willOpen('menu')` を呼ばない**（呼ぶと、その吹き出しが閉じる）。吹き出しの外を押したかの判定では、`#contextmenu` の中を吹き出しの続きとみなす（IMP-280）。吹き出しの中のスクロールでも閉じる。
- **色の名前と値は IMP-265 の一覧から採る**（FR-147。文言は `strings.js`）。

**4.186.0 で足した項目と、相手の決め方**

- **`Open link in new window`**（FR-054, UI-085）: 場所の表の 4 で、リンクの上（`linkHref` で得た行き先）が、`#` で始まるか、**スキームが無く、拡張子（`?`・`#` より前）が `InitialStateDTO.extensions` の 3 つの一覧のどれかにある**とき、いちばん上に出す。拡張子の一覧を JS に書き写さない。画像ファイルと図のファイルの表示では、本文にリンクが無いので出ない（Mermaid の図の中のリンクは対象）。実行は `api.openLinkInNewWindow(href)`。
- **●のメニュー**（FR-163, UI-085）: `Done`（完了したものでは `Reopen`）、5 つの色（いまの色に印。`openColorList` と同じ、色の●付きの項目）、区切り、`Edit`、`Delete` の順に出す。実行は IMP-282 の `markComment`。
- **キーボードから開いたときの相手**（[BUG-122](../bugs/2026-12-26-bug-122-keyboard-context-menu-target-webkitgtk.md)）: `contextmenu` がキーボードによるもの（直前の 1 秒の間に `Shift+F10` かアプリケーションキーの `keydown` を受けた。マウスの右ボタンの `pointerdown` を受けていない）なら、**`event.target` ではなく `document.activeElement` で、場所の表を引く**（`menuplace.js` の `targetOf`）。WebKitGTK は、フォーカスのある要素の枠の左下の角にあるものへ届ける。フォーカスが `body` なら、今までどおり `event.target` を使う。選択のある本文では、`#viewer` にフォーカスがあるので、場所の表の 4 になる。**`event.button` では見分けない**（4.191.0 で条件から外した。WebKitGTK は、キーから開いたものも `button` を 2 で届ける。L1 で見た）。
- 拡大画面で表を見ている間（IMP-259）は、舞台の上で `Copy` と `Select all` だけのメニューを出す（FR-126, UI-104）。

## 12.6 状態画面・ダイアログと図の保存の枚（IMP-250 系）

### IMP-250: 状態画面 **MUST**

UI-052 を実装する。

```js
// js/overlay.js
export function showStateScreen(kind, params)
// kind: 'welcome' | 'confirm-large' | 'too-large' | 'render-error'
// params: ErrorDTO（IMP-307。path / size / limit / message）と、confirm-large のときの押した処理（onConfirm）。welcome では無し
export function hideStateScreen()
```

```js
// js/docswitch.js
export function leaveDocument()   // 文書の切り替えと状態画面への移行の後始末（下記）
```

- `#state-screen` に描画し、`#markdown` は空にする。
- **状態画面へ移ることは文書の切り替えである**（1.7, DSP-352）。`#markdown` を空にする**前に**、`renderDocument` の手順 0a の「偽」の場合と同じ後始末を行う。**2 か所に書かず、`docswitch.js` の 1 つの関数（`leaveDocument()`）にまとめ、`viewer.js`（手順 0a）と `navigate.js`（状態画面を出す前）から呼ぶ。** `leaveDocument()` は次を行う。
  - 編集欄は開いていない（開いている間は文書の切り替えを拒み、状態画面への移行も控える。IMP-264。4.75.0）。右クリックメニューを閉じる（`closeContextMenu`。IMP-249）。検索を閉じる（IMP-241）。
  - 拡大画面を閉じる（`onDocumentSwitched`。IMP-253）。
  - **図の保存の枚を閉じ、保存の途中なら取りやめる**（`pngpanel.js` の `leavePngPanel()`。FR-123, UI-058。4.116.0）。**行番号の列を空にして隠す**（`linenumbers.js` の `clearLineNumbers()`。状態画面と文書未表示には番号を出さない。FR-028。4.116.0）。
  - 並べ替えの状態を空にする（`tablesort.js` の `clearSort`。IMP-229）。原寸表示の状態を空にする（IMP-228）。修飾の控え（当て直す選択と `Range`）を捨てる（`format.js` の `clearFormatState`。IMP-265, DSP-352。4.76.0）。
  - **図と数式を描き終えるまで位置を保つのをやめる**（`readpos.js` の `releaseHold()`。IMP-220。4.192.0）。
  - **コメントの吹き出しを閉じ、●とハイライトを消し、ペインを隠して、`state.comments` を空にする**（`comments.js` の `clearComments()`。`#btn-comments` を淡色にする。FR-160。4.169.0）。**図の見た目の枚は閉じない**（UI-028）。
  - `state.editable` と `state.editMode` を偽にして画面へ写す（IMP-260 の `leaveEditMode()`。`state.editSeq` は変えない）。
- **`leaveDocument()` を `viewer.js` にも `overlay.js` にも置かない。** `viewer.js` は `overlay.js` を import しており（`hideStateScreen` ほか）、`overlay.js` から `viewer.js` の関数を呼ぶと循環参照になる（IMP-201）。**`docswitch.js` が import するモジュール（`editmode.js` / `contextmenu.js` / `search.js` / `expand.js` / `tablesort.js` / `media.js` / `format.js` / `pngpanel.js` / `linenumbers.js` / `comments.js`。`pngpanel.js` と `linenumbers.js` は 4.116.0、`comments.js` は 4.169.0）は、`viewer.js` / `overlay.js` / `main.js` / `navigate.js` / `docswitch.js` を import しない。**
- **v1.0.0 の `main.js` の `leaveDocument`（文書を離れる直前にスクロール位置を記録する。IMP-311）は `recordScroll` と呼び分ける**（`navigate.js` に置く）。同じ名前の関数が 2 つあると、呼ぶべきほうを取り違える。
- **状態画面を出すのは `navigate.js` の `enterStateScreen` だけとする**（`OpenResultDTO` / `LinkResultDTO` / イベントの `ErrorDTO` と、起動時。起動時は `main.js` がこれを呼ぶ）。順序は、`leaveDocument()` → `state.doc = null` と `state.target` の設定 → `showStateScreen(kind, params)` → `updateStatus()` とする。**`showStateScreen` の後に、`#viewer` を先頭へ戻す**（4.175.0。大きな倍率では状態画面がスクロールするため（DSP-180）、前の文書の位置が残ると、途中から見える）。**最後に、本文ペインへフォーカスを移す**（IMP-220 の `focusViewer()`。UI-051。4.175.0）。
- **文書を開く操作の戻り値で画面を差し替えるのは、`navigate.js` の `handleResult` の 1 か所だけとする**（4.180.0。[BUG-112](../bugs/2026-12-20-bug-112-link-state-screen-edit-box.md)）。`OpenResultDTO` も、`LinkResultDTO` の `document` と `error` も、ここを通す（2 つの型で、`document` と `error` の形は同じである）。応答を待つ間に開いた編集欄のために控えること（IMP-264。FR-140）も、ここだけが行う。`handleLink` が自分で扱うのは、画面を差し替えない `anchor` と `external` だけとする——**`v1.2.0-rc.6` まではリンクの分を別に書いており、状態画面になる失敗だけが控えられていなかった**（編集欄が入力ごと消え、開いた扱いだけが残って、以後の操作がすべて拒まれた）。
- **状態画面の間も、ステータス領域の左に対象のファイルのパスを出す**（FR-016, UI-060, DSP-302）。`state.target` に `ErrorDTO` の `path` / `displayPath` / `outsideTree` / `targetKind`（IMP-307。`targetKind` は 4.76.0）を入れ、`status.js` の `updateStatus()` は **`state.doc ?? state.target`** のパスを出す（ツリー外なら絶対パスと `(outside tree)`。DSP-150）。**右の文字コード・行数は出さない**（描画していない）。`welcome` では `state.target` を `null` にする。**ツリーの強調（`filetree.js` の選択状態と、対象までの経路を開く処理。DSP-330）も同じく `state.doc ?? state.target` から決める**（DSP-302 の「対象ファイル」。ツリー外なら強調しない）。**v1.0.0 の `updateStatus()` とツリーの `markSelected` は `state.doc` しか見ておらず、状態画面の間も前の文書のパスと強調が残っていた**（[BUG-012](../bugs/2026-09-14-bug-012-state-screen-previous-document.md)）。
- **状態画面を出したら、アウトラインを空にして `No headings` を出し、見出しの見張りも外す**（UI-052, FR-040。4.130.0。[BUG-066](../bugs/2026-12-13-bug-066-outline-on-state-screen.md)）。`navigate.js` の `enterStateScreen` が、`showStateScreen` の後に `outline.js` の `renderOutline([])` と `observeHeadings(#markdown, [])` を呼ぶ（その後でステータス領域とツリーの強調を合わせる）。**4 つの状態（`welcome` を含む）と、起動時に状態画面で始まる場合**（`main.js` も同じ入口を通る）**のすべてに当たる。** `outline.js` は `strings.js` と `util.js` だけを import するため、循環しない。**v1.0.0 から、UI-052 の要求がどの IMP にも割り当てられておらず、前の文書の見出しが残っていた。**
- `confirm-large` の `Open anyway` の押下で `api.openConfirmed(path)` を呼ぶ（IMP-310, IMP-314）。**呼ぶ前に、ボタンを `disabled` にして文言を `S.rendering`（`Rendering...`）に変える**（処理中であることを示す。二度押しも防ぐ。FR-016, UI-052, DSP-181。4.81.0。利用者の判断）。本文が出れば状態画面ごと消え、別の状態画面になれば描き直される。**応答で何も変わらなかったとき（`OpenResultDTO` の `document` も `error` も空。確認待ちでなかった等。IMP-314）は、元の文言に戻して押せるようにする。** **理由をステータス領域に出すだけの失敗（待つ間にファイルが消えた等）で確認画面が残ったときも、呼び出しそのものが失敗した（`Promise` が拒否された）ときも元に戻す。** `disabled` にするとフォーカスが外れるため、戻したらフォーカスもボタンへ戻す（**ほかへ移っていれば奪わない**。もう一度押すと外側の本文ペインへ落ちるので、ボタンを含む要素にあるときは戻す。4.142.0）。画面を差し替えたかは、`navigate.js` の `openConfirmed` が真偽で返す（4.130.0。[BUG-044](../bugs/2026-12-13-bug-044-open-anyway-rendering-label.md)——`v1.2.0-rc.5` までは文言だけが用意され、使う処理も淡色の見た目も無かった）。
- **`render-error` では、`params.message`（失敗の内容）を副テキストに `textContent` で出す**（UI-052, DSP-181, IMP-315）。**Go 側は、`v1.2.0-rc.5` まで 1 行目と同じ定型文を渡しており、同じ文が 2 行並んでいた**（4.140.0 で直した。[BUG-071](../bugs/2026-12-14-bug-071-render-error-detail.md)。4.132.0 は、Go 側を見ずに「v1.0.0 からの実物」と書いていた）。空なら出さない。
- **`welcome` の文言は、開くファイルの種類を名指ししない**（`S.welcomeTitle` / `S.welcomeHintDrop`。UI-052。4.75.0）。
- 文言は `strings.js` から取得する。

### IMP-251: 情報ダイアログ **MUST**

UI-100 を実装する。

```js
// js/overlay.js
export function initOverlay(deps)   // { onLink, onBrowse, onOpenEditor, onCloseEditors }（後の 3 つは IMP-252。4.105.0 で書き足した）。暗幕クリックと Tab の制御を配線する
export function showAbout(about)    // about: AboutDTO（IMP-306）
export function hideAbout()         // 閉じたら true、開いていなければ false
export function isAboutOpen()
```

- `#overlay` に描画する。**独立したウィンドウを開かない**（AR-060, UI-100）。
- **`main.js` は `api.getAbout()` の応答を受け取って `showAbout` を呼ぶ直前に、拡大画面が開いていれば（`isExpandOpen()`）出さない。** 応答を待つ間に拡大画面を開けるためである。両者は同じ層（DSP-015 の 60）にあり、DOM では `#expand-view` が `#overlay` より後ろにあるため、後から出したダイアログが拡大画面の下に隠れる。
- **開く入口で `sheets.js` の `closeSheets(['treefilter', 'treesort', 'pngpanel', 'diagramstyle', 'commentbubble'])` を呼ぶ**（UI-033, UI-034, UI-058。IMP-254。4.116.0）。保存の途中の保存の枚も閉じる（保存は続ける）。
- **Go を呼ぶのは `main.js` の役目とし、`overlay.js` は受け取った `AboutDTO` を描くだけにする**（IMP-201）。リンクの処理も `onLink` として受け取り、本文中のリンクとまったく同じ経路（IMP-312）へ渡す。**ダイアログの中身は `about.js` の `buildAboutDialog(about, handlers)` が組み立てる**（IMP-011。IMP-252 の `editors.js` と同じ形）。API はこの 4 つだけとし、`overlay.js` に置く。
- 表示中は背後をフォーカストラップし、`Tab` / `Shift+Tab`（IMP-244 の `isTabKey` で判定する。4.130.0）がダイアログ外へ出ないようにする。端に来たときだけ折り返し、途中では既定の移動に任せる。**ただし右クリックメニュー（`#contextmenu`。IMP-249）へのフォーカスは外に出たとみなさない。**
- **キーボードのショートカットも止める**（UI-100 の「背後のメインウィンドウの操作を受け付けない」）。暗幕はマウスしか塞がない。**通すのは `Esc` と `Ctrl+A` と、アプリケーションの終了（`Ctrl+Q`。UI-090。4.132.0。利用者の判断）だけとする**（`Ctrl+A` はライセンス欄を選ぶ。IMP-244 の `selectAll` の表が、開いているダイアログから場所を決める。FR-062。4.130.0）。止めるときも既定の動作は抑止する（`false` を返さない。IMP-244）。そうしないと `Ctrl` + `+` が WebView 自身のページ拡大として処理される。
- **ただし `Enter` / `Shift+Enter` は既定の動作を残す**（`false` を返す。IMP-244）。`Enter` の既定の動作は「フォーカスしている操作要素を実行する」であり、これは背後ではなく**ダイアログ自身の操作**である。抑止すると、`Open`（UI-103）や `Close` にフォーカスがあっても `Enter` で実行できない。**割り当て自体（検索の次候補へ移動）は止まる**ので、背後を受け付けないことと両立する。
- `Esc`、閉じるボタン、またはオーバーレイ**そのもの**のクリックで閉じる。中身のクリックで閉じないよう、対象が `#overlay` 自身であることを確かめる。
- 閉じたら**フォーカスを `#btn-about` へ戻す。** 開く前に別の操作要素へフォーカスがあった場合だけ、そこへ戻す。`F1` で開いたときの直前のフォーカスは `<body>` であることが多く、そのまま戻すとどこにもフォーカスがない状態になる。
- リポジトリの URL には `href` を与えず、クリックと `Enter` / `Space` で `onLink` を呼ぶ（UI-102）。**遷移し得ない形にしておく。**
- ライセンス欄だけがダイアログの残りの高さを受け持つ。基準は 240px とし、**伸びはせず、収まらないときだけ縮む**（DSP-170 の「ウィンドウが小さい場合は内側に収まるよう縮小」）。
- ライセンス全文は `<textarea readonly>` ではなく `<pre>` + `overflow:auto` で表示し、選択・コピーを可能にする（UI-101）。
- 見出しの横にアプリケーションアイコンを `<img src="/appicon.png" alt="">` として表示する（UI-025, DSP-171）。装飾目的のため `alt` は空とし、読み上げの対象にしない。パスは IMP-160 が配信するもので、外部 URL を参照しない。

### IMP-252: エディタ選択ダイアログ **MUST**

[UI-103](03-ui.md) を実装する。

```js
// js/overlay.js
export function showEditors(list, opener)   // list: EditorListDTO（IMP-309）。opener は閉じたときにフォーカスを戻す要素（4.75.0）
export function hideEditors()       // 閉じたら true、開いていなければ false
export function isEditorsOpen()
```

**API はこの 3 つだけとし、`overlay.js` に置く。** ダイアログの中身（行の組み立てと選択の状態）は `editors.js` が持つ（IMP-011。`overlay.js` が 400 行の目安を大きく超えるため）。`editors.js` は `overlay.js` を `import` しない。開閉・フォーカスの復帰・`Tab` の制御は `overlay.js` の側にあり、`Browse` / `Open` / `Cancel` の処理は引数として渡す。**循環参照を作らない。**

- **情報ダイアログ（IMP-251）と同じ `#overlay` を使い、同じ規則に従う。** フォーカストラップ、キーの制御（通すのは `Esc` と `Ctrl+Q`。**`Ctrl+A` は何も選ばず、既定の動作だけを止める**——情報ダイアログと違い、選ぶライセンス欄が無い。IMP-244 の `selectAll` の表。4.130.0）、暗幕そのもののクリックで閉じる判定のいずれも共通とする。**2 つを同時に開かない。**
- **Go を呼ぶのは `editorflow.js` の役目とし（4.93.0 で `main.js` から分けた。IMP-200）、`overlay.js` は受け取った `EditorListDTO` を描くだけにする**（IMP-201）。`Browse` と `Open` の処理、**`Open` 以外で閉じたときの処理（`onCloseEditors`。下の `api.closeEditor()`。4.93.0）**は `deps` として受け取る（`main.js` の `initOverlay` が配線する）。**`editorflow.js` は応答を受け取って `showEditors` を呼ぶ直前に `isExpandOpen()` を確かめ、真なら出さない**（IMP-251 と同じ理由）。
- **見出しの下に、開くファイルの名前（`EditorListDTO.fileName`）を `textContent` で出す**（UI-103, DSP-172。4.75.0）。**ウィンドウを開いた時点で Go が控えた対象の名前**であり、開いている間に文書が切り替わっても書き換えない（FR-091）。
- **ツールバー・`Ctrl+E` からは `api.listEditors()`、ファイルツリーの `Open in editor...` からは `api.listEditorsForTree(path)` で一覧を得る**（IMP-310, IMP-270）。どちらも同じ `showEditors` で描く。**Go を呼ぶのはどちらも `editorflow.js` である**（ツリーのメニューは `deps.openEditorsForTree(path, opener)` を呼ぶ。IMP-270。4.93.0）。`editors` が空なら出さない（ツリーに出していないもの（IMP-196）と、ツールバーから開いたときに対象が文字のファイルでないもの（IMP-310））。
- **どの入口（ツールバー・`Ctrl+E`・ツリーの `Open in editor...`）でも、出す前に `sheets.js` の `closeSheets(['treefilter', 'treesort', 'pngpanel', 'diagramstyle', 'commentbubble'])` を呼ぶ**（UI-033, UI-034, UI-058。IMP-254。4.116.0。`editorflow.js` が呼ぶ）。保存の途中の保存の枚も閉じる（保存は続ける）。
- **`Cancel`・右上の閉じるボタン（`[x]`）・`Esc`・暗幕のクリックで閉じたら、`api.closeEditor()` を呼ぶ**（Go 側の控えを捨てる。IMP-310）。`Open` で閉じた場合は呼ばない（`OpenInEditor` が捨てる）。
- 一覧は `<input type="radio" name="editor">` のリストとする。`available` が偽の行は `disabled` とし、`(not installed)` を添える（UI-103）。**行を消さない。**
- 描画順は `EditorListDTO.editors` の順そのままとする。**フロントエンドで並べ替えない**（IMP-309）。
- 開いた時点のフォーカスは、`selected` の行があれば `Open` ボタン、無ければ一覧の先頭の選択可能な行に置く（UI-103）。
- `Open` は、選択が無い間 `disabled` とする。**`custom` の行そのものは常に選べる**（UI-103）が、`Browse` で実行ファイルが選ばれるまでは `Open` を `disabled` のままとする。行まで選べなくすると `Browse` へ辿り着けない。
- `Open` の活性は「選ばれていて、かつ `available` が真」という**1 つの式だけで決める。** 行の種類ごとに条件を書くと `custom` が別扱いになり、いつか食い違う。フロントエンドは実行ファイルのパスを見ない（NFR-035 の 3）。
- `Browse` は `deps.onBrowse()` を呼び、返ってきた `EditorListDTO` で**一覧全体を描き直す**。差分更新しない。行数も選択状態も Go 側が決める（IMP-309）。
- 閉じたら**フォーカスを開いたボタンへ戻す**（ツールバーなら `#btn-edit`、ツリーのメニューから開いたなら**右クリックした項目**（`showEditors` の `opener`。IMP-270）。IMP-251 と同じ理由。UI-032）。**ツリーの場合、メニューを開く前のフォーカスの位置へは戻さない**——右クリックだけではフォーカスが動かない（FR-036）ため、開く前のフォーカスは本文などツリーの外にありうる。UI-032 の「開く前の位置へ戻す」はメニューを閉じたときの決まりであり、`Open in editor...` ではエディタ選択ウィンドウへ移るため、その後の戻し先はここで決める（4.105.0 で実物に合わせた。それまでは「メニューを開く前のツリーの項目」としていた）。
- `EditorListDTO.error` があるときは**ウィンドウを出さない。** 選べるものが 1 つも無いウィンドウを出しても意味がなく、理由はステータス領域へ出す（IMP-315）。`Browse` の戻りが同じ状態だった場合は**描き直さず、いま出ている一覧を保つ。** 描き直すと、出ていた一覧が消えて何も選べないウィンドウが残る。
- 表示・非表示は `hidden` 属性で切り替える。`style.display` を直接触らない（IMP-202）。
- **文言は `strings.js` から採る**（IMP-290）。エディタ名は `EditorDTO.name` をそのまま `textContent` で入れる。Go 側が組み立てた文字列であり、`innerHTML` へは渡さない（IMP-220）。

### IMP-253: 拡大画面 **MUST**

FR-122 / UI-104 / DSP-173 を実装する。**図の PNG 保存のボタンと `S`（FR-123, UI-058。4.116.0）もここに置く。**

```js
// js/expand.js
export function initExpand(deps)                 // { focusViewer, onSavePng(key, target, button), isPngPanelFromExpand(), onClosing() }（後の 3 つは 4.116.0。IMP-254 へは main.js がつなぐ）
export function openExpand(target, key, opener)  // target: svg / img、key: IMP-228 の鍵、opener: 押したボタン
export function closeExpand()                    // 閉じたら true、開いていなければ false
export function isExpandOpen()
export function handleExpandKey(event)           // IMP-244 から。扱ったら true
export function onTargetSettled(key, target)     // IMP-228 から。対象の準備が済んだ（target が null なら失敗）。差し替えに使う
export function onImagesNumbered(count)          // IMP-228 の numberImages から。開いている画像の番号が count 以上なら閉じる
export function onAllDiagramsSettled()           // IMP-228 から。開いている図の知らせが届いていなければ閉じる
export function onDocumentSwitched()             // IMP-220 の手順 0a と IMP-250。閉じる
```

**器**

- `#expand-view` に描画する（IMP-202）。**`#overlay` を使わない**——`#overlay` は全面を覆い、拡大画面はステータス領域を覆わない（UI-104）。表示・非表示は `hidden` 属性で切り替える。
- **図の中のリンク（MD-081）は押しても何もしない**（UI-104）。既定の動作（WebView の中での遷移）は `viewer.js` が `#expand-view` に置くリスナが止める（IMP-223）。**`expand.js` にリンクの処理を置かない。** ドラッグの `setPointerCapture` により、押して離したクリックは舞台へ届くことが多いが、エンジンの振る舞いに頼らない（NFR-061）。
- 中身は、操作バー（`.expand-bar`）と、図を置く舞台（`.expand-stage`）と、その中の移動する器（`.expand-content`）とする。**画像ファイル（`state.doc.kind === 'image'`）の画像を開いたときは、`#expand-view` に `is-image-file` のクラスを付け、画像の範囲に市松模様を敷く**（FR-027, DSP-129, DSP-173。4.75.0）。
- **編集欄が開いたままでも開ける**（FR-140 の表の「保ったまま」）。開いている間は背後を操作できないため、閉じてから編集を続ける（FR-145）。操作バーのボタンは `.expand-fit` / `.expand-actual` / `.expand-zoom-out` / `.expand-zoom-in` / `.expand-png`（図のときだけ。4.116.0）/ `.expand-close`、倍率の表示は `.expand-zoom-value` とする。
- **`expand.js` は `viewer.js` / `main.js` / `docswitch.js` / `shortcuts.js` / `zoom.js` を import しない**（いずれもこのモジュールを呼ぶ。`shortcuts.js` は `isExpandOpen` / `handleExpandKey` を直接 import し、`zoom.js` へは `main.js` が `isExpandOpen` を `deps` で渡す（4.192.0））。本来の大きさのために `media.js` の `naturalSize` を import する（`media.js` は `expand.js` を import しない。拡大画面へは `main.js` が渡す `deps` で知らせる）。
- 操作バーのボタンは `data-tip` と同じ文字列の `aria-label` を持つ（IMP-247, IMP-295）。**キーの表記は操作バーのキーの表（`expandbar.js`。4.91.0 で `expand.js` から分けた）から組み立て、`strings.js` に書かない**（IMP-290 の考え方）。**キーの表には閉じるボタンの表記のために `Esc` も載せるが、`handleExpandKey` は `Esc` を処理しない**（下記）。

**対象を移す**

- **複製せず、本文の要素そのものを `.expand-content` へ移す。** 本文の元の位置には、移す前の大きさを持つ代わりの要素（`.expand-placeholder`）を置く。閉じたら要素を代わりの要素の位置へ戻す。
- **`img` が `<picture>` の直接の子なら、`<picture>` の要素ごと移し、閉じたら要素ごと戻す**（4.171.0。[BUG-100](../bugs/2026-12-20-bug-100-raw-html-image-size-picture.md)）。`img` だけを移すと `<source>` が効かなくなり、選ばれた画像ではなく `img` の画像に替わる（IMP-228 と同じ理由）。大きさを測る相手は、中の `img` のままとする。
- **複製しない理由は 2 つある。** (1) Mermaid の SVG は `id` を持ち、中の `<style>` と矢印（`url(#…)`）がその `id` を参照する。複製すると `id` が 2 つになり、参照の解決先が定まらない。(2) 画像を複製すると、FR-120 の「再取得しない」を WebView のキャッシュの振る舞いに委ねることになる（NFR-061）。同じ URL の画像はページの中で使い回されることが多いが（[BUG-026](../bugs/2026-11-08-bug-026-stale-embedded-image.md)。`no-store` でも使い回す）、それを当てにしない（4.81.0 で理由を改めた。4.80.0 までは「`no-store` なので取り直しが起きうる」としていた——BUG-026 で覆った前提である。IMP-162）。
- 代わりの要素の大きさは、移す前の `getBoundingClientRect()` の幅と高さを CSS カスタムプロパティ（`--placeholder-width` / `--placeholder-height`）で与える。**本文のレイアウトを動かさない**（FR-122 の「本文のスクロール位置を保つ」）。
- **Mermaid の SVG のインラインの `max-width` は、移すときに控えて外し、戻すときに戻す**（IMP-228 と同じ扱い）。
- **PlantUML の `Classic` を Dark で描いた図（本文の器に `is-light-ground` がある。IMP-236）では、`.expand-content` にも同じ印を付け、中身の地を白くする**（MD-092, DSP-272。4.169.0）。閉じるときに外す。**開いている間に同じ文書の再描画で中身を差し替えたときも、新しい器に合わせて付け外しする**（4.171.0）。

**倍率と位置**

- 状態は `{ scale, x, y, fit }` をモジュール変数に持つ。`scale` は 0.1〜10（FR-122 の 10 %〜1000 %）。
- **倍率は CSS の `transform: scale()` で掛けない。`.expand-content` の幅と高さを「本来の大きさ × 倍率」にする**（CSS カスタムプロパティ `--expand-width` / `--expand-height`）。中の `svg` / `img` はその器いっぱいに描く（DSP-173）。**`transform` による拡大は、エンジンが描画済みのビットマップを引き伸ばすことがあり、SVG の輪郭がぼやけうる**（FR-122 の MUST）。**位置の移動にだけ `transform: translate()` を使う**（CSS カスタムプロパティ `--expand-x` / `--expand-y`。px）。 `will-change` を付けない（ビットマップとして固定されうる）。**両エンジンで輪郭がぼやけないことを実機で確かめる**（NFR-061）。
- 本来の大きさは IMP-228 の `naturalSize`（幅と、同じ規則の高さ。`height` 属性か `viewBox` の高さ、`naturalHeight`）とする。**本文から外す前に測る**——固有の大きさを持たない画像は本文で描いている大きさを使うため、外した後では 0 になる（4.91.0。v1.1.0 は外した後に測り、0 なら外す前の大きさを使う処理を別に持っていた。規則を `naturalSize` の 1 か所にした）。**「固有の大きさを持たない」の見分けは、IMP-228 の `is-fluid` と同じ判定とする**（`naturalWidth` が 0 か、器の中で幅 0 に縮んだもの）。**`naturalWidth` が 0 かどうかだけで見分けない**——Chromium（W1）は大きさを持たない SVG に 300 を返し、`1:1` が 300 × 150 になる（DSP-173 の「本文で描いている大きさを本来の大きさとみなす」に反する）。4.105.0 で改めた（それまでは「`naturalWidth` が 0 の画像」としていた。[BUG-038](../bugs/2026-11-30-bug-038-expand-nosize-svg.md)）。
- **開いた時点の倍率（`Fit`）**は `min(舞台の幅 / 本来の幅, 舞台の高さ / 本来の高さ)` を 0.1〜10 に丸めたものとし、中央に置く（FR-122）。
- `+` / `-` とボタンは 1.25 倍ずつ、**画面の中心を基準に**変える。範囲の端では丸める（UI-104）。
- **範囲の端では、`-`（10 %）または `+`（1000 %）のボタンに `aria-disabled="true"` を与え、`disabled` 属性は付けない。** `disabled` にするとフォーカス中のボタンからフォーカスが外れ、操作バーの中を巡るフォーカス（下記）が壊れる。`aria-disabled` のボタンを押しても何もしない。見た目は DSP-173。
- **ホイールは、カーソルの下の点が動かないように倍率と位置を同時に変える**（FR-122）。1 回の `wheel` を 1 段とし、`deltaY` の符号で向きを決める。**タッチパッドの細かいイベントは、50 ms の間に届いたものを 1 段にまとめる。** `Ctrl` の有無を問わない。`preventDefault()` する（IMP-242 の本文の倍率を動かさない）。
- ドラッグは `pointerdown`（主ボタン）で `setPointerCapture` し、`pointermove` を `requestAnimationFrame` でまとめて位置を変える（NFR-012 の 60 fps）。**選択を始めない**（`user-select: none`。DSP-173）。
- 方向キーは 1 回 40px 移動する。**向きはスクロールと同じ**とする（`→` で右側が見える。中身は左へ動く）。ドラッグ（中身がポインタと一緒に動く）とは逆向きになる。
- **位置は、対象の少なくとも 48px が舞台の中に残る範囲に丸める**（UI-104 の「画面の外へ完全に出ない」）。
- `0` は倍率 1、`F` は開いた時点の規則で決め直す。`fit` は `F` と `Fit` で真、それ以外の倍率の操作で偽にする。
- `resize` のとき、`fit` が真なら決め直し、偽なら舞台の中心に見えている点を保つ（UI-104）。
- 倍率は `.expand-zoom-value` に整数の百分率で出す（`S.expandZoom`）。

**開閉とフォーカス**

- 開いたら、操作バーの最初のボタンへ `focus({ preventScroll: true })` する。`Tab` / `Shift+Tab` は操作バーの中だけを巡る（IMP-251 のフォーカストラップと同じ形）。
- `handleExpandKey` は UI-104 の表のキーを扱う。**`Esc` は扱わない**（閉じるのは IMP-244 の振り分けの (3)。IMP-244 は `Esc` を先に振り分けてから、残りのキーをここへ渡す）。**`Enter` / `Space` はフォーカスしているボタンの既定の実行に任せる**（`false` を返す。IMP-251 と同じ理由）。
- 閉じたら、要素を戻してから、**`opener` がまだ DOM にあればそこへ、無ければ同じ鍵のボタン（IMP-228）へ、それも無ければ `deps.focusViewer()` で本文ペインへ**フォーカスを戻す（FR-122）。
  - **`opener` と同じ鍵のボタンへは `focus({ preventScroll: true })` で戻す。** 再描画の後のボタンは画面の外にありうるため、`focus()` だけでは本文がスクロールして、FR-122 の「本文のスクロール位置を開く前のまま保つ」と DSP-350 に反する。
  - **閉じた状態にしてから戻す**（`focusViewer` は拡大画面の表示中は何もしない。IMP-220）。
  - **`onDocumentSwitched` で閉じるときはフォーカスを戻さない**（新しい文書の IMP-220 の手順 11 が移す）。
- **開いている間は背後の操作を受け付けない**（UI-100 と同じ）。`#expand-view` がツールバーと本文を覆うため、マウスは届かない。キーは IMP-244 が止める。
- **ステータス領域は覆わないが、操作も受け付けない**（UI-104）。開いている間は `#statusbar` に `inert` 属性を与え、閉じたら外す。**表示の更新（通知）は止まらない。**

**図の PNG 保存**（FR-123, UI-058, UI-104。4.116.0）

- **図を開いているときだけ**、操作バーの `+` と閉じるボタンの間に PNG 保存のボタン（`button.expand-png`。`aria-haspopup="dialog"` と、枚の開閉に合わせた `aria-expanded`。`icon-download`。ツールチップと `aria-label` は `S.tipSavePng` にキーの表の `S` を足した `Save as PNG (S)`。IMP-247）を出す（UI-104。画像（埋め込み画像・画像ファイル）では `hidden`。DSP-173）。図かどうかは開いた鍵（IMP-228 の `mermaid:<n>` / `plantuml:<n>` / `wavedrom:<n>`）で決める。キーの表（`expandbar.js`）に `save`（`s` / `Shift+s`。表記は `S`）を足す。
- ボタンと `S` は `deps.onSavePng(key, target, button)` を呼ぶ（`main.js` が IMP-254 の `togglePngPanel` へ、拡大画面から開いたものとしてつなぐ。`button` は `expand-png`）。**`main.js` は `source.block` を、本文に残っている `.media-actions[data-media-key="<key>"]` の `closest('.code-block')` で求める**（拡大画面へ移しているのは図の要素（`svg`。WaveDrom では `img`）だけで、ブロックとボタンの器は本文に残る。IMP-228。鍵からブロックを返す関数を `media.js` に置いてもよい）。図でなければ `S` は何もしない（`false` を返す）。**`expand.js` と `expandbar.js` は `pngpanel.js` を import しない**（IMP-200）。
- **拡大画面から開いた保存の枚を開いている間**（`deps.isPngPanelFromExpand()`）は、ホイール・ドラッグと、操作バーの PNG 保存以外のボタンを働かせない（押しても何もしない）。**押してもフォーカスを移さない**（操作バーの `mousedown` の既定の動作を止める。PNG 保存のボタンは枚を閉じる入口なので止めない。移すと `Tab` が枚ではなく操作バーを巡る。UI-104。4.126.0。P43 の独立したレビュー）。本文から開いた枚が残っていても拡大画面の操作は止めない（判定を「保存の枚が開いているか」にしない）。キーは、`handleExpandKey` がこの間は `S` だけを扱い、ほかは `false` を返す（IMP-244, UI-058, UI-104）。`#expand-view` の `Tab` の巡回は、枚の中（`#pngpanel`）からのキーを扱わない（枚が自分の中で巡らせる。IMP-254）。
- **閉じるときは、先に拡大画面から開いた保存の枚を閉じる**（`closeExpand` の初めに `deps.onClosing()`。`main.js` が IMP-254 の `closePngPanel(false)` へつなぐ。UI-058 の「拡大画面を閉じたとき」）。**保存の途中でも閉じ、保存は続ける**（枚は `#app` の直下へ戻して隠す。IMP-254）。保存の途中は、`Esc` が IMP-244 の (2) で止まり、操作バーの閉じるボタンも上のとおり働かないため、利用者の操作では閉じない——当たるのは自動で閉じるとき（同じ文書の再描画で対象が無くなった・文書の切り替え）である。**文書の切り替え（`onDocumentSwitched`）では、IMP-250 が保存を取りやめる。**
- **開く入口で、本文から開いた保存の枚と、ツリーのフィルターの枚・並べ替えの枚・図の見た目の枚・コメントの吹き出し（後の 2 つは 4.169.0）を閉じる**（`sheets.js` の `closeSheets`。FR-122, UI-058。IMP-254）。保存の途中の保存の枚も閉じる（保存は続ける）。
- 保存するのは図の全体である（拡大画面の倍率と位置に関わらない。FR-123）。IMP-255 は `target` の `svg` を複製し、本来の大きさ（`naturalSize`）から描くため、拡大画面の大きさ（`--expand-width`）の影響を受けない。

**再描画と文書の切り替え**（FR-122, DSP-352）

- **同じ文書の再描画**（IMP-220 の手順 0a で `sameDocument` が真）では閉じない。本文が差し替わると、移していた要素の元の位置（代わりの要素）が消える。**移していた要素は拡大画面に残したまま、同じ鍵の対象を待つ。**
- `onTargetSettled(key, target)` で**開いている鍵と同じ鍵**が届いたら、`target` が図か読み込めた画像なら新しい要素と差し替え（古い要素は捨てる）、`scale` / `x` / `y` を保つ。**描画に失敗した・読み込めなかった知らせなら閉じる**（FR-120 の「描画が終わってから判断する」）。**届いたのが移している要素そのものなら（`<picture>` が幅の条件で選び直した）、本来の大きさを測り直して器に合わせ、`fit` なら合わせ直し、そうでなければ倍率と位置を保つ**（4.175.0）。
- **「開いている鍵の知らせがまだ届いていない」は、`onImagesNumbered` を受けた時点から数える。** 同じ文書の再描画は必ず手順 5a（`numberImages`）を通るため、これを再描画が始まった合図とし、以後に同じ鍵の `onTargetSettled` が来たかを控える。開く前の描画の遅れた `onAllDiagramsSettled`（開いた時点で他の図がまだ描画中だった）では閉じない。
- **同じ鍵の対象が文書に無い**（再描画後の図や画像の数が減った）ことは、図なら `onAllDiagramsSettled`（IMP-228, IMP-230）を受けた時点で、開いている鍵の知らせがまだ届いていないことから分かる。画像なら `onImagesNumbered(count)`（IMP-228 の `numberImages`。IMP-220 の手順 5a）で、開いている番号が `count` 以上であることから分かる。そこで閉じる。**画像はあっても読み込みを待つ**（成否は `onTargetSettled` で届く）。
- 差し替えた後に閉じた場合、新しい要素を新しい代わりの要素の位置へ戻す。**差し替えの前に閉じた場合は、古い要素を戻さず捨てる**（元の位置はもう無い）。
- **文書の切り替え**（`onDocumentSwitched`）では閉じる。移していた要素は捨てる。

- **図の中のリンクの色**（MD-081。4.186.0。[BUG-129](../bugs/2026-12-26-bug-129-expand-diagram-link-color.md)）: `components.css` の、本文の図の中のリンクの色と下線の規則を、`#expand-view .expand-content` の中の図にも当てる（DSP-173）。**`cursor` 属性を持つ要素のカーソルも、舞台のものに戻す**（4.190.0。Mermaid は、`click` を付けたノードに `cursor="pointer"` を書くので、`a` の規則だけでは手の形が残る）。
- 表の拡大画面は、同じ `#expand-view` を使うが、中身と操作は `tableexpand.js`（IMP-259）が受け持つ。

### IMP-254: 図の保存の枚 **MUST**

FR-123 / UI-053 / UI-058 / UI-060 / UI-090 / UI-104 / DSP-174 を実装する（4.116.0）。配置は `js/pngpanel.js`（枚と保存の流れ）と、枚の排他の登録簿 `js/sheets.js`。**画像を作るのは IMP-255、保存先を決めて書くのは Go である**（IMP-197 の `SaveDiagramPNG`。IMP-310）。

```js
// js/pngpanel.js — import の制約は IMP-200
export function initPngPanel(limits, deps)  // limits: { maxPixels, maxSide }（InitialStateDTO の pngMaxPixels / pngMaxSide。IMP-303）。deps: { api, notify, focusViewer, isDialogOpen, isExpandOpen }（後の 2 つは手順 7 の判定。isDialogOpen は main.js が overlay.js の isAboutOpen() || isEditorsOpen() で作る（IMP-251, IMP-252）。拡大画面は含めない。4.117.0）
export function togglePngPanel(source)      // source: { block, key, svg, opener, fromExpand }。svg は図の要素（WaveDrom では img。IMP-228 の diagramTarget）。同じ opener の枚が開いていれば閉じ、別の図なら閉じて開き直す。
                                            // 保存の途中・svg（図の要素）が無い（描き直しの間）なら何もしない
export function isPngPanelOpen()
export function isPngPanelFocused()         // IMP-244 の Esc の (5)、IMP-264 の canTakeFocus
export function isPngPanelFromExpand()      // IMP-244 の Esc の (2)、IMP-253 の拡大画面の操作を止める判定
export function isPngSaving()               // 保存の途中か（画像を作り始めてから、Go の結果が届くまで。枚を閉じても続く）
export function closePngPanel(restoreFocus) // 開いていれば閉じて true。保存の途中でも閉じる（保存は続ける。下記）
export function leavePngPanel()             // IMP-250 の leaveDocument。保存の途中なら取りやめ、枚を閉じる
export function onBlockEditing(block)       // IMP-264。その図の編集欄を開いたら閉じる（保存の途中でも閉じる。保存は続ける）。
                                            // ブロックそのものか、ボタンの器の鍵（data-media-key）が source.key と同じなら閉じる（保存の途中の同じ文書の再描画の後、枚が持つブロックは前のもの。4.126.0）
export function onDialogShown(docSeq)       // png:dialog（IMP-320）を受けたら呼ぶ。docSeq は Go が受け取った文書の版。今の保存の控えと同じときだけ Preparing the PNG... を消す（4.117.0）
export function onRenderTookFocus()         // IMP-220 の手順 11 が、保存の途中の枚の中からフォーカスを本文ペインへ移す前に呼ぶ（手順 7 の控え。4.117.0）
export function placePngPanel()             // 本文から開いた枚の位置を求め直す（行番号・Front Matter・倍率の切り替えの後に main.js が呼ぶ）

// js/sheets.js — 自前の他のモジュールを import しない
export function registerSheet(name, close)  // name: 'treefilter' | 'treesort' | 'pngpanel' | 'menu' | 'diagramstyle' | 'commentbubble'（後の 2 つは 4.169.0）。close(restoreFocus) は閉じたら true
export function willOpen(name)              // name を開く直前に呼ぶ。同時に開かないものを close(false) で閉じる（下の表）
export function closeSheets(names)          // 拡大画面・情報ウィンドウ・エディタ選択ウィンドウを開く入口から
```

**枚の排他**（UI-033, UI-034, UI-058。`sheets.js`。登録簿の形は Claude の案）

| 開くもの | 閉じるもの |
| --- | --- |
| ツリーのフィルターの枚（IMP-271） | 並べ替えの枚、図の保存の枚 |
| ツリーの並べ替えの枚（IMP-272） | フィルターの枚、図の保存の枚 |
| 図の保存の枚（本 ID） | フィルターの枚、並べ替えの枚、右クリックメニュー（ツリーのメニュー・ツールバーの文字色の一覧を含む） |
| 右クリックメニュー・ツリーのメニュー・文字色の一覧（IMP-249） | 図の保存の枚、**図の見た目の枚、コメントの吹き出し（読むだけのもの）**（4.169.0） |
| **図の見た目の枚**（IMP-256。4.169.0） | フィルターの枚、並べ替えの枚、図の保存の枚、右クリックメニュー、コメントの吹き出し |
| **コメントの吹き出し**（読むだけのもの。IMP-280。4.169.0） | 上の 4 つの枚すべてと、右クリックメニュー |

- **フィルターの枚・並べ替えの枚・図の保存の枚を開いたときも、図の見た目の枚とコメントの吹き出しを閉じる**（4.169.0）。**コメントの入力欄は排他に入れない**——入力を捨てないためで、開いている間の扱いは IMP-264 が決める。
- **後から開いた方を残す**（UI-058）。**4 つの枚（フィルター・並べ替え・図の保存・図の見た目（4.169.0））とコメントの吹き出しのうち、開いているのは多くて 1 つ**で、**図の保存の枚と右クリックメニューも同時に開かない**。**右クリックメニューとツリーの 2 つの枚は同時に開ける**（UI-033, UI-034。上の表。4.117.0 で書き方を直した）。**図の保存の枚は、保存の途中でも閉じる**（保存は続ける。下の「保存の途中に枚を閉じる」）。開く側が閉じる側を import すると循環する（IMP-200）ため、登録簿（`sheets.js`）を間に置き、各モジュールは初期化で自分の閉じる関数を登録する。
- **枚の名前の一覧は `sheets.js` の `ALL_SHEETS` に 1 つだけ置き、次の入口はそれを渡す**（4.177.0。3 か所に並べて書いていた）。拡大画面（IMP-253）・情報ウィンドウ（IMP-251）・エディタ選択ウィンドウ（IMP-252。ツリーの `Open in editor...` を含む）を開く入口は `closeSheets(['treefilter', 'treesort', 'pngpanel', 'diagramstyle', 'commentbubble'])` を呼ぶ（UI-033, UI-034, UI-058, FR-122）。拡大画面から開いた保存の枚は、これらを開く時点では開いていない（拡大画面の表示中は背後を操作できない）。
- **自動で閉じるときのフォーカス**: 閉じる枚の中にフォーカスがあれば、**隠す前に**移す——本文から開いた枚は `deps.focusViewer()` で本文ペインへ（続けて開くものが自分の中へ移す。IMP-271 と同じ）、拡大画面から開いた枚は `expand-png`（見えていれば）か拡大画面の操作バーの最初のボタンへ（`focusViewer` は拡大画面の表示中は何もしない。IMP-220）。UI-058 の「閉じさせた側へ移る」。

**開く**

- 本文の図の PNG 保存のボタン（`media-btn-png`。IMP-228）と、拡大画面の操作バーのボタン（`expand-png`）と `S`（IMP-253）から、`main.js` が `togglePngPanel(source)` を呼ぶ。`source.block` は鍵の合う図のブロック（拡大画面から開いたときは IMP-253 の求め方）、`key` は IMP-228 の鍵（`mermaid:<n>` / `plantuml:<n>` / `wavedrom:<n>`）、`svg` は表示中の図の要素（IMP-228 の `diagramTarget`。Mermaid と PlantUML は `svg`、**WaveDrom は `img`**。4.131.0。拡大画面へ移しているときもその要素）、`opener` は押したボタン（`S` のときは拡大画面の `expand-png`）、`fromExpand` は拡大画面から開いたか。
- **何もしないとき**: 保存の途中（保存は 1 つずつ。FR-123）と、`source.svg`（図の要素）が無いか DOM から外れているとき（テーマの描き直しの間。描画を待っている図は対象にしない。FR-123。IMP-228）。
- 開く前に `willOpen('pngpanel')`。器は `#pngpanel` の 1 つだけとし（UI-058 の「開ける保存の枚は 1 つだけ」）、**本文から開いたら `#viewer` の中、拡大画面から開いたら `#expand-view` の中へ移して出す**（IMP-202）。`#viewer` の中に置くのは、開いたボタンに付いて本文と一緒にスクロールさせるためである（UI-058。スクロールする器は `#viewer` だけ。UI-051）。**`#markdown` の中には置かない**——同じ文書の再描画（`innerHTML` の差し替え）で消え、検索と全選択の対象になる。開いたボタンの `aria-expanded` を真にする。
- **位置と幅**（UI-058, DSP-174）: 開いたボタンの下に、枚の右端をボタンの右端にそろえて置く（ツリーのフィルターの枚と同じ形。IMP-271）。本文から開いたときは `#viewer` の内容の座標（`getBoundingClientRect()` の差に `scrollTop` / `scrollLeft` を足したもの）、拡大画面から開いたときは `#expand-view` の座標で求める。**幅は CSS が `min(320px, 器の内容の幅 − 16px)` で与え**（DSP-174）、JS は左端を器の左端から 8px 以上に、右端を器の右端から 8px 以内に収める（`#viewer` は横にスクロールしない。UI-050）。位置は CSS カスタムプロパティで渡す（DSP-174）。**求め直す契機**: `window` の `resize`、`#viewer` の大きさの変化と `#markdown` の大きさの変化（`ResizeObserver`。IMP-267 と同じく本文の中の位置が動く）、行番号・Front Matter の見せ方・表示倍率の切り替えの後（ツールバーのボタンとショートカットの配線（`main.js`）が `placePngPanel()` を呼ぶ。`linenumbers.js` / `frontmatter.js` / `zoom.js` は `pngpanel.js` を import しない）。**本文のスクロールでは求め直さない**（器の中にあるので一緒に動く）。
- **中身**（UI-058, DSP-174）: 見出しの行（`.pngpanel-head`）に見出し `Save as PNG`（`.pngpanel-title`。`S.pngTitle`）と閉じるボタン（`button.pngpanel-close`。`icon-close`。`aria-label` は `S.close`）。その下に 3 組のラジオボタン（`Scale` の `1x`〜`4x`、`Colors` の `Light` / `Dark`、`Background` の `Fill` / `Transparent`。`name` は `png-scale` / `png-colors` / `png-background`。組ごとに見出し（`.pngpanel-group-name`。`S.pngScale` / `S.pngColors` / `S.pngBackground`）を持つ `role="radiogroup"` の器（`.pngpanel-group`）に入れる。ラジオボタンは文言の `span` と一緒に `label.pngpanel-option` で包む。クラスは 4.117.0 で足した。DSP-174）、出来上がりの画素数の行（`.pngpanel-size`。`S.pngSize(w, h)`）、注意の行（`.pngpanel-note`。`1x` でも作れないときだけ `S.pngTooLarge`）、`Save...`（`button.pngpanel-save`。`S.pngSave`）。文言は英語だけ（UI-024）。
- **初めの値**（FR-123）: 倍率は `state.pngScale`、背景は `state.pngTransparent`、色は `state.theme`（保存しない）。**前回の倍率が上限を超える図では、超えない最大の倍率を選んだ状態で開く**（設定は変えない。利用者が選んだときだけ保存する。FR-123, UI-058 に 4.117.0 で書き足した。利用者の判断）。
- **大きさ**（FR-123, UI-058）: 倍率ごとの出来上がりを IMP-255 の `pngSize(svg, n)` で求める。**幅か高さが `limits.maxSide` を超えるか、面積（幅 × 高さ）が `limits.maxPixels` を超える倍率のラジオボタンを `disabled` にし、その `label` に `data-tip`（`S.pngTooLargeAt(n, w, h)`）を置く**（IMP-247）。**`1x` でも超える図**では、すべての倍率が淡色になる——`Save...` に `aria-disabled="true"` を与え、注意の行を出し、画素数の行には `1x` の値を出す（ステータス領域には出さない。UI-058）。**上限の値を JavaScript に書き写さない**——Go が `InitialStateDTO` で渡す値を使う（面積 2^26 画素。4.126.0 で測って決めた。FR-123, IMP-185）。Go は保存の前にもう一度確かめる（IMP-197）。
- **選んだら**: 倍率と背景は `state.pngScale` / `state.pngTransparent` を書き換え、その場で `saveConfig()`（IMP-210。UI-114, FR-123）。色は保存しない。画素数の行を書き換える。
- **フォーカス**（UI-058）: 開いたら選んでいる倍率のラジオボタンへ移す。**`1x` でも作れない図では閉じるボタンへ移す**（選べるラジオボタンが無い。UI-058 に 4.117.0 で書き足した。利用者の判断）。**`Tab` / `Shift+Tab` は枚の中を巡らせる**（枚の `keydown`。端で折り返す。UI-058 の「`Tab` は枚の中を巡る」）。

**閉じる**

- **利用者が閉じる**（`Esc`（IMP-244 の (2) / (5)）・閉じるボタン・開いたボタンをもう一度・拡大画面の `S`）: `closePngPanel(true)`。**保存の途中は、これらの操作を受け付けない**（呼び出し側が `isPngSaving()` を見て何もしない。UI-058）。フォーカスは `opener` へ戻す。`opener` が DOM から外れているか見えていなければ、同じ鍵の本文の PNG 保存のボタン（再描画で作り直されたもの）へ、それも無ければ、拡大画面から開いていたなら拡大画面の操作バーの最初のボタンへ、本文から開いていたなら `deps.focusViewer()` で本文ペインへ移す（UI-058。同じ鍵のボタンへ戻すのは IMP-253 と同じ形。Claude の案）。どれも `focus({ preventScroll: true })`。
- **自動で閉じる**（`closePngPanel(false)`。UI-058。フォーカスは上の「自動で閉じるときのフォーカス」）:

| 契機 | 保存の途中でないとき | 保存の途中のとき |
| --- | --- | --- |
| 同じ文書の再描画（IMP-220 の手順 0a）、テーマの切り替え（IMP-243）、`GitHub view` の切り替え（IMP-269。4.131.0） | 閉じる | **閉じない**（呼び出し側が `isPngSaving()` を見る。UI-058） |
| 図の見た目の枚を開く（IMP-256。4.169.0。**見た目を変えたときではない**——枚を開いた時点で閉じている。4.177.0 で直した） | 閉じる | 閉じる（保存は続ける。下の「保存の途中に枚を閉じる」） |
| ほかの枚・右クリックメニュー・文字色の一覧を開いた（`willOpen`）、拡大画面を開いた（本文から開いた枚。FR-122）・閉じた（拡大画面から開いた枚。IMP-253）、情報ウィンドウ・エディタ選択ウィンドウを開いた（`closeSheets`）、その図の編集欄を開いた（`onBlockEditing`。IMP-264） | 閉じる | **閉じる。保存は続ける**（下記） |
| 文書の切り替えと状態画面への移行（`leavePngPanel`。IMP-250） | 閉じる | **保存を取りやめて閉じる**（FR-123, UI-058。状態画面は 4.116.0 で要求に書き足した。利用者の判断） |

- **保存の途中に枚を閉じる**: 枚を `#app` の直下へ戻して隠す（拡大画面が保存の途中に自動で閉じたときも同じ）。保存は続け、`Preparing the PNG...` とすべての PNG 保存のボタンの淡色（`is-png-saving`）はそのまま残し、Go の結果が届いたら手順 6 のとおり知らせる。
- 閉じたら `#pngpanel` を元の場所（`#app` の直下）へ戻して `hidden` にし、開いたボタンの `aria-expanded` を偽にする。

**保存の流れ**（FR-123, UI-058, UI-060）

保存ごとに番号を振り（モジュールの数で 1 ずつ増やす）、**手順 3〜7 は、自分の番号が今の番号のときだけ画面に触る**。`leavePngPanel` は保存を取りやめると番号を進め、保存の途中を解く（`is-png-saving` を外し、`Preparing the PNG...` を消す）——**その後すぐ、新しい文書で新しい保存を始めてよい**（前の呼び出しは、Go が `docSeq` を比べて書かずに取りやめる。IMP-197）。**取りやめた呼び出しの `png:dialog` が後から届いても、運ぶ `docSeq` が今の保存の控えと違うので、新しい保存の `Preparing the PNG...` を消さない**（IMP-320。同じ文書の保存は重ならない——保存の途中はボタンを押せない。FR-123。4.117.0。利用者の判断）。

| # | 処理 | 失敗したとき・取りやめたとき |
| --- | --- | --- |
| 1 | `Save...` を押す（`aria-disabled` なら何もしない）。番号を進めて控える。**保存の途中にする**: `#app` に `is-png-saving` を付け（すべての PNG 保存のボタンを淡色にする。DSP-124, DSP-173）、その時点の PNG 保存のボタンと `Save...` に `aria-disabled="true"`、ラジオボタンと閉じるボタンに `disabled` を与える（`Save...` は `disabled` にしない——フォーカスが `body` へ落ちる。IMP-253 の範囲の端のボタンと同じ）。`docSeq` に `state.doc.docSeq` を控える（IMP-302） | — |
| 2 | ステータス領域に `S.pngPreparing` を、**5 秒で消さない情報**として出す（`status.js` の `showMessage(text, 'info', { sticky: true })`。UI-060, DSP-151）。**ほかの知らせに置き換えられても、その知らせが消えるときに、消さない情報が残っていれば出し直す**（`status.js` が控える。UI-060 の「保存ダイアログを出すまで出し続ける」。`clearSticky()` で控えを消す） | — |
| 2b | **画面が 1 回描かれるのを待つ**（`painted()`。`requestAnimationFrame` の中から `setTimeout(…, 0)` で次のタスクへ送る。**0.5 秒で待つのをやめる**——最小化していると `requestAnimationFrame` が呼ばれない）。画像を作る処理は画面と同じスレッドで動くので、待たないと、終わるまで手順 1・2 の変化が見えない。L1 では、同じ図を続けて保存した 2 回目から、知らせが 1.5〜2 秒遅れた。エンジンの名前では分けない（4.338.0。[BUG-247](../bugs/2027-01-01-bug-247-png-preparing-late.md)）。**手順 3 に渡すものは、テーマと図の原文も含めて、待つ前に読む**（待つ間の再描画やテーマの切り替えで変わらないように） | 待つ間に取りやめていれば（自分の番号が今のものでなければ）、何もせずに終える |
| 3 | IMP-255 の `makePng(source.svg, { scale, colors, transparent, kind, source: ownSource(block), drawn: state.theme })` で PNG の base64 を作る（色が `drawn`——手順 1 の時点のテーマ——と違えば描き直す。`drawn` は 4.338.0） | 例外なら `{ kind: 'png-create' }` を `deps.notify`（IMP-315）して 7 へ |
| 4 | **文書が切り替わっていないかを確かめる**（自分の番号が今のものでないか、`state.doc` が null か、`state.doc.docSeq` が控えと違えば、何もせずに終える。枚は `leavePngPanel` で閉じている） | 知らせない（FR-123） |
| 5 | `await deps.api.saveDiagramPNG(docSeq, kind, n, base64)`（`kind` と `n` は `source.key` から。IMP-310）。Go はバイト列を確かめてから、保存ダイアログを出す直前に `png:dialog`（受け取った `docSeq` を運ぶ。IMP-320）を送る——受けたら `onDialogShown(docSeq)` が、保存の途中で、**運ばれた `docSeq` が手順 1 の控えと同じなら** `S.pngPreparing` を消す（`clearSticky()`。違えば取りやめた前の保存の知らせなので何もしない。4.117.0） | — |
| 6 | 結果（`SavePNGResultDTO`。IMP-318）: **`saved` なら、自分の番号が今のものでなくても（応答の時点で文書が切り替わっていても）`S.pngSaved(name)` を情報として出す**（Go の最後の確かめの後に切り替わったときは、ファイルは書かれている。IMP-197。UI-060）。自分の番号が今のものなら、`error` は `deps.notify(error)`（`png-*` と、保存ダイアログを出せなかった `dialog-failed`（4.130.0）。IMP-315）、`canceled` は何も出さない（取り消し・文書の切り替え。FR-123）。番号が今のものでなければ、`saved` 以外は何もせずに終える | — |
| 7 | **自分の番号が今のものなら**、保存の途中を解く（`is-png-saving`・`aria-disabled`・`disabled` を外す。`clearSticky()`）。**枚が開いていれば閉じる**（保存しても、取り消しても、失敗しても。UI-058）。**順序**（4.117.0）: (a) 閉じる前に、フォーカスの位置と控えを読んで戻すかを決める、(b) 戻すなら戻し先へ移す（枚の中にフォーカスがあっても、隠す前に外へ出る）、(c) 枚を隠す——`closePngPanel` を通さず（「自動で閉じるときのフォーカス」も「利用者が閉じたとき」の戻し方も使わない）、フォーカスを動かさない内部の閉じる処理で隠す（`#app` の直下へ戻して `hidden`、開いたボタンの `aria-expanded` を偽。下の「閉じたら」と同じ）。戻さないと決めたときはフォーカスを動かさない。**フォーカスを戻すのは、フォーカスが枚の中か `body`（どこにも無い）にあるか、`onRenderTookFocus()` の控えがあって今も本文ペイン（`#viewer` そのもの）にあり（同じ文書の再描画が枚から本文ペインへ移した後。UI-051。4.117.0。利用者の判断）、かつダイアログが開いていず（`deps.isDialogOpen()`）、本文から開いた枚なら拡大画面も開いていない（`deps.isExpandOpen()`）ときだけ**（利用者が移した先から奪わない。IMP-264 の `canTakeFocus` と同じ考え方）。戻し先は利用者が閉じたときと同じとし、**DOM にあるだけでなく見えていること**（`checkVisibility()`）も確かめる。控えは手順 1 と、手順 7 で戻すかを決めた後と、手順 7 の外で枚を閉じたとき（利用者が閉じたときと自動で閉じたとき）に消す | — |

- **画像を作ってから保存ダイアログを出す**（FR-123）——保存先のパスをフロントエンドへ返さないため、Go はバイト列を受け取ってからダイアログを出す。大きな図は受け渡しに数秒かかる（実現性検討の試作で 1MB あたり約 50ms。実機の Linux で 128MB に約 11 秒）。その間 `S.pngPreparing` を出し続ける。
- **保存の途中の同じ文書の再描画とテーマの切り替えと `GitHub view` の切り替え（4.131.0）では、枚も保存も続ける**（UI-058。作り始めた画像のまま。FR-123）。開いたボタンが再描画で作り直されて DOM から外れても、**`GitHub view` を入れて隠れても**（PlantUML と WaveDrom の図のボタン。IMP-269。4.132.0）、枚はその前の位置に残す（Claude の案）。隠れたボタンの矩形は 0 であり、そこから位置を求め直さない。
- 保存の途中に描き終えた図の PNG 保存のボタン（IMP-228）は、`#app` の `is-png-saving` で淡色になり、押しても `togglePngPanel` が何もしない（描き直しの間に付けた `aria-disabled` は、保存の途中は外さない）。**手順 7 で保存の途中を解くときは、手順 1 で付けたものに加えて、描き直しの途中でない本文の PNG 保存のボタンの `aria-disabled` をすべて外す**——付けたものだけを外すと、保存を始めたときに描き直しの途中だったボタンが、保存の途中に描き終えても淡色のまま残る（本文の PNG 保存のボタンに `aria-disabled` を付けるのは、描き直し（IMP-228）と保存の 2 つだけ。4.126.0。P43 の独立したレビュー）。
- **保存の途中の `Esc`**: 拡大画面から開いた枚なら何もしない（IMP-244 の (2)）。本文から開いた枚は閉じず、振り分けではこの枚を数えない（IMP-244 の (5)。利用者の判断。4.116.0。UI-090）。保存ダイアログを出している間は、OS のダイアログがウィンドウを塞ぐ。
- **編集モードの間も保存できる**（FR-123。表示中のファイルを書き換えない。FR-140 の表の「保ったまま」）。
- 多重起動: 倍率と背景の保存は自分のウィンドウだけに効く（設定は後勝ち。UI-115）。

- **図とコードの切り替え（IMP-257）で、その図から開いていた枚は閉じる**（4.186.0。保存の途中なら切り替えない）。表の拡大画面には保存のボタンが無い。

### IMP-255: 図を PNG にする **MUST**

FR-123 を実装する（4.116.0）。配置は `js/pngimage.js`。

```js
// js/pngimage.js — import の制約は IMP-200（lazy.js・linkring.js（4.326.0）・media.js・pumlstyle.js（4.177.0）・state.js・util.js）
export function pngSize(svg, scale)          // { width, height }。IMP-228 の naturalSize(svg) × scale を Math.round で整数にしたもの
export async function makePng(svg, options)  // options: { scale, colors: 'light' | 'dark', transparent, kind: 'mermaid' | 'plantuml' | 'wavedrom', source, drawn }。drawn は図を描いたときのテーマ（4.338.0。無ければ state.theme）
                                             // WaveDrom（4.131.0）では svg に表示中の img を受け、いつも source から作り直す（下記）
                                             // PNG の base64（data: の接頭辞なし）を返す。作れなければ例外を投げる
```

| # | 処理 |
| --- | --- |
| 1 | **使う SVG を決める**: `colors` が `drawn`（`Save...` を押した時点のテーマ。IMP-254 の手順 2b。4.338.0。無ければ `state.theme`）と同じなら表示中の `svg`（描き直さない。画面の図のとおり。FR-123）。違えば、Mermaid は `lazy.js` の `renderMermaidImage(source, colors)`、PlantUML は `renderPlantUMLImage(source, colors === 'dark')` で描き直した SVG（IMP-231, IMP-233。本文には入れない。FR-120 の「再描画を行わない」は保存には当てはめない） |
| 2 | **複製する**（`cloneNode(true)`。**表示中の図を変えない**）。**Mermaid の描き直した SVG の文字列は、`DOMParser` の `text/html` で読み、`svg` の要素を取り出す**（`image/svg+xml` で読むと、ラベルの中の `&nbsp;` などの HTML の実体参照で失敗しうる。書き出しは 3 の `XMLSerializer` が XML として行う）。PlantUML は描き直した要素を受ける（IMP-233）。使う SVG の本来の大きさ（IMP-228 の `naturalSize`）× 倍率を `width` / `height` 属性に px で書き、`viewBox` が無ければ本来の大きさで足す（ベクタのまま目的の大きさで描かせる。拡大してもぼやけない）。ルートの `style` 属性を外す（Mermaid の `max-width`、PlantUML の大きさと地の色の指定。地は 4 で塗る）。`xmlns` が無ければ足す。**フォーカスの枠（IMP-296）が入っていれば除く**（4.326.0。CSS の無い画像の中では、黒く塗った四角になる） |
| 3 | `XMLSerializer` で文字列にし、**data URL**（`data:image/svg+xml;charset=utf-8,` ＋ `encodeURIComponent(文字列)`）で `new Image()` に読み、`await img.decode()` |
| 4 | `canvas`（幅と高さは 2 の大きさ）を作る。`Fill`（`transparent` が偽）なら先に地の色で塗る。**地の色は、選んだ色のテーマの `--canvas-default`（DSP-010）**——`#app` の外に置いた見本の要素（`hidden`。`data-theme` に `light` / `dark`）の `getComputedStyle(見本).getPropertyValue('--canvas-default')` を読む（`util.js` の `themeCanvasColor(theme)`。WaveDrom の図の下敷きの色（IMP-234）も同じ関数で読む。4.145.0。値を JavaScript に書き写さない。`#app` の中に置くと、`#app` の `data-theme` を継承して選んだ色と違う値になりうる。DSP-011）。続けて `drawImage(img, 0, 0, w, h)`。**canvas は `getContext('2d', { willReadFrequently: true })` で作り、CPU で描かせる**（4.126.0。利用者の判断。下の注記） |
| 5 | `canvas.toBlob(…, 'image/png')`。`null` か例外（`SecurityError` を含む）なら、作れなかったとして例外を投げる（呼び出し側は `png-create`。IMP-315） |
| 6 | `FileReader.readAsDataURL(blob)` の結果から `data:image/png;base64,` を除いた文字列を返す。canvas の幅と高さを 0 にして手放す |

- **blob URL（`URL.createObjectURL`）で読まない。`createImageBitmap` も使わない**（FR-123 の NOTE）。Mermaid の HTML のラベル（`foreignObject`）を含む SVG を blob URL で読むと、W1（WebView2）でも WebKitGTK でも canvas が汚れて `toBlob` が拒まれる。data URL なら両方とも画面のとおりに（日本語のラベルも）描ける（実現性検討の試作。2026-12-06）。**拒まれたときに HTML のラベルを使わない設定で描き直して試す経路は持たない**（利用者の判断）。
- **PNG を作る canvas を GPU で描かせない**（手順 4 の `willReadFrequently: true`。4.126.0。利用者の判断）。W1（WebView2）の実機で、GPU の canvas は WebView2 の GPU のプロセスに画像の大きさの十数倍のメモリを取らせた——2,800 万画素の `1x` で MarkView 全体が 2.3 GB を超えた（CPU の canvas では 631 MB。6,209 万画素でも山は 1 GB 以下で、増えたのは画像の大きさほど）。WebKitGTK（CI のランナー）でも、既定の canvas は作るたびにメモリが増えて戻らなかった（CPU の canvas は作る間だけ増えて戻る）。かかる時間はどちらも変わらない。保存は 1 回描いて PNG にするだけで、GPU の得が無い。**DOM 検査のヘッドレスの Edge（`--disable-gpu`）はもともと CPU で描くため、外しても振る舞いでは気づけない**（90.6.5 の PNG の上限の行）。本文の表示とスクロールは今までどおり GPU を使う。
- **WaveDrom の図**（FR-123。4.131.0）: 画面には `img` しか無いため、**色が表示中のテーマと同じでも、`renderWaveDromImage(source, colors, { transparent })`（IMP-234）で SVG の文字列を作り直す**（1 枚 3〜24 ミリ秒）。文字列の `width` / `height` を倍率に合わせて書き換え（`DOMParser` の `image/svg+xml` で読み、画面の DOM には入れない）、手順 3 から後は同じに進む。`Transparent` では、矢印の上の文字の下敷きも塗らない。
- **Mermaid の図は、`GitHub view` の間は見えている見た目（GitHub に合わせた設定）で作る**（FR-072。4.131.0）。描き直すときも、`effectiveStyle` と `mermaidConfig`（IMP-235）で、`dark` だけを保存の色にして組み立てる（IMP-231。4.171.0 で書き直した）。**3 つの描き直し（`renderMermaidImage`・`renderPlantUMLImage`・`renderWaveDromImage`）の引数に見た目は足さず、それぞれの中で `state` から読む**（本文の描画と同じ）。**影が図の端で切れないことを、実装の時点で確かめる**（切れるなら、書き出す SVG の `viewBox` に影の分の余白を足す）。
- **図の見た目の設定（FR-073。4.169.0）は、表示中のものをそのまま使う**: 描き直すときも IMP-235 / IMP-236 / IMP-234 に同じ見た目を渡し、`dark` だけを選んだ色に合わせる。**PlantUML の `Classic` は、`Colors` に関わらず、`Fill` の地を Light の `--canvas-default` にし、`Colors` が違っても描き直さない**（いつも同じ明るい図になる。MD-092）。**`Classic` かどうかは、器の印（`is-light-ground`）ではなく、選んでいる見た目と、設定を当てる図か（IMP-236 の `followsSetting`。4.177.0）と、表示中の図がエラー図か（`isErrorDiagram`）で決める**（4.171.0）——アプリが Light のときは器に印が無く、印で見ると `Colors: Dark` の地が暗くなって線と文字が沈む。**エラー図は、ほかの見た目と同じく `Colors` のテーマで描き直し、そのテーマの地で塗る**（何も差し込まずに描いているため。MD-092）。
- **画素数は、使う SVG（描き直したならその SVG）の本来の大きさから求める**。枚に出した画素数（表示中の図から求めた。IMP-254）とわずかに違いうるが、枚の表示は直さない（上限は Go が確かめ直す。IMP-185, IMP-197。Claude の案）。
- 大きさの上限は、呼び出し側（IMP-254）が開くときと選ぶたびに確かめる。ここでは確かめ直さない。
- **PNG に出ないもの**（FR-123）: 図が参照する外部の画像（4.167.0 までは Mermaid のラベルの中の数式も——12 は KaTeX の HTML で描き、CSS とフォントが SVG の外にあった。13 は図形で描くので出る。4.168.0）。画像として読んだ SVG は外のものを読まない。図そのものが地の矩形を描くもの（PlantUML の `skinparam backgroundColor` など）は、`Transparent` でもその色が残る（Claude の案）。いずれも利用者向け文書の「困ったとき」に書く（NFR-071）。
- かかる時間: 普通の図は数十 ms、縦に約 4 万 px の図（PlantUML の 4 倍）でも W1 で 0.3 秒、実機の Linux で 1.8 秒（実現性検討の試作）。**描き直しは、PlantUML の大きな図では数秒メインスレッドを止める**（IMP-233。NFR-012 の例外）。
- 作った文字列は保持しない（呼び出し側が Go へ渡したら捨てる）。

### IMP-256: 図の見た目の枚 **MUST**

FR-073 / UI-028 / UI-020 / UI-021 / DSP-175 を実装する（4.169.0）。配置は `js/diagramstyle.js`。**枚の作りはツリーの並べ替えの枚（IMP-272）と同じとし、違うのは中身と、描き直すことだけである。**

```js
// js/diagramstyle.js — import の制約は IMP-200
export function initDiagramStyle(deps)            // { focusViewer }。枚を組み立て、registerSheet('diagramstyle', closeDiagramStyle)
export function toggleDiagramStyle()              // #btn-diagramstyle
export function isDiagramStyleOpen()
export function isDiagramStyleFocused()           // IMP-220 の手順 11、IMP-244 の Esc の (5)、IMP-264 の canTakeFocus
export function closeDiagramStyle(restoreFocus)   // 利用者が閉じたら true
export function syncDiagramStyleButton()          // GitHub view の入・切でボタンの淡色を合わせる（IMP-269）
```

- **ボタン**: `#btn-diagramstyle`。`aria-expanded` は枚の開閉、`disabled` は `state.gitHubView`。ツールチップと `aria-label` は `S.tipDiagramStyle`（状態で変えない。UI-024）。
- **枚の中身**（UI-028, DSP-175）: 見出しの行（`S.styleTitle` と閉じるボタン）と、種類ごとの組 3 つ。組は見出し（`S.styleMermaid` / `S.stylePlantUML` / `S.styleWaveDrom`）を名前に持つ `role="radiogroup"` に、見た目のラジオボタン（`name` は `style-mermaid` ほか）を並べる。Mermaid と PlantUML には、`Color` の行（別の `radiogroup`。値は空文字と 5 色。見た目は色の見本で、`input` は見えないが `Tab` と方向キーで選べる形。`aria-label` は色の名前。**見本（`label`）の `data-tip` にも色の名前を置く**（「色を選ばない」は `S.styleNone`。IMP-247, DSP-102。4.171.0））と、選んでいる色の名前（`S.styleNone` か色の名前）を置く。**見た目が `default` でなければ、`Color` の行の `input` を `disabled` にする。**
- **選んだら**（`change`）: `state` の値を書き換え、`saveConfig()`（IMP-210）を呼び、描き直しを頼む。**描き直すのは、変えた種類の図だけとする**（`switchDiagramStyle(#markdown, [kind])`。IMP-230）。描き直しは `keepReadingPosition`（IMP-267）の中で行い、`Promise` を渡す（図の大きさが変わるため）。終わったら行番号とコメントの置き直しを頼む（`requestLineNumbers()`。コメントペインの●も同じ知らせで置き直る。IMP-267, IMP-280。4.171.0 で 1 つにした）。
  - **描き直さなくてよいとき**: `GitHub view` の間（ボタンが淡色で、ここへは来ない）、文書に鍵の合うその種類の図が無いとき（`switchDiagramStyle` が資産を読まずに戻る）。
  - **続けて選ばれたら、後の呼び出しが前の描画の世代を止める**（IMP-230）。最後に選んだものになる。
  - **図の保存の枚をここで閉じる処理は持たない**（4.177.0）——この枚を開くときに閉じており（下の `willOpen`）、保存の枚を開くとこの枚が閉じる。同時に開いていることが無い。編集欄を開いている図は飛ばし、閉じたときに今の見た目で描く（IMP-264 の「テーマが変わっていれば描き直す」に、図の見た目の違いを足す）。
- **開く前に `willOpen('diagramstyle')`。** 位置はボタンの下に左端をそろえ、ウィンドウの右端から 8px 以内に収める（`resize` で求め直す。**閉じない**。UI-028。4.171.0）。`Tab` は枚の中に閉じ込めない（モーダルではない）。
- **利用者が閉じるのは `Esc`（IMP-244 の (5)）・閉じるボタン・`#btn-diagramstyle` だけとし、外のクリックでは閉じない**（UI-028）。文書の描画と切り替えでは閉じない。

### IMP-257: 図とコードの切り替え **MUST**

FR-124 / UI-053 を実装する（4.186.0）。配置は `js/codeview.js`。

```js
export function initCodeView(deps)                 // { closeSearch, onSwitched }。main.js が配線する。onSwitched は、図のボタンを決め直す（IMP-228）
export function toggleCodeView(key, block, button) // ボタン（IMP-228）から
export function showCode(block)                    // コードの表示にする（コメントの行番号を押したとき。IMP-280）。既にそうなら何もしない
export function isCodeShown(block)                // drawing.js から再 export する
export function captureCodeViews()                 // IMP-220 の手順 0a。コードの表示の鍵の集合（当て直しを待つものを含む）
export function restoreCodeViews(snapshot)         // 手順 6b。以後、onDiagramSettled のたびに当て直す
export function dropPendingCodeViews(keep)         // 描き終えた後に、keep（描けた図の鍵）に無い、当て直しを待つものを捨てる
export function clearCodeViews()                   // IMP-250 の leaveDocument
export function applyCodeView(key, block)          // 図を描き終えたとき（media.js の onDiagramSettled）に呼ぶ
export function suspendCodeViews(root)             // GitHub view の切り替えの前（IMP-269）。root の中のコードの表示を、図の表示に戻す
export function resumeCodeViews()                  // その後（applySourceView のすぐ後）。描いた図がそのまま残っているものに、当て直す
```

- **見せ方**: 図の器（`.mermaid-rendered` ほか）に `hidden` を付け、その前に、原文の `pre` を `drawing.js` の `sourcePre(className, source)` で作って置く（`source` は `refs.js` の `ownSource(block)`。`GitHub view` の PlantUML / WaveDrom と同じ作り。IMP-269）。ブロックに `is-code-shown` を付ける。戻すときは `pre` を取り除いて `hidden` を外す。**図の要素は作り直さない。**
- **鍵（`key`）は `<種類>:<番号>`**（`mermaid:0` など。目印（IMP-120）から変換ごとの乱数を除いたもの。再描画しても同じ図は同じ鍵になる）、`button` は押したボタン（IMP-228）、`isCodeShown(block)` の `block` は `.code-block` とする。**鍵の合わないブロック（生 HTML で書いた偽の図）は切り替えない**（NFR-030。4.187.0）。
- **原文が既に見えているとき（まだ描いていない・`GitHub view` の PlantUML と WaveDrom）は、コードの表示にしない**（4.196.0）。コメントの行番号を押したとき（`showCode`）に、同じ原文を 2 つ並べない。
- `pre` の行は Go の出力と同じ形（1 行が `span.line` 1 つ）なので、行番号（IMP-267 の `sourceLines`）・検索（IMP-241）・コピー（`data-source`。IMP-221）は、普通のコードブロックと同じに働く。見た目は DSP-270 / DSP-272 に従う（図の地と角丸を外し、コードブロックの地にする）。
- **手順**: (1) `deps.closeSearch()`（FR-080。Front Matter の切り替えと同じ。フォーカスは動かさない）。(2) 押した図の上端（`.code-block` の上端）の、本文ペインの上端からのずれを控える。(3) 切り替える。(4) 同じずれになるよう `#viewer.scrollTop` を足し引きする。図の途中を見ていて、切り替えた後のブロックが短く、上端より上に出てしまうときは、ブロックの下端が見える所までにする。(5) `requestLineNumbers()` を頼む。
- ボタンの `data-tip` と `aria-label`・アイコンを、押すと出るほうのもの（`S.tipShowCode` / `S.tipShowDiagram`。`icon-code` / `icon-diagram`）に替える。**ボタンの要素は使い回す**（フォーカスを失わない）。
- **修飾（IMP-265）・チェックボックス・セルの対象にはならない**（目印が違う）。ダブルクリックでの編集（FR-145）は、図の表示と同じに働く。
- **引き継ぎ**（DSP-352）は、原寸表示の集合（IMP-228）と同じ形とする: 鍵の集合をモジュール変数に持ち、再描画では `restoreCodeViews` が当て直しを待つ集合に入れ、図が描き終わった時点で当てる。**原文で出ている間（描く前）に、コードの表示にする必要は無い**（同じものが見えている）。描けなかったら捨てる。
- **`GitHub view` の切り替え**（IMP-269）: 入れるとき・切るときのどちらも、`applySourceView` の前に、コードの表示の `pre` を外して図の器を見せた形に戻す（`suspendCodeViews(root)`）。集合は残し、PlantUML と WaveDrom は切ったときに（`applySourceView` のすぐ後の `resumeCodeViews()`）、Mermaid は描き直しの後に当て直す。2 つの仕組みが、同じブロックに `pre` を 2 つ置かないようにするためである。
- **図の保存の枚（IMP-254）が、その図から開いていれば、切り替える前に閉じる**（`sheets.js` の `closeSheets`）。保存の途中なら、切り替えない。

### IMP-258: 重ねる横スクロールバー **MUST**

FR-125 / DSP-135 を実装する（4.186.0）。配置は `js/hscroll.js`。

```js
export function initHScroll()          // #hscroll の要素を作り、見張りを始める（main.js）
export function pinHScroll(scroller, host) // 決まった 1 つの器に、いつも出す（表の拡大画面。IMP-259）。戻り値は外す関数
```

- 要素は `<div id="hscroll" aria-hidden="true" hidden><div class="hscroll-thumb"></div></div>` を、**`#viewer-frame` の中（スクロールする `#viewer` の外）**に置く。**WebView のスクロールバーを借りない**——L1 では、出した後に薄れて見えなくなり（FR-125 の「出している間は見え続ける」を満たさない）、触るまで戻らない（試作で確かめた）。
- **対象の候補**: `#markdown` の中の、`table`（`display: block` の、横に動く器そのもの。Front Matter の表を含む）・`pre`（コードブロック・図の原文・Front Matter の原文・生 HTML のもの）・`.katex-display`・`.math-block > .katex`・`.math-inline[data-display]`（数式。4.206.0。**4.245.0 で、`.math-block` から、横に動く中の器に改めた**。DSP-271。[BUG-174](../bugs/2026-12-29-bug-174-list-marker-before-display-math.md)）・`.media-frame.is-actual` のうち、`scrollWidth > clientWidth + 1` のもの（FR-125 の「横に動かせるものすべて」。4.195.0 で、数式と生 HTML の `pre` を足した）。
- **選び方**: 候補のうち、下端が本文ペインの下端より下にあり、上端が本文ペインの下端より上にあるもの（下端をまたいでいるもの）。2 つ以上当たるとき（表の中のコードブロックなど）は、いちばん外側にする。上端が見えたばかりで、見えている高さがバーの高さの 2 倍に満たないものは選ばない。
- **見つけ方**（4.195.0 で改めた）: 候補の、本文の中での上端と下端を控えておき（本文の大きさか中身が変わったら捨てて、次に選ぶときに測り直す）、下端の線をまたぐものだけを、いまの位置とはみ出しで確かめる。**候補のすべてを `IntersectionObserver` で見張らない**——表が 1,013 個ある 1 MB の文書で、L1 のスクロールの 1 フレームが 3 ms 延びた（NFR-012 の 2 ms を超える）。閉じた折りたたみの中のものは `checkVisibility()` で除く（W1 は、その中の要素も位置と大きさを返す）。
- **選び直す契機**: スクロールが **100 ms 落ち着いた後**、本文の大きさの変化（`ResizeObserver`）、`#markdown` の子の入れ替わり（本文の差し替え・コードの表示・並べ替え）。**スクロールの 1 コマごとに選び直さない**（L1 で、1 コマ 52 ms が 70 ms になった）。ただし、**いまの対象の下端が見えたら、その場で消す**（スクロールの 1 フレームごとに、いまの対象の位置だけを見る。4.195.0）。
- 位置と幅は、対象の見えている左右の端に合わせる（`#viewer-frame` の座標）。下端は、本文ペインの中身の見えている下端とする（本文ペインに横スクロールバーは無い。UI-050）。
- **つまみ**: 幅は `clientWidth / scrollWidth` の割合（最小 32px）、位置は `scrollLeft` から決める。対象の `scroll` を `passive` で受けて追従させる。`pointerdown` で `setPointerCapture` し、`pointermove` を 1 フレームにまとめて `scrollLeft` を書く。溝の `pointerdown` は、押した側へ `clientWidth` の 9 割だけ動かす。**`mousedown` の `preventDefault()` でフォーカスと選択を動かさない。** 右から左に書く器（`dir="rtl"`）では、`scrollLeft` が 0 から負へ動くので、つまみは右端から始める（4.195.0）。 左ボタン以外（`isUnknownButton` を含む。IMP-244）では何もしない。
- 拡大画面・ダイアログの間は、覆われるので何もしない。**`#hscroll` の上のホイールは、本文へ渡す**（`#viewer-frame` の中にあって `#viewer` の外なので、そのままでは本文が動かない。`wheel` を受けて `#viewer.scrollTop` に足す）。
- 検索（IMP-241）・見出しへの移動は、対象の `scrollLeft` を今までどおり動かす。バーは追従するだけである。
- **表の拡大画面では、スクロールバーが重なる形のとき（`util.js` の `overlayScrollbarWidth` が 0 より大きいとき。L1）だけ、`pinHScroll` で舞台の下端に同じ部品を出す。** 場所を取る形（W1）では、舞台そのもののスクロールバーがいつも見えている。エンジンの名前で決めない（NFR-061）。

### IMP-259: 表の拡大画面 **MUST**

FR-126 / UI-053 / UI-104 / DSP-176 を実装する（4.186.0）。ボタンは `js/tablebutton.js`、画面は `js/tableexpand.js` に置く。

```js
// js/tablebutton.js
export function initTableButtons(deps)       // { onExpand(table, key, button), focusViewer }
export function attachTableButtons(root)     // IMP-220 の手順 6c の後。表に番号を振る（図と画像の番号とは別。key は "table:<n>"）
export function refreshTableButtons()        // 出すかを決め直す
// js/tableexpand.js
export function initTableExpand(deps)        // { focusViewer, onClosed }。onClosed は、表を本文へ戻した後、フォーカスを戻す前に呼ぶ
export function openTableExpand(table, key, opener)
export function closeTableExpand()           // 閉じたら true
export function isTableExpandOpen()
export function handleTableExpandKey(event)  // IMP-244 から（pngwire.js の振り分けを通る）
export function lendTable()                  // 同じ文書の再描画の前（手順 0a）。表を本文の元の所へ返す（4.196.0）
export function onTablesReady(root)          // 同じ文書の再描画の後（手順 10c）。同じ番号の新しい表を移す
export function dropTableExpand()            // 文書の切り替えと状態画面への移行。移していた表を捨てて閉じ、フォーカスは戻さない
```

**ボタン**

- 対象は、`#markdown` の `table` のうち、ほかの `table` と `.front-matter` の中に無いもの。番号は DOM の順とする。
- 表の直前に `<div class="table-actions"><button class="media-btn media-btn-expand">…</button></div>` を置く。**高さ 0 で余白も持たない**ので、前後の余白の重なりは変わらない（DSP-176）。**表を包まない**——包むと、末尾の要素の余白の規則・検索・行の目印の並びに影響する。表が先頭の要素のときは、`.markdown-body > :first-child` の規則が当たらなくなるが、表は上の余白を持たないので見た目は変わらない。
- **出すかの判定**: 横にはみ出している（`scrollWidth > clientWidth + 1`）か、高さが本文ペインの見えている高さより大きい。図と画像の「縮小表示中」と同じ契機（IMP-228）で決め直し、**すべて読んでから書く**（NFR-012）。見えている範囲の近く（上下 1 画面）の表だけを測る。隠すボタンにフォーカスがあれば、先に本文ペインへ移す。
- **ボタンは、要る表が近くに来たときに初めて作り、空の器には `position` を与えない。器を `IntersectionObserver` で見張らない**（4.195.0）。表が 1,013 個ある 1 MB の文書で、すべてに作って見張ると、L1 のスクロールの 1 フレームが 7 ms 延びた（器の 1 つずつが描画の層になる）。器の、本文の中での高さを控えておき（本文の大きさが変わったら捨てる）、前に決めた所から半画面動いたら決め直す。
- **位置は JavaScript が決める**（4.195.0）: 表の見えている右端の 2px 外。ただし、本文ペインの右端（コメントペインを出していれば、その左端）より右へは出さない。**L1 では、本文に重なるスクロールバーが右端の 21px の押下を受け取る**ので、その分も空ける（`overlayScrollbarWidth()`。UI-059 と同じ）——アウトラインを出した幅 1280px のウィンドウでは、表に 17px ほど重なる（UI-053 が許す）。見出しの並べ替えのボタンより手前に出す（`z-index` を 1 つ上げる）。
- `GitHub view` の間の「マウスを乗せたときとフォーカスがあるときだけ」は、CSS で行う（DSP-176）。

**開く**

- `#expand-view`（IMP-253 と同じ器。`is-table` を付ける）に、**表のための操作バー（`expandbar.js` の `buildTableBar`）と舞台を入れ替えて置き**（図と画像のものは、閉じるときに戻す。4.195.0）、その舞台に、**表の要素そのものを移す**。舞台は `.markdown-body` も持ち、文字・罫線・しま模様・`GitHub view` は本文の規則がそのまま当たる。複製しない——並べ替え（IMP-229）の状態と、並べ替えの後の行の順がそのまま両方に効き、戻すときに写し直しが要らない。元の位置には、IMP-253 と同じ代わりの要素（`.expand-placeholder`）を置く。
- 初めに `holdTable(表)` を呼ぶ（IMP-267。4.196.0）。
- 移す前に、本文での `scrollLeft` と、本文ペインの上端に見えている最初の行（`tr`）を控える。開いた後の舞台を、その行が見出し行のすぐ下に来る位置に合わせる。**横は、本文で左端に見えていた列（とその中の割合）を、固定した左の列のすぐ隣に合わせる**——列の幅が移した先で変わるため、px では写さない。本文で横に動かしていなければ、左端から見せる（4.195.0）。
- 開く入口で、IMP-253 と同じく枚とメニューと吹き出しを閉じる。**編集欄が開いていれば開かない**（`refuseIfEditing()`。セルの編集欄は表の中にあり、移すと入力の途中でフォーカスを失う）。
- **開いている間は、コメントの位置・行番号・重ねた横スクロールバー・表のボタンを求め直さない**（`#app` の `is-table-expanded` を見て戻る）。閉じたら、1 度ずつ求め直す（`onClosed`。印は、表を戻す前に外す）。検索は、本文を触れないので動かない（ヒットの印は、表と一緒に移って見える）。
- 固定する左の列の判定（FR-126。幅が舞台の 1/3 以下で、表に `colspan` / `rowspan` が 1 より大きいセルが無い）は、開いたとき・文字の大きさ・ウィンドウの幅が変わったときに行い、舞台に `is-column-fixed` を付ける。**初めは付けて組み、広ければ外す**（大きな表の組み直しが 1 回で済む。4.195.0）。固定そのものは CSS の `position: sticky` で行う（DSP-176）。
- 横スクロールバーは、IMP-258 の最後の項に従う。
- セルの書き換え（IMP-262）とチェックボックス（IMP-261）は、`#markdown` に置いたリスナが受けるので、移した表では働かない。**見た目でも押せないことを示す**（帯を出さない。編集モードの間も）。リンクは、`#expand-view` の既定の止め方（IMP-223）で何も起きない。

**操作**

- 舞台（`.expand-stage`）を縦と横にスクロールする器にする。ホイールと `Shift` + ホイール・方向キー・`PageUp` ほかは、舞台に `tabindex="-1"` のフォーカスを置いて、WebView のスクロールに任せる。**開いたときのフォーカスは、舞台に置く**（図と画像は操作バーのボタン。UI-104 のキーがすぐ効くように）。操作バーにフォーカスがある間にスクロールのキーを押したら、先に舞台へフォーカスを移す（4.195.0）。
- 文字の大きさは、`--table-zoom`（50〜300、刻みは 10）を舞台に書いて変える。`Ctrl` + ホイールと `+` / `-` / `0`。本文の倍率（`--zoom`）は、移した先では 100 とする。範囲の端の扱いは IMP-253 と同じ。続けて届いた変更は、IMP-242 と同じく 1 回にまとめる。**見ていた行と列（とその中の割合）を保つ**（4.195.0）。
- `Ctrl+A` は表の全体を選び、`Ctrl+C` は WebView の既定に任せる。右クリックは `Copy` と `Select all`（IMP-249。実行は AR-062 の経路）。
- 並べ替えは、見出しのボタンの既定の動作（IMP-229）のまま。並べ替えの後は、舞台の縦の位置を先頭へ戻さない。
- `Tab` / `Shift+Tab` は、操作バー → 舞台の中の並べ替えのボタンを巡る（IMP-251 と同じ形）。**移った先の見出しが、固定した左の列の下や画面の外に隠れていれば、見える所まで横に動かす**（4.195.0）。`Esc` は IMP-244 の拡大画面と同じ段で閉じる。

**閉じる・再描画・切り替え**

- 閉じたら、表を代わりの要素の位置へ戻し、本文の `scrollTop` と、舞台で最後に見ていた横の位置（表の `scrollLeft`）を当てる（**舞台で横に動かしていなければ、開く前の位置をそのまま戻す。** 右端まで動かしていれば右端、途中なら同じ列。4.195.0）。縦に見ていた行には移らない（FR-122 の「本文のスクロール位置を開く前のまま保つ」）。フォーカスは IMP-253 と同じ順で戻す。
- **同じ文書の再描画**では閉じずに、新しい本文の同じ番号の表と差し替え、舞台の縦と横の位置と文字の大きさを保つ。**番号の表が無ければ閉じる。** 並べ替えは、DSP-352 のとおり引き継いだもの（IMP-229 の `restoreSort` の後）を受け取る。
- **描き直しの前に、表をいったん本文の元の所へ返す**（`lendTable()`。手順 0a の控えより前。4.196.0）。表が無いまま控えを取ると、表の中の折りたたみ・チェックボックスの分だけ、番号がずれる。表の中にフォーカスがあれば、先に舞台へ移す。舞台の位置は控えておき、10c で新しい表を移したときに当てる。拡大画面は開いたままなので、画面の上では何も動かない（返してから移すまでが、1 つのタスクの中に収まる）。
- **文書の切り替え**では閉じ、移していた表を捨てる。
- **数千行の表では、開閉に数秒かかる**（FR-126, NFR-012。4.195.0 の実測: 3,000 行 × 12 列で W1 約 1 秒・L1 約 3 秒。300 行 × 12 列では W1 95〜135 ms・L1 230〜330 ms で、L1 の分は表の組み直し 1 回の時間そのものである）。待つ間の表示は設けない（配置の計算はメインスレッドで起き、出しても描かれない）。

## 12.7 編集モードと、行番号・Front Matter の切り替え（IMP-260 系）

FR-140〜FR-147 / UI-055 のフロントエンド側。**判断と書き込みは Go 側が持つ**（IMP-195）。ここにあるのは、指示を送ることと、見た目を先に変えて結果で整えることだけである。**行番号の列（IMP-267）と Front Matter の切り替え（IMP-268）は編集モードではないが、章の ID を番号の順に並べるため、この節の終わりに置く**（4.116.0）。

### IMP-260: 編集モードの切り替えと目印の照合 **MUST**

```js
// js/editmode.js
export function initEditMode(deps)       // { api, notify, focusViewer }。#editmode-badge に文字（S.editModeBadge）を入れる（起動時に 1 度。IMP-202）
export function toggleEditMode()         // ボタンと Ctrl+Shift+M の共通の入口。何もしなければ false
export function applyEditMode(doc)       // renderDocument の手順 6d
export function leaveEditMode()          // editable と editMode を偽にして画面へ写す（leaveDocument と document:removed）
export function isEditableCell(element)  // 編集モード中で、element が鍵の合うセルの中にあるか（IMP-223）
export function isEditableBlock(element) // 編集モード中で、element が鍵の合う図のブロックの中にあるか（IMP-223。4.75.0）

// js/refs.js — 目印の照合（IMP-120）。state.js 以外を import しない
export function isOwnRef(element, kind)  // data-ref の鍵が state.doc.refKey と合い、種類が kind か（task / table / cell / mermaid / plantuml / wavedrom（4.131.0） / code / text / frontmatter。4.75.0 で code と text を、4.116.0 で frontmatter を足した）
export function ownLinkTarget(anchor)    // data-link の鍵が合えば書かれたとおりのリンク先、合わなければ null（IMP-249）
export function ownSource(block)         // 鍵の合う図のブロック（mermaid / plantuml / wavedrom）なら data-source、それ以外は null（IMP-221, IMP-230）
export function ownRef(element, kind)    // isOwnRef が真なら data-ref の値そのもの、偽なら null（IMP-261, IMP-262, IMP-264, IMP-265 が Go へ渡す。IMP-316）
export function lineOf(element)          // data-line（<鍵>:<行>。IMP-129）の鍵が合えば行（1 以上の整数）、合わなければ 0（IMP-267。4.116.0）
export function ownFrontMatter(root)     // root の直下の、鍵の合う Front Matter の器（.front-matter。data-ref が <鍵>:frontmatter。IMP-125）。無ければ null（IMP-268。4.116.0）
export function ownGitHubLink(box)       // data-link-github（IMP-120）の鍵が合えば { written, mark }、合わなければ null（IMP-269。4.163.0）
export function isOwnNoLink(anchor)      // data-no-link-github（IMP-120）の鍵が合えば真（IMP-269。4.250.0）
export function ownGitHubMath(element)   // data-math-github（IMP-120）の鍵が合えば GitHub が出す文字、合わなければ null（IMP-269。4.204.0）
export function ownGitHubTeX(element)    // data-tex-github（IMP-120）の鍵が合えば GitHub が渡す TeX、合わなければ null（IMP-269。4.213.0）
export function ownGitHubOnlyMath(element) // data-math-only-github（IMP-120）の鍵が合えばその TeX、合わなければ null（IMP-269。4.219.0）
```

- **目印の照合は `refs.js` の `isOwnRef` / `ownLinkTarget` / `ownSource` / `ownRef` / `lineOf` / `ownFrontMatter` / `ownGitHubLink` / `ownGitHubMath` / `ownGitHubTeX` / `ownGitHubOnlyMath` / `isOwnNoLink` の 11 関数（後の 7 つは 4.116.0・4.163.0・4.204.0・4.213.0・4.219.0・4.250.0）に閉じ込め、鍵を読むのはこのモジュールだけとする。** **行番号の目印（`data-line`。IMP-129）も、読むのは `refs.js` の `lineOf` だけとする**（生 HTML で書いた `data-line` で偽の番号を出させない。NFR-030。4.116.0）。 **`data-ref` の値を Go へ渡す箇所（チェックボックス・セル・コードブロックと図・修飾するブロック）も、`getAttribute('data-ref')` を自分で読まずに `ownRef` を通す**——照合を通ったものだけが渡り、`data-ref` を読む箇所が `refs.js` だけに保たれる（`grep` で確かめられる）。 並べ替え（IMP-229）、右クリックメニュー（IMP-249）、リンク捕捉（IMP-223 の `isEditableCell` 経由）、チェックボックスとセル（IMP-261, IMP-262）、コードブロックと図の編集欄（IMP-264）、修飾（IMP-265）、図の描画（IMP-230）、コピー（IMP-221）、図と画像のボタン（IMP-228）、**行番号の列（IMP-267）、Front Matter の切り替え（IMP-268）**（4.116.0）もこれを使う。**鍵を読む箇所を増やさない**——1 か所でも照合を忘れると、生 HTML の要素が編集・並べ替え・描画・コピーの対象になる（FR-141, FR-130, NFR-030, [BUG-014](../bugs/2026-09-14-bug-014-diagram-marker-spoofing.md)）。
- **照合を `editmode.js` ではなく葉のモジュール（`refs.js`）に置くのは、`lazy.js` / `copy.js` / `media.js` からも使うためである。** これらが `editmode.js` を import すると、`editmode.js` の依存を通じて循環しうる（`viewer.js` → `lazy.js` → `editmode.js` → …）。**`refs.js` は `state.js` 以外を import しない。**
- `data-ref` の値は `<鍵>:<種類>:<番号…>` とし、種類と番号の形は IMP-120 の表のとおりとする。**鍵と種類の両方が合うときだけ真とする。** `ownSource` は `data-mermaid` / `data-plantuml` / `data-wavedrom` の有無ではなく、鍵の合う `mermaid` / `plantuml` / `wavedrom` の目印で判断する。
- `toggleEditMode()` は、`state.editable` が偽なら何もせず `false` を返す（UI-021 のボタンは淡色）。**編集欄が開いていれば、終える側でも始める側でも IMP-264 の `refuseIfEditing()` で拒む**（FR-140。始める側で開いているのは、コメントの入力欄だけである。4.169.0。4.168.0 までは終える側だけを書いていた）。真なら `api.setEditMode(!state.editMode)` を呼び、返った `EditModeDTO.on` を `state.editMode` へ入れて画面へ写す。**呼んだら応答を待たずに `true` を返す**（IMP-244 は戻り値が `false` でなければ既定の動作を止める。`Promise` を返すと、開始できない状態の `false` と区別できない）。**呼ぶ前に見た目を変えない**——開始できなかった場合に戻す処理が要り、得るものが無い。
- **始めてから描き直しを当てるまでの間を、`isEditModeStarting()` で知らせる**（4.171.0）: 始める呼び出しをした時点で真、応答が「始めなかった」か失敗なら偽、始めたなら、Markdown の文書では目印付きの描き直し（IMP-195）を当てた時点、図のファイルでは応答の時点で偽にする。**`error` イベントが届いたとき（読み直しの失敗）・文書が切り替わったとき・状態画面へ移ったとき・`leaveEditMode()` でも偽にする**（描き直しが届かないまま真で残ると、コメントの入力欄が黙って開かなくなる）。`error` イベントでは、`main.js` が `endEditModeStarting()` を呼ぶ（`edit-busy` を除く。4.179.0）。**この間は、コメントの入力欄を開かせない**（IMP-280）——開けると、描き直しを外部の更新とみなし（IMP-264）、ファイルは変わっていないのに `edit-held` の警告が出て、確定もできなくなる。
- `applyEditMode(doc)` は `doc.editable` / `doc.editMode` を `state` へ写し、次を行う。**Go 側の値を正とし、フロントエンドが持っていた値で上書きしない**（IMP-302）。**ただし `doc.editSeq` が `state.editSeq` より小さければ写さない**（到着順が入れ替わった古い値。IMP-302）。写すときは `state.editSeq` も更新する。**版が古くて値を写さなかったときも、画面への反映（下の箇条）は行う**——本文は差し替わっており、チェックボックスの有効化とセルの印を新しい本文に付け直す必要がある。`toggleEditMode` の結果（`EditModeDTO.seq`）も同じ規則で写す。**さらに、`state.editable` が偽のときは、`on` が真の `EditModeDTO` を写さない。** 状態画面への移行と `document:removed` は版番号を運ばない（`EditSeq` は `DocumentDTO` と `EditModeDTO` にしか無い。IMP-302, IMP-316）ため、その後に遅れて届いた `SetEditMode(true)` の結果（版は手元より大きい）を写すと、**状態画面や削除の後に枠とラベルとボタンの ON が出る**（FR-140, DSP-320）。次に編集できる文書が届けば、`DocumentDTO` の版で揃う。
  - `#btn-editmode` の `aria-pressed` と、`state.editable` が偽のときの `disabled`（UI-021）
  - `#viewer-frame` の `is-editing` クラスと、`#editmode-badge` の `hidden`（UI-055, DSP-126）。**ラベルの文字（`Edit mode`。`S.editModeBadge`）は、ここではなく `initEditMode` が起動時に 1 度だけ入れる**（`index.html` では空。IMP-202 の「空の要素を埋める担当」。4.105.0 で書き足した）。**ラベルをスクロールバーの内側に置くため、`#viewer` の `offsetWidth - clientWidth` を `--viewer-scrollbar-width` として `#viewer-frame` に与える**（ウィンドウ幅の変化でも測り直す。DSP-126）
  - チェックボックスの有効化（IMP-261）と、セルの印（IMP-262）、**コードブロックと図の編集のボタン（IMP-264）、ツールバーの修飾の群と修飾の操作（IMP-265）**（4.75.0）
  - **ボタン・枠・ラベル・チェックボックス・セルの印は 1 つの関数（`render`）で同時に切り替え、`applyEditMode` / `leaveEditMode` / `EditModeDTO` を写すときのすべてがそこを通る**（DSP-320）。
  - **修飾の群（`#tb-format`）を隠すとき、その中のボタン（`#btn-strike` / `#btn-color`）にフォーカスがあれば、隠す前に `#btn-editmode` へ `focus({ preventScroll: true })` で移す**（UI-020, IMP-202）。**`#btn-editmode` が `disabled` なら**（状態画面への移行・ファイルの削除・編集できない文書の再描画で終えたとき）、**`deps.focusViewer()` で本文ペインへ移す。** `render` の中で、ボタンの `disabled` を決めた後、`hidden` を切り替える前に行う——終える経路（ボタン・`Ctrl+Shift+M`・削除・読み直し・状態画面・文書の切り替え）のすべてが `render` を通るため、ここ 1 か所に置く。`hidden` にした要素にフォーカスが残ると `body` へ落ち、`Tab` の起点と `PageUp` / `PageDown` が失われる（BUG-007 と同じ症状）。修飾のボタンは押してもフォーカスを移さない（IMP-265）が、`Tab` では移れる。**v1.2.0-rc.2 の `render` は `hidden` を切り替えるだけだった**（4.105.0。[BUG-036](../bugs/2026-11-30-bug-036-format-group-focus.md)）。
  - **編集欄が開いている間は、編集モードを終える表示へ移らない**（FR-140。4.75.0）。利用者の操作で終える（ボタン・`Ctrl+Shift+M`）ことは拒み（IMP-264）、自動で終える知らせ（`document:removed`、不正なバイト列を含んでいた再描画）は IMP-264 が控えて、**編集欄を閉じた時点で当てる。** v1.1.0 はここでセルの編集欄を取り消していた（FR-142 の改訂で、入力を捨てなくなった）。**閉じた時点で編集欄にフォーカスがあれば `deps.focusViewer()` で本文ペインへ移す**（`body` に落とすと `PageUp` / `PageDown` が効かなくなる。BUG-007 と同じ症状）。
- `document:removed`（IMP-320）を受けたら `state.editMode` と `state.editable` を偽にして画面へ写す（`main.js` の購読が `leaveEditMode()` を呼ぶ。Go 側は既に終えており、次に読み込めるまで開始させない。IMP-195, FR-140 の表）。**編集欄が開いていれば、IMP-264 が控え、閉じた時点で呼ぶ**（入力を残す。FR-140）。
- **編集モードを始めたら、Go 側が修飾の目印付きで描き直した `document:changed` が届く**（`trigger` が `reload`、`textRefs` が真。Markdown のときだけ。IMP-195）。それまでは `state.doc.textRefs` が偽であり、修飾の操作は使えない（IMP-265）。**終えたときは描き直さない**——残った目印は、編集モードでない間は使われない。
- **状態画面（`showStateScreen`。IMP-250）を出すときも、`state.editable` と `state.editMode` を偽にして写す**（FR-140 の表。`leaveDocument()` が `leaveEditMode()` を呼ぶ）。

**4.160.0 で足したもの**（[BUG-088](../bugs/2026-12-19-bug-088-raw-html-pre-lang.md)）:

- 図とコードブロックの目印の番号の前の `h`（生 HTML の `<pre lang>` から作ったブロック。IMP-115）を、`isOwnRef` は `code` / `mermaid` / `plantuml` / `wavedrom` の形として受ける（描画・コピー・図のボタン・`GitHub view` の原文は、フェンス付きと同じに働く）。**書き換え（FR-145）の入口は `isEditableRef(element, kind)`（`isOwnRef` が真で、番号が `h` で始まらない）を使う**——`codeedit.js` の編集のボタンと、`editmode.js` の図の中のリンクを止める判定。`h` のブロックには編集のボタンを出さない

- **`--viewer-scrollbar-width` は `#editmode-badge` に書き、値が変わらなければ書かない**（4.186.0。[BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md)。それまでは `#viewer-frame` に、大きさが変わるたびに書いていた。使うのはこのラベルだけである）。

### IMP-261: チェックボックスの切り替え **MUST**

FR-141 / DSP-126 / DSP-321 を実装する。

- 編集モードの間、`isOwnRef(input, 'task')` が真の `input[type=checkbox]` から `disabled` を外し、`is-editable` のクラスを付ける。**編集モードでない間と、鍵の合わない `input`（生 HTML）には何もしない**——`disabled` のまま、CSS の `pointer-events: none`（DSP-121）も残る。
- `#markdown` に `change` のリスナを 1 つ置く（イベント委譲）。対象が上の条件を満たすときだけ処理する。
- **編集欄が開いていれば、`checked` を元へ戻し、IMP-264 の `refuseIfEditing()` を呼んで終える**（FR-140, FR-141。4.75.0）。Go を呼ばない。
- **見た目はブラウザが既に反転している**（`change` の時点）。これが FR-141 の「即座に反転」（NFR-012）にあたる。その値を `checked` として `api.setTask(ref, checked)` を呼ぶ。`ref` は `data-ref` の値そのものを渡す（IMP-316）。**値は `refs.js` の `ownRef(input, 'task')` で得る**（IMP-260）。**呼び出しそのものが失敗した（`Promise` が拒否された）ときは `stale` と同じく戻し、通知しない**（Go 側は回復したパニックも DTO で返す。IMP-310）。
- 結果に応じて整える。

| 結果 | 見た目 | 通知 |
| --- | --- | --- |
| `changed` | そのまま（再描画で同じ状態が届く） | なし |
| `changed` が偽で `stale` も `error` も無い（既にその状態だった） | そのまま | なし |
| `stale` | **戻す**（`checked` を反転） | なし（FR-143） |
| `error`（`edit-conflict` / `edit-failed`） | **戻す** | `notify(error)`（IMP-315） |

- **戻すのは、その `input` がまだ DOM にある場合だけとする。** 再描画（`document:changed`）が先に届いていれば、`input` は既に差し替わっており、新しい DOM がファイルの状態を示している。**戻り値とイベントのどちらが先でも同じ結果になる**（IMP-316）。
- `Space` で切り替えた場合も `change` が発火し、同じ経路を通る。**再描画の後もフォーカスは同じ順番のチェックボックスに戻る**（IMP-220 の手順 11）ため、続けて `↓` や `Tab` で移って `Space` を押せる（FR-014）。

### IMP-262: セルの編集欄 **MUST**

FR-142 / UI-055 / DSP-127 / DSP-321 を実装する。配置は `js/celledit.js`（4.75.0 で `editmode.js` から分けた。IMP-200）。**開いている間の扱い（拒む・保留・確定の待ち・開き直し）は、コードブロックの編集欄と共通の `blockedit.js`（IMP-264）が持つ。**

```js
// js/celledit.js
export function initCellEdit(deps)   // { api, notify, focusViewer }
export function markEditableCells(root, on)  // applyEditMode（IMP-260）から。root（#markdown）の鍵の合うセルに is-editable を付け外しする
```

**編集できるセルの印**

- 編集モードの間、`isOwnRef(cell, 'cell')` が真の `th` / `td` に `is-editable` のクラスを付け、編集モードを終えたら外す（`applyEditMode` から呼ぶ。IMP-260）。**鍵の合わないセル（生 HTML の表、補われたセル）には付けない**——見分けられることが UI-055 の要件であり、CSS は鍵を読めないためクラスで伝える（DSP-126）。

**開く**

- `#markdown` に `dblclick` のリスナを 1 つ置く。`state.editMode` が真で、`closest('th, td')` が `isOwnRef(cell, 'cell')` を満たすときだけ処理する。
- **セルの中のボタンの上でのダブルクリックは無視する**（FR-142）。対象は `.sort-btn`（IMP-229）と `.media-actions`（IMP-228）であり、判定は `closest('.sort-btn, .media-actions, .cell-editor-box')` で行う。**開いている編集欄（`.cell-editor-box`）の中のダブルクリックも無視する**——語を選ぼうとしてダブルクリックすると、同じセルで編集欄が作り直され、入力中の文字が失われる。無視するときは下の `removeAllRanges()` も呼ばない（編集欄の中の語の選択を残す）。**セルの中のリンクの上では編集を始めてよい**（1 回目のクリックの遷移は IMP-223 が止めている）。
- **別の編集欄（セル・コードブロック）が開いていれば、開かずに IMP-264 の `refuseIfEditing()` を呼ぶ**（FR-140 の「別の編集欄」。4.75.0）。v1.1.0 は開いていた編集欄を取り消してから開いていた。
- 既定のダブルクリックによる単語の選択は、`dblclick` で `getSelection().removeAllRanges()` を呼んで消す。
- `api.getCellSource(ref)` を呼ぶ（`ref` は `ownRef(cell, 'cell')`）。`stale` なら何もしない。`error` なら `notify` して開かない（`edit-conflict` のときは Go 側が読み直しを送っている。IMP-195）。
- **応答を待つ間にセルが DOM から消えていたら（再描画が先に届いた）、または `state.editMode` が偽になっていたら、開かない。** **後から別のセルをダブルクリックしていたときも開かない**——ダブルクリックのたびに番号を進め、応答が届いた時点で最新の番号でなければ捨てる。
- **IMP-264 の `await openBox(cell, handlers)` が `true` を返したら**（4.76.0。偽なら何もしない。`handlers` は IMP-264 の `{ cancel(), focus(), root() }`。4.105.0 で書き足した）、**セルの中**に `<div class="cell-editor-box">` を置き、`<input type="text" class="cell-editor">`（`value` に `text`）と、`Save` / `Cancel` のボタンの行（`<div class="edit-actions">` に、**`button.edit-cancel`、`button.edit-save` の順**。見た目の並び（右寄せで `Cancel` `Save`）と `Tab` の順をそろえる。DSP-172 の `Cancel` / `Open` と同じ。文言は `S.cancel` / `S.save`）を入れる（4.75.0。UI-055）。`th` / `td` に `is-cell-editing` のクラスを付ける（配置と寸法は DSP-127）。**置いた直後に `.edit-actions` の左端が表（`table`）の左端より左へ出ていれば、`.cell-editor-box` に `is-align-left` を付ける**（左端をセルの左端にそろえる。DSP-127。表は横スクロールの器であり、左へはみ出した分は見えない。4.76.0）。`focus({ preventScroll: true })` し、`setSelectionRange` でカーソルを末尾へ置く。**`value` の設定でもカーソルは末尾へ移る（HTML の規則）が、フォーカスの移動で全体を選ぶエンジンがありうるため、明示して置く**（NFR-061）。

**キー**（`input.cell-editor` の `keydown`）

- **`event.isComposing` が真なら何もしない**（FR-142 の IME）。**`keyCode` が 229 のときも何もしない**——変換を確定する `Enter` を、`isComposing` が偽の `keydown` として届けるエンジンがある（NFR-061。実機で見る）。
- `Enter`: 確定する（`Save` と同じ）。`preventDefault()` と `stopPropagation()` を行う（IMP-244 の検索の移動へ届かせない）。
- `Esc` はここで扱わない。**IMP-244 の振り分けの (4) が、編集欄にフォーカスがあるときに `cancelEditBox()` を呼ぶ**（4.117.0 で番号を直した。4.116.0 で (2) が挟まった）（右クリックメニューが開いていれば (1) が先に閉じる）。
- `Ctrl+Z` / `Ctrl+Y` / `Ctrl+Shift+Z` はここで扱わない（IMP-244 が入力欄の中の取り消しとやり直しを実行する。FR-144。4.130.0。4.129.0 までは「素通しする」としていた）。
- `Tab` は既定の動作に任せる（`Save` / `Cancel` へ移る。編集欄は開いたまま）。

**貼り付け**

- 編集欄の `paste` で `preventDefault()` し、`clipboardData.getData('text/plain')` の改行（`\r\n` / `\r` / `\n`）を半角空白へ置き換えて `replaceInInput`（IMP-264）で入れる（FR-142。貼り付けも 1 回の取り消しで戻せる。FR-144。4.130.0。4.129.0 までは `setRangeText`）。**`input type="text"` は既定で改行を黙って取り除き、語が連結される**ため、既定に任せない。
- 右クリックメニューの `Paste` は IMP-249 が同じ置き換えを行う。

**フォーカスが外れたとき**

- **何もしない**（取り消さない。書き込まない。FR-142。4.73.0）。**v1.1.0 は `blur` で取り消していた。** フォーカスを奪い返さない（UI-055）——利用者が移した先（ツールバーのボタンや検索バー）から奪わない。
- ウィンドウが `focus` を取り戻したとき、編集欄がまだ開いていて、フォーカスがどこにも無ければ（`document.activeElement` が `body`）、編集欄へフォーカスを戻す。
- 右クリックメニューを閉じたときのフォーカスは IMP-249 が扱う（メニューの外のクリックでは押した先へ、それ以外の契機では編集欄へ。FR-142, UI-085）。

**確定**（`Enter` か `Save`）

0. IMP-264 の `canSubmit()` が偽なら何もしない（外部の更新を控えている・削除された。警告は `canSubmit` が出す。編集欄は開いたまま）。
1. `value` を控え、編集欄（`.cell-editor-box`）を DOM から外して控える（開き直しに使う）。
2. **見た目を先に変える**（NFR-012, DSP-321）。**セルの直接の子のうち `.sort-btn` 以外**を 1 つの `DocumentFragment` へ退避し（画像の `.media-actions` は `.media-image` の中にあり、画像ごと退避する。IMP-228）、代わりに `<span class="cell-pending">` に `textContent` で控えた文字列を入れて**セルの先頭に**置く（並べ替えのボタンは末尾に残る）。**`innerHTML` を使わない**（IMP-220）。**本文ペインへのフォーカスの移動（`deps.focusViewer()`）は、この直後、`setCell` の応答を待つ前に行う。**
3. `api.setCell(ref, value)` を呼ぶ。**応答を待つ間も、IMP-264 は編集欄が開いているものとみなす**（再描画を控える）。
4. 結果に応じて整える。

| 結果 | 見た目 | 編集欄 | 通知 |
| --- | --- | --- | --- |
| `changed` | そのまま（再描画を待つ） | 閉じる（`is-cell-editing` を外して `closeBox`） | なし |
| `changed` が偽で `stale` も `error` も無い（内容が変わらない） | 退避した子で戻す | 閉じる（同上） | なし |
| `stale` | 退避した子で戻す | **入力ごと開き直し、フォーカスを編集欄へ戻す**（4.74.0。FR-142） | なし（控えた外部の更新があれば `edit-held`） |
| `error`（`edit-conflict` / `edit-failed` / `edit-rejected`） | 退避した子で戻す | **入力ごと開き直し、フォーカスを編集欄へ戻す** | `notify(error)`（IMP-315） |

- **文字列の整形（改行・前後の空白・`|` のエスケープ）はフロントエンドで行わない。** Go 側の `PlanCell`（IMP-106）が行う。**2 か所で整形すると、見た目と書き込まれる内容が食い違う**——`.cell-pending` に出すのは入力された文字列そのままでよい（FR-142 の「文字としてそのまま出したものでよい」）。
- **v1.1.0 は失敗のときに入力を捨てていた**（見た目を戻して通知するだけ）。**4.74.0 で、入力を捨てない**と決めた（FR-142）。
- **開き直した編集欄へフォーカスを戻すのは、IMP-264 の `canTakeFocus()` が真のときだけとする**——情報ウィンドウ・エディタ選択ウィンドウ・拡大画面の表示中（確定の応答を待つ間に開いたもの）は動かさない（フォーカストラップを破らない。DSP-321, FR-140）。**ツリーのフィルターの枚・並べ替えの枚・図の保存の枚・図の見た目の枚（4.169.0）の中にフォーカスがあるとき（`deps.isSheetFocused()`。IMP-271 / IMP-272 / IMP-254。後の 2 つは 4.116.0。UI-055）も動かさない**——確定の応答を待つ間に利用者が枚を開いていると、開き直した編集欄が枚からフォーカスを奪う（IMP-220 の手順 11 の条件 2 と同じ形。[BUG-039](../bugs/2026-11-30-bug-039-filter-panel-focus.md)）。枚が開いていても、フォーカスが枚の外にあれば戻す。4.105.0 で DSP-321（4.93.0）に合わせて書き足した（枚は BUG-039 で足した）。

**取り消す**（`Esc`（編集欄にフォーカスがあるとき）か `Cancel`）

- 編集欄を取り除き、セルの `is-cell-editing` を外し、IMP-264 の `closeBox()` を呼ぶ（控えた描画があれば当てる）。`deps.focusViewer()` で本文ペインへフォーカスを戻す（UI-055）。Go は呼ばない。

- **押せることを示す帯**は `outline` で描く（DSP-126。4.186.0。[BUG-120](../bugs/2026-12-26-bug-120-checkbox-hover-webkitgtk.md)）。

### IMP-263: 取り消し・やり直し **MUST**

FR-144 を実装する。

```js
export function undoEdit()   // 編集モードでなければ false
export function redoEdit()
```

- **`state.editMode` が偽でも、コメントペインを出している間（IMP-280 の `isCommentPaneShown()`）は呼ぶ**（FR-144。4.169.0）。コメントの操作だけを戻すことは Go 側が決める（IMP-109）。**戻り値に `comments` があれば（IMP-316）、`document:changed` は届かない**（本文の行番号が動く操作の取り消しでは `comments` は `null` で、`document:changed` が届く。4.170.0）ので、`applyCommentList(result.comments)`（IMP-280）で一覧と●を合わせる。**コメントの書き込みの応答を待つ間（`comments.js` の `isCommentPending()`）は、編集モードかどうかに関わらず、取り消しとやり直しを受け付けない**（IMP-280 の「1 つずつ」。4.171.0）。**取り消しとやり直しは `comments.js` の `sendHistory(call)` を通して送る**（応答と描き直しを待つ間、コメントの操作を受け付けないため。4.179.0）。
- `state.editMode` もコメントペインも無ければ `false` を返す（IMP-244。既定の動作を止めない）。**真なら呼んで、応答を待たずに `true` を返す**（`toggleEditMode` と同じ理由）。
- `api.undoEdit()` / `api.redoEdit()` を呼ぶ。**見た目を先に変えない。** どこが変わるかをフロントエンドは知らない（`Patch` は Go 側にある。IMP-108）。表示は `document:changed` で届く。
- `error` なら `notify` する。`changed` が偽（取り消すものが無い）なら何もしない（FR-144 の「通知しない」）。**`stale` なら何もしない**（通知しない。取り消しは鍵を持たないため、編集モードでなくなっていた・状態画面へ移っていた場合に当たる。FR-143）。
- **入力欄にフォーカスがあるときは、ここへ来ない**（IMP-244 が、入力欄の中の取り消しとやり直しを `execCommand` で実行する。FR-144。4.130.0。4.129.0 までは WebView の既定の動作に任せていた）。
- **編集欄が開いていて、フォーカスが外にあるときは、IMP-264 の `refuseIfEditing()` で拒む**（FR-144, FR-140。4.75.0）。

### IMP-264: 編集欄（共通の部品とコードブロック） **MUST**

FR-140 / FR-142 / FR-145 / UI-053 / UI-055 / UI-090 / DSP-128 を実装する（4.75.0）。

```js
// js/blockedit.js — 編集欄の共通の部品（セル・コードブロックと、コメントの入力欄（IMP-280。4.169.0））
export function initBlockEdit(deps)   // { api, notify, focusViewer, isModalOpen, isSheetFocused, applyHeld(item) }（isSheetFocused はフィルターの枚・並べ替えの枚・図の保存の枚・図の見た目の枚（4.169.0）の中にフォーカスがあるか。4.116.0 で isTreeFilterFocused から広げた）
export async function openBox(target, handlers) // api.setEditBoxOpen(true) を待ち、出してよければ開いたと登録して true（同時に 1 つだけ。下記）
                                      // handlers: { cancel(), focus(), root() }（取り消す・フォーカスを戻す・中にフォーカスがあるかを見る要素。4.93.0）
export function closeBox()            // 閉じたと登録し、控えたものを当てる。api.setEditBoxOpen(false)
export function markSubmitting(on)    // 確定の応答を待つ間か（警告の抑止。下記の 4.81.0。4.93.0）
export function isEditBoxOpen()       // 開いているか（確定の応答を待つ間を含む）
export function isEditBoxFocused()    // 編集欄（入力欄と Save / Cancel）にフォーカスがあるか
export function cancelEditBox()       // フォーカスがあれば取り消して true（IMP-244 の Esc の (4)）
export function refuseIfEditing()     // 開いていれば edit-busy の警告を出し、編集欄へフォーカスを戻して true
export function holdIfEditing(item)   // 開いていれば、画面を差し替えるものを控えて true
export function canSubmit()           // 確定してよいか。控えた外部の更新・削除があれば警告を出して false
export function canTakeFocus()        // 編集欄へフォーカスを移してよいか（deps.isModalOpen() が偽で、ツリーのフィルターの枚・並べ替えの枚・図の保存の枚・図の見た目の枚（4.169.0）の中にフォーカスが無いか（deps.isSheetFocused()）。失敗で開き直すとき。4.105.0 で書き足した。BUG-039。後の 2 つの枚は 4.116.0。UI-055）

// js/codeedit.js — コードブロックと図の編集欄
export function initCodeEdit(deps)    // { api, notify, focusViewer }
export function markEditableBlocks(root, on)  // applyEditMode（IMP-260）から。root（#markdown）の対象に編集のボタンを付け外しする
```

**開いている間の操作**（FR-140 の表。**判断はこのモジュールだけに置く**）

| 扱い | 操作 | 入口 |
| --- | --- | --- |
| **拒む**（`refuseIfEditing()`） | 文書を開く（ダイアログ・ツリー・ツリーのメニューの `Open`・リンク（**同一文書内のアンカーを除き、外部の URL と開けないファイルへのリンクも拒む**。4.76.0。利用者の判断。IMP-223）・戻る / 進む・同じファイルの開き直し）、再読み込み | `navigate.js` の各経路の入口（ボタン・キー・サイドボタン・クリックのどれもここを通る） |
| 〃 | チェックボックス | IMP-261（ブラウザが反転した見た目を戻す） |
| 〃 | 別の編集欄を開く（セル・コードブロック。ダブルクリックと編集のボタン） | IMP-262 と本 ID |
| 〃 | 修飾（ツールバー・メニュー・`Ctrl+Shift+X`） | IMP-265 |
| 〃 | 編集欄の外にフォーカスがあるときの `Ctrl+Z` / `Ctrl+Y` / `Ctrl+Shift+Z` | IMP-263 |
| 〃 | 編集モードの終了（ボタン・`Ctrl+Shift+M`） | IMP-260 の `toggleEditMode` |
| 〃 | 表の並べ替え | IMP-229 |
| 〃 | `GitHub view` の切り替え（4.131.0。行の並びと図の中身が入れ替わるため） | IMP-269 |
| 〃 | コメントを付ける・直す・消す（4.169.0）・まとめ直す・すべて消す（4.170.0） | IMP-280 |
| 〃 | **コメントの入力欄が開いている間だけ**: 編集モードの開始（本文が描き直されるため）、コメントペインを隠す操作（4.169.0） | IMP-260 の `toggleEditMode`、IMP-280 の `toggleComments` |
| 〃 | ドロップ | **Go 側**（`SetEditBoxOpen`。IMP-245, IMP-313）。拒んだ知らせ（`error` イベントの `edit-busy`）を受けて、ここと同じく警告を出す |
| **保留する**（`holdIfEditing()`） | **イベント**: `document:changed`（外部の更新・自分の書き込みの直後）、`document:opened`（知らせが Go に届く前のドロップ）、状態画面の種別の `error`、`document:removed`。**戻り値**（編集欄を開く前に呼び、開いた後に届いたもの）: `OpenResultDTO` と `LinkResultDTO` の文書と、状態画面の種別の失敗（4.180.0 で書いた。[BUG-112](../bugs/2026-12-20-bug-112-link-state-screen-edit-box.md)） | イベントは `main.js` の購読、戻り値は `navigate.js` の `handleResult`（IMP-250） |
| **保ったまま行う** | 同一文書内のアンカーへの移動・テーマ・検索・ツリーの展開とフィルター・ペインの開閉・倍率・拡大画面を開く・情報ウィンドウ・エディタ選択ウィンドウ・ツリーのメニュー（`Open` 以外）・**行番号と Front Matter の見せ方の切り替え・ツリーの並び順の変更・図の PNG 保存（編集欄を開いていない図）**（この 4 つは 4.116.0）・**ツリールートを 1 つ上へ移すこと（ボタンと `Alt+↑`。IMP-273。4.131.0）**・**図の見た目の変更（編集欄を開いている図は飛ばす。IMP-256。4.169.0）・コメントペインの出し入れ（コメントの入力欄が開いていないとき。IMP-280。4.169.0）**（FR-140 の表） | （何もしない） |

- **拒んだら、何もせずに `edit-busy` の警告を出し（IMP-315）、フォーカスを編集欄へ戻す。** **ただし情報ウィンドウ・エディタ選択ウィンドウ・拡大画面の表示中（`deps.isModalOpen()`）は、フォーカスを動かさない**（FR-140）——フォーカストラップを破らない。
- **編集モードを始めたときの描き直し**（IMP-195）は、編集欄が開いている間には届かない。セルとコードブロックの編集欄は編集モードの間だけ開き、終了は拒む。**コメントの入力欄（4.169.0）は編集モードでなくても開くが、開いている間は開始を拒み、始めてから描き直しを当てるまでの間は開かせない**（IMP-260 の `isEditModeStarting()`。4.171.0）。表に入れない（4.76.0）。
- **控えるのは最新の 1 つだけ**とし、後から届いたもので置き換える。**置き換える前に控えていたものが文書の切り替え（`sameDocument` が偽・状態画面）なら、後のものも切り替えとして当てる**（`sameDocument` を偽として扱う。並べ替え・原寸表示・拡大画面の解除を落とさない。4.76.0）。**ただし削除の印（`document:removed`）は、その後の再描画で消さず、閉じた時点まで残す**（FR-140 の「閉じた時点で終える」）。警告は次の順に 1 つだけ選ぶ（DSP-151 は前のメッセージを置き換える。4.76.0）: **削除を控えたら `removed-editing`**、**読み直した内容が不正なバイト列を含んでいた（`editable` が偽の再描画）なら `encoding-editing`**（FR-110。その旨と、編集欄を閉じると編集モードを終える旨。4.75.0）、それ以外の外部の更新（`trigger` が `watch` / `reload`）・切り替え・状態画面なら `edit-held`。**自分の書き込みの直後（`trigger` が `edit`）では出さない。**
- **編集モードでない間（コメントの入力欄だけが開いているとき）の、削除と不正なバイト列の警告は、文言を替える**（4.171.0。利用者の判断。FR-110）。種別は同じ `removed-editing` / `encoding-editing` とし、2 文目を `Edit mode ends when you close the edit.` から `Your comment cannot be saved.` にする（`S.warnRemovedEditing(path, editMode)` / `S.warnEncodingEditing(editMode)`。IMP-290。渡すのは `state.editMode`）——入っていない編集モードが終わる、と知らせないためである。
- **`blockedit.js` は呼び出し側を import しないため、取り消し・フォーカスの戻し・中にフォーカスがあるかの判定は `openBox` の `handlers` で受ける**（4.93.0。`cancelEditBox` / `refuseIfEditing` / `isEditBoxFocused` が使う）。**確定の応答を待つ間かは `markSubmitting(on)` で知らせる**（呼び出し側が確定の前後で呼ぶ。下の警告の抑止に使う）。
- **閉じた時点で、控えたものを当てる**（`deps.applyHeld(item)`。`main.js` が配線し、届いたときと同じ処理——`renderDocument`・`enterStateScreen`・`leaveEditMode`——へ渡す）。**再描画と状態画面は、`path` が `state.doc.path` と同じなら、当てる前に `displayPath` / `outsideTree` を `state.doc` の今の値へ差し替える**（4.141.0。[BUG-073](../bugs/2026-12-14-bug-073-held-update-tree-root.md)）——編集欄が開いている間もツリールートは変えられ（FR-140）、控えたものは届いた時点のツリールートからの値を持っている。差し替えないと、閉じた後にパスと強調が前のツリールートのものへ戻る（FR-030）。`state.doc` の値は、ツリールートが変わるたびに Go 側の値で差し替わっている（IMP-270, IMP-319）。削除の印があり、**その後に再描画を控えていなければ**、その後に `leaveEditMode()` を呼ぶ。**削除の後に再描画が届いていれば呼ばない**——ファイルが戻った後の Go 側の状態（編集モードは終わり、開始できる）を運んでおり、それに従う（4.76.0）。
- **確定の応答を待つ間に控えた再描画では、警告（`edit-held`）を出さない。知らせは確定の応答が決める**（4.81.0。利用者の判断。**削除（`document:removed`）は再描画ではないため、待つ間も `removed-editing` を出す**。4.93.0）——ファイルが変わっていれば `edit-conflict`（エラー）、成功なら何も出さない。Go は衝突のとき読み直した再描画（`trigger: reload`）も送り、応答との届く順は決まっていない（IMP-195）。ここで出すと、最後に残る知らせが到着順で変わる（DSP-151 は前のメッセージを置き換える）。控えた再描画は、開き直した編集欄の次の確定で `canSubmit()` が `edit-held` を出す。
- **確定の応答を待つ間も「開いている」とみなす**（4.75.0）。待つ間に届いた再描画も控え、失敗で開き直すときに、書き込む先の要素が DOM に残っているようにする。応答で閉じるときに、控えたものを当てる。**待つ間も `is-cell-editing` / `is-code-editing` は付けたままにし、閉じるときに外す**（表の下の余白（DSP-127）と右上のボタンの隠し（DSP-128）を保ち、テーマの描き直しもそのブロックを飛ばす。4.76.0）。**失敗で開き直すときは `openBox` を呼び直さない**——登録は開いたまま続いており、Go 側の `editBoxOpen` も真のままである。
- **確定の呼び出しそのものが失敗した（`setCell` / `setCode` / `applyFormat` の `Promise` が拒否された）ときは、`stale` と同じに扱う**（IMP-261 のチェックボックスと同じ。編集欄は入力ごと開き直し、修飾は包みを外す。通知しない。4.76.0）。扱わないと「開いている」とみなしたまま固まり、文書の切り替えもドロップも拒まれ続ける。
- **確定してよいか**（`canSubmit()`）: 外部の更新・切り替え・状態画面を控えていれば `edit-held`、削除の印があれば `edit-removed` の警告を出し直して `false` を返す（FR-145, FR-140）。**編集欄は閉じず、Go へ送らない。** 送っても Go 側は鍵の照合か編集モードの確かめで `Stale` にする（IMP-195）——**安全は Go 側が保ち、ここは知らせ方を決める。** 自分の書き込みの直後の再描画だけを控えているときは確定してよい（鍵は引き継がれている。IMP-102）。
- **`openBox(target, handlers)` は `Promise<boolean>` を返す**（4.76.0。順序は IMP-245）。`api.setEditBoxOpen(true)` を待ち、応答の後で `target`（セルかブロック）がまだ DOM にあれば（`isConnected`）、開いたと登録して `true` を返す。**待つ間に文書が描かれたかは `isConnected` だけで見る**（4.93.0）——本文の描画は手順 1 で `#markdown` の中身を差し替えるため、描かれれば `target` は必ず外れる（4.92.0 までは「描画の世代が同じ」も求めていたが、同じことを 2 度見るだけだった）。そうでなければ `api.setEditBoxOpen(false)` を呼んで `false` を返す。**呼び出し側（IMP-262 と下のコードブロック）は、`true` が返ってから編集欄を DOM に置く**——待つ間、編集欄は見えない。**待つ間は「開きかけ」とし、`refuseIfEditing()` は拒むが、`holdIfEditing()` は控えない**（届いた描画はそのまま当て、上の `isConnected` の確かめで検知する）。`closeBox` は `false` を呼ぶ（IMP-310）。**`setEditBoxOpen` は、前の呼び出しの応答を待ってから送る**——立て続けの `false` と `true` の到着順が入れ替わらないようにする（IMP-210 の `saveConfig` と同じ事情）。Go 側はドロップを拒むためにだけ使う（IMP-313）。
- **開いている編集欄の入力を、MarkView が黙って捨てる場面を作らない**（FR-140）。閉じるのは、確定の成功・内容が変わらない確定・`Cancel`・フォーカスのある `Esc` だけである（アプリケーションの終了を除く）。
- **コメントの入力欄も `openBox` で登録する**（IMP-280。4.169.0）。編集モードでない間も同じであり、`target` には付ける相手の行の要素を渡す。`handlers.root()` は吹き出しの入力欄を返す。**`deps.applyHeld` などの扱いは、セルやコードブロックの編集欄と変わらない。**
- **編集欄を取り消したときの「いまのテーマでの描き直し」は、図の見た目の設定（IMP-235, IMP-236。4.169.0）が変わっていたときにも行う。** **比べるのは、開いたときの設定ではなく、その図を描いたときの見え方の控え（器の `data-drawn-look`。`state.js` の `diagramLook()` = テーマと図の見た目の 5 つ。4.177.0）とする**——開いている間に描き終えた図（原文が出ている間に編集欄を開いた PlantUML）は、開いたときとも閉じるときとも違う見え方でありうる。
- **編集欄を開いた・閉じたら、行番号の置き直しを頼む**（`openBox` が開いたと登録した後と `closeBox` の後に、IMP-267 の `requestLineNumbers()`。FR-028。4.116.0）。開いている編集欄のブロックの番号は出さない（IMP-267 の「見えているか」）。

**コードブロックと図の編集欄**（`codeedit.js`。FR-145）

- **対象**: `isOwnRef(block, 'code' | 'mermaid' | 'plantuml' | 'wavedrom')` が真の `.code-block`（PlantUML ファイルの図と Mermaid ファイル・WaveDrom ファイルを含む。IMP-126, IMP-127。`wavedrom` は 4.131.0）。**`GitHub view` でコードのまま見せている PlantUML と WaveDrom のブロックも、同じに編集できる**（編集のボタンはコードブロックと同じ位置。DSP-024）。鍵の合わないブロック（生 HTML）は対象にしない（NFR-030）。
- **編集のボタン**: 編集モードの間、対象に `<button class="media-btn media-btn-edit">`（`icon-pencil`。`data-tip` と `aria-label` は `S.tipEditBlock`）を置く。図では `.media-actions` の先頭（**無ければ作る**——図の描画は手順 8 で非同期に終わり、手順 6d の時点では器が無い。描けなかった図と描かなかった PlantUML も編集できるようにする。`data-media-key` は IMP-228 と同じ図の鍵とし、後から描き終えた図は同じ器にボタンを足す。4.76.0）、コードブロックでは `.media-actions` を作って入れる（IMP-228, UI-053）。**`data-locked="1"` を持つブロックでは `disabled` とする**（前置きが行ごとに違う。FR-145）。編集モードを終えたら取り除く（`markEditableBlocks`）。ボタンのクリックは `preventDefault()` と `stopPropagation()` を行う。
- **開き方**: 編集のボタンの押下か、`#markdown` の `dblclick`（`closest('.code-block')` が対象で、`state.editMode` が真）。**右上のボタン（`.copy-btn` / `.media-actions`）と、開いている編集欄の上のダブルクリックは無視する**（FR-145）。**`data-locked` のブロックをダブルクリックしたら、`code-locked` の警告を出して開かない**（FR-145, IMP-315）。既定のダブルクリックによる語の選択は `removeAllRanges()` で消す。**既に編集欄が開いていれば `refuseIfEditing()`。**
- `api.getCodeSource(ref)`（`ref` は `ownRef(block, kind)`）を呼ぶ。`stale` なら何もしない。`error` なら `notify` して開かない（`code-locked` は警告、`edit-conflict` は Go 側が読み直しを送っている）。応答を待つ間にブロックが DOM から消えた・編集モードが終わった・後から別のブロックを押していたら開かない（IMP-262 と同じ）。
- **編集欄**: **`await openBox(block, handlers)` が `true` を返したら**（4.76.0。偽なら何もしない。`handlers` は取り消し・フォーカスを戻す先・編集欄の器。上の API）、`.code-block` の中に `<div class="code-editor-box">` を置き、`<textarea class="code-editor" spellcheck="false">`（`value` に `text`）と、`Save` / `Cancel` のボタンの行（`.edit-actions`。IMP-262 と同じ）を入れる。**ブロックの元の中身（`pre` や描いた図）は `hidden` にして残し**（取り消したら戻す）、`.code-block` に `is-code-editing` のクラスを付ける（閉じたら外す。右上のボタンを隠す。DSP-128）。**高さ**（DSP-128。4.76.0）: `#viewer` の `clientHeight` の 60 % を `--code-editor-max`（px）として編集欄に入れる（開いたときと、`#viewer` の大きさが変わったとき。`codeedit.js` が `window` の `resize` と、`#viewer` を見る自前の `ResizeObserver` で測り直す。4.105.0 で参照を直した——それまでは「IMP-246 の `ResizeObserver`」としていたが、IMP-246 は持たない）。`input` のたびに `scrollHeight` を `--code-editor-height` に入れ直す（最小 3 行と上限は CSS の `min-height` / `max-height`）。**利用者が手で高さを変えたら（`resize` が `style.height` を付ける）、以後は入れ直さない**（上限は `max-height` なので、手で変えたときにも効く）。`focus({ preventScroll: true })` し、カーソルを先頭に置く。
- **キー**（`textarea` の `keydown`。IME の変換中（`isComposing` か `keyCode` 229）は何もしない）:
  - `Ctrl+Enter`: 確定する（`preventDefault()` と `stopPropagation()`）。
  - `Enter`: 改行（既定の動作）。**検索の移動へ回さない**（`stopPropagation()`。IMP-244）。
  - `Tab` / `Shift+Tab`: 字下げを入れる / 外す（`preventDefault()`）。選択が無ければカーソル位置にタブ文字を入れる（`Shift+Tab` は行の先頭のタブ文字を 1 つ除く）。**選択が複数行にかかれば、選択にかかる各行の先頭にタブ文字を足す / 先頭のタブ文字を 1 つ除く。** **変更は `util.js` の `replaceInInput(input, start, end, text)` で行い、その後で選択を整える**——範囲を `setSelectionRange` で選んでから、`text` が空なら `document.execCommand('delete')`、**改行を含まなければ `execCommand('insertText', false, text)`、改行を含めば `execCommand('insertHTML', false, html)`** を呼ぶ（改行を含む形は 4.137.0。下の項）。**複数行の字下げは、かかる行の全体を、変えた後の文字列で 1 回だけ置き換える**（行ごとに呼ぶと、取り消しが行の数だけに分かれる）。貼り付け（IMP-249 の `Paste` と IMP-262 のセル）も同じ関数を使う（FR-144, FR-145。4.130.0。[BUG-050](../bugs/2026-12-13-bug-050-input-undo-webkitgtk.md) の 5.3）。`input` イベントは `execCommand` が発火する。**`text` は、入れる前に入力欄の値の規則にそろえる**（4.143.0。`textarea` では改行を `\n` だけにし、1 行の入力欄では改行を除く。そろえないと、入れた後の `value` と比べられない）。**`start` と `end` が同じで `text` が空なら何もしない**（`delete` を呼ぶと、カーソルの前の 1 文字が消える）。**字下げで 1 文字も変わらなければ置き換えない**（何も起きない取り消しの 1 手を作らない）。**4.129.0 までの `setRangeText` は取り消しの履歴に載らず、Chromium ではそれより前の入力の履歴も使えなくなる**（「`textarea` の中の取り消しが効く形」と書いていたが、どちらのエンジンでも効かなかった）。`execCommand` が `false` を返したときだけ `setRangeText` に落とし、`input` イベントを自分で出す。**字下げと貼り付けが W1 / L1 とも取り消しの 1 手になることを確かめた**（4.137.0。直前に打った文字は別の 1 手になり、やり直しも効く）。 **`Tab` で編集欄の外へ出る手段は持たない**（確定か取り消しで閉じる。FR-145）。**`readOnly` の入力欄では何もしない**（4.179.0。確定の応答を待つコメントの入力欄。`setRangeText` は `readOnly` でも効く）。
  - **改行を含む文字列を `insertText` で入れない**（4.137.0）。どちらのエンジンも行の区切りごとに編集と配置の計算をやり直し、`input` も行ごとに 2 回出す。**L1 では、全体が 1,000 行のブロックの 10 行を字下げするだけで 1.7 秒、200 行で 31 秒、画面が止まった**（W1 は 10 ms と 0.24 秒）。`insertHTML` なら 1 回の編集で済み、L1 でも 0.2〜0.3 秒、取り消しも 1 手のままである。渡す HTML は、**`&`・`<`・`>` をすべて実体参照に替えた文字列を `<span style="white-space:pre">` で包んだもの**とし、**文字列が改行で終わるときは改行を 1 つ足す**（どちらのエンジンも末尾の改行を 1 つ落とす）。`textarea` に入るのは文字だけで、要素は入らない。入れた後の `value` が目当ての文字列と違ったら、`execCommand('undo')` で戻してから `setRangeText` に落とす。乱数で作った 1,500 通り（空行・連続する空白・実体参照の形の文字・絵文字）で、W1 / L1 とも目当ての文字列になり、1 回で戻ることを確かめた。
  - `Esc` はここで扱わない（IMP-244 の (4)）。`Ctrl+Z` / `Ctrl+Y` も扱わない（IMP-244 が `textarea` の中の取り消しを実行する。4.130.0）。`Tab` の判定は `isTabKey`（IMP-244）で行う。
- **貼り付け**は既定の動作に任せる（改行をそのまま入れる。FR-145）。右クリックメニューの `Paste` も改行を残す（IMP-249）。
- **フォーカスが外れても何もしない**（開いたまま。FR-145）。ウィンドウがフォーカスを取り戻したときの扱いは IMP-262 と同じ。
- **確定**（`Ctrl+Enter` か `Save`）: `canSubmit()` が偽なら何もしない。真なら、入力を控えて編集欄を外し、**ブロックの元の中身の代わりに `<pre class="code-pending">` を置いて、`textContent` で入力をそのまま出す**（ハイライトと図は再描画で戻る。NFR-012, DSP-321）。`focusViewer()` で本文ペインへフォーカスを移し、`api.setCode(ref, text)` を呼ぶ。**文字列の整形（改行コード・前置き・囲いの延長）はフロントエンドで行わない**（Go 側の `PlanCode`。IMP-122）。
- **結果**: IMP-262 の確定の表と同じに扱う。`changed` なら再描画を待って閉じる。`changed` が偽なら元の中身へ戻して閉じる。**`stale` と `error` では、元の中身へ戻し、編集欄を入力ごと開き直して、フォーカスを編集欄へ戻す**（FR-145。4.74.0。**`canTakeFocus()` が偽——ダイアログ・拡大画面の表示中と、ツリーのフィルターの枚・並べ替えの枚・図の保存の枚・図の見た目の枚（4.169.0）の中にフォーカスがあるとき——なら動かさない**。IMP-262 と同じ。4.105.0。BUG-039）。`error` は `notify`（`edit-rejected` / `code-locked` は警告。IMP-315）。`stale` では、控えた外部の更新・削除があれば `canSubmit()` の警告を出す（IMP-262 の表の `edit-held` と同じ）。
- **取り消し**（`Esc`（編集欄にフォーカスがあるとき）か `Cancel`）: 編集欄を取り除き、元の中身を戻し（**`GitHub view` の間の Markdown の文書では、隠している PlantUML と WaveDrom の器と理由の行を見せない**——`showOriginal` が「後から描き終えたもの」として見せる選択子から外す。`GitHub view` でなければ、`.wavedrom-rendered` / `.wavedrom-source` / `.wavedrom-error` も見せる対象に加える。4.131.0。**描いている印の付いた PlantUML の器（IMP-233）は戻さない**——描き終えれば原文の `hidden` を引き継いで入れ替わる。戻すと描きかけの器が原文の下に見え、描けない図では処理系が器へ書いた英文が完了の判定の猶予の間出る。4.109.0）、`closeBox()`（控えたものを当てる）、`focusViewer()`。Go は呼ばない。
- **テーマの切り替えの図の描き直し（IMP-231, IMP-233, IMP-234）は、編集欄を開いているブロック（`.is-code-editing`）を飛ばす**（FR-140 の表の「保ったまま」）。飛ばしたブロックは、編集欄を閉じた時点の扱い（取り消しなら元の図を、いまのテーマで描き直す。確定なら再描画を待つ）で整える。編集欄の色だけがテーマに追随する（DSP-370）。
- **拡大画面へ移している図**（IMP-253）の編集のボタンは、閉じるまで本文に無い。拡大画面を開いたまま編集欄を開くことはできない（背後を操作できない）。
- **図の編集欄を開いたら、その図の保存の枚を閉じる**（IMP-254 の `onBlockEditing(block)`。図が隠れる。UI-058。4.116.0）。保存の途中でも閉じ、保存は続ける（作り始めた画像は、複製した図から作っている。IMP-255。UI-058）。編集欄を開いている間は右上のボタン（`.media-actions`。PNG 保存を含む）が隠れる（DSP-128）ため、その図の PNG 保存は始められない（FR-123）。**PNG 保存のボタンのダブルクリックでは編集を始めない**（`.media-actions` の中。上の「開き方」。FR-145）。

- **コードの表示（IMP-257）の図から編集欄を開いて取り消したら、コードの表示へ戻す**（FR-124。4.186.0）。編集欄が隠すのは「いま見えているもの」（図の器か原文の `pre`）とし、閉じたら同じものを見せる。確定した後の描き直しでは、`captureCodeViews`（IMP-257）で引き継ぐ。

### IMP-265: 選んだ文字の修飾 **MUST**

FR-146 / FR-147 / UI-020 / UI-021 / UI-085 / UI-090 / DSP-141 / DSP-321 を実装する（4.75.0）。配置は `js/format.js`。**画面の選択をソースの位置に対応付けるのは Go 側である**（IMP-123, IMP-124）。ここは、選択を「ブロックの目印・見える文字の上の位置・見える文字の全体」に変えて送り、見た目を先に変えて結果で整えることだけを行う。

```js
// js/format.js
export const COLORS                     // [{ name: 'red', label: S.colorRed }, …]。FR-147 の順
export function initFormat(deps)        // { api, notify }
export function canFormat()             // 使えるか（下記）
export function canColor()              // 文字色を使えるか。canFormat() かつ GitHub view でない（下記。4.131.0）
export function selectionState()        // { strike: bool, color: 名前 | null }（メニューと色の一覧の印）
export function toggleStrike()          // Ctrl+Shift+X・ツールバー・メニュー。使えなければ false
export function applyColor(name)        // 色の一覧・メニューのサブメニュー。"red" … "gray" / "default"
export function updateFormatButtons()   // selectionchange と applyEditMode で、ツールバーのボタンの淡色を切り替える
export function restoreSelection(trigger) // renderDocument の手順 6d。doc.trigger が edit なら控えた選択を当て直す（4.93.0）
export function clearFormatState()      // leaveDocument（IMP-250）から。控えた選択と Range を捨てる（4.76.0）
```

**使える条件**（`canFormat()`。FR-146）。次のすべてを満たすとき。

1. `state.editMode` と `state.doc.textRefs` が真（修飾の目印付きの描画。IMP-302）
2. 選択（`getSelection()` の最初の `Range`）が空でない。**ツールバー（`.toolbar`）の中のどこかにフォーカスがある間は、下の控えた `Range` で判定する**（L1 ではボタンへフォーカスが移った時点で選択が解除される。4.76.0。**範囲を修飾の 2 つのボタンからツールバーの全体に広げた**。4.130.0。[BUG-053](../bugs/2026-12-13-bug-053-format-selection-lost-on-tab-webkitgtk.md)——`Shift+Tab` は途中の `?` と編集モードのボタンを 1 つずつ通る）
3. 選択の両端が、**同じ 1 つの修飾できるブロック**の中にある。ブロックは、端の要素から祖先へたどり、`isOwnRef(el, 'text')` か `isOwnRef(el, 'cell')` が真の最も近い要素とする（IMP-260）。**実装は、始まりの端からブロックを決め、終わりの端をそのブロックの見える文字の中の位置として求める**——別のブロックやリストの項目の数えない部分にあれば `offsetOf` が -1 を返し、使えない（4.93.0）
4. 選択の端が入力欄（検索バー・編集欄）の中に無く、フォーカスも入力欄に無い（FR-146。フォーカスは 4.93.0。Chromium では入力欄にフォーカスがあると選択の端は入力欄の位置へ移り、どちらか一方で足りるが、選択の表し方をエンジンに委ねない。NFR-061）

- **文字色だけは、`state.gitHubView` が真の間は使えない**（FR-072, FR-147。4.131.0。利用者の判断）。`canColor()`（`canFormat()` かつ `GitHub view` でない）を足し、`#btn-color` とメニューの `Text color`（IMP-249）の可否はこれで決める。`applyColor` の入口でも確かめる。**印の付け方（`selectionState()` の `color`）は変えない。**
- 満たさないとき、ツールバーのボタンとメニューの項目は淡色、`Ctrl+Shift+X` は何もしない（`false` を返す）。**編集欄が開いていれば、押したときに IMP-264 の `refuseIfEditing()` で拒む。**
- **値の正規化（両端の空白・部品の全体への広げ）はフロントエンドで行わない**（Go 側の IMP-124 の 3）。2 か所で整えると、見た目と書き込まれる内容が食い違う。

**送るもの**（`api.applyFormat`。IMP-310, IMP-316）

- `ref`: そのブロックの `ownRef(el, 'text' | 'cell')`
- `start` / `end`: 選択の両端を、**そのブロックの見える文字（IMP-266）の中の Unicode の符号位置**へ変えたもの（JavaScript の文字列の位置は UTF-16 なので変換する。`visible.js` の `offsetOf`。**始まりは `edge` を `start`、終わりは `end` で求める**——部品の中の端は、どちらでも部品を含む側へ寄る。4.92.0）
- `visible`: そのブロックの見える文字の全体（`visible.js` の `visibleText`）
- `style`: `{ strike: true }` か `{ color: name }`

**L1 の選択範囲**（[BUG-019](../bugs/2026-09-21-bug-019-context-menu-copy-webkitgtk.md)。UI-021）

- **ツールバーの `#btn-strike` / `#btn-color` は、`pointerdown` と `mousedown` で `preventDefault()` し、フォーカスを移さない。** WebKit は要素へフォーカスを移すと文書の選択範囲を解除する。**ここを外すと、L1 でだけ「押しても何も起きない」になる。**
- **`Tab` でボタンへ移ってから `Enter` を押す場合に備え、`selectionchange` のたびに、修飾できる選択なら `Range` を控え**、ボタンの実行では控えた `Range` を当て直してから使う。**修飾できない選択になったら控えを捨てる。ただし次の 2 つでは捨てない**: (1) **選択が空になり**、フォーカスがツールバーの中にある（4.130.0。BUG-053。ボタンへ移った時点で WebKit が選択を解くため、捨てるとボタンが押せなくなる。**空になったときに限る**——ツールバーの中で `Ctrl+A` を押して選び直したのに捨てないと、画面では全体が選ばれているのに、ボタンは前の選択に働く。4.143.0）。(2) **選択が空になり、その直前の操作が `Tab` / `Shift+Tab` だった**（4.134.0。下の項）。**ほかの場合に捨てないと、本文をクリックして選択を解いてからツールバーへ移ったときに、古い選択が戻る**（4.93.0 の「捨てない」は、控えを使うのが修飾の 2 つのボタンだけだったときの決まりで、根拠が成り立たなくなった）。控えた位置が DOM から外れていたら当て直さない。**ツールバーの `focusin` で、控えた `Range` を当て直す**（IMP-249 の `restoreRange` と同じ形。4.129.0 までは修飾のボタンの `focus` だけだった）——選択が画面に残り、淡色の切り替えが途中のボタンで外れない。
- **ツールバーに着く前に通る所で解かれた選択も、控えを残す**（上の (2)。UI-021。4.134.0。利用者の判断）。画面の並びはツールバー・ファイルツリー・本文の順なので、ツリーを表示していれば `Shift+Tab` は必ずツリーの項目を、選んだ所より前に見出しやリンクがあればそのアンカー（IMP-227）やリンクを先に通り、WebKit はそこで選択を解く。4.133.0 までの「フォーカスがツールバーの外なら捨てる」では、BUG-053 の直しがほとんど効かない（rc.5 の L1 の手動テストでも、見出しの後ろの段落では先に見出しのリンクへ移っていた）。
  - **直前の操作は、`document` のキャプチャの `keydown` と `pointerdown` で控える**（`isTabKey`（IMP-244）なら「キーでの移動」、ほかのキーと押下ならそうでない）。`selectionchange` は、どちらの後にも遅れて届く。**選択が空でない（`Ctrl+A` などで選び直した）ときは (2) に当てはめず、捨てる**——当てはめると、新しい選択の代わりに古い選択が戻る。**本文ペイン（`#viewer`）の中の `pointerdown` では、その時点の選択が空なら控えを捨てる**（選択がもう空なので `selectionchange` が届かないことがある。捨てないと、ツリーを通った後に本文を押してから戻ったときに、古い選択が戻る）。
  - **修飾のボタンの上で `Ctrl+A` を押したときは、ボタンを淡色にする前に、フォーカスを `#btn-editmode` へ移し、選んだばかりの選択を当て直す**（4.143.0。淡色にするとフォーカスが `body` へ落ちる。移すと WebKit は選択を解く。移し先は群を隠すとき（IMP-260）と同じ）。
  - ツールバーの外では、控えを使えるかの判定（`canFormat()`）に使わない。通る間はボタンが淡色になるが、ツールバーの `focusin` で当て直した時点で押せるようになる（ツールバーの右端の `?` はいつもフォーカスを受ける）。
  - **L1（WebKitGTK 2.52.6）で成り立つことを確かめた**（4.137.0。試作を当て、本物のドラッグとキーの入力で、見出しのアンカー・リンク・ツリー・並べ替えとフィルターのボタンを通ってから、取り消し線と文字色のボタンで選択が戻って実行でき、表のセルでも同じであること。本文を押した後・`Ctrl+A` の後・文書を切り替えた後には、古い選択が戻らないこと）。
- 右クリックメニューと色の一覧（IMP-249）は、開く前に `Range` を控え、実行の直前に当て直す（BUG-019 と同じ）。

**見た目を先に変える**（NFR-012, DSP-321）

- **取り消し線を外す操作では、仮の見た目を出さない**（祖先の `<del>` が引いた線は子孫の要素から消せない。再描画で外れて見える。FR-146, NFR-012。4.81.0。利用者の判断）。選択の中の文字（空白を除く）がすべて `del` / `s` / `strike` の中にあれば外す操作とみなし、包まずに送る（外すかどうかの正は Go 側。IMP-124 の 5。ここは見た目だけを決める）。
- 送る前に、選んだ範囲のテキストを仮の `span`（取り消し線は `fmt-pending-strike`、色は `fmt-pending-color md-color-<名前>`、`default` は `fmt-pending-default`）で包む。**テキストノードごとに包み**（要素の境界をまたいで 1 つの `span` で包まない）、包んだ `span` を控える。包みは見える文字を変えない（IMP-266 は包みそのものを数えない）。
- 結果: `changed` なら再描画を待つ。`changed` が偽・`stale`・`error` なら、包みを外して元に戻す。`error` は `notify`（`format-rejected` は警告。IMP-315）。**`notice` が `format-widened` なら警告を出す**（FR-146。IMP-316）。

**再描画の後も選択を残す**（FR-146）

- 送るときに `{ ref, start, end }` を控え、**自分の修飾の書き込みの直後の再描画（`doc.trigger` が `edit`）**（IMP-220 の手順 6d の `restoreSelection(doc.trigger)`）で、**同じ目印のブロックの見える文字の同じ位置**へ選択を当て直す（`visible.js` の `rangeAt`）。**同じ目印のブロックは、同じ種類（`text` / `cell`）の鍵の合うブロックを文書の順に数えた位置で引く**（4.93.0）——再描画で鍵が変わるため `data-ref` の値では引けず、番号を読むと鍵を読むのが `refs.js` だけという規約（IMP-260）に触れる（IMP-228 の図の番号と同じ考え方）。修飾は見える文字を変えない（IMP-124 の 9）ため、同じ位置が同じ文字を指す。**取り消し線の直後に続けて色を付けられる。** ブロックが見つからない・見える文字の長さが足りない・結果が失敗だった・`changed` が偽だった・**それ以外の再描画が先に届いた**（DSP-352。4.76.0）ときは当て直さず、控えを捨てる。

**ツールバーの修飾の群**（UI-020）

- `applyEditMode` で、編集モードの間だけ `#tb-format` を出す（IMP-202）。**隠すときのフォーカスの移し先は IMP-260 の `render` が決める**（`#btn-editmode`、押せなければ本文ペイン。4.105.0。BUG-036）。**`updateFormatButtons()` は `document` の `selectionchange` を `requestAnimationFrame` でまとめて呼び、`#btn-strike` は `canFormat()`、`#btn-color` は `canColor()`（4.131.0）で `disabled` を切り替える**（UI-021）。
- `#btn-strike` は `toggleStrike()`、`#btn-color` は IMP-249 の `openColorList(button, { byKey: event.detail === 0 })` を呼ぶ（4.130.0。キーで押した `click` は `detail` が `0` になる）。
- **色の一覧の名前と順は FR-147 の表と同じにする**（`COLORS`。Go 側は IMP-123 の `TextColors`、CSS は DSP-010 のトークン）。**値（`#d1242f` など）はフロントエンドに書かない**——ファイルへ書く値は Go 側が決め（IMP-124）、画面の色は CSS が決める。

**3 回クリックの選択**（FR-146。4.186.0。[BUG-125](../bugs/2026-12-26-bug-125-format-triple-click.md)）

- 3 回クリックの選択の終わりは、次のブロックの先頭（位置 0）になる。上の 3 の判定で、**終わりの端が始まりのブロックの外にあるときは、始まりのブロックの終わりから選択の終わりまでの間に、見える文字（IMP-266 と同じ数え方。空白だけなら無いとみなす）が 1 つも無いかを見る。** 無ければ、終わりを始まりのブロックの見える文字の終わりにそろえる。1 文字でもあれば、今までどおり使えない。
- **間を調べるのは、始まりのブロックのすぐ後ろから順に、見える文字を 1 つ見つけるまで**とする（文書の終わりまでの長い選択で、全部をなめない）。
- 項目（`li`）の始まりのブロックは、その項目自身の文字だけとし、入れ子のリストを含めない（`isOwnRef(el, 'text')` の範囲のまま）。
- 仮の見た目と、Go へ送る `start` / `end` は、そろえた後の範囲で作る。
- **見える文字が無いかの判定は `visible.js` の `clearUntil`**（IMP-266）が行う。UI が足した要素と、SVG の `title` / `defs` / `style`（PlantUML の図が持つ）の中の文字は、見えないので飛ばす（4.191.0）。

### IMP-266: 見える文字の数え方 **MUST**

FR-146 / BR-054 を実装する（4.75.0）。配置は `js/visible.js`（自前の他のモジュールを import しない。IMP-200）。**Go 側の IMP-123 と同じ数え方にする。** どちらかを変えたら、もう一方と描画スモーク（BR-054）を同じ変更で直す。

```js
// js/visible.js
export function visibleText(block)            // ブロックの見える文字（文字列）
export function offsetOf(block, node, offset, edge) // DOM の位置 → 見える文字の中の符号位置。edge は "start" | "end"（選択の始まりの端か終わりの端か。4.92.0）。範囲の外なら -1
export function rangeAt(block, start, end)    // 見える文字の符号位置 → DOM の Range（再描画の後の当て直し）
export function clearUntil(block, root, node, offset)  // block の後ろから root の中の位置までに、見える文字が 1 つも無いか（3 回クリックの選択。IMP-265。4.191.0）
```

| 本文の中のもの | 数え方 |
| --- | --- |
| テキストノード | 文字（符号位置で数える。サロゲートペアは 1 つ） |
| `br` | **0**（変換器は `<br>` の後ろに改行を書き、そのテキストノードの `\n` が改行の 1 文字になる。IMP-123 の「改行」。4.76.0） |
| インラインコード（`code`） | 中の文字 |
| 数式（`.math-inline`。KaTeX が描いた中身を含む） | **要素全体で 1 文字（U+FFFC）** |
| 画像（`img`）と、読み込みに失敗した画像（`.img-broken`。IMP-226） | **1 文字（U+FFFC）**（`.img-broken` の中の代替テキストを数えない） |
| 脚注の参照（`a.footnote-ref` を含む `sup`） | 1 文字（U+FFFC）（中の番号を数えない） |
| 脚注の戻りリンク（`a.footnote-backref`） | 中の文字（`↩`。U+21A9）。直前の `&#160;`（U+00A0）も文字として数える（合わせて 2 文字。IMP-123） |
| タスクのチェックボックス（`input`） | 0。**直後のテキストノードの先頭の半角空白 1 つも数えない**（変換器が書く。構文木には無い。IMP-120。4.76.0） |
| **UI が足した要素**（見出しのアンカー、並べ替えのボタン、`.media-actions`、`.copy-btn`）と、**変換器が折りたたみに足した題**（`.details-title`。IMP-116, MD-026。4.274.0。[BUG-200](../bugs/2026-12-30-bug-200-details-without-summary.md)） | **要素ごと数えない** |
| **包むだけの要素**（検索の `<mark>`、修飾の仮の `span.fmt-pending-*`、`.cell-pending`） | 要素そのものは数えず、中の文字を数える |
| リストの項目（`li`） | **最初のブロック要素（`p` / `ul` / `ol` / `pre` / `div` / `blockquote` / `table` / `details` / `section`（4.270.0。[BUG-197](../bugs/2026-12-30-bug-197-section-tag.md)）など）の手前まで**。**その手前の空白だけのテキストと、文字の後ろの改行 1 つは数えない**（変換器が書く。IMP-123 の「入れ子のブロックを持つリストの項目」。4.76.0） |

- 対象のブロックは IMP-265 が決める（`text` / `cell` の目印を持つ要素）。
- **行番号の目印（生 HTML のブロックの前に Go が置く中身の無い `span.line-mark`。IMP-129）は 0 文字とし、リストの項目でブロック要素の手前の改行を除くときも、その間の `span.line-mark` を飛ばして見る**（4.123.0。P40 の独立したレビュー）。飛ばさないと、詰まったリストの項目の中の生 HTML（`- a`・`  <div>x</div>`）で、`div` のすぐ前が `span.line-mark` になって手前の改行を数え（`"a\n"`）、Go 側（`"a"`）と食い違ってその項目を修飾できない（IMP-124 の 2。行番号の目印による退行。`v1.2.0-rc.4` までは目印が無く一致していた）。**この形は描画スモークの入力（`testdata/smoke.md` の「見える文字の照合」の節。詰まったリストの項目 2 つ）で見る**（4.125.0。利用者の判断。直す前の `visible.js` では 2 件の食い違いで落ちる。UT-817）。
- **1 文字と数える部品（数式・画像・壊れた画像・脚注の参照）の中の位置は、`edge` が `start` なら部品の手前、`end` なら部品の後ろとする**——どちらの端でも部品を選択に含める（4.92.0。利用者の判断）。部品には中の位置に当たる符号位置が無い。**IMP-124 の 3 の「部品の一部にかかっていたら全体へ広げる」と同じ向き**であり、選択の終わりが数式の描画の中にあっても、その数式は選んだ範囲に入る。部品の直前・直後（要素の位置）はどちらの端でも同じ値になる。判定は `visible.js` の 1 か所に置く（呼び出し側で部品を見分けない）。4.91.0 までは端の向きが無く、実装（T27-2）は「部品の手前」としていたため、終わりの端が部品の中にあると部品が範囲から外れた。
- **生 HTML で、上の表の対象と同じ形を作ったもの**（行の中の `<input type="checkbox">` など。`a.footnote-ref` を含む `sup` は、4.251.0 から、書き手のものに `class` が残らない。IMP-116）も表のとおりに数える。**`visible.js` は鍵を照合しない**ため、Go 側（IMP-123）と食い違い、そのブロックが修飾できないだけで済む（設計どおり。4.78.0）。
- **脚注の戻りリンクにかかった選択は、そのまま Go へ送る。** 選択から外すのは Go 側である（IMP-124 の 3。4.78.0。利用者の判断）。
- **1 文字と数える部品は U+FFFC で表す**（4.77.0。利用者の判断。IMP-123 と同じ文字）。見える文字は Go 側と文字列として照合する（IMP-124 の 2、BR-054）ため、**数だけでなく文字もそろえる。** 4.76.0 までは「1 文字」とだけ書いており、どの文字かが決まっていなかった。
- **4.75.0 の表は、`br` を 1 つと数え、チェックボックスの後ろの空白と `li` の入れ子の手前の改行を数えていた**（4.76.0 で直した）。Go 側（IMP-123）はどれも数えず、タスクの項目・ハード改行を含む段落・入れ子を持つリストの項目で、修飾が黙って効かなくなる（IMP-124 の 2 の `Stale`）。実現性検討の試作はこの 3 つを扱っていた。
- **描画スモーク（BR-054）は、全ブロックについて `visibleText` と Go 側の `VisibleTexts`（IMP-123）を突き合わせる**（Chromium だけ）。WebKitGTK との差は手動テストで見る（NFR-061）。
- **数え方を合わせるために、Go 側の結果を画面へ送らない**（送ると、照合の意味が無くなる。FR-146 は両側が独立に数えて照合することを求めている）。

### IMP-267: 行番号の列 **MUST**

FR-028 / UI-056 / DSP-130 を実装する（4.116.0）。配置は `js/linenumbers.js`（見ていた位置を保つ `keepReadingPosition` だけは `js/readpos.js`。4.142.0）。番号のもとになる目印（`data-line="<鍵>:<行>"`）は Go が付ける（IMP-129）。**行を数えるのは Go であり、ここでは目印の位置に番号を置くだけ**とする（AR-031。フロントエンドは原文の行を数えない）。**4.169.0 で、目印を見張ることと、見えている行の位置を求めることを `js/linerows.js` に出し、コメントペイン（IMP-280）と共用する**（行番号の列を隠していても、コメントペインのために見張る）。下の規則は変えない。

```js
// js/linenumbers.js — 自前のモジュールのうち state.js・refs.js・readpos.js・linerows.js（4.169.0）・util.js だけを import する（IMP-200）
export function initLineNumbers()            // #btn-linenumbers の aria-pressed を state.lineNumbers に合わせ、見張りを用意する（IMP-211）
export function toggleLineNumbers()          // ボタンと Ctrl+Shift+L の共通の入口（IMP-244）
export function prepareLineNumbers(doc)      // IMP-220 の手順 0c。列を出すか・桁・列の幅を当てる（本文を差し替える前。4.125.0）
export function attachLineNumbers(root)      // IMP-220 の手順 10a。差し替えた本文の目印を集めて見張る（4.125.0 で列の幅を 0c へ分けた）
export function clearLineNumbers()           // IMP-250 の leaveDocument。列を空にして隠す
export function requestLineNumbers()         // 置き直しを頼む。linerows.js の requestRows() を呼ぶだけとし、列を隠していても止めない（4.171.0。下記）
export function remeasureLineColumn()        // 列を出していて、前に測った倍率と違えば、列の幅をその場で測り直す（IMP-242。4.132.0）

// js/linerows.js（4.169.0）— 自前のモジュールのうち linehead.js（4.295.0）・refs.js・util.js だけを import する
export function watchLines(root, client)     // client: { name, onRows(rows, scrolled) }。root の鍵の合う目印を集めて見張る。使う側（'numbers' / 'comments'）ごとに登録し、誰もいなければ見張らない
export function unwatchLines(name)
export function requestRows(scrolled)        // 次のフレームで 1 回だけ位置を求め、登録した全員の onRows(rows, scrolled) を呼ぶ。scrolled は、頼まれたのがスクロールのためだけなら真（4.179.0）
                                             // rows: [{ line, top, height, atTop, element }]（見えている範囲だけ。座標は #viewer の内容。top と height は行箱。描いた図と数式は atTop が真で height が 0——上端にそろえる。4.179.0）
export function rowOfLine(line)              // 見えている範囲に関わらず、その行を含むまとまりの目印の要素と位置・行を返す（4.171.0。下記）

export function isShownInBody(element)      // 本文の要素が見えているか（下の「見えているか」。コメントのハイライトも使う。4.179.0。中身は 4.295.0 で linehead.js へ移し、ここから出し直す）

// js/linehead.js（4.295.0。BUG-220 で linerows.js から分けた。1 ファイル 400 行の目安。IMP-011）— 自前のモジュールのうち refs.js だけを import する
export function markTarget(mark)             // 生 HTML のブロックの前の目印の、位置を測る要素（下の表）
export function headOf(mark, target)         // 目印の先頭の行の位置 { top, height, atTop }。出さなければ null（下の表）
export function rememberShown(run)           // run の間だけ、isShownInBody の答えを控えて使い回す

// js/readpos.js（4.142.0）
export function keepReadingPosition(change, options)  // options: { proportional }（表示倍率だけが真を渡す。下記。4.132.0）。change() の前後で、見ていた本文の位置を保つ（IMP-268, IMP-269 と、IMP-242 の倍率（4.132.0）も使う）。change が Promise を返せば、それが終わるまで保つ（4.131.0）
export function holdUntil(done)       // この後に決める位置を保つ終わりを置く（4.192.0。IMP-220 の手順 8）。描くものも画像（4.325.0）も無ければ null
export function applyScroll(scroll, previous) // ScrollDTO の mode に従って位置を決める（IMP-220 の手順 9。4.192.0 で viewer.js から移した）
export function moveTo(target)        // { element } か { scrollTop } へ移り、描いている途中なら、描き終えるまで保つ（4.192.0）
export function releaseHold()         // 一度合わせ直してから保つのをやめ、保っていたもの { done, target } を返す（4.192.0）
export function holdHere(element)     // 自分で動かした後に、element を今の画面の高さのまま、描き終えるまで保つ（検索・コメント。4.196.0）
export function holdTable(table)      // table の中のものを保っていたら、table そのものに替える（並べ替え・表の拡大画面の前に呼ぶ。4.196.0）
export function isHoldingPlace()      // 見出しか当て直す値を保っている間か（IMP-240。4.196.0）
export function readingPlace()        // 履歴に記録する { top, anchor }。保っている間は、当て直す値か、保っている見出しの名前（4.192.0 の readingTop を 4.196.0 で改めた）。top は整数に丸める（IMP-311。4.197.0）
```

**出す・出さない**

- 列（`#linenumbers`。IMP-202）を出すのは、`state.lineNumbers` が真で、文書を表示していて（`state.doc` がある）、画像ファイルでない（`state.doc.kind !== 'image'`）ときだけとする（FR-028）。文書未表示の案内・状態画面・画像ファイルでは隠す（`hidden`）。拡大画面は列の上を覆う（拡大画面に番号を出さない）。
- 出すときは `#viewer` に `has-line-numbers` のクラスを付け、**列の幅を測って `--line-col-width`（px）として入れる**（入れる先は、4.186.0 で `#viewer` から `#markdown` と `#linenumbers` に、4.329.0 で `#markdown` を `#markdown-frame` に替えた。下の「4.186.0 で変えたもの」）——番号の要素に、最大の行番号（`DocumentDTO.LineCount`。IMP-302）と同じ桁数の数字を入れて、列の書体で一度だけ測る。測るのは桁数が変わったとき（`prepareLineNumbers`。4.125.0 で `attachLineNumbers` から移した）と倍率が変わったとき（IMP-242 の `remeasureLineColumn()`。前に測った倍率と違えば。4.132.0 で、次のフレームの `requestLineNumbers()` から、その場で測る形に改めた）だけとする。**CSS の `ch` に頼らない**——`#markdown` の書体と倍率では `1ch` が列の数字の幅と同じにならない。本文の左の余白はこの変数で決める（DSP-130, UI-056）。`style.width` を書かない。
- **切り替え**（`toggleLineNumbers()`）: `state.lineNumbers` を反転し、`keepReadingPosition` の中で列の表示と `has-line-numbers` を切り替え、`#btn-linenumbers` の `aria-pressed` を書き換え、`saveConfig()`（IMP-210）を呼ぶ。**本文を挿し直さない**（文書の切り替えでも同じ文書の再描画でもない。FR-028）——編集モード・開いている編集欄・表の並べ替え・原寸表示・開いた折りたたみ・検索の状態は、触らないので保たれる。**文書が無いとき・画像ファイルでも押せ、設定だけが切り替わる**（FR-028, UI-021）。いつも `true` を返す（IMP-244 は既定の動作を止める）。
- **行番号の列もコメントペイン（IMP-280。4.169.0）も出していない間は、目印を見張らない**（出したときに集める）。**どちらか一方でも出していれば見張る。** `requestLineNumbers()` は、列を隠していても `requestRows()` へ届ける（4.171.0）——表の並べ替え・テーマの描き直し・編集欄の開閉などは、大きさが変わらずに中が動くことをこの関数だけで知らせており、列を隠しているときに止めると、コメントペインだけを出しているときに●が古い位置に残る。

**`rowOfLine(line)`**（FR-160。4.171.0。Claude の案）: 目印には番号を出さないもの（後ろに何も無い閉じのタグだけのブロックや、後ろの要素が自分の目印を持つもの。下の表）と、見えないもの（閉じた折りたたみ・`hidden`・編集欄）がある。

1. **その行そのものが目印を持ち（コードブロックと原文では中身の行も）、番号を出すものなら**、見えていればそれを返し、見えなければ `null` を返す。**同じ行の目印が 2 つ以上あれば、見えているもののうち、いちばん内側のもの**（番号と同じ高さになる。4.275.0。[BUG-201](../bugs/2026-12-30-bug-201-duplicate-line-number.md)）。
2. そうでなければ（空行・段落の 2 行目以降・注釈の行・閉じのタグだけの行など）、**その前で最も近い、番号を出していて見えている目印**を返す。無ければ、見えている最初の目印を返す。

**1 と 2 で見つけた目印が、後ろのコードのために番号を出さないもの（下の表の `codeLine`）なら、コードの 1 行目の位置と、その行の番号を返す**（4.315.0。[BUG-231](../bugs/2026-12-31-bug-231-line-number-before-code.md)）。●がコードの 1 行目の高さに出て、吹き出しの行と、まとめ直しで書く行も、そこの番号になる（FR-160, FR-162）。

2 で見えないものを飛ばすのは、閉じた折りたたみや隠した Front Matter のすぐ後ろの空行を指すコメントまで消さないためである。閉じた折りたたみの中の段落の 2 行目以降を指すものも前の見えている行に出るが、黙って消えるよりよい。

**目印と番号の対応**（FR-028。Go の付け方は IMP-129）

| 目印の要素 | 番号を置く位置 |
| --- | --- |
| 段落・見出し・リストの項目・Alert・水平線（鍵の合う `data-line` を持つ要素） | その要素の先頭の行（下の「縦の位置」）。**見えるものの無い段落（`<a name="x"></a>` だけの行）は、すぐ後ろのブロックの先頭の行**（間に別の行の目印があってもよい。リストの項目の先頭がその形のときも同じ。表と生 HTML のコードは 4.295.0。[BUG-220](../bugs/2026-12-30-bug-220-wrapped-table-line-number.md)。見出し・Alert・水平線・リスト・図・数式などは 4.296.0。[BUG-221](../bugs/2026-12-30-bug-221-heading-line-number-after-anchor.md)。下の行の「中身の無い `a`・`span`・`p`」と同じ関数で決める。その場所で測ると、後ろのブロックの番号と 8〜11px ずれて重なる）。**すぐ後ろが、各行に番号の出る器（囲みのコードと、原文の見えている図）なら、番号を出さない**（4.315.0。下の「番号を出さない目印」。4.314.0 までは、その場所で測って両方を出していた）。**Alert は見出し（アイコンと `Note` の行）の高さに `> [!NOTE]` の行**（FR-028 の表に 4.117.0 で書き足した。利用者の判断）。**リストの項目（`li`）の先頭が、描いた図か数式のブロックなら、その上端**（4.286.0。[BUG-211](../bugs/2026-12-30-bug-211-list-item-math-diagram-line-number.md)。先頭は、下の行の「最初の子をたどる」のと同じ関数で探す。入れ子の項目・引用・`div` の中も含む。項目の 1 行目で測ると、中身の 1 行目の番号と約 3px の差で重なって読めなかった。脚注の定義も同じ）。**先頭が、各行に番号の出る器なら、番号を出さない**（4.315.0。同じ） |
| 表の見出しの行（**`thead` に付く**）と本文の各行（`tr`） | 見出しは `thead` の中の `tr` の 1 行目、本文はその `tr` の 1 行目（Front Matter の表の一番外の行も `tr`。**値のセルが入れ子の表から始まる行は、その表の最初のセルの 1 行目**。最初のセルの中も表なら、その中へ進む。`linehead.js` の `nestedCell`。4.337.0。[BUG-246](../bugs/2027-01-01-bug-246-nested-front-matter-line-number.md)）。**Go は見出しの行の目印を `thead` に付ける**（goldmark v1.8.5 の見出しの行の描画器が `tr` に属性を書かない。IMP-129。4.116.0） |
| 生 HTML のブロックの前の `span.line-mark` | **すぐ後ろの要素の先頭**（**中身が注釈だけのブロックには、Go が目印を付けない**。IMP-129。4.171.0）。ただし、後ろの要素が鍵の合う自分の目印を持つなら番号を出さない（その要素の番号を使う）、後ろが文字（テキストノード）なら目印そのものの位置に置く、後ろに何も無ければ出さない（IMP-129 と同じ規則。4.116.0）。**後ろの最初のノードを探すとき、ほかの `span.line-mark` と空白だけの文字は飛ばす**（生 HTML の表の中の目印は、ブラウザの HTML パーサで `<table>` の前へ移されうる。IMP-129。空白は 4.125.0 で書き足した——HTML のブロックの間の改行が文字のノードとして残る）。後ろの要素が表（`<table>`）なら最初のセルの 1 行目で測る（4.125.0。表の上の枠と余白の分だけ番号が上にずれた）。**後ろの要素が、画面の側が生 HTML の `<pre>` を包んだ器（`.raw-code`・`.raw-pre`。IMP-221, IMP-220 の手順 5）なら、中の `<pre>` で測る**（4.264.0。[BUG-192](../bugs/2026-12-29-bug-192-list-marker-before-code-block.md)。器の上端で測ると、番号とコメントの●が、上の余白の分（約 13px）だけコードの 1 行目より上に出る。`.raw-code` は 4.230.0 からそうなっていた。配布物には入っていない）。**後ろの要素の先頭が、鍵の合う自分の目印を持つブロック（見出し・コードブロック・表の見出しの行など）なら、そのブロックの先頭の番号の位置で測る**（**先頭がコード——生 HTML の `<pre lang>` の器（`.code-block`）か生の `<pre>`——でも、HTML で書いた見出し（`h1`〜`h6`。4.296.0。[BUG-221](../bugs/2026-12-30-bug-221-heading-line-number-after-anchor.md)。自分の行の目印を持たないので、包みの 1 行目で測ると、行の高さと上の余白の違いの分だけずれる）でも同じ**。後ろの要素そのものがコードのときも含む。4.285.0。[BUG-210](../bugs/2026-12-30-bug-210-pre-lang-line-number.md)。`<pre lang>` の器は、鍵は合うが行の目印を持たないので、器や包みの上端で測ると、番号とコメントの●が、余白の分（12〜16px）だけ 1 行目より上に出る。画面の側が付ける器は中の `<pre>` まで進む。描いた図は図の上端、原文の行の無い空のコードは今までどおり）——最初の子を、空白だけの文字とほかの `span.line-mark` を飛ばしてたどり、先頭が文字になったら（要素の 1 行目がその文字の行）たどるのをやめる。**たどる途中で表に着いたら、その表の最初のセルの中もたどり、何も無ければ最初のセルの 1 行目で測る**（4.295.0。[BUG-220](../bugs/2026-12-30-bug-220-wrapped-table-line-number.md)。HTML で書いた表は自分の行の目印を持たないので、包みの上端で測ると、セルの余白の分（約 7px）だけ上に出て、包みの後に空行を置いた形では 2 つの番号が重なった）。**中身の無い `a`・`span`・`p`（空白だけのものも。`<p><table>` からブラウザが作る空の `p` を含む）は飛ばし、すぐ後ろのブロックの 1 行目で測る**（同じ版で表と生 HTML のコードを、4.296.0 でほかのブロックを。**各行に番号の出る器が後ろのときは、番号を出さない**。4.315.0）。**先頭が囲みのコードか、コードブロックから始まる項目のときも、番号を出さない**（4.315.0。下の「番号を出さない目印」。4.314.0 までは、囲みのコードの 1 行目の高さに生 HTML の行の番号を出し、1 行目の番号が隠れていた）。**読み込みに失敗した画像の枠（`span.img-broken`。IMP-226）は、空でも中身に数える**（4.296.0。数えないと、代替テキストの無い画像の行の番号が、後ろの見出しへ移る）。同じ高さになり、小さいほう（生 HTML の行）だけが出る（UI-056。4.125.0。P42 の独立したレビュー。`<div align="center">` で包んだ `# Title` は、`div` の 1 行目の高さで測ると見出しの行の高さと 7px ずれ、2 つの番号が重なって読めなかった。README によくある形） |
| コードブロックの器（`.code-block`） | 中の `pre` の `span.line` の i 番目（0 起点）に「器の行 ＋ i」（各行。囲いの行は画面に無い）。**中の空行にも出す**（FR-028。4.116.0。利用者の判断。空行も `span.line` 1 つに包まれている） |
| 図の器（`.code-block`。Mermaid・PlantUML・WaveDrom） | **描いた図が見えている間は、図の上端に器の行（中身の 1 行目）だけ**。原文が見えている間（描き終えるまで出している原文・描けなかった図・描かなかった図・**`GitHub view` でコードのまま見せている PlantUML と WaveDrom**（4.131.0））は、原文の `span.line` で各行（コードブロックと同じ） |
| 数式のブロック（`.math-block`） | 要素の上端に 1 つ（中身の 1 行目）。**`GitHub view` で文字のまま出している間（`data-as-text`）は、段落と同じく、文字の 1 行目の高さに置く**（4.220.0。BUG-159） |
| Front Matter の器（`.front-matter`） | 表の状態では表の行（上の `tr`）。原文の状態（と、表の状態で読めずに原文を出しているとき）は、原文の `span.line` の i 番目に「器の行（1）＋ i」（区切りの行を含む各行）。**`GitHub view` の間、別名を使った YAML は原文の各行、TOML の本文には出さない**（FR-028） |

- **番号を出さない目印**（4.315.0。[BUG-231](../bugs/2026-12-31-bug-231-line-number-before-code.md)）: `linehead.js` の `headOf` は、先頭が各行に番号の出る器である項目と、その器の前の中身の無い要素と、その器を先頭に包んだ要素では、器の 1 行目の位置に、その行の番号を `codeLine` として添えて返す。`linerows.js` は、`codeLine` のある位置を、番号の一覧（`onRows` に渡すもの）に入れず、`rowOfLine` でだけ使う。**位置そのものを「無し」にしない**——その行に付けたコメントの●が、前のブロックへ移ってしまう。生 HTML の `<pre lang>` は、鍵は合うが行の目印を持たず、番号が 1 つしか出ないので、当てはまらない（番号を出す）。**原文が見えているかで決まる**ので、図から始まる項目の番号は、描き終えるまでは出ず、描いた図に替わると図の上端に出る。コードの編集欄を開いている間は、コードの行が見えないので、項目の行の番号が元の高さに出る。
- **各行の番号を「器の行 ＋ i」で求めるのは、Go が 1 行を `span.line` 1 つで包んだものだけ**である（言語のあるコードブロックは chroma が、言語の無いコードブロックと図の原文は Go が同じ形で包む。利用者の判断。IMP-115, IMP-129）。
- **鍵の合う目印だけを使う**（`refs.js` の `lineOf`。0 なら使わない。IMP-260）。生 HTML で書いた `data-line` は無視する（NFR-030）。**`data-line` の値をこのモジュールで読まない。**

**見えているか**（FR-028）

- **隠れた要素の番号は出さない。ただし大きさや `offsetParent` で見分けない**（BUG-004 と同じ教訓）。W1（Chromium）は閉じた `<details>` の中身を `content-visibility` で隠し、中の要素が大きさと位置を返す（実現性検討の試作で、閉じた折りたたみの中の番号が後ろの見出しの上に重なった）。**`element.checkVisibility()` が偽のもの**（`hidden` と `display: none` の中。隠した Front Matter の表と原文、描き終えて隠した原文、描いている途中で隠した器）と、**閉じた `<details>` の中のもの（その `<summary>` の中を除く）**を除く。`checkVisibility` の無いエンジンでも、後半の判定だけで閉じた折りたたみは除ける。
- **開いている編集欄のブロックの番号は出さない**（FR-028）: `.is-code-editing` の器の中と、`.is-cell-editing` のセルを持つ表の中（`table:has(.is-cell-editing)`）。編集欄の開閉で置き直す（IMP-264 が頼む）。

**置き方**（Claude の案。FR-028 の「見えている範囲だけに番号を置くなどして避ける」。NFR-012）

- **見えている範囲の目印にだけ番号を置き、番号の要素は作り直さずに使い回す**。目印が 9,000 個ある文書で全件を置き直すと、実機の Linux で 1 回あたり約 2 秒止まった（実現性検討の試作）。
- **`IntersectionObserver`**（root は `#viewer`、`rootMargin` は上下に 1 画面ずつ（`100% 0px`））で目印の要素を見張り、見えている範囲に入っている要素の集合を持つ。コードブロックと図の器は器そのものを見張り、置くときにその中の `span.line` のうち見えている範囲の行だけを読む（行は上から順に並ぶので、範囲の端は二分探索で求めてよい）。生 HTML の目印は、すぐ後ろの要素を見張る。
- **置く処理は `requestAnimationFrame` で 1 フレームに 1 回にまとめ**、位置をまとめて読んでから（`getBoundingClientRect`）番号の要素へまとめて書く（読みと書きを交互にしない）。番号の要素（`#linenumbers` の子。`textContent` で番号を入れる）は、足りなければ作り、余れば `hidden` にして残す。
- **縦の位置**: `#viewer` の内容の座標（要素の `getBoundingClientRect().top` − `#viewer` の上端 ＋ `scrollTop`）で、**番号の行箱の中央を、本文の行の行箱の中央にそろえる**（UI-056）。文字を持つ要素は「要素の上端 ＋ 上の枠と余白 ＋ 行の高さ（`getComputedStyle` の `line-height`。`normal` なら文字の大きさの 1.2 倍）の半分」を中央とする（`tr` と `thead` は最初のセルで測る）。`span.line` はその矩形の中央とする。描いた図と数式のブロックは要素の上端に番号の上端をそろえ、水平線は要素の中央にそろえる（Claude の案）。位置は CSS カスタムプロパティ（`--line-top`）で渡す（`style.top` を書かない。DSP-130）。
- **1 つの行に 2 つ以上の位置があれば、いちばん内側のブロック（文書の順で最も後ろ）のものだけを残す**（UI-056。4.275.0。[BUG-201](../bugs/2026-12-30-bug-201-duplicate-line-number.md)。`linerows.js` の `innermost`。行番号とコメントペインの両方に効く）。`- # 見出し` では、`li` と `h1` が同じ行の目印を持ち、1 行目の高さが違う。**高さで選ばない**——水平線から始まる項目は、内側（線）のほうが上にある。
- **同じ高さ（1px 以内）に 2 つ来たら、小さいほうを出す**（UI-056。リストの項目とその中の別の行のブロックなど）。
- **置き直す契機**（FR-028）: 本文の大きさの変化（`#markdown` の `ResizeObserver`。図の描き終わり・画像の読み込み・折りたたみの開閉・ウィンドウとペインの幅・表示倍率）、目印が見えている範囲に出入りしたとき（`IntersectionObserver`）、そして**大きさが変わらずに中が動くもの**——表の並べ替え（IMP-229）・テーマの切り替えでの図の描き直し（IMP-243）・Front Matter の切り替え（IMP-268）・編集欄の開閉（IMP-264）・`GitHub view` の切り替え（IMP-269。4.131.0）——は、それぞれの終わりに `requestLineNumbers()` を呼ぶ。**本文のスクロールでは、原則として測り直さない**（番号は `#viewer` の中にあり本文と一緒に動く。新しく見えた目印は `IntersectionObserver` で受ける）。
- **例外: 見えている範囲（上下の 1 画面を含む）からはみ出す原文（コードブロック・図の原文・Front Matter の原文）が範囲にかかっている間は、スクロールでも置き直す**（`#viewer` の `scroll` で `requestLineNumbers()`。置くときに、範囲にかかる器の原文の先頭の行か末尾の行が範囲の外にあれば、この状態にする。4.125.0。P42 の独立したレビュー）。器そのものは範囲に入ったままなので `IntersectionObserver` は知らせず、置いた時点の範囲の行にしか番号が無い——数画面より長いコードブロックの中を 1 画面ずつ下げると、4 画面目から見えている行すべてに番号が無かった。原文の各行を見張る案は、見張る要素が数万に増えるため採らなかった。置き直し 1 回は、5,000 行のコードブロックの中のスクロールで最大 2.6 ms（W1 の Edge 158 のヘッドレス。P42）。
- **`prepareLineNumbers(doc)`**（IMP-220 の手順 0c。4.125.0）: 前の見張りを外し、列を出すかを決めて列と `has-line-numbers` を切り替え、桁を入れ直し、桁か倍率が変わっていれば列の幅を測る。**本文を差し替える前に呼ぶ**（IMP-220 の手順 0c の理由）。
- **`attachLineNumbers(root)`**（IMP-220 の手順 10a）: 列を出しているなら、`root` の中の鍵の合う目印を集めて見張り、置き直しを頼む。**切り替え（`toggleLineNumbers`）は、本文を差し替えないので、両方を続けて行う。**
- **実装の初めに測る**: 目印 9,000 個の文書（`testdata/showcase.md` と、`docs/` の利用者向け 5 文書（`usage.md`・`markdown.md`・`settings.md`・`troubleshooting.md`・`showcase.md`）をつないだものを 6 回繰り返したもの。実現性検討の試作と同じ。4.125.0 で書き方を直した——`testdata/showcase.md` だけを 6 回つないでも目印は約 770 個にしかならない）で、スクロール・幅の変更・図の描き終わりの置き直しが 1 フレーム（16 ms）程度に収まることを、実機の Linux か CI のランナー（WebKitGTK）で測る（FR-028。試作は全件を置いて測った）。収まらなければ、`IntersectionObserver` の代わりに目印の位置の二分探索を試し、それでも収まらなければ利用者に伺う（Claude の案）。
- **番号は押せず、選べず、読み上げない**（FR-028, UI-056）: 列は `aria-hidden="true"`、`pointer-events: none`、`user-select: none`（DSP-130）。`pointer-events: none` なので、列の上の押下と右クリックは本文ペイン（`#viewer`）に届く（本文の左の余白と同じ。IMP-249 の場所の表の 4）。マウスを乗せても何も出さない。`#markdown` の外にあるので、検索（IMP-241）・全選択（IMP-249 の `Select all` は `#markdown` を選ぶ）・コピーの対象にならない。

**見ていた位置を保つ**（FR-028, FR-029 の SHOULD と、FR-072・FR-081 の決まり。Claude の案）

- `keepReadingPosition(change)`: `change()` の前に、`#markdown` の直下の要素のうち（Front Matter の器を除く）、下端が本文ペインの上端より下にあるいちばん上のものと、その上端の本文ペインの上端からのずれを控える。`change()` の後に同じずれになるよう `#viewer.scrollTop` を足し引きする。**Front Matter の器を除くのは**、Front Matter の切り替えで器そのものの高さが変わるためである（器より下の本文を動かさない）。
  - **4.131.0 で、基準をより内側に取る**（`GitHub view` では行の高さが変わり、長いリストの途中を読んでいると、リストの上端を保つだけではずれる）: 見つけた要素から、上端にかかっている子のブロック（`li`・`p`・引用の中のブロックなど）を順にたどり、いちばん内側のものを基準にする。**表・コードブロック・図のブロック・画像の器の中には入らない**（行の並びと中身が入れ替わる）。**上端が 2 つのブロックの間の余白にあるときは、後ろのブロックを基準にする。前に文字しか無ければ（入れ子のリストを持つ項目の、初めの文字の行）、その項目のままとする**（4.142.0）。
  - **書く `scrollTop` は整数に丸める**（4.142.0）。WebKitGTK は端数を切り捨てるため、そのままでは、倍率を続けて変えるたびに同じ向きへずれていく（L1 で、10 段上げて 10 段戻すと 8px ずれた）。
  - **`change` が `Promise` を返したら、それが終わるまで、`#markdown` の大きさが変わるたびに同じずれへ戻す**（`ResizeObserver`。図の描き直しは後から終わり、上にある図の高さが変わる）。**その間に利用者がスクロールしたら（自分が書いた `scrollTop` と違う値になったら）やめる。**
  - **`proportional` が真（表示倍率）で、基準の要素の上端が本文ペインの上端より上にあるとき（ブロックの途中を読んでいるとき）は、ずれの px ではなく、要素の高さに対する割合を保つ**（FR-081。4.132.0）。倍率ではブロックの中身も一緒に拡大されるため、px のずれに戻すと、長いコードブロックの途中では読んでいた行が大きく動く（200 行目で 110 % にすると約 400px）。倍率に追随しない図と画像（DSP-021）は高さが変わらないので、割合でも同じ所になる。ほかの切り替えでは、要素の中身の高さがほとんど変わらないので px のままとする。**段落は倍率で折り返しが変わるため、割合を保っても、読んでいた語は前後する**（4.152.0。利用者の判断で受け入れる）——W1 で、高さ 2,150px の段落の真ん中の語を上端に置いて 300 % にすると、本文ペインの上端の段落の中の割合は 0.524 のまま保てるが、語の割合が 0.525 から 0.530 に変わり、語は約 122px（行の高さ 76.8px の 1.6 行）動いた。行番号を出していると番号の列の幅も変わり、2.5 行ほど動く。110 %・150 % では 0〜23px。**語（文字の位置）を基準に合わせる方式は採らない。** **スクロールが本文の下端に当たって同じ高さに置けないときは、下端までとする**（文書の末尾の近くで倍率を下げたとき。どの方式でも保てない。4.152.0）。
- ペインの開閉の位置の保ち方（IMP-240 の相対位置）とは別に持つ（**図を描き終えるのを待って位置を保っている間だけは、ペインの操作もこちらを通す**。4.196.0）。
- **本文ペインが文書の先頭にある（`scrollTop` が 0）ときは、先頭のまま保つ**（Front Matter を出したときに、出した表が上へ押し出されて見えなくならないように。4.116.0）。
- **この保ち方（`#markdown` の直下の要素のうち Front Matter の器を除いたものから、いちばん内側のブロックまでたどる）を正とする**（DSP-311 の見え方もこれに合わせる）。行番号・Front Matter・`GitHub view`・表示倍率のどの切り替えでも同じ関数を使い、基準の取り方を分けない（戻し方だけ、表示倍率では上の割合を使う）。

**4.186.0 で変えたもの**

- **`--line-col-width` は `#viewer` ではなく、`#markdown-frame` と `#linenumbers` に書き、`inherits: false` とする**（[BUG-121](../bugs/2026-12-26-bug-121-first-resize-style-recalc.md)。IMP-246, DSP-130）。`#viewer` に書くと、本文の全体の体裁が計算し直される。**`#markdown` にも書かない**（4.329.0。[BUG-240](../bugs/2027-01-01-bug-240-comment-pane-slow-after-svg-webkitgtk.md)。WebKitGTK で、同じことが起きる。IMP-202）。
- **`readpos.js` に、決めた位置を保つ関数を足す**（[BUG-124](../bugs/2026-12-26-bug-124-scroll-position-diagrams.md)。IMP-220 の「描き終えるまで保つ」。4.192.0 で、1 つの `holdPosition` としていたものを、上の一覧の 5 つに分けた——終わりを知っているのは手順 8、位置を決めるのは手順 9 と本文のリンクで、呼ぶ所が違うため）。`moveTo` に渡すのは、上端に保つ要素か、当て直す `scrollTop` のどちらか 1 つとする。当て直しと、利用者のスクロールの見分け方と、終わり方は、`keepReadingPosition` と同じ 1 つの関数（`stay`）が受け持つ。**保つものは同時に 1 つだけ**で、後から始めたほうが引き継ぐ。
- **当て直す値（`{ scrollTop }`）を保っている間に、本文の高さの変わる操作（倍率・行番号・コメントペイン・ペインの幅・Front Matter・`GitHub view`・テーマ）が来たら、値を、操作の後の本文での値に写しながら保つ**（4.196.0）。控えた値は、操作の前の本文で描き終えたときのものなので、そのまま当てると違う所になる（倍率を 1 段変えただけで、検査の文書で 5,840px ずれた）。描いていない図の高さはまだ分からないので、1 度に写せない。
  - 操作の直前と直後に、`#markdown` の直下の要素ごとの長さ（その上端から、次の上端まで）を控える。図を描き終えるたびに、上から数え直して、値の指す要素と、その中の割合を求め、いまの本文での位置に直す。
  - 操作の前の長さは、操作の後に変わっていない要素では控えたもの、**描いた図と画像では、いまの長さ**（倍率にも書体にも追随しない。DSP-021）、そのほか（数式など）では、本文と同じ割合で変わったものとする。
  - 続けて操作が来たら、写し方を重ねる。要素の数が変わったら（ふつうは起きない）、写さずに値を当てる。
  - **操作の前の長さは、操作を行う前に求める**——テーマなどの切り替えは、描いた図を原文へ戻すので、後では図かどうかを見分けられない。
  - **`GitHub view` の切り替えだけは、ぴったりにはならない**——図の見た目が変わり（Mermaid）、描かなくなる（PlantUML・WaveDrom）ので、操作の前の高さが分からない。検査の文書では、Mermaid の図だけのもので 357px、PlantUML の図の多いもので約 3,100px ずれた。描き終えてから切り替えれば、ずれない。**本文の幅より広い図のある文書でのペインの開閉と幅の変更**も、描いていなかった図が縮む分だけずれる（検査の文書で 78px）。
- **コメントペインの高さも見張り、文書を替えるときと隠すときに消す**（4.196.0。IMP-280）。前の本文の高さが残っていると、出したときに本文が実物より長くなり、すぐに縮んで、位置が下端で切り詰められる。L1 で、それを利用者のスクロールと取り違えて、保つのをやめることがあった。
- **検索やコメントで移ったとき（`holdHere`）に保つのは、渡された要素そのものではなく、途中で消えないブロックとする**（4.196.0）: 図とコードのブロック（`.code-block`）、無ければ行の目印を持つ要素、無ければ `<mark>` の親。検索のハイライトは検索を閉じると、図の原文は図が描けると、本文から無くなる。無くなった要素を保っていると、合わせ直さないまま、エンジンの働きだけが止まり、図が描けるたびに画面が飛ぶ。長い原文の途中を見ていて、図に替わって短くなり、保った高さではそのブロックが本文ペインの上へ出てしまうときは、ブロックの上端を見せる。
- **表の中のものを保っている間に、並べ替えるか、表の拡大画面を開くときは、表そのものに替える**（`holdTable`。4.196.0）。並べ替えると行と一緒に動き、拡大画面を開くと本文から出ていくので、それを追いかけてしまう。拡大画面へ移している間の表の高さは、本文に残した器（`.expand-placeholder`）で見る。
- **行き先の要素が本文から無くなったら、保つのをやめる**（生 HTML の要素が差し替わったときなど。4.196.0）。
- **下端での切り詰めと、利用者のスクロールの見分け方**（4.196.0）: 位置が、自分の書いた値より**下**なら、利用者が動かした。**上**で、いま下端に居れば、切り詰め。上で、下端に居ないときは、**動かせる範囲（`scrollHeight - clientHeight`）が、値を書いたときから変わっていて、保ち始めてから利用者の操作（`wheel`・`keydown`・`pointerdown`）が 1 つも無ければ、切り詰め**とみなし、合わせ直す。ほかは利用者が動かした。
  - 図を差し替える途中では、本文が一瞬短くなって下端で切り詰められ、`ResizeObserver` の知らせが届く前にまた伸びることがある。下端に居るかだけで見分けると、利用者のスクロールと取り違え、下の方を読んでいて離れて戻ったときに、読んでいた所より上に戻った（W1 の実行ファイルで 492px）。
- **戻る・進むでは、保っていた高さまでは戻らない**（控えるのは、値か、上端に保つ見出しの名前だけ。検索やコメントで移った直後に離れたときは、その見出しが上端に来るか、描きかけの本文での値になる）。
- **`--line-col-width` も、値が変わらなければ書かない**（4.192.0。IMP-246 の「値が変わらなければ書かない」と同じ）。
- 表の拡大画面のボタンの器（`.table-actions`。IMP-259）は、生 HTML のブロックの前の目印から後ろの要素を探すとき（`markTarget`）に、空白だけの文字と同じく飛ばす。
- 表の拡大画面を開いている間（IMP-259）は、位置を求め直さない。

### IMP-268: Front Matter の切り替え **MUST**

FR-029 / UI-057 / MD-073 / DSP-131 を実装する（4.116.0）。配置は `js/frontmatter.js`。表と原文は Go が両方を組み立てて出す（IMP-125。AR-031。**フロントエンドは YAML / TOML を解かない**）。ここは、どちらを見せるかを `hidden` で切り替えるだけとする。

```js
// js/frontmatter.js — import の制約は IMP-200
export function initFrontMatter(deps)    // { closeSearch, focusViewer }。#btn-frontmatter の aria-pressed とツールチップを state.frontMatter に合わせる（IMP-211）
export function toggleFrontMatter()      // ボタンと Ctrl+Shift+F の共通の入口（IMP-244）。hidden → table → source → hidden
export function applyFrontMatter(root)   // IMP-220 の手順 1b。root の Front Matter の器へ state.frontMatter を当てる
```

**器**（Go の出力。IMP-125）

```html
<div class="front-matter" data-ref="<鍵>:frontmatter" data-format="yaml|toml" data-line="<鍵>:1" data-error="<行>" data-problem="<原因の語>" data-alias="1" data-escape="<行>:<桁>" data-tail="<空行の数>">
  <div class="front-matter-table">…一番外の縦の表…</div>                      <!-- 読めないとき・中身が無いときは無い -->
  <div class="front-matter-source"><pre class="chroma"><code>…</code></pre></div>
  <div class="front-matter-body">…原文を本文として描いたもの…</div>          <!-- TOML だけ（4.160.0） -->
</div>
<!-- data-error は読めないときだけ付く。行が分からなければ空文字。data-problem は YAML として読めないものだけ（4.282.0）。data-alias は別名を使った YAML だけ（4.160.0）。data-escape は二重引用符の中に \' のある YAML だけ（4.259.0）。data-tail は GitHub がエラーと原文で出す YAML で、後ろの空行が 2 行以上のものだけ（4.273.0） -->
```

- **切り替えるのは `refs.js` の `ownFrontMatter(root)` が返す器（鍵の合うもの）だけ**（FR-029, NFR-030）。生 HTML で同じ形を書いても、鍵が合わないので触らない（書き手が書いたとおりに見える）。
- **当て方**（`applyFrontMatter`）:

| `state.frontMatter` | 器 | 表 | 理由の行 | 原文 |
| --- | --- | --- | --- | --- |
| `hidden` | `hidden` | — | — | — |
| `table`（読めた） | 見せる | 見せる | 無し | `hidden` |
| `table`（読めない。`data-error` がある） | 見せる | （無い） | **見せる** | **見せる**（UI-057。行番号は原文の各行。FR-028） |
| `table`（中身が無い TOML と空の対応表。表も `data-error` も無い） | `hidden`（MD-073 の「表の状態でも何も出さない」） | — | — | — |
| `source` | 見せる | `hidden` | `hidden` | 見せる |

  - **`state.gitHubView` が真の間は、`state.frontMatter` の値に関わらず `table` の行を当てる**（FR-029, FR-072。4.131.0。**GitHub が断る YAML と TOML を除く。下の「`GitHub view` の間の 2 つ」**。4.160.0）。当てる値は 1 つの関数（`effectiveFrontMatter()`）で決め、`applyFrontMatter` だけが使う。`state.frontMatter` は書き換えない。
  - **理由の行**（`p.front-matter-error`）は、要るときにこのモジュールが作って原文の前に置き、`textContent` に `S.fmErrorYaml(行)` / `S.fmErrorToml(行)` を入れる（`data-format` で選ぶ。`data-error` が空なら行を付けない文言。UI-057）。**文言は Go が書かない**（IMP-290 の一元定義。IMP-125）。
  - `hidden` を付け外しするのは、器・表・理由の行・GitHub の文言の理由の行（`div.front-matter-alias`）・原文・**TOML の本文の部分**の 6 つだけとし（後の 2 つを足したのは 4.160.0。本項へは 4.171.0 で書いた）、中の要素に触れない。**TOML の本文の部分（`div.front-matter-body`）は、`GitHub view` の間だけ見せ、既定の表示ではどの状態でも隠す**——Go は `hidden` を付けずに出すので、隠し忘れると表と一緒に見える。**非表示では器そのものに `hidden` を付ける**（中の表と原文だけでなく。DSP-131 が、隠した器を本文の先頭の余白の判定から除く）。
  - **隠す部分の中にフォーカスがあれば、隠す前に `deps.focusViewer()` で本文ペインへ移す**（隠した要素にフォーカスが残ると `body` へ落ち、`Tab` の起点と `PageUp` / `PageDown` が失われる。IMP-202。4.116.0）。
- **切り替え**（`toggleFrontMatter()`）: `state.frontMatter` を次へ進め、`#btn-frontmatter` の `aria-pressed`（`hidden` 以外で真）とツールチップ（`S.tipFrontMatterHidden` / `S.tipFrontMatterTable` / `S.tipFrontMatterSource`。`toolbar.js` の `setTip`。IMP-247）を書き換え、`saveConfig()`（IMP-210）を呼ぶ。表示中の文書に鍵の合う Front Matter の器（`ownFrontMatter($('markdown'))`）があれば、`deps.closeSearch()`（**検索の状態のリセット**。FR-029, FR-080）の後に `keepReadingPosition(() => applyFrontMatter($('markdown')))`（IMP-267）で当て直し、`requestLineNumbers()` を呼ぶ。**器が無ければ検索を閉じない**（本文の文字は変わらない。4.125.0。P42 の独立したレビュー——4.116.0 は「表示中の文書があれば」閉じると書いており、FR-029 の「設定だけが切り替わる」と食い違っていた）。**本文を挿し直さない**（文書の切り替えでも同じ文書の再描画でもない。FR-029）——編集モード・開いている編集欄・表の並べ替え・原寸表示・開いた折りたたみは、触らないので保たれる。**文書が無いとき・Markdown 以外のとき・Front Matter が無いときも押せ、設定だけが切り替わる**（FR-029）。いつも `true` を返す。
- **編集と並べ替えの対象にならない**（FR-029, FR-130, FR-142, FR-145, FR-146）: 表には `table` / `cell` の目印が無く（IMP-125）、原文は `.code-block` ではなく、どちらにも `text` の目印が無い。並べ替え（IMP-229）・セルの編集欄（IMP-262）・コードブロックの編集欄とコピー（IMP-264, IMP-221）・修飾（IMP-265）のどれも拾わない。**このモジュールで改めて除く処理は持たない**——拾われないことは目印の照合（IMP-260）による。
- **検索**: 見えている表と原文は探し、隠した部分は探さない（IMP-241 の `hidden` の除外）。理由の行は UI の文言として外す（IMP-241）。
- アウトライン（IMP-224）には出ない（Go の見出しの一覧に入らない。FR-029）。
- 多重起動: 自分のウィンドウだけに効く（設定は後勝ち。UI-115）。

**`GitHub view` の間の 2 つ**（4.160.0。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)。MD-073）: 器に `data-alias` があれば（別名を使った YAML。**`data-error` があっても**——表を組めない別名。4.161.0）、表と読めない理由の行の代わりに、GitHub と同じ文言の理由の行（`div.front-matter-alias`。文言は `strings.js` の `fmGitHubAlias`。`Error in user YAML: Alias parsing is not enabled.`）と原文（コピーボタン付き。IMP-221）を見せる。`data-format` が `toml` なら、表と原文の代わりに本文の部分（`div.front-matter-body`。IMP-125）だけを見せる。**読めない TOML でも本文の部分を見せる**（GitHub は TOML を読まない）。別名の理由の行は検索の対象にしない（IMP-241 の除外。理由の行と同じ扱い）。**`data-escape` があるときも同じに扱う**（4.259.0。[BUG-187](../bugs/2026-12-29-bug-187-yaml-quote-escape.md)。2 つをまとめて `isRejectedByGitHub` で見る）——違うのは文言だけで、`fmGitHubEscape(行, 桁)`（`Error in user YAML: (<unknown>): found unknown escape character while parsing a quoted scalar at line … column …`）を使う。両方あれば、こちらを出す。**`data-problem`（読めない YAML。4.282.0。[BUG-207](../bugs/2026-12-30-bug-207-front-matter-yaml-error-look.md)）も同じに扱い**、文は `fmGitHubProblem(原因の語)`（`Error in user YAML: ` と原因の語）とする。`data-problem` の無い `data-error`（MarkView の上限）は、`GitHub view` でも `p.front-matter-error` のまま出す。既定の表示（設定による 3 つの見せ方）は変えない。**原文のコピーボタンは、既定の表示では CSS が隠す**（`components.css`）ため、`GitHub view` を切るときに中のフォーカスを移すのは IMP-269 の手順 2 である（4.161.0）。

**原文の後ろの空行**（4.273.0。[BUG-199](../bugs/2026-12-30-bug-199-front-matter-error-blank-lines.md)。MD-073）: 器に `data-tail` があれば、その数だけの改行を入れた `span.front-matter-tail` を、原文の `pre code` の末尾に 1 度だけ作り、**`GitHub view` の間だけ見せる**（`hidden` を付け外しする 7 つ目の要素）。末尾の改行 1 つは画面に出ないので、見える空の行は「数 − 1」行になる（GitHub と同じ）。**`span.line` にしない**——行番号（IMP-267）とコメントの●は `span.line` を原文の行として数えるので、同じ番号が本文の側と重なる。コピーする文字は `pre code` の文字から取るので（IMP-221）、手を入れなくても空行が入る。

### IMP-269: `GitHub view` の切り替え **MUST**

FR-072 / UI-027 / MD-003 / DSP-024 を実装する（4.131.0）。配置は `js/githubview.js`。**本文を挿し直さず、Go も呼ばない**（AR-031。設定の保存だけ）。

```js
// js/githubview.js — import の制約は IMP-200
export function initGitHubView(deps)      // { closeSearch, closePngPanel, isPngSaving, refuseIfEditing, updateFormatButtons, focusViewer, closeDiagramStyle, syncDiagramStyleButton }（後の 2 つは 4.169.0）。#app とボタンを state.gitHubView に合わせる（IMP-211）
export function toggleGitHubView()        // ボタンと Ctrl+Shift+G の共通の入口（IMP-244）
export function applySourceView(root)     // 描いた PlantUML と WaveDrom の図と原文の見せ方を、state.gitHubView と文書の種類に合わせる
```

**見た目の切り替え**

- `#app` に `data-view="github"` を付け外しする（`data-theme` と同じ形）。**CSS の上書きは `github.css` にまとめ**（DSP-024）、`#app[data-view="github"] .markdown-body.is-markdown …` の形で、**Markdown の文書の本文だけに当てる**——`#markdown` に、文書の種類が Markdown のときだけ `is-markdown` のクラスを付ける（IMP-220 の手順 1a。画像ファイルの `is-image-file` と同じく、判断は `doc.kind` で行う）。Mermaid ファイルに要るのは図の設定（IMP-231）だけで、CSS は当てない（図の枠の最低の高さも当てない。IMP-231 の 3, IMP-235）。
- **ボタンの状態**: `#btn-diagramstyle` の `disabled`（`deps.syncDiagramStyleButton()`。IMP-256。4.169.0）、`#btn-githubview` の `aria-pressed`、`#btn-frontmatter` の `disabled` と `aria-pressed`（入れている間は偽。ツールチップは `S.tipFrontMatterTable`）、文字色のボタン（`deps.updateFormatButtons()`）。

**切り替え**（`toggleGitHubView()`）

| # | 処理 |
| --- | --- |
| 1 | 編集欄が開いていれば `deps.refuseIfEditing()` で拒んで戻る（FR-140） |
| 2 | 文書が Markdown なら `deps.closeSearch()`（FR-080）。**保存の途中でなければ（`deps.isPngSaving()`）図の保存の枚を閉じる**（`deps.closePngPanel(false)`。テーマの切り替えと同じ。IMP-254）。**入れるときは図の見た目の枚も閉じる**（`deps.closeDiagramStyle(false)`。UI-028。4.169.0）。**入れるときに、これから隠す・淡色にする部品（並べ替えのボタン、PlantUML と WaveDrom の図のボタン、`#btn-frontmatter`、`#btn-color`、`#btn-diagramstyle`（4.169.0））にフォーカスがあれば、先に `deps.focusViewer()` で本文ペインへ移す**（隠した後ではフォーカスが `body` へ落ちる。BUG-036 と同じ形）。**切るときも、CSS が隠すコピーボタン（別名の原文の `.front-matter > .front-matter-source > .copy-btn`（IMP-268）と、生 HTML の `<pre><code>` の `.raw-code > .copy-btn`（IMP-221。4.230.0））にフォーカスがあれば同じく移す**（4.161.0。レビューの指摘。`hidden` で隠す部品は IMP-268 の `applyFrontMatter` が移す） |
| 3 | `state.gitHubView` を反転し、**`keepReadingPosition`（IMP-267）の中で** 4〜7 を行う（読んでいた所を動かさない。FR-072）。渡す関数は 7 の描き直しの `Promise` を返す——2 つの表示では図の高さが違い、描き終えるたびに下の本文が動くためである |
| 4 | `#app` の `data-view` とボタンの状態を合わせる。**属性を書き換える間だけトランジションを止める**（`util.js` の `withoutTransitions`。IMP-243 と同じ） |
| 5 | Markdown の文書なら、`applyFrontMatter`（IMP-268）・`applyGitHubLinks`（下記。4.163.0）・`applyGitHubMath`（下記。4.204.0）・`refreshItemMarkers`（下記。4.245.0）・`suspendSort`（IMP-229）・`applySourceView`（下記）を呼ぶ |
| 6 | 行番号とコメント（IMP-280。4.169.0）の置き直しを頼む（`requestLineNumbers()`。コメントペインの●も同じ知らせで置き直る。IMP-267。本文の書体と行の高さが変わり、番号の位置が動く）。**列の幅は測り直さない**——列は `#markdown` の外にあり、書体も倍率も変わらない（IMP-267, DSP-130） |
| 7 | 図の描き直しを起動する（待たない）: **Markdown の文書と Mermaid ファイルのときだけ、`lazy.js` の `switchDiagramView` を 1 回だけ呼ぶ**（IMP-230。**PlantUML・WaveDrom・画像のファイルと状態画面では呼ばない**——見せ方が変わらず、呼ぶと描画の世代が進み、描いている途中の図を捨てて描き直す。4.149.0。P55 の独立したレビュー）。Mermaid の図は新しい設定で描き直し（Mermaid ファイルでも）、切ったときは、まだ描いていない PlantUML と WaveDrom の図を描く。**`applyGitHubMath` が「まだ描いていない数式がある」と返したら、`drawMath`（IMP-232）も呼ぶ**（`GitHub view` の間に開いた文書。4.204.0）。**描き終えたら、行番号の置き直しをもう一度頼む**（テーマの切り替えと同じ。描き直しの間は高さを固定しているため、大きさの変化で気づけないことがある。IMP-243。4.132.0） |
| 8 | `saveConfig()`（IMP-210） |

- **文書が無い・状態画面・画像ファイルなどでも切り替えられる**（設定とボタンと `data-view` だけが変わる。FR-072）。
- **拡大画面・ダイアログの表示中は呼ばれない**（UI-090）。

**PlantUML と WaveDrom の見せ方**（`applySourceView`。FR-072）

- 描き終えた図は原文の `pre` が器（`.plantuml-rendered` / `.wavedrom-rendered`）に置き換わっている（IMP-233, IMP-234）。**入れるとき**は、器に `hidden` を付け、その前に原文の `pre` を作り直して置く（`puml.js` / `wave.js` が描き直しのときに原文を戻す関数と同じもの（`lazy.js` の `plantUMLSource` / `waveDromSource`）を使う。**原文の `pre` は `drawing.js` の `sourcePre(className, source)` が作り、行の包み（`span.line`）を Go の出力と同じ形で付ける**——行番号が各行の位置を読む。IMP-115, IMP-267。4.130.0 までの `puml.js` の関数は包みを付けていなかった）。**切るとき**は、作った `pre` を取り除いて器の `hidden` を外す。**その図を描いたときの見え方が今と違えば（入れている間にテーマを変えた）、器のほうを捨てて `pre` を残す**（手順 7 の描画が、まだ描いていない図として今のテーマで描く）。描いたときの見え方は器に `data-drawn-look` で持つ（`state.js` の `diagramLook()`。編集欄（IMP-264）と共用する。4.177.0 で `data-drawn-theme` から替えた）。
- 描けなかった図・拒んだ図（`.plantuml-error` / `.wavedrom-error`）は原文が見えているので、理由の行だけを隠す。
- **図の地と角丸の見た目（DSP-272 の「印の無い器を持つブロック」）は、`hidden` の器では外す**——`GitHub view` の間だけは、器が隠れていればコードブロックの見た目にする（DSP-024 で上書きする。編集欄を開いているときの規則（`hidden` で選ばない。IMP-233）は変えない）。
- 右上のボタン（原寸表示・拡大画面・PNG 保存）は出さず、コピーボタンと（編集モードの間の）編集のボタンだけを出す（**コピーボタンは GitHub と同じ置き方（DSP-024。4.160.0）、編集のボタンは既定の表示と同じ見え方**。UI-027）。原寸表示の状態は捨てず、切ると戻る（IMP-228）。
- **`renderDocument` からは呼ばない。** `GitHub view` の間に文書を描くときは、手順 8 の描画が PlantUML と WaveDrom を飛ばす（IMP-230）ため、原文の `pre` がそのまま見えている。

**裸の URL のリンクの範囲**（`js/githublinks.js` の `applyGitHubLinks(root)`。MD-003, IMP-138。4.163.0。[BUG-093](../bugs/2026-12-19-bug-093-bare-url-autolink.md)）

- Go は、GitHub のほうが広い範囲をリンクにする所だけを `span[data-link-github]` で囲んでいる（IMP-120）。**入れるとき**は、`a` を 1 つ作り、`href` と `data-link` に GitHub の範囲の値を入れ、`span` の中身をすべてその中へ移す。**切るとき**は元へ戻す。
- **中の `a` は、入れている間だけ `span` に替えておく**（`a` の中に `a` を置かない。クリックと右クリックが内側の URL を拾う）。**要素は作り直さずに動かす。** 切った後の HTML は、入れる前と 1 文字も違わない。
- `href` は、`www.` に `http://` を足し、ASCII でない文字を `%` で書く（GitHub と同じ）。`Copy link address`（FR-063）は書かれたとおりの文字列を渡す。
- **鍵の合う `span` だけを触る**（`refs.js` の `ownGitHubLink`。NFR-030）。
- **範囲の中にフォーカスがあれば、切り替えの前に本文ペインへ移す**（手順 2）。要素を動かすとフォーカスが外れるためである（IMP-202）。

**文字だけで出すリンク**（同じ `applyGitHubLinks(root)`。MD-070, MD-003, IMP-120。4.250.0。[BUG-178](../bugs/2026-12-29-bug-178-colon-in-link-target.md)）

- **鍵の合う `a[data-no-link-github]`（`refs.js` の `isOwnNoLink`）を、入れるときに文字だけにする**: 属性をすべて控え、`href` と `data-link` を外す。`id` も `name` も無ければ `title` も外す（GitHub は `a` ごと外す）。**要素は残す**——中の画像の配線・見える文字の数え方（IMP-266）・コメントの控え（IMP-281）が、どちらの表示でも変わらない。
- 見た目は、行き先の無い `a` の体裁（DSP-121）がそのまま当たる。クリック（IMP-223）と右クリックメニュー（IMP-249）も、行き先の無い `a` として何もしない。
- **切るときは、控えた属性を、書かれていた順ですべて付け直す。** 切った後の HTML は、入れる前と 1 文字も違わない。
- **そのリンクにフォーカスがあれば、切り替えの前に本文ペインへ移す**（手順 2。`inGitHubLink`）。`href` を外すとフォーカスが外れるためである（IMP-202）。

**文字のまま出す数式**（`js/githubmath.js` の `applyGitHubMath(root)`。MD-060, MD-003, IMP-146。4.204.0。[BUG-143](../bugs/2026-12-27-bug-143-github-view-math-text.md)）

- Go は、GitHub が数式にしない `$…$` と `$$…$$` の要素に、GitHub が出す文字を `data-math-github` で持たせている（IMP-120）。**入れるとき**は、要素の中身（描いた数式か、描く前の TeX ソース）を取り出して控え、文字に入れ替えて `data-as-text` を付ける。**切るとき**は控えた中身を戻し、印を外す。描き終えていた数式は描き直さない。
- **要素（`span.math-inline` と、リストの項目などの中の `div.math-block`。4.220.0）は残す。** 見える文字の数え方（IMP-266）・コメントの控え（IMP-281）・修飾の対象外（IMP-265）が、どちらの表示でも変わらない。検索は、文字で出している間だけ中を探す（KaTeX の出力ではないため。IMP-241。切り替えると検索は閉じる）。
- 色は周りの文字に合わせる（DSP-024）。リンクや斜体の中のものが多いためである。
- **鍵の合う要素だけを触る**（`refs.js` の `ownGitHubMath`。NFR-030）。
- **戻したものに、まだ描いていない数式があれば真を返す**（手順 7）。
- **`data-display="default"` の数式（`.math-inline` と `.math-block`）は、切り替えのたびに TeX ソースへ戻し、描き直しを頼む**（真を返す。4.206.0。`.math-block` は 4.220.0。[BUG-145](../bugs/2026-12-27-bug-145-math-in-paragraph.md)）。独立した行に描いたものと文の中に描いたものは、KaTeX の出す形（分数の大きさ・総和の添え字の置き方）が違い、CSS だけでは替えられない。ソースは KaTeX が残した `annotation` から取り、描けなかったものは文字のまま使う。KaTeX は読み終えているので、画面に出る前に描き終わる。
- **`data-tex-github` を持つ数式（`.math-inline` と `.math-block`）は、入れるときに書いたとおりの TeX を控えて GitHub の TeX に入れ替え、切るときに戻す**（4.213.0。[BUG-152](../bugs/2026-12-27-bug-152-github-view-math-backslash.md)）。どちらも `data-rendered` を外して描き直しを頼む（真を返す）。控えるソースの取り方は、上の `data-display` と同じ。**先にこちらを行う**——両方に当たる数式は、`data-rendered` が外れるので 2 度は戻さず、`drawMath` が新しい TeX を今の置き方で描く。鍵の合う要素だけを触る（`ownGitHubTeX`）。GitHub の TeX が描けない式は、既定の表示の書き間違いと同じく赤い原文になる（MD-060）。
- **`data-math-only-github` を持つ文字（Front Matter の値と、TOML の本文の部分。IMP-125）は、入れるときに数式にし、切るときに書かれたとおりの文字へ戻す**（4.219.0。[BUG-158](../bugs/2026-12-27-bug-158-front-matter-math.md)）。入れるときは、文字を `data-as-math` に控え、`math-inline` のクラスを付けて、中身を目印の TeX に替え、描くよう頼む（真を返す）。切るときは、控えた文字を戻し、付けたものをすべて外す（往復した後の HTML が元と同じになる）。鍵の合う要素だけを触る（`ownGitHubOnlyMath`）。`data-as-math` はサニタイズが通さない（IMP-116）ので、書き手は装えない。
- **項目の印の付け直し**（`refreshItemMarkers(root)`。4.245.0。[BUG-174](../bugs/2026-12-29-bug-174-list-marker-before-display-math.md)）: `data-display="default"` のインラインの数式は、切り替えで、行の中の箱とブロックの間を行き来する。同時に項目の書体と行の高さも変わるため、WebKitGTK は、外側の項目の印を元の行に残し、式がその 1 行分下がることがある（`- - $$x$$` で見つけた）。そのような数式を含む項目（外側のものもすべて）の `list-style-position` を一度 `inside` にし、スタイルだけを計算させて戻す。**配置はやり直させない。** 使った `style` の属性は残さない。エンジンの名前で分けない（NFR-061）。

**GitHub が変わったとき**（MD-002）は、`github.css` か `GITHUB_DIAGRAM`（IMP-231。4.169.0 から `mermaidstyle.js`）を直す。**コードの色（`genchroma` の言語ごとの組。IMP-114）は既定の表示にも効くので、変える前に、既定の表示をどうするかを利用者が決める**（MD-002, DSP-013。4.150.0。4.171.0 で書き分けた）。違いを挙げる道具は BR-055。

**4.160.0 で、切り替えで合わせるものに足した**: Front Matter の別名と TOML の見せ方（`applyFrontMatter`。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）。Mermaid の図は今どおり描き直す（ラベルのタグの絞り込みと、測るときの書体も変わる。IMP-231。[BUG-091](../bugs/2026-12-19-bug-091-github-view-mermaid-page.md)）。コードブロックのコピーボタンの置き方は CSS だけで変わる（DSP-251。[BUG-090](../bugs/2026-12-19-bug-090-github-view-copy-button.md)）。

**4.186.0**: 切り替えの前に `suspendCodeViews()`（IMP-257）を呼び、終えた後に当て直す。`Show code` のボタンは、`GitHub view` の間は Mermaid の図にだけ出す（IMP-228）。重ねる横スクロールバー（IMP-258）と表の拡大画面（IMP-259）は `GitHub view` でも働く。

## 12.8 ファイルツリーの操作と、本文に重ねるボタンの切り替え（IMP-270 系）

FR-036 / FR-037 / UI-032 / UI-033 のフロントエンド側（4.75.0）と、FR-038 / UI-034 の並べ替え（4.116.0）。**パスの検査は Go 側が行う**（IMP-135, IMP-196）。ここは、メニューと枚を出し、押された操作を Go へ渡し、結果を画面へ写すことだけを行う。

### IMP-270: ファイルツリーの右クリックメニュー **MUST**

FR-036 / UI-032 / DSP-140 を実装する。配置は `js/treemenu.js`。**器・開閉・キー・フォーカス・閉じる契機は IMP-249 の右クリックメニューを使う**（`#contextmenu`。場所の表の 5）。

```js
// js/treemenu.js — contextmenu.js / filetree.js / navigate.js を import しない（main.js が配線する）
export function initTreeMenu(deps)     // { api, notify, openFromTree(path), openEditorsForTree(path, opener), applyTreeAction(dto), goUp(), isTreeSheetFocused(), focusViewer() }（goUp は treeup.js（IMP-273。4.132.0）。後の 2 つは 4.109.0。isTreeSheetFocused はフィルターの枚か並べ替えの枚の中にフォーカスがあるか。4.116.0 で isTreeFilterFocused から広げた）
export function treeMenuItems(place)   // 右クリックした所（ファイル・ディレクトリ・ツリールートの名前の行）の項目
export function runTreeAction(action, place)
```

| 右クリックした所 | 判定 | 項目（`strings.js`） | 実行 |
| --- | --- | --- | --- |
| ファイル | `li.tree-item` で、ディレクトリでない | `Open` / `Open in editor...` / `Open containing folder` / 区切り / `Copy absolute path` / `Copy relative path` | `deps.openFromTree(path)`（ツリーのクリックと同じ `navigate.js` の経路。編集欄が開いていれば拒む）/ `deps.openEditorsForTree(path, opener)`（`editorflow.js` が `api.listEditorsForTree(path)` を呼び、IMP-252 の確かめ（拡大画面の表示中は出さない）を経て `showEditors` で描く。4.76.0。4.81.0 で、IMP-252 に無い「フィルターの枚」を確かめの中から外した。**`opener` はメニューを開いた項目**で、閉じたときのフォーカスの戻し先（IMP-252）。右クリックだけではフォーカスを動かさない（FR-036）ため、渡さないと戻す先が分からない。4.93.0）/ `api.openContainingFolder(path)` / `api.copyTreePath(path)` / `api.copyTreeRelativePath(path)` |
| ディレクトリ | `li.tree-item` で、ディレクトリ | `Open in file manager` / `Set as tree root` / 区切り / `Copy absolute path` / `Copy relative path` | `api.openInFileManager(path)` / `api.setTreeRoot(path)` / `api.copyTreePath(path)` / `api.copyTreeRelativePath(path)` |
| ツリールートの名前の行（「上へ」のボタンの上では出さない。4.131.0） | `#tree-root-name` | `Open in file manager` / `Set parent as tree root` / 区切り / `Copy absolute path`（**`Copy relative path` は出さない**。UI-032） | `api.openInFileManager(root)` / **`deps.goUp()`**（「上へ」のボタンと `Alt+↑` と同じ入口。IMP-273。4.132.0 で、`api.setTreeRootUp()` を直接呼ぶ形から改めた——前の移動が終わるまで次を受け付けない決まり（FR-039）の外に出ないため）/ `api.copyTreePath(root)` |

- **パスは `li` の `data-path`（Go が一覧を返したときの値）とツリールート（`state.treeRoot`）を渡す。** 検査は Go 側が行う（IMP-135, IMP-196）。**フロントエンドでパスの形や種類を判断しない**（IMP-300 の 2）。
- **使えない項目**（淡色。UI-032）:
  - 画像ファイル（`TreeNodeDTO.kind` が `image`。`li` に `data-kind` として写す。IMP-304）の `Open in editor...`
  - **ツリールートの名前の行の `Set parent as tree root` は、使えない状態で出してから `api.canSetTreeRootUp()` を呼び、真なら使える状態にする**（ファイルシステムの根とドライブの根では偽。IMP-310）。**右クリックメニューの `Paste` の可否と同じ形**（IMP-249）とし、応答が届く前にメニューが閉じていたら何もしない。根かどうかをフロントエンドでパスから判断しない。
- **右クリックだけでは項目を選ばず、開かず、ツリーの強調とフォーカスも動かさない**（FR-036）。**`#tree` と `#tree-root-name` で、右ボタンの `pointerdown` / `mousedown` の既定の動作を止める**（4.93.0）——Chromium は右ボタンでもフォーカスできる要素（`tabindex` を持つ項目）へフォーカスを移し、roving tabindex も付け替わる。`contextmenu` は止めても届く。メニューを閉じたら、フォーカスは開く前の位置へ戻る（IMP-249。ツリーの項目とは限らない——本文にあったなら本文へ戻る）。**`Open` で文書を開いたら、フォーカスは本文ペインへ移る**（IMP-220 の手順 11）。**ツリーのフィルターの枚・並べ替えの枚の中にフォーカスがあったときも移す**（UI-051 の例外。4.109.0。並べ替えの枚は 4.116.0）——メニューは閉じるときにフォーカスを開く前の位置（枚の中）へ戻し、手順 11 の条件 2 はそこから奪わないため、`treeOpen` は、戻したフォーカスが枚の中（`deps.isTreeSheetFocused()`）なら外して `deps.focusViewer()` を呼んでから開く（開けなかったときも本文ペインに置き、`body` に落とさない。編集欄が開いていて拒んだときは、IMP-264 が編集欄へ戻す）。ほかの項目（パスのコピーなど）は、開く前の位置へ戻したままにする。`Open in editor...` ではエディタ選択ウィンドウへ移り、閉じたら**右クリックした項目**へ戻る（`opener`。IMP-252。4.105.0 で書き分けた——それまでは両方を「ツリーの項目」と書き、開く前のフォーカスがツリーにある場合しか書いていなかった）。
- **キーボード**（UI-031, UI-032）: ツリーの項目にフォーカスがあるときの `Shift+F10` / アプリケーションキーは、IMP-249 がフォーカスのある項目の下に開く（`li` の矩形ではなく `.tree-row` の矩形を使う。展開中の `li` は配下の木全体を含む）。
- **結果の反映**（`Set parent as tree root` では、知らせと反映も IMP-273 の `goUp()` が行う）:
  - `TreeActionDTO.error` があれば `notify`（`not-found` / `permission` / `open-failed` / `clipboard`。IMP-315。`permission` は 4.81.0 で書き足した。IMP-196）。
  - **`root` が空でなければ、`deps.applyTreeAction(dto)` を呼ぶ**（`treeroot.js`。`main.js` が配線する）。**次の順に行う**（4.130.0。[BUG-068](../bugs/2026-12-13-bug-068-tree-root-change-display-path.md)）: ① `state.treeRoot` を新しいルートにする。② **`state.doc` か `state.target` の表示用パスを `displayPath` / `outsideTree` で差し替え**、`updateStatus()` でステータス領域を合わせる（FR-052）。③ ツリーを読み直す（`loadTreeRoot`。FR-035 の 4 番目の契機。IMP-240）。**②を③より先に行う**——`loadTreeRoot` は最後に `revealCurrent` を呼び、表示用パスから表示中の文書までの経路を開いて強調する（DSP-331）。逆にすると、古い相対パスで経路を探して開かず、直下に同じ名前の別のファイルがあればそちらへスクロールし、ツリーの外だった文書が中に入っても強調しない（4.129.0 までの手順はこの順だった）。1 つ上へ移したときの違い（`{ up: true }`）は IMP-273。**表示中の文書・履歴・編集モードは変えない**（FR-030）。**`Set as tree root` で、メニューを開いた項目が組み直しで消えたら（フォーカスが `body` に落ちる）、組み直したツリーの `tabindex="0"` の項目（IMP-248）へ `focus({ preventScroll: true })` で移す**（4.76.0。DSP-330）。
  - `Copy absolute path` と `Copy relative path` の成功は知らせない（UI-060）。**相対パスはフロントエンドで求めない**——`data-path` とツリールートから組み立てられても、Go 側（`CopyTreeRelativePath`。IMP-196）に任せる（IMP-300 の 2。ステータス領域と同じ算出にするため。4.101.0）。
- **閉じる契機は IMP-249 と同じ**とし、**ツリーのスクロール（`.pane-body` の `scroll`）でも閉じる**（UI-032）。IMP-249 の `scroll` の購読（キャプチャ）に `.pane-body` を含める。
- **ツリーの項目とツリールートの名前の行の外（ペインの余白・見出しの行・フィルターの枚・並べ替えの枚）では出さない**（UI-032, IMP-249 の場所の表）。

- **`Open in new window`**（FR-054, UI-032。4.186.0）: ファイルのメニューの 2 番目に出し、`api.openInNewWindow(path)` を呼ぶ。`TreeActionDTO.error` があれば `notify`（`not-found` / `new-window-failed`）。画像ファイルでも使える。**文書を切り替えないので、編集欄が開いていても拒まず、フォーカスは開く前の位置へ戻す**（`Open` のように本文ペインへ移さない）。
- キーボードで開いたときの相手は、IMP-249 の決まり（フォーカスのある要素）で、フォーカスのある項目とする（4.186.0。[BUG-122](../bugs/2026-12-26-bug-122-keyboard-context-menu-target-webkitgtk.md)）。

### IMP-271: ファイルツリーのフィルター **MUST**

FR-037 / UI-033 / UI-024 / DSP-115 を実装する。配置は `js/treefilter.js`。

```js
// js/treefilter.js
export function initTreeFilter(extensions, deps) // ExtensionsDTO（IMP-303）。文言の拡張子（このモジュールの変数に持つ）。チェックボックスの初期値は state から（IMP-211）。deps: { focusViewer }（4.93.0）
export function toggleTreeFilter()            // フィルターボタン（#btn-treefilter）
export function isTreeFilterOpen()
export function isTreeFilterFocused()         // IMP-244 の Esc の (5)
export function closeTreeFilter(restoreFocus) // Esc・閉じるボタン・ボタンでは true、自動で閉じるときは false
```

- **枚の中身**: 見出しの行（`.treefilter-head`）に見出し `Show in tree`（`.treefilter-title`。`S.filterTitle`）と閉じるボタン（`button.treefilter-close`。`icon-close`。`aria-label` は `S.close`）、その下に 3 つの選択肢（`label.treefilter-option` に `input[type=checkbox]` と文言の `span`）。文言は `S.filterMarkdown(exts)` / `S.filterDiagrams(exts)` / `S.filterImages(exts)`（`exts` は `ExtensionsDTO` の並びを `/` でつないだもの）。**拡張子をこのモジュールにも `strings.js` にも書かない**（FR-037 の「2 か所に書かない」）。`Markdown` は `checked` と `disabled`（淡色だが文言は読める濃さ。DSP-115）。各選択肢の `label` に `data-tip`（`S.tipFilterMarkdown` など。英日併記。UI-024）を置く。
- **位置**（UI-033, DSP-115）: 開くとき、`#btn-treefilter` の `getBoundingClientRect()` から求める。**枚の右端をボタンの右端にそろえ、ボタンの下に置く。** 左端がウィンドウの左端から 8px より左へ出るなら、左端を 8px に寄せる。**`window` の `resize` とファイルツリーペインの幅の変化（`ResizeObserver`）で位置を求め直す。**
- **開閉**: `#btn-treefilter` で開閉する（`aria-expanded`。押された見た目は DSP-115 がこれで選ぶ）。**図の見た目の枚（IMP-256）・コメントの吹き出し（IMP-280）とも、互いに閉じ合う**（4.169.0。IMP-254 の表）。**利用者が閉じるのは `Esc`（IMP-244 の (5)）・閉じるボタン・フィルターボタンだけとし、外のクリックでは閉じない**（UI-033）。**自動で閉じる**: ファイルツリーペインを隠したとき（IMP-240）、拡大画面・情報ウィンドウ・エディタ選択ウィンドウを開いたとき（それぞれを開く入口で `sheets.js` の `closeSheets(['treefilter', 'treesort', 'pngpanel', 'diagramstyle', 'commentbubble'])` を呼ぶ。IMP-254。4.116.0 で `closeTreeFilter(false)` から改めた）、**並べ替えの枚（IMP-272）と図の保存の枚（IMP-254）を開いたとき**（同時に開かない。`sheets.js` の `willOpen`。UI-033。4.116.0）。**開くときは `willOpen('treefilter')` を呼び、並べ替えの枚と保存の枚を閉じる**（後から開いた方を残す。初期化で `registerSheet('treefilter', closeTreeFilter)` を登録する）。検索バー・右クリックメニューとは同時に開ける。
- **フォーカス**: 開いたら `Diagrams` のチェックボックスへ移し、利用者が閉じたら `#btn-treefilter` へ戻す（UI-033）。**自動で閉じたときは、枚の中にフォーカスがあれば本文ペインへ移す**（`deps.focusViewer()`。4.93.0）。ダイアログ・拡大画面を開く入口では枚を閉じてから開くため、移ったフォーカスはすぐ開いたものへ移り、結果は「開いたものへ移る」と同じになる。ファイルツリーペインを隠して閉じたときは、開いたものが無いため本文ペインに残る（4.76.0）。並べ替えの枚・図の保存の枚を開いて閉じたときも、移ったフォーカスはすぐ開いた枚の中へ移る（4.116.0。UI-033 の「閉じさせた側へ移る」）。`treefilter.js` は `viewer.js` を import しない（循環しうる。IMP-220 の `deps.focusViewer` と同じ渡し方）。**`Tab` は枚の中に閉じ込めない**（モーダルではない。FR-110）。
- **切り替え**（FR-037）: チェックボックスの `change` で `state.treeShowDiagrams` / `state.treeShowImages` を書き換え、**`await saveConfig()`（IMP-210）の後で、ツリーを展開の状態・強調・スクロール位置を保って読み直す**（`filetree.js` の `reloadTreeKeepingState()`。FR-035 の 5 番目の契機）。ボタンのツールチップ（`S.tipFilter`）も書き換える（IMP-247）。
  - `reloadTreeKeepingState()` は、展開している `li` の `data-path` の集合と `.pane-body` の `scrollTop` を控えて `loadTreeRoot` で組み直し、控えたディレクトリを上から順に展開し直してから、スクロール位置を戻す。**隠した種類だけを含むディレクトリは一覧から無くなり、展開し直さない。** 強調は `state.doc ?? state.target` から付け直す（IMP-250）。**表示中のファイルの種類を隠したら、強調する行は無くなる**（FR-031, FR-052。ステータス領域のパスは変えない）。**読み直しには世代の番号を持たせ、`ReadDir` の応答が届いた時点で番号が今のものでなければ捨てる**（フィルターと並べ替え（IMP-272）を続けて切り替えたとき、古い応答で組み直さない。4.116.0）。**`loadTreeRoot`（ツリールートの読み込み）も同じ番号を進め、自分の応答も同じく確かめる**（読み込みの途中に並べ替え・フィルターを選ぶと読み直しの応答が先に届き、読み込みの古い応答で行を二重に足していた。v1.2.0-rc.1 のフィルターから。4.126.0。P43 の独立したレビュー）。**読み直しの途中で次の読み直しが始まったら、最初に控えた展開とスクロール位置を引き継ぐ**（途中のツリーは組み直しの最中で、展開し直す前のディレクトリが閉じて見える。4.126.0 で実装に合わせた）。
- **編集欄が開いていても使える**（FR-140 の表の「保ったまま」）。ツリーのペインが非表示の間は開けない（ボタンが見えない）。
- **多重起動**: 切り替えは自分のウィンドウだけに効く（設定は後勝ち。UI-115）。

### IMP-272: ファイルツリーの並べ替えの枚 **MUST**

FR-038 / UI-030 / UI-034 / UI-024 / DSP-116 を実装する（4.116.0）。配置は `js/treesort.js`。**並べるのは Go である**（IMP-137。`ReadDir` が `App.cfg` の並び順で並べてから 1000 件で切る。FR-032）。ここは、枚を出し、選んだ並び順を設定として送り、ツリーを読み直すだけとする。

```js
// js/treesort.js — viewer.js と treefilter.js を import しない（IMP-200）
export function initTreeSort(deps)            // { focusViewer }。ボタンのツールチップと枚を組み立てる。初めの値は state から（IMP-211）
export function toggleTreeSort()              // 並べ替えボタン（#btn-treesort）
export function isTreeSortOpen()
export function isTreeSortFocused()           // IMP-244 の Esc の (5)、IMP-220 の手順 11、IMP-264 の canTakeFocus、IMP-270 の Open
export function closeTreeSort(restoreFocus)   // Esc・閉じるボタン・並べ替えボタンでは true、自動で閉じるときは false
```

- **ボタン**: `#btn-treesort`（IMP-202。フィルターボタンの左）。アイコンは**いつも `icon-sort-desc`**（UI-034。並び順で形を変えない）。ツールチップと `aria-label` は `S.tipTreeSort(基準, 向き)`（例: `Sort / 並べ替え (Name, ascending)`。UI-024）とし、**いまの並び順を示す**（ボタンの見た目は変えない。押された見た目は枚を開いている間だけで、`aria-expanded` で選ぶ。DSP-115, DSP-116）。並び順を変えたら書き換える（IMP-247）。
- **枚の中身**（UI-034, DSP-116）: 見出しの行（`.treesort-head`）に見出し `Sort by`（`.treesort-title`。`S.sortTitle`）と閉じるボタン（`button.treesort-close`。`icon-close`。`aria-label` は `S.close`）。その下に基準のラジオボタン 3 つ（`label.treesort-option` に `input[type=radio][name=tree-sort-key]`（値は `name` / `created` / `modified`）と文言の `span`。文言は `S.sortName` / `S.sortCreated` / `S.sortModified`）、その下に向きのボタン 2 つ（`button.treesort-dir`。`aria-pressed`。`icon-sort-asc` ＋ `S.sortAscending`、`icon-sort-desc` ＋ `S.sortDescending`。アイコンは利用者の判断。4.116.0）。選択肢の `label` と向きのボタンに `data-tip`（`S.tipSortName` / `S.tipSortCreated` / `S.tipSortModified` / `S.tipSortAscending` / `S.tipSortDescending`。英日併記。UI-024）を置く。
- **位置**: ツリーのフィルターの枚と同じ（IMP-271。ボタンの下に、右端をボタンの右端にそろえる。左端は 8px まで。`resize` とペインの幅の変化で求め直す）。求め方は IMP-271 と同じ関数を使う（`util.js` に置いてよい）。
- **開閉**: `#btn-treesort` で開閉する。開く前に `willOpen('treesort')`（フィルターの枚・図の保存の枚・図の見た目の枚・コメントの吹き出しを閉じる。後の 2 つは 4.169.0。IMP-254 の表）。**図の見た目の枚（IMP-256）とコメントの吹き出し（IMP-280）を開いたときも、この枚を閉じる**（互いに閉じ合う）。初期化で `registerSheet('treesort', closeTreeSort)` を登録する。**利用者が閉じるのは `Esc`（IMP-244 の (5)）・閉じるボタン・並べ替えボタンだけとし、外のクリックでは閉じない**（UI-034）。**自動で閉じる**: ファイルツリーペインを隠したとき（IMP-240）、拡大画面・情報ウィンドウ・エディタ選択ウィンドウを開いたとき（`closeSheets`）、フィルターの枚・図の保存の枚を開いたとき（`willOpen`）。検索バー・右クリックメニュー（ツリーのメニューを含む）とは同時に開ける。開いたまま、ツリーの展開や文書を開く操作ができる。**枚を開くショートカットは設けない**（UI-034）。
- **フォーカス**: 開いたら選んでいる基準のラジオボタンへ移し、利用者が閉じたら `#btn-treesort` へ戻す（UI-034）。**自動で閉じたときは、枚の中にフォーカスがあれば本文ペインへ移す**（`deps.focusViewer()`。続けて開いたものが自分の中へ移す。ファイルツリーペインを隠して閉じたときは本文ペインに残る。IMP-271 と同じ）。`Tab` は枚の中に閉じ込めない（モーダルではない。フィルターの枚と同じ）。
- **選んだら**（FR-038）: ラジオボタンの `change` と向きのボタンの `click` で `state.treeSortKey` / `state.treeSortDesc` を書き換え、向きのボタンの `aria-pressed` と並べ替えボタンのツールチップを書き換え、**`await saveConfig()`（IMP-210）の後で `reloadTreeKeepingState()`**（IMP-271。展開の状態・強調・スクロール位置を保って読み直す。FR-035 の 6 番目の契機。続けて選び直したときは、読み直しの世代で古い応答を捨てる）。**Go 側は `UpdateConfig` で受け取った値で並べる**（IMP-303。フロントエンドから並び順を `ReadDir` に渡さない。フィルターと同じ形）。いま選ばれている向きのボタンを押し直したときは何もしない。
- **キーボード**: ラジオボタンは方向キーで選ぶ（既定の動作。選び直すたびに `change` が来て読み直す）。向きのボタンは `Enter` / `Space`（既定の動作）。`Esc` の振り分けは IMP-244 が持つ。
- **ツリーの項目のツールチップの日時**（UI-030, UI-034）は `treenodes.js` が付ける（IMP-247）。並び順に関わらず出す。
- **編集欄が開いていても使える**（FR-140 の表の「保ったまま」）。ツリーのペインが非表示の間は開けない（ボタンが見えない）。
- **効くのはツリーだけ**（FR-038）: ファイル選択ダイアログ・アウトライン・表示履歴には関係しない。
- **多重起動**: 自分のウィンドウだけに効く（設定は後勝ち。UI-115）。

### IMP-273: ツリールートを 1 つ上へ移す **MUST**

FR-039 / UI-035 / DSP-117 を実装する（4.131.0）。配置は `js/treeup.js`。**Go の処理は右クリックメニューの `Set parent as tree root` と同じ `SetTreeRootUp()` であり**（IMP-196）、画面への反映も同じ関数を通す。

```js
// js/treeup.js — import の制約は IMP-200
export function initTreeUp(deps)      // { api, notify, applyTreeAction, focusTree, isBlocked }。#btn-treeup を配線する
export function goUp()                // ボタンと Alt+↑ と右クリックメニューの Set parent as tree root の共通の入口（IMP-244, IMP-270）
export function refreshTreeUp()       // ボタンの淡色を決め直す（ツリールートが変わるたびに呼ぶ）

// js/filetree.js に足すもの
export async function loadTreeRoot(root, options)  // options: { keepOpen: [パス…], anchor: パス }（4.131.0）。下記
export function openPaths()                        // 開いている項目の data-path（上から順）
```

**`goUp()`**

| # | 処理 |
| --- | --- |
| 1 | 前の移動の途中・ボタンが `disabled`・ファイルツリーペインを閉じている（`state.fileTreeVisible` が偽。幅の不足では隠れない。UI-026）・`deps.isBlocked()`（拡大画面・ダイアログ・右クリックメニューの表示中）なら何もしない |
| 2 | 途中の印を立てる（連打を受け付けない。ボタンは淡色にしない——淡色にするとフォーカスが外れる） |
| 3 | `await deps.api.setTreeRootUp()`。`error` があれば `deps.notify`（`not-found` / `permission`。**ツリールートは変わっていない**。IMP-196）して 5 へ。**`root` が空なら（根で何もしなかった。IMP-317）、何もせずに 5 へ**——根に着いた直後は、ボタンの淡色がまだ決まっていない間に次の押下が入りうる。空のまま 4 へ進むと、ツリーが消える（4.132.0） |
| 4 | `await deps.applyTreeAction(dto, { up: true })`（下記） |
| 5 | 途中の印を下ろす。フォーカスは動かさない（ツリーの項目にあったときの扱いは下記） |

**`applyTreeAction(dto, { up: true })`**（`treeroot.js`（4.142.0）。IMP-270 の手順に足す。**右クリックメニューの `Set parent as tree root` もこの形で呼ぶ**。FR-036, FR-039）

- 変える前に、**開いているディレクトリのパス（`openPaths()`）と、いまのツリールートのパス**を控え、`loadTreeRoot(root, { keepOpen: [元のツリールート, …控えたパス], anchor: 元のツリールート })` に渡す。順序は IMP-270 と同じ（表示用パスの差し替えが先）。
- **`loadTreeRoot` は、新しい一覧と、`keepOpen` のディレクトリの中身をすべて受け取ってから、ツリーの DOM を 1 回で差し替える**（待つ間は今のツリーを見せておく。FR-039）。`keepOpen` は上から順に展開し、一覧に出ないもの（隠すディレクトリなど）は飛ばす。読めなかった子も飛ばす（通知しない）。
- **差し替える時点でフォーカスがツリーの項目にあれば、その `data-path` を控え、差し替えた後に同じ `data-path` の項目へ `focus({ preventScroll: true })` で戻す**（`tabindex="0"` もその項目に置く。**差し替える前の項目に `is-key-active` が付いていたら、戻した項目にも付ける**——WebKitGTK ではこの印が無いとフォーカスの見た目が消える。BUG-054。IMP-248。4.132.0）。`Alt+↑` はツリーをキーで操作している途中でも働くため（UI-035）、戻さないと、差し替えで項目ごとフォーカスが消える。元のツリールートの中は開いたまま保つので、ふつうは同じ項目がある。無ければ `tabindex="0"` の項目へ移す。フォーカスがツリーの項目に無ければ（ボタン・本文・入力欄）、何もしない。
- 差し替えた後に `revealCurrent` で表示中の文書までの経路を開いて強調し、**スクロールは `anchor` の行が見える位置に合わせる**（`block: "nearest"`）。`anchor` の行が無ければ先頭を見せる。**この場合の `revealCurrent` はスクロールしない**（2 つのスクロールが競わないように）。
- ほかの契機の `loadTreeRoot(root)`（`options` なし）は今どおりである。
- **見える位置に合わせるのは `anchor` の行（`.tree-row`）**であり、`li` ではない（4.143.0。理由は IMP-248 の可視にする項と同じ——開いた `li` は配下の全体を含む）。
- **名前の行（`#tree-root-name`）は、ツリーの差し替えと同時に変える**（4.143.0。待つ間のツリーと名前を食い違わせない）。**新しい一覧を読めなかったときは、名前を変えてツリーを空にし、理由を知らせる**（Go 側のツリールートはもう変わっている。確かめてから変える（IMP-196）ため、まず起きない）。
- **待つ間に並べ替えかフィルターを切り替えたら、`reloadTreeKeepingState`（IMP-271, IMP-272）が引き継ぐ**（4.143.0）。後から始まった読み直しが前のものを捨てる（世代）ため、引き継がないと、元のツリールートが閉じた形になり、名前の行も前のままになる。**引き継いだ側は、組み直した後に `swapTreeRoot` と同じことをする**——表示中の文書までの経路を開いて強調し（スクロールはしない）、`anchor` の行を見せる。一覧を読めなければ、ツリーを空にする。
- **逆の順（並べ替えかフィルターの組み直しが終わる前の「上へ」）でも、開いていた所を保つ**（4.143.0。FR-039 の「続けて押せば」を含む）。組み直しの途中のツリーは、展開し直す前のディレクトリが閉じて見えるため、`openPaths()` は、組み直しの途中なら画面からではなく、最初に控えたもの（IMP-271）を返す。
- **戻す先の項目も、`tabindex="0"` の項目も無ければ、本文ペインへ移す**（4.143.0。ツリーが空になったとき。フォーカスを `body` へ落とさない。「上へ」のボタンを淡色にするときも同じ）。

**ボタンの淡色**（`refreshTreeUp()`）

- `await api.canSetTreeRootUp()`（IMP-310）の結果で `#btn-treeup` の `disabled` を決める。**根かどうかをパスから判断しない**（IMP-300 の 2）。呼ぶのは `loadTreeRoot` が終わった後（起動時・ツリールートが変わるすべての契機がここを通る）。**`filetree.js` の `loadTreeRoot` の終わりの 1 か所で、`initFileTree` の `deps` で受けた関数（`main.js` が `refreshTreeUp` をつなぐ）を呼ぶ**——`loadTreeRoot` を呼ぶ側ごとに足すと、1 か所忘れただけで淡色が古いまま残る（4.132.0 で担当を書いた）。**一覧を読めなかったときも呼ぶ**（`finally`）——根かどうかは一覧の成否と関係が無く、呼ばないと、起動時のツリールートを一覧できないときにボタンが淡色のままになり、上へ移る手段が無くなる（`goUp()` の手順 1）。`filetree.js` は `treeup.js` を import しない。応答を待つ間にツリールートがまた変わっていたら、結果を捨てる。
- **`disabled` にする前にボタンにフォーカスがあれば、`deps.focusTree()` でツリーの `tabindex="0"` の項目（IMP-248）へ移す**（UI-035）。
- ツールチップは `S.tipTreeUp` にキー `Alt+↑` を足す（IMP-247）。

### IMP-274: 本文に重ねるボタンの表示・非表示 **MUST**

FR-127 / UI-020 / UI-053 / DSP-136 を実装する（4.318.0）。配置は `js/overlaybuttons.js`。**ボタンを作る側（IMP-221, IMP-228, IMP-257, IMP-259, IMP-264）は変えない**——いつもどおりに作り、見せるかどうかは `#app` のクラスと CSS だけで決める。

```js
// js/overlaybuttons.js — 自前のモジュールのうち state.js・util.js だけを import する（IMP-200）
export function initOverlayButtons(deps)   // { closePngPanel, isPngSaving, focusViewer }。#app の is-overlay-hidden と #btn-overlaybuttons の aria-pressed を state.overlayButtons に合わせる（IMP-211。最初の renderDocument より前）
export function toggleOverlayButtons()     // ツールバーのボタンと Ctrl+Shift+B の共通の入口（IMP-244）。いつも true
```

**切り替え**（`toggleOverlayButtons()`）

1. 保存の途中でなければ、図の保存の枚を閉じる（`deps.closePngPanel(false)`。IMP-254）。開いたままだと、開いたボタンが消えて枚だけが残る（実現性検討の試作で確かめた）。
2. **これから消すときは、消すボタンの中にフォーカスがあれば `deps.focusViewer()` で本文ペインへ移す。** 消した後では、フォーカスが `body` へ落ちて `PageDown` が効かない（同。W1 と L1 の両方で起きた。IMP-202 の「隠す前に移す」と同じ形）。編集のボタンと並べ替えのボタンは消さないので、フォーカスを動かさない。
3. `state.overlayButtons` を反転し、`#app` の `is-overlay-hidden` と `aria-pressed` を合わせる。
4. `saveConfig()` を呼ぶ（UI-110）。

- **`display: none` と `hidden` で消さない。`visibility: hidden` で消す**（DSP-136）。画像のボタンの置き場所（IMP-228 の `is-outside`）は、ボタンの並びの幅を測って決めており、幅が 0 だと「まだ決めない」と判断する。`display: none` では、消したまま開いた文書で後からボタンを出すと、置き場所が決まっていない（実現性検討の試作で、W1 と L1 の両方で確かめた）。`visibility: hidden` は、場所を保ったまま、描かず・押せず・`Tab` で止まらず・読み上げられない。
- **器（`.media-actions`）ごと消し、編集のボタンだけを `visibility: visible` で見せる。** 器を残すと、見えない器が下の文字の選択と押下を受け取る。
- **文書を読み直さず、図も描き直さない。** `keepReadingPosition`（IMP-267）も要らない——本文の寸法が 1 つも変わらない。行番号とコメントの位置（IMP-280 の見張りは `#markdown` の中だけを見る）も求め直さない。
- **ボタンへフォーカスを戻す所は、戻したボタンが実際にフォーカスを受け取ったかを確かめる**（IMP-254 の `focusBack`）。保存の途中にボタンを消すと、保存を終えて枚を閉じるときの戻し先が、DOM にはあるのに見えない。`checkVisibility()` は、引数なしでは `visibility` を見ない。受け取らなければ次の候補へ、無ければ本文ペインへ移す。
- 拡大画面を開いている間はキーが届かず（IMP-244）、ツールバーは拡大画面の下に隠れるので、閉じたときの戻し先が消えていることは無い。

## 12.9 コメント（IMP-280 系）

### IMP-280: コメントペインと吹き出し **MUST**

FR-160 / FR-161 / FR-162 / UI-059 / DSP-132 / DSP-133 を実装する（4.169.0。FR-162 は 4.170.0）。配置は `js/comments.js`（入口・出し入れ・ペインを押したときの振り分け）と、`js/commentview.js`（状態と出し方）・`js/commentedit.js`（付ける・直す・消す・まとめ直す）・`js/commentwait.js`（1 つずつ）・`js/commentplace.js`（位置を求める時機）・`js/commentdots.js`（●）・`js/commentfloat.js`（浮かぶボタン）・`js/commentbubble.js`（吹き出しの組み立てと置き場所）（4.179.0 で分けた。IMP-200）。**コメントの読み取り・書く形・書き込みは Go が行う**（IMP-139, IMP-199）。ここは、一覧を描いた本文の上に置き、利用者の操作を Go へ渡すだけとする。

```js
// js/comments.js — import の制約は IMP-200
export function initComments(deps)          // { api, notify, focusViewer, openButtonMenu, isEditModeStarting }。#btn-comments・ペイン・吹き出し・#commentbtn・#btn-commentmenu を配線し、
                                            // 後の 2 つのボタンにアイコン・文言・data-tip・aria-label を入れる（IMP-202 の担当）
export function toggleComments()            // ボタンと Ctrl+Shift+K の共通の入口（IMP-244）
export function prepareComments(doc)        // IMP-220 の手順 0c。一覧を写し、ペインを出すかを決める（本文を差し替える前）
export function attachComments(root)        // IMP-220 の手順 10b。位置を求めて置く
export function clearComments()             // IMP-250 の leaveDocument
export function isCommentPending()          // 取り消し・やり直しを受け付けないか（IMP-263。4.171.0。編集モードの取り消しどうしは続けて押せる。4.179.0）
export function isCommentBusy()             // コメントの操作を受け付けないか（下の「1 つずつ」。4.179.0）
export function sendHistory(call)           // 取り消し・やり直しを送り、応答か描き直しを待つ（IMP-263。4.179.0）
export function noteCommentRender()         // 描き直しが届いた（描いたときと、編集欄が開いていて控えたとき。main.js。4.179.0）
export function endCommentWait()            // 待つのをやめ、書けるかを合わせ直す（error イベントと削除の知らせ。main.js。4.179.0）
export function canWriteComments()          // ペインを出していて、書ける文書か（IMP-249。4.179.0）
export function commentOfDot(dot)           // ●がコメント 1 つのものなら { item, rev }、2 つ以上なら null（IMP-249 の 2a。4.179.0）
export function isCommentBubbleOpen() / isCommentBubbleFocused()  // IMP-244 の Esc の (5)。4.179.0
export function isCommentPaneShown()        // 設定が真で、Markdown の文書を表示しているか（IMP-244, IMP-249, IMP-263）
export function canAddComment(range)        // IMP-249 の Add comment と #commentbtn
export function addCommentAt(range)         // 選んだ文字に付ける入力欄を開く
export function openCommentBubble(dot)      // ●を押した・2 つ以上の●を右クリックした
export function closeCommentBubble(restoreFocus)  // 読むだけの吹き出しを閉じる。閉じたら true
export function editComment(index, rev) / deleteComment(index, rev)   // 吹き出しのボタンと●のメニュー。rev は番号を決めたときの一覧の版（省くと今の版）で、替わっていれば何もしない（4.179.0）
export function moveCommentsToEnd() / deleteAllComments()   // 上端のボタンのメニュー（FR-162。4.170.0）
export function applyCommentList(list)      // Go が返した新しい一覧（CommentListDTO か null。CommentResultDTO.list / EditResultDTO.comments）を写して置き直す（4.171.0 で引数を 1 つの形にした）
```

**出す・出さない**

- ペインを出すのは、`state.commentsVisible` が真で、`state.doc?.kind === 'markdown'` のときだけとする（FR-160）。`#viewer` に `has-comments` を付け、`#commentpane` の `hidden` を外す（幅の分の余白は、`#markdown-frame` が取る。IMP-202。4.329.0）。**`prepareComments` で、本文を差し替える前に当てる**（幅の分だけ折り返しが変わり、スクロール位置の決め方に効く。行番号の列と同じ理由。IMP-220 の手順 0c）。
- `toggleComments()`: Markdown の文書を表示していなければ何もしない。**コメントの入力欄が開いていれば `refuseIfEditing()` で拒む**（セルとコードブロックの編集欄なら拒まない。FR-140）。`state.commentsVisible` を反転し、`keepReadingPosition`（IMP-267）の中で切り替え、`saveConfig()` を呼ぶ。**返った `Promise` を控え、コメントの操作はこれが解決するまで受け付けない**（下の「1 つずつ」と同じ扱い。Go 側は、ペインを出す設定が届いてから受け付ける。IMP-303。4.171.0）。**●か吹き出しの中にフォーカスがあれば、隠す前に `deps.focusViewer()`**（UI-051）。
- **ボタン**: `#btn-comments` の `disabled`（Markdown の文書を表示していない）・`aria-pressed`（出しているか）・**`data-has-comments`（隠していて、一覧が空でない。黄色い点は CSS。DSP-101）**。点を出している間だけ、`aria-label` を `S.tipCommentsMarked` にする（ツールチップは変えない。UI-021）。
- **設定を保存しないウィンドウ**（`GetInitialState` がゼロ値を返したとき。IMP-211）では、ペインを出す設定が Go 側に届かず、書き込みがすべて拒まれる。コメントのボタンを淡色のままにする（4.171.0）。
- **ペインの高さ**: `#commentpane` の `--comment-pane-height` に、`#markdown` の下端までの高さを入れ、CSS が `height: max(100%, var(--comment-pane-height))` とする（4.171.0。Claude の案。絶対配置の `100%` は本文ペインの見えている高さなので、短い文書では、ウィンドウの高さが変わっても CSS だけで追随する）。**文書を替えるときとペインを隠すときに消す**（`clearDots`。4.196.0。前の本文の高さが残ると、合わせ直すまでの間だけ本文が長くなり、読んでいた所を保つ処理（IMP-267）が、下端での切り詰めを利用者のスクロールと取り違える）。スクロールする器の中の絶対配置は、`top: 0; bottom: 0` では見えている 1 画面分の高さにしかならない（IMP-202）。求め直すのは、行の位置と同じ契機（`#markdown` の大きさの変化。IMP-267）とする。**本文の下端より下へは伸ばさない**（スクロールできる範囲を広げない）。W1 と L1 の両方で、広がらないことを確かめた（4.179.0）。
- **重なる形のスクロールバー**（4.179.0。DSP-132。利用者の判断）: `initComments` が、見えない試しの器（`overflow-y: scroll`）を 1 度だけ置いて、その場で捨てる。`offsetWidth` と `clientWidth` が同じ（場所を取らない）なら、右端から何 px まで `elementFromPoint` が中身ではなく器そのものを返すかを数え、`#viewer-frame` の `--overlay-scrollbar-width` に入れる（`util.js` の `overlayScrollbarWidth`）。WebKitGTK 2.52.6 で 21px、WebView2 は 0。**エンジンの名前で決めない**（NFR-061）。スクロールするかどうかで動かさない（短い文書でも同じ位置）。

**●の置き方**

1. `locateAll`（IMP-281）で、一覧の 1 つずつについて行・範囲・見つかったかを求める。**一覧か本文の文字が変わったときだけ求め直し、置き直し（スクロールや幅の変化）では使い回す。** **スクロールだけの置き直しでは、2 で測った縦の位置も使い回す**（4.179.0。`onRows` の第 2 引数が真のとき。内容の座標なので変わらない。1 MB・400 個の文書で、1 フレームの計算が W1 5 ms → 0.5 ms、スクロールの 1 フレームが L1 で 150 → 121 ms。ペインを隠しているときは 92 ms で、残りは描画エンジンの分）。
2. 見えている行の位置（`linerows.js` の `onRows`）から、縦の位置を決める。文字を選んで付けたものは範囲の最初の行（`Range.getClientRects()` の先頭。**見えているか**（`linerows.js` の `isShownInBody`）を先に見て、見えないものには置かない。4.179.0 で、見えている範囲に限らずに測ることにした——400 個でも W1 1 ms・L1 5 ms で、生 HTML のブロックの 2 つ目以降の段落を取りこぼさない）、ほかは行の番号の位置。**`rowOfLine` が `null` を返す（その行そのものが見えない。閉じた折りたたみ・隠した Front Matter・開いている編集欄）ものには置かない**（FR-160）。**目印の無い行（空行・段落の途中・注釈の行など）を指すものは、`rowOfLine` がその前の見えている行を返すので、そこに出る**（FR-160。4.171.0。4.170.0 までの書き方では `null` になり、「見えないもの」と区別が付かずに●が黙って出なくなるところだった）。
3. 上から順に見て、前の●と重なる（中心の差が●の高さより小さい）ものは、前の●にまとめる。`button.comment-dot`（`type="button"`。`data-color` は IMP-282、`aria-label` は `S.commentDot`（IMP-290）の形）を使い回して置く。中には、数（2 つ以上のとき）か、1 つで完了しているものの `✓` を入れる。**まとめたもののどれかが見つかっていれば普通の●、すべて見つからなければ `is-lost`**（中が白い）とする。
4. **フォーカスのある●は、見えている範囲を外れても残す**（消すとフォーカスが `body` へ落ちる）。まとめ方が変わっても、その番号を含む●に同じ要素を使い、**DOM の中で動かさない**（動かすとフォーカスが外れる。前にある要素のほうを入れ直す）。折りたたみを閉じたなどで無くなるときは、先に `deps.focusViewer()`（4.179.0）。
5. **ハイライト（`commentmark.js`）も、●と同じ判定で「見えているもの」だけを渡す**（4.179.0。DSP-132）。塗る範囲が変わったときだけ登録し直す。

- **置き直す契機**は行番号と同じとする（IMP-267。`linerows.js` を共有し、`requestLineNumbers()` / `requestRows()` のどちらで頼まれても、この `onRows` が呼ばれる）。**●を置き直すたびに、開いている吹き出し・入力欄と `#commentbtn` の位置も求め直す**（UI-059。4.171.0）。相手が見えなくなったときは、その場に残す。**`commentplace.js` は `#viewer` の `scroll` も見て、前に置き直した所から本文ペインの高さの半分より動いたら頼む**（4.179.0。●は上下 1 画面までしか置かない。背の高い生 HTML のブロックは目印が先頭の 1 つだけで、その途中では目印の出入りの知らせが来ず、●が出ないままになる）。
- **位置を求め直す契機**（`locateAll` をやり直すとき）は、**`comments.js` が自分で見張る**（4.171.0。Claude の案）: ペインを出している間だけ、`#markdown` に `MutationObserver`（`childList`・`characterData`・`subtree` と、`attributes` は `hidden` だけ）を 1 つ置き、知らせが来たら「本文の文字が変わった」印を立てて `requestRows()` を頼む。次の `onRows` で、印があれば索引（IMP-281 の `buildIndex`）を作り直す。**図の中のリンクのフォーカスの枠（IMP-296）だけの変化は数えない**（`isRingOnly`。4.326.0。文字は変わらない。重ねる横スクロールバーの見張り（IMP-258）も同じ）。
  - 数式と図の描き終わり・検索の印・修飾の仮の包み・Front Matter と `GitHub view` の切り替え・表の並べ替えは、どれも `#markdown` の中の変化なので、これで足りる。**それぞれの所から頼ませない**——頼む側を 1 か所でも忘れると、数式をまたぐコメントが「見つからない」のまま残るなど、気づきにくい形で壊れる。import の制約（IMP-200）も、頼ませる形では満たせない
  - **編集欄（セル・コードブロック）が開いている間も作り直す**（4.179.0。4.178.0 までは「作り直さず、閉じたときに作り直す」としていた）。元の中身は隠れて残っており、索引は隠れているかを見ず、編集欄の部品（`textarea`・`input`・`.edit-actions`）の文字を入れないので、開く前と同じ文字になる。作り直さずにいると、検索の印で替わった文字のノードを指したまま残り、選んだ範囲と比べて例外になる（右クリックメニューも出なくなる）
  - 1 回の変化で知らせがまとめて届き、作り直しは 1 フレームに 1 回までなので、数式の多い文書でも増えない。**1 回に 8 ms より長くかかる文書では、本文の変化が 200 ms 落ち着いてから作り直す**（4.179.0。実装で測って決めた——1 MB の文書では W1 で約 40 ms・L1 で約 85 ms で、1 フレームに収まらない。検索の 1 文字ごとに作ると入力が遅れる）。それまでは前の範囲を使い、高さだけを測り直す。**利用者の操作（選ぶ・付ける・直す・まとめ直す）の時点では、待たずに作る**
- **点線の丸**: `#commentpane` の `pointermove` で、その高さを押すと付く行を `rows` から求めて 1 つだけ出す。**付く行は、その高さより上で始まる行のうち最も下のものとし、まとまりがそこまで続いていなければ（まとまりの間の余白）、次の行と近いほうにする**（4.179.0）——高さの近さだけで選ぶと、折り返しの多い段落の途中で、次の段落の行になる（FR-161 の「段落の最初の行」。L1 で見つけた）。同じ高さ（1px 以内）の行は、小さいほう（UI-056）。**コメントの入力欄が開いている間と、●の高さでは出さない。**コメントを書けない文書（`state.editable` が偽。FR-161 の表）では出さない。`pointerleave` で消す。
- ペインの `click` は、●でなければその行への入力欄を開く（`event.button` が 0 のときだけ。●の上でも同じ——古い WebKitGTK は、中ボタンでも `click` を出す。[BUG-016](../bugs/2026-09-17-bug-016-link-middle-click.md)。**`pointerdown` の時点で `isUnknownButton(event)`（IMP-244）だったものは数えない**——L1 のサイドボタンは `button` が 0 で届く。4.171.0）。●の高さなら●を押したことにする（FR-161）。**ダブルクリックの 2 回目（`event.detail` が 2 以上）を数えない**（●の上でも。開いてすぐ閉じることになる。4.179.0 で書き直した。4.178.0 までは「入力欄が開いていれば `refuseIfEditing()`」とだけ書いており、警告が出た）。

**吹き出し**（`commentbubble.js`）

- `#commentbubble` は 1 つだけとし、読む・書くのどちらにも使う。位置は●の左に、上端を●にそろえ、**`#viewer` の見えている範囲の下にはみ出すなら上へずらす**（座標は `#viewer` の内容。IMP-254 の保存の枚と同じ求め方）。**開いた後は、付けた相手の高さが動いたときだけ置き直す**（4.179.0）——本文のスクロールでも置き直しの知らせは来るので、毎回ずらし直すと、スクロールの途中で跳ねる。**入力で高さが伸びて、見えている範囲の下へはみ出したときも、上へずらす**（4.179.0。`Save` と `Cancel` が隠れる）。
- 読む吹き出しを開く前に `willOpen('commentbubble')`。外の `pointerdown` で閉じる。**`event.button` が 0 でないときと、`isUnknownButton(event)`（IMP-244）が真のときは閉じない**（L1 のサイドボタンは `button` が 0 で届くので、`button` だけでは見分けられない。[BUG-064](../bugs/2026-12-13-bug-064-side-button-closes-menu-webkitgtk.md)。4.171.0 で書き直した）。**●の高さ（ペインの中。●の左右の余白も。FR-161）の `pointerdown` では閉じず、続く `click` で決める**——開いている●なら閉じてフォーカスを●へ戻し、別の●ならそちらを開く（UI-059。余白の分は 4.179.0。`pointerdown` で閉じると、続く `click` で開き直す。IMP-249 の文字色の一覧と同じ事情。4.171.0）。**本文の文字の選択と `#commentbtn` は、閉じる契機に数える。**
- **開いたら、フォーカスを吹き出しの器（`tabindex="-1"`）へ移す**（4.179.0。中のボタンに置くと、`Enter` の 2 度押しで `Edit` が働く）。`Tab` で `Edit`・`Delete`・`Add comment` へ移れる。中のボタンを押せなくするとき・組み立て直すときも、先に器へ移す。
- **コメントの文・控えた文字は、必ず `textContent` で入れる**（FR-160, IMP-220）。改行は CSS（`white-space: pre-wrap`）で出す。1 行に省略した控えた文字には、全文を `title` に入れる（IMP-247）。
- **`state.editable` が偽なら、吹き出しの中の `Edit`・`Delete`・`Add comment` を `disabled` にする**（FR-161 の「書けないとき」。4.171.0）。開いている間に変わったら（`document:removed` など）合わせ直す。

**入力欄**（FR-161, UI-059）

- 開く前に、コメントを書ける文書か（`state.editable` と `isCommentPaneShown()`）を見て、`refuseIfEditing()` で拒み、**編集モードを始めている途中（`deps.isEditModeStarting()`。IMP-260）なら何もせず**（4.171.0）、`openBox`（IMP-264）を待つ。**待つ間（開きかけ）は、●を押しても読む吹き出しを開かず、ペインも隠さず、`refuseIfEditing()` で拒む**（4.179.0。器は 1 つなので、開くと入力欄と重なり、後で外を押したときに入力欄ごと消えて、編集欄が開いたまま閉じられなくなる）。`placeholder` は `S.commentPlaceholder` とする。**5 色の●（IMP-282。4.186.0。灰は 4.317.0）**と、**`textarea.comment-input`** と、`Save`（空白だけの間は `disabled`）/ `Cancel`（`.edit-actions`）を置き、フォーカスを移す。付ける相手（`S.commentLine(行)` と控える文字）を上に出し、その範囲を仮にハイライトする（IMP-281。**開いている間に本文の文字のノードが替わったら（検索の印など）、`rangeOfAnchor` で範囲を取り直す**。4.179.0）。
- `Ctrl+Enter` で確定、`Enter` は改行（`stopPropagation()`。検索へ回さない）。**`Tab` は奪わない**（字下げに使わない。FR-161）。`Esc` はここで扱わない（IMP-244 の (4)）。IME の変換中は何もしない。
- **確定**: `canSubmit()` が真なら、`markSubmitting(true)` で `Save` を押せなくし、**入力欄は `readOnly` にする**（`disabled` にすると、その時点でフォーカスが `body` へ落ちる。4.171.0）。**●とハイライトを先に出して**（NFR-012）から、`api.addComment(req)` / `api.updateComment(index, req)` を呼ぶ。`req` は `CommentRequestDTO`（IMP-324）で、行番号・控える文字・文と、**入力欄を開いたときの `state.commentRev`** を持つ（確定のときの値ではない。番号はその一覧の中のものなので、開いた後に一覧が替わっていれば `stale` になる。4.179.0）。
- **結果**: `error` も `stale` も無ければ、`applyCommentList(result.list)` → `closeBox()` → `focusViewer()`。**`stale` なら、入力欄を入力ごと残し、通知しない。ただし、控えた外部の更新か削除があれば、`canSubmit()` の警告を出す**（コードブロックの編集欄と同じ。FR-143, FR-145。後の文は 4.171.0 で書き足した）。`error` なら入力欄を残して `notify`（`comment-rejected` は警告。IMP-315）。**先に出した●は、失敗したら消す。** `Promise` が拒否されたとき（呼び出しそのものの例外も。4.179.0）は `stale` と同じに扱う。**`stale` と `error` では、入力欄を書ける状態に戻し、`canTakeFocus()`（IMP-264）が真なら入力欄へフォーカスを戻す**（UI-055 と同じ。待つ間に利用者が移した先の枚やダイアログからは奪わない。4.171.0）。**応答が届いたときに、フォーカスが吹き出しの中にも `body` にも無ければ（検索バーへ移ったなど）、成功でも失敗でも動かさない**（4.179.0）。**応答を待つ間（`readOnly`）は、右クリックの `Paste` でも文字を入れない**（`replaceInInput`。IMP-264。4.179.0）。
- **直すときの行番号と控える文字**（FR-161）: `locateAll` で見つかっていれば、いまの行の番号（控えた文字の無いものは、●が出ている行。上のまとめ直しと同じ）と、いまの本文から作り直した控え（`anchorFromRange` / `anchorFromLine`）を渡す。見つかっていなければ、受け取ったものをそのまま渡す（行番号が文書の行数を超えていても、丸めずに渡す。Go は、今のコメントと同じ値なら受け付ける。IMP-139。4.171.0）。

**1 つずつ**（4.171.0。Claude の案。FR-161 の「1 つ済むまで次を受け付けない」）

- **コメントの書き込み（付ける・直す・消す・まとめ直す・すべて消す・コメントの操作を戻す取り消しとやり直し）の応答を待つ間は、次のコメントの操作と、入力欄を開くことと、取り消し・やり直し（編集モードの間も）を受け付けない。** 吹き出しの `Edit`・`Delete`・`Add comment` は `disabled`、上端のメニューの項目は淡色にし、行を押す・`Comment` のボタン・右クリックの項目・`Ctrl+Z` では何もしない。`commentwait.js` が「待っている途中」のものを持ち、入口ごとに見る（`editmode.js` の取り消しとやり直しへは `isCommentPending()` で知らせる）。
- **待ち終えるのは次のときとする。** 応答が届いた（`redraw` でないとき）／`redraw` なら、`state.commentRev` が送ったときの値より大きくなった（その `document:changed` を写した。**応答より先に届いていれば待たない**）／**`error` イベントが届いた・文書が切り替わった・状態画面へ移った・削除を知らされた**（書き込みの後の読み直しだけが失敗すると、`document:changed` は届かない。IMP-195）。取り消しとやり直しでは、`changed` が真で `comments` が `null` なら `redraw` とみなす。**このときは、一覧の版ではなく、送った後に文書が描かれたことで待ち終える**（4.179.0）——本文だけが戻ったとき（チェックボックスなど）は、一覧の版が変わらない（IMP-109 の `crev`）ので、版を待つと終わらない。
- **編集モードの間の取り消し・やり直しは、続けて押せる**（4.179.0。FR-143）。応答を待つ間、止めるのはコメントの操作だけとする——取り消しは一覧の版を持たないので、取り違えない。**止めるのは、送ったすべての応答が届き、描き直しを待つものの数だけ描き直しが届くまでとする**——1 つ目の描き直しでやめると、残りで一覧がずれる間に次の操作を受け付ける。編集欄が開いていて控えた描き直しは 1 つにまとまるので（IMP-264）、当てたときではなく届いたときに数える。コメントの操作の応答を待つ間は、上のとおり受け付けない。
- **届いた応答が前の文書のものなら（待つ間に文書が切り替わった）、何もしない**（先に見せた●を戻すこともしない。新しい文書の一覧は版が大きいので、上書きもされない）。
- **応答を待つ間に先に見せている●は、まだ一覧に無い。** 右クリックメニュー（`dotMenu`）は、付けている途中のコメントの色と完了で組み立て、項目はどれも押せなくする（4.196.0。4.195.0 までは、一覧を引いて例外になり、メニューが出なかった）。
- 続けて送らない理由: コメントは番号と一覧の版で指す（IMP-324）。前の応答の前に送ると必ず `Stale` になり、消したコメントが理由も無く戻る。**送る直前の版に付け替える作りにしない**——版の照合は、古い一覧で作った指示が別のコメントや別の文書に当たるのを防ぐためのもので、付け替えると守りが働かない（IMP-109）。列に並べて順に送る作りも、描き直しを控える入力欄（IMP-264）と互いに待ち合う形ができるので採らない。
- ふつうは一瞬である（書き込みと、解き直しが 2 回）。大きな文書で描き直しを伴うときは数秒になりうる。

**消す**: `refuseIfEditing()` の後、●から先に除いて見せ、`api.deleteComment(index, state.commentRev)` を呼ぶ。失敗したら戻して `notify`（**待つ間に利用者が別の●を開いていれば、その吹き出しには触らない**。4.179.0）。確認は出さない（FR-161）。**●のメニューでは、メニューを開いたときに指していたコメント（番号と一覧の版）を消す・直す**（4.179.0。開いている間に一覧が替わると、同じ●が別のコメントを指す）。吹き出しに残りがあれば出し直し、無ければ閉じて本文ペインへフォーカスを移す。

**まとめ直しとすべて削除**（FR-162。4.170.0）

- `#btn-commentmenu` の `click` で `deps.openButtonMenu(button, entries)` を呼ぶ。項目の並びは UI-059、淡色にする条件は FR-162 の表に従う（4.186.0 で増えた。`commentmenu.js` の `openCommentMenu`）。**点線の丸と「行を押して付ける」は、ボタンの上では働かせない**（ペインの `pointermove` と `click` は、ボタンの中なら何もしない）。
- どちらも `refuseIfEditing()` の後に呼ぶ。読む吹き出しが開いていれば閉じる。
- **まとめ直し**: `locateAll`（IMP-281）の結果から、一覧の順に行の番号の並びを作る。**控えた文字の無いもの（`kind` が空）で、画面に無い行を指すものは、●が出ている行（`rowOfLine` が返した目印の行）の番号にする**（FR-162 の「いま●が出ている行の番号」。4.171.0）。（元の文字が見つからないものは、`locateAll` が返す「書いてある行番号」のまま。文書の行数を超えていれば最後の行にする——超えた番号を Go は受け付けない。IMP-139）。`api.moveCommentsToEnd(lines, state.commentRev)` を呼ぶ。●は動かないので、先に見せるものは無い。**閉じた折りたたみの中のものも番号を渡す**（位置は求めてある。出していないだけである）。
- **すべて削除**: ●とハイライトを先に消して見せ、`api.deleteAllComments(state.commentRev)` を呼ぶ。失敗したら戻す。
- **知らせ**: `changed` が真なら、`count` から `S.commentsMoved(count)` / `S.commentsDeleted(count)`（まとめ直しで `count` が 0 なら `S.commentsUpdated`。行番号と色のどちらを直したときも同じ文言。4.317.0 で名前と文言を改めた）を情報で出す。まとめ直しで `changed` も `stale` も偽で `error` が無ければ `S.commentsInPlace` を出す。`stale` は知らせない。`error` は `notify`（`comment-rejected` は警告）。終えたら `focusViewer()`。

**応答の写し方**（`applyCommentList(list)`）: **`list` が `null` なら何も写さない**（`redraw` が真のとき）——本文の行番号が動いており、新しい一覧は `document:changed` と一緒に届く（4.170.0。途中のコメントを消した・行数を変えて直したときも。入力欄が開いていた間に届いた描画は控えてあり、入力欄を閉じると当たる。IMP-264）。`list.rev` が `state.commentRev` より小さければ写さない。`state.comments` / `state.commentRev` / `state.doc.lineCount` を写し、`updateStatus()` と位置の求め直しを行う。**一覧より古い描き直し（入力欄を開いている間に控えたもの）を後で当てるときは、`doc.lineCount` も一覧と一緒に届いた値に直す**（`prepareComments`。4.179.0。行数だけが、足す前の値に戻る）。**`renderDocument` は呼ばない**（FR-161 の「本文を描き直さない」）。

**`Comment` のボタン**（`#commentbtn`）

- `selectionchange` では消すことだけを行い、出すのは `pointerup` と `keyup` の後（ドラッグの途中で出さない。UI-059。選択の中をクリックしたときは離した後に外れるので、次のタスクで見る。4.179.0）。条件は `canAddComment(range)`。位置は、選択の中の最後の文字の矩形の右下とし、`#viewer` の内容の座標で置く（4.179.0。`Range.getClientRects()` は、全選択では大きな文書で数百 ms かかる）。**`tabindex="-1"` とし、`Tab` では移れない**（4.179.0）——L1 では、移った時点で選択が外れてボタンが消え、フォーカスが `body` へ落ちる。文字を選ぶ操作と同じくマウスで使う（UI-059 の「キーボード」）。
- **`mousedown` で `preventDefault()` し、フォーカスを動かさない。** 押したときに使う範囲は、出したときに控えた `Range` の複製とする（L1 は、要素へフォーカスを移すと選択を解除する。[BUG-019](../bugs/2026-09-21-bug-019-context-menu-copy-webkitgtk.md)）。

**4.186.0 で変えたもの**

- 色と完了・未完了の移動・`Hide done` は IMP-282 が定める。上の「点」（`data-has-comments`）の条件は、未完了のコメントがあるとき、に改めた。
- **上端のメニューの項目**は UI-059 の順とする。数の表示は `role="presentation"` の行とし、`↑` / `↓` では止まらない。`Hide done` と `Turn gray when done`（4.317.0。IMP-282）は `menuitemcheckbox` とする。
- **図の表示のままペインを押したとき・`Add comment` を選んだとき**は、図全体のコメントにする（FR-161, MD-093）: `anchorFromLine`（IMP-281）が、コードの中身の最初の空でない行の番号と、その頭の文字を返す。コードの表示では、押した行の行全体のコメントになる（普通のコードブロックと同じ）。
- **図の表示では、その図のコードに付いたコメントを、図の上端の 1 つの●にまとめる**（FR-160）。`locateAll` が返した行を含む図のブロックが、図の表示なら、縦の位置を図の上端とする（`rowOfLine` が返す位置と同じになる。IMP-267）。コードの表示に替えると、`#markdown` の子の変化で位置を求め直し、1 行ずつの●になる。
- 表の拡大画面を開いている間（IMP-259）は、求め直しも置き直しもしない。

### IMP-281: コメントの位置とハイライト **MUST**

FR-160 / FR-161 / MD-093 / DSP-132 を実装する（4.169.0）。配置は `js/commentpos.js`（探す・控えを作る）と `js/commentmark.js`（ハイライト）。

```js
// js/commentpos.js — 自前のモジュールのうち commentindex.js（本文の文字の索引。refs.js だけを import する）だけを import する（描画スモークが直接読む。BR-054）
export function buildIndex(root)                 // 本文の見えている文字を 1 本につなぎ、文字の位置 ↔ ノード・行の対応を持つ
export function locateAll(index, comments, lastLine)  // [{ line, range, lost }]。range は選んだ文字のものだけ。lastLine は文書の行数（省くと、目印のある最後の行。4.179.0）
export function rangeOfAnchor(index, anchor)     // 作った控え 1 つの範囲を求め直す（4.179.0）
export function anchorFromRange(index, range)    // { line, kind: 'text', before, quote, after, range }。控えられる文字が無ければ null。range は実際に控えた範囲（4.179.0）
export function anchorFromLine(index, line)      // { line, kind: 'line', quote } か { line, kind: '' }（文字の無い行）

// js/commentmark.js
export function showMarks(marks)                 // CSS Custom Highlight API。使えないエンジンでは何もしない。marks は [{ range, color, done, current }]（4.187.0。下の「ハイライト」）
export function clearMarks()
```

**文字の並べ方**（`buildIndex`）

- `#markdown` のテキストノードを文書の順に集め、**続く空白と改行を半角空白 1 つに詰めて**つなぐ（控える文字と同じ形。MD-093）。行の目印（IMP-129）を持つまとまり（段落・見出し・リストの項目・表の 1 行・**1 つのコードブロック**。`refs.js` の `lineOf` で鍵を確かめる）の境目には区切りを入れ、**探すときに境目をまたがない**。コードブロックの中の改行は、ほかの空白と同じく半角空白 1 つに詰める（何行かをまとめて選んだものを探せる。FR-161）。**空白とみなすのは MD-093 の 5 つだけとする**（正規表現の `\s` は全角の空白と NBSP も含むので使わない。4.171.0）。
- **生 HTML のブロックは、直前の `span.line-mark`（IMP-129）の行を持つ 1 つのまとまりとする**（FR-161。4.171.0）。範囲は、その目印の後ろから、次に鍵の合う目印を持つ要素か、次の `span.line-mark` の手前までとする（書き手の要素には目印が付いていない）。
- **入れないもの**（4.171.0 で書き直した）:
  - **（図のブロックは、4.186.0 で「入れるもの」に改めた。下の「図のブロックの文字」。以下は数式だけの決まりとして読む）数式（`.math-inline` / `.math-block`）と図のブロック（鍵の合う mermaid / plantuml / wavedrom の `.code-block`）の中は、描く前・描けなかったとき・`GitHub view` でコードのまま見せている間も入れない**。行全体のコメントだけを付けられる所であり（FR-161）、描く前だけ入れると、描き終えたときに同じ文字が見つからなくなる。行の番号は、器の目印で持つ
  - **読み込めなかった画像の代替テキスト（`.img-broken`）**（4.179.0。画像には控える文字が無い（FR-161）。読めるようになると、同じ文字が見つからなくなる）
  - 自前の部品の文字（検索の走査から外すもの（IMP-241）と同じ一覧）、Front Matter の `front-matter-body`（行の目印が無い。`GitHub view` でしか見えない）
- **見えていなくても入れるもの**（位置は求めるが、●は見えるまで出さない）: **閉じた `<details>` の中**と、**隠した Front Matter**。外すと、同じ文字が本文の別の所にあるときにそちらへ●が付き、まとめ直し（FR-162）で誤った行番号をファイルに書く（4.171.0）。**Front Matter は、見せている方（表か原文）だけを入れ、非表示の間は表（読めなければ原文）を入れる**——両方を入れると、同じ文字が 2 度出ることになる。
- **`GitHub view` の間だけ数式で出している文字（`data-as-math` を持つもの。IMP-269）は、数式の要素の中を見ずに、控えた文字を入れる**（4.219.0。[BUG-158](../bugs/2026-12-27-bug-158-front-matter-math.md)）。既定の表示で値に付けたコメントが `GitHub view` でも見つかり、逆も同じになる。索引の部分には文字のノードの代わりに要素（`box`）を持たせ、範囲（`range`）の端がそこにかかるときは、数式の全体に広げる。`anchorFromRange` も、数式の全体を 1 つの文字の並びとして控える。
- 行の番号は、その文字を含むまとまりの目印の行とする。コードブロックと原文は `span.line` の順番で 1 行ずつ数える（IMP-267 と同じ）。

**探し方**（`locateAll`。FR-160）

1. `kind` が空なら、書いてある行番号をそのまま使う（最後の行を超えたら最後の行）。
2. `text` は `before + quote + after` を、`line` は `quote` を、つないだ文字の中ですべて探し、**書いてある行番号に最も近い所**を選ぶ（同じ近さなら前の方）。`line` は、まとまりの頭（コードブロックでは行の頭）にあるものだけを候補にする。
3. 見つからなければ、`text` は `quote` だけで、`line` は頭の 12 字だけで探し直す。
4. それでも無ければ `lost` を真にし、行は書いてある行番号とする（最後の行を超えていれば最後の行。1 と同じ。4.171.0）。

- **控えた文字（`before`・`quote`・`after`）の続く空白も、半角空白 1 つに詰めてから探す**（4.179.0。MD-093。手で書かれたものは詰めてあるとは限らない）。
- **全部の一致を数え上げるので、短い文字がたくさん出る文書では時間がかかりうる。** 1 つのコメントで調べる候補は 5,000 までとする（Claude の案。超えた分は見ない）。実現性検討の測りでは、400 個のコメントで Windows 7 ms・Linux 8 ms だった。**1 MB の文書の 400 個では W1 約 45 ms・L1 約 70 ms かかるので、つないだ文字が同じ間は、控えごとに前の結果を使い、範囲だけを取り直す**（4.179.0）。
- **確かめた精度**（同じ検討。文書の途中に行を足した写しで、正しい行へ戻った割合）: 文字を選んだもの 1,199 / 1,200、行全体 1,684 / 1,690。行番号だけでは 2 割に満たない。

**控えの作り方**

- `anchorFromRange`: 選択の始まりのあるまとまり（FR-161 の「段落」）の中だけに詰め、選んだ範囲の先頭から 200 字で切る（FR-161 の「最初の段落に入っている分」。**字は符号位置で数え、その境目で切る**。MD-093。4.171.0）。前後の空白を除いて空なら `null`。**文書の中で 1 度しか出なければ前後を付けない。** 何度も出るなら、**前と後を 1 字ずつ一緒に足してから**（まとまりの端か 40 字に届いた側は、そこで止める）、1 度しか出ないかを確かめ、1 度になったら止める（例: 3 つの段落 `朝の…`・`昼の…`・`夜の…` にある `くり返し` のうち `昼のくり返し作業です。` のものは、`昼の[くり返し]作業` になる。片側ずつ足すと別の控えになり、ファイルに書かれる内容が決まらない。4.172.0）。
- `anchorFromLine`: まとまりの頭（**コードブロックでは、押した行の頭**）から 24 字。同じ書き出しがほかにあれば 6 字ずつ、最大 60 字まで延ばす。**ほかにあるかは、前後の空白を除いた、控える文字そのもので見る**（4.179.0。24 字目が空白だと、除いた 23 字では別の行にも当たりうる）。文字が無ければ `kind` を空にする。

**ハイライト**（`commentmark.js`）

- `CSS.highlights` に、**色ごとの `mv-comment-red` / `-yellow` / `-blue` / `-green` / `-gray` と、開いている間の `mv-comment-red-current` ほか 4 つ**の 10 の名前で登録し（4.317.0。それまでは、灰が無く、完了したものの `mv-comment-done-current` があった）、色は CSS の `::highlight()` で与える（DSP-132, DSP-134。4.187.0 で名前を決めた。4.186.0 までは `mv-comment` と `mv-comment-current` の 2 つ）。`marks` の 1 つは、範囲・色（`''` は黄）・完了・開いているか、である。**完了したものは、開いている間だけ、その色の名前で塗る。** 当てはまるものが無い名前は登録しない。`priority` は、奥から **灰・緑・青・黄・赤・灰・緑・青・黄・赤（後ろの 5 つは、開いている間のもの）** の順に大きくする（重い色と、開いているものを手前に。DSP-134）。**本文に要素を足さない**——検索（IMP-241）と修飾（IMP-265, IMP-266）が本文の要素と文字を数えているためである。
- **`CSS.highlights` が無いエンジンでは何もしない**（●だけが出る。FR-160）。判定は `'highlights' in CSS` で行い、エンジンの名前を見ない（NFR-061）。
- 本文の文字のノードが分かれる・置き換わる処理の後は、範囲を取り直す（気づくのは IMP-280 の見張り。4.171.0）。
- **登録し直す前と、登録を外す前に、前に登録した `Highlight` の `clear()` を呼ぶ**（`showMarks` と `clearMarks`。4.323.0。[BUG-238](../bugs/2026-12-31-bug-238-comment-highlight-remains-webkitgtk.md)）。WebKitGTK は、`CSS.highlights.delete(名前)` と、別の `Highlight` への置き換えだけでは、前に塗っていた所を描き直さない——完了・削除したコメントの色が、画面に残る。**どちらのエンジンでも同じ処理にする**（エンジンの名前で分けない。NFR-061）。4.322.0 までは「登録し直すだけで、前の範囲を手で外さない」としていた。

**図のブロックの文字**（FR-160。4.186.0。上の「入れないもの」のうち、図のブロックの行を改める）

- **鍵の合う図のブロックは、`data-source` の文字を 1 行ずつ索引に入れる**——描く前・描いた後・描けなかったとき・`GitHub view`・コードの表示のどれでも同じとする（どの状態でも、同じコメントが同じ行で見つかる）。行の番号は「器の行 ＋ i」（IMP-267。器の行は中身の 1 行目）とする。数式は今までどおり入れない。
- 索引の各部分は、文字のノードの代わりに、「図のブロックと行」を指せるようにする。`range` は、原文が見えている間だけ、見えている `pre` の `span.line` から作り、図の表示の間は `null` とする（ハイライトは出ない）。**`lost` は、文字が見つかれば偽**とする。
- `anchorFromRange` は、見えている原文の選択なら、普通のコードブロックと同じに控えを作る。前後の文字（`before` / `after`）も、`data-source` の同じ行から取る。
- `anchorFromLine` は、図の表示なら、**コードの最初の空でない行の番号と、その頭の文字を返す**（器の行の番号ではない。4.187.0 で書き直した。上の IMP-280）。すべて空なら `kind` を空にし、器の行の番号を返す。
- **生 HTML で書いた偽の図のブロックの `data-source` は、索引に入れない**（鍵が合わない。NFR-030。4.187.0）。
- 索引に入れる図のコードは、画面の文字と同じ決まり（続く空白を 1 つに詰める。空白は 5 つだけ）で扱う（MD-093）。
- **描画スモークの comments 部**（UT-836）は、図のブロックの行も、Go の書く形と突き合わせる。

### IMP-282: コメントの色と完了・未完了の移動 **MUST**

FR-163 / FR-164 / UI-059 / DSP-134 を実装する（4.186.0）。配置は `js/commentstate.js`（判断）・`js/commentnav.js`（移動）・`js/commentmenu.js`（メニューの項目）（後の 2 つは 4.191.0 で分けた）。

```js
export const COLORS = ['red', '', 'blue', 'green', 'gray'] // 一覧と入力欄の並び（重い順）。'' は黄。灰は 4.317.0
export function colorName(color)                     // S.commentColors から。'Must fix' ほか
export function labelOf(comment)                     // 吹き出しに出す名前。'Must fix' / 'Done (Must fix)' / 灰の完了は 'Done'（4.317.0）
export function colorAfter(comment, turnsGray)       // Done / Reopen を押した後の色（4.317.0）。turnsGray は state.commentGrayDone
export function heaviest(comments)                   // まとめた●の色。未完了のうち最も重い色。すべて完了なら、その中で最も重い色（4.317.0）
export function toneOf(comments)                     // 見た目を選ぶ名前。heaviest の値で、黄だけ 'yellow'（data-color に入れる。4.191.0）
export function visibleComments(comments)            // [{ index, comment }]。Hide done の間は、未完了だけ。index は元の一覧の番号
export function isDoneHidden() / toggleDoneHidden()  // モジュール変数。設定に保存しない。文書を替えても保つ
export function countComments(comments)              // { total, open, done, byColor }。byColor は、完了したものも含めて色ごとに数える（4.317.0）
export function nextOpen(places, from, backwards)    // 移る先の item。無ければ null。下の「移動」
```

**`Done` と `Reopen` の後の色**（FR-163。4.317.0）

- 色を決めるのは画面であり、Go へは今までどおり色と完了を一緒に送る（`markComment`。1 回の書き込みで両方が変わり、1 回の `Ctrl+Z` で両方が戻る）。Go に設定を見させない。
- `colorAfter({ color, done }, turnsGray)`: `turnsGray` が偽なら `color`。真なら、未完了のもの（これから完了にする）は `gray`、完了したもの（これから戻す）は、`gray` なら `''`（黄）、ほかは `color`。
- **`commentstate.js` は `state` を import しない**（画面に触れない判断だけを置く。描画スモークが直接読む）。呼び出し側（吹き出しのボタンと●のメニュー）が `state.commentGrayDone` を渡す。
- `Turn gray when done` を選んだら、`state.commentGrayDone` を反転して `saveConfig` を呼び、フォーカスを本文ペインへ移す（`Hide done` と同じ）。●と吹き出しは変わらない。

**書き込み**（`commentedit.js`）

- `markComment(index, color, done)`: 消すとき（IMP-280）と同じ流れとし、先に見た目を変えてから `api.markComment(index, color, done, state.commentRev)` を呼ぶ。失敗したら戻す。「1 つずつ」の対象に含める。**開いている吹き出しは閉じず、その場で中身だけを替える**（続けて色を替える・完了を外すため）。フォーカスは押したボタンに残す。**`Hide done` の間に完了にしたものは、その場で吹き出しと●から消える**——吹き出しに残りが無ければ閉じ、フォーカスは本文ペインへ移す（4.191.0）。
- **組み立て直した後のフォーカス**（4.191.0）: 応答を待つ間はボタンが押せないので、フォーカスは吹き出しへ移し、応答の後に、同じ役（`data-role`）と番号（`data-item`）のボタンへ戻す。**消したときは戻さない**（番号が詰まり、次のコメントの `Delete` に当たる）。待つ間に利用者がほかの所へ移していれば動かさない。
- 押せなくするのは書き込むボタン（色の名前・`Done`・`Edit`・`Delete`・`Add comment`。`data-writes` の印）だけとする（見た目は DSP-133。色の名前は、矢印だけを淡くする。4.330.0）。**行番号と控えた文字は、書けない文書でも押せる**（読むだけの操作。4.191.0）。
- 入力欄の色は、`CommentRequestDTO.comment.color` で送る。5 色の●は `role="radiogroup"` の中の `role="radio"` とし、`←` / `→` で移り、選んだものだけが `Tab` の相手になる。**●を押しても、入力欄からフォーカスを移さない**（続きを書ける）。**確定の応答を待つ間は選べない**（どちらも 4.191.0）。
- 吹き出しの色の名前は、`openColorList`（IMP-249）と同じ部品（`openButtonMenu`）で一覧を出す。
- `Delete all done` は、すべて削除と同じ流れで `api.deleteDoneComments(state.commentRev)` を呼び、知らせは `S.commentsDeleted(count)`。

**見せ方**（`commentview.js` / `commentdots.js` / `commentmark.js`）

- ●に `data-color`（`red` / `yellow` / `blue` / `green` / `gray`。4.317.0）を付け、色は CSS が与える（DSP-134）。**中のコメントがすべて完了なら、数に関わらず `icon-check` の `path` を写した SVG を入れる**（IMP-203 の `iconSvg`。4.317.0）。未完了が 1 つでもあれば、2 つ以上のときに数を出す。`aria-label` は UI-059 の形とする。
- **`Hide done` の間は、`visibleComments` を通した一覧で●・まとめ・吹き出しを作る。** 位置は、すべてのコメントについて求めたまま使う（まとめ直しがすべての行番号を要るため。FR-162）。
- ハイライトは、色ごとの名前（`mv-comment-red` など 5 つと、開いている間の 5 つ。DSP-132, DSP-134。4.317.0）で登録し、`Highlight.priority` に重さ（赤がいちばん大きい）を入れる。開いている間のものは、どの色よりも手前にする。完了したものは、吹き出しを開いている間だけ登録する。
- ツールバーの点（`data-has-comments`）は、**未完了のコメントが 1 つ以上あるとき**だけ付ける。

**移動**（`F8` / `Shift+F8` とメニュー。IMP-244）

- ペインを出しているときだけ働く。`refuseIfEditing()` で拒む。ダイアログ・拡大画面・メニューの間は働かない（IMP-244 の振り分け）。
- 並びは、未完了のコメントのうち●を出せるものを、`rowOfLine`（IMP-267）で求めた縦の位置の順に並べたものとする。同じ高さなら、ファイルに書かれた順。**閉じた折りたたみの中のものは、折りたたみの `<summary>` の下端の高さで並べ（見出しそのものに付けたものより後。4.196.0）、その中では文書の順とし、移るときに `openAncestorDetails` で開く。** 隠した Front Matter の中のものは入れない。
- 始まりは、読む吹き出しが開いていればその●の次（まとめた●なら、その●の最後の次）、無ければ、本文ペインの見えている範囲の上端より下（`Shift+F8` では下端より上）の最初のものとする。無ければ反対の端へ回る。
- **上端の `…` のメニューから移るときは、メニューを開く直前に開いていた吹き出しを、始まりに使う**（4.321.0。[BUG-235](../bugs/2026-12-31-bug-235-comment-menu-next-previous.md)）。メニューを開くと吹き出しは閉じるので（`sheets.js`。同時に開かない）、`moveToOpenComment` が始まりを求めるときには、もう残っていない。
  - `openCommentMenu` が、項目を作るときに、開いている吹き出しと一覧の版（`state.commentRev`）を控え、`Next open comment` / `Previous open comment` の `run` から `moveToOpenComment(backwards, from)` に渡す。**控えはそのメニューの項目だけが持つ**（メニューを閉じれば消える）。一覧の版が替わっていたら使わず、見えている範囲の端から始める
  - **マウスで `…` を押したときは、押した時点で吹き出しが閉じている**（`comments.js` の `onPointerDown`）。閉じる前に `view.left` へ移しておき、`openCommentMenu` がそれを受け取って空にする。`…` のほかを押したときは、`view.left` を空にする。キーで開いたとき（`click` の `detail` が 0）は、まだ開いているほうを使う
  - `F8` / `Shift+F8` は `from` を渡さない（今までどおり、開いている吹き出しから数える）
- **`nextOpen` の `places` は `[{ item, y, rank, done }]`**（●を出せるものだけ。並びの順は問わない。`item` は一覧の番号、`y` は縦の位置、`rank` は閉じた折りたたみの中での文書の順（1 から。中に無ければ 0）。`rank` は 4.196.0）、`from` は `{ y, rank, item }` とする（4.187.0）。`(y, rank, item)` の組で比べ（`comparePlaces`）、`from` より後ろ（`backwards` では前）の、未完了の最初のものを返す。無ければ反対の端から探す。完了したものは飛ばし、未完了が 1 つも無ければ `null`。**始まりが見えている範囲の端のときは、`item` に、同じ高さのものを飛ばさない値（`F8` は -1、`Shift+F8` は一覧の数。`rank` は 0 と `Infinity`）を渡す。**
- **折りたたみの中の順は、`commentplace.js` の `compareInFold(a, b)` が決める**（4.196.0）: その行の要素（`elementOfLine`。無ければ、選んだ文字を含む要素）の文書の順、同じ要素なら行の番号、選んだ文字の始まりの順。**閉じた中のものは、どれも同じ高さになる**ので、4.195.0 まではファイルに書かれた順になり、開くと順が入れ替わった。
- **折りたたみの `<summary>` の位置は、`commentplace.js` の `foldOf(at)` が求める**（いちばん外の、閉じた折りたたみ。その見出しも見えなければ `null`。4.191.0。`y` は見出しの下端。4.196.0）。行だけのコメントでは、`linerows.js` の `elementOfLine(line)` でその行の要素を引いてから探す。
- 移った先が見えていなければ、本文ペインの上から 1/3 の所に来るようにスクロールし（スムーズにしない。FR-041）、●の置き直しを待ってから吹き出しを開く。
- **1 つも無ければ `S.commentsNoOpen` を情報で出す。** `Hide done` には左右されない。

**行番号を押したとき**（FR-160, UI-059）

- 吹き出しの行番号と控えた文字のボタンは、位置が求まっていれば、その行へ移る。**描いた図のコードの行なら、`showCode(block)`（IMP-257）で替えてから移る。** 移ったら吹き出しを閉じ、その文字に、開いている間のハイライトを 2 秒だけ出す。元の文字が見つからないものでは、書いてある行番号の所へ移る。**一覧が替わったら、2 秒を待たずにやめる**（番号が別のコメントを指す。4.191.0）。

## 12.10 UI 文言（IMP-290 系）

### IMP-290: 文言の一元定義 **MUST**

UI-024 / AR-050 を実装する。

```js
// js/strings.js
export const S = {
  // ツールチップのみ英日併記（UI-024）。
  // キー表記は含めない。shortcuts.js の定義から組み立てる（IMP-244）
  tipBack:      'Back / 戻る',                       // UI-024（4.75.0）
  tipForward:   'Forward / 進む',
  tipOpen:      'Open / 開く',
  tipReload:    'Reload / 再読み込み',
  tipThemeDark: 'Dark theme / ダークテーマ',
  tipThemeLight:'Light theme / ライトテーマ',
  tipOutline:   'Outline / アウトライン',
  tipFileTree:  'File tree / ファイルツリー',
  tipOpenInEditor: 'Open in editor / エディタで開く',   // UI-024（4.39.0 で改名）
  tipEditMode:     'Edit mode / 編集モード',            // UI-024, FR-140
  tipStrike:       'Strikethrough / 取り消し線',         // UI-024, FR-146（4.75.0）
  tipColor:        'Text color / 文字色',                // UI-024, FR-147（ショートカットを持たない）
  tipAbout:     'About / アプリケーション情報',
  tipLineNumbers:       'Line numbers / 行番号',                           // UI-024, FR-028（4.116.0）。状態で変えない
  tipFrontMatterHidden: 'Front matter: Hidden / Front Matter: 非表示',      // UI-024, FR-029（4.116.0）。いまの見せ方を示す
  tipFrontMatterTable:  'Front matter: Table / Front Matter: 表',
  tipFrontMatterSource: 'Front matter: Source / Front Matter: 原文',
  tipGitHubView:        'GitHub view / GitHub の表示',                     // UI-024, FR-072（4.131.0）。状態で変えない
  tipComments:          'Comments / コメント',                              // UI-024, FR-160（4.169.0）。状態で変えない
  tipCommentsMarked:    'Comments / コメント (this document has open comments)', // 黄色い点を出している間の aria-label（UI-021。4.169.0）
  tipOverlayButtons:    'Overlay buttons / 本文に重ねるボタン',             // UI-024, FR-127（4.318.0）。状態で変えない
  tipDiagramStyle:      'Diagram style / 図の見た目',                       // UI-024, FR-073（4.169.0）。ショートカットを持たない

  // ファイルツリーペインの見出しのボタンとフィルターの選択肢も英日併記（UI-024。4.75.0）
  tipFilter:         (kinds) => `Filter / フィルター (${kinds.join(', ')})`,  // kinds は下の kind* の並び
  tipFilterMarkdown: 'Markdown / マークダウン (always shown)',
  tipFilterDiagrams: 'Diagrams / 図 (PlantUML, Mermaid, WaveDrom)',    // WaveDrom は 4.131.0
  tipTreeUp:         'Up / 上へ',                                        // UI-035, FR-039（4.131.0）
  tipFilterImages:   'Images / 画像',

  // ファイルツリーの並べ替えのボタンと選択肢も英日併記（UI-024, UI-034。4.116.0）。ボタンはいまの並び順を示す
  tipTreeSort:       (key, dir) => `Sort / 並べ替え (${key}, ${dir})`,  // key は sortName / sortCreated / sortModified、dir は sortAsc / sortDesc
  sortAsc:           'ascending',
  sortDesc:          'descending',
  tipSortName:       'Name / 名前',
  tipSortCreated:    'Date created / 作成日時',
  tipSortModified:   'Date modified / 更新日時',
  tipSortAscending:  'Ascending / 昇順',
  tipSortDescending: 'Descending / 降順',

  // それ以外はすべて英語（UI-024）
  paneFiles:   'Files',
  paneOutline: 'Outline',
  noHeadings:  'No headings',
  searchPlaceholder: 'Find in document',
  searchNoResults:   'No results',
  searchCount:    (i, n) => `${i} / ${n}`,        // DSP-160
  searchPrevious: 'Previous match',               // アイコンボタンの読み上げ名
  searchNext:     'Next match',
  searchClose:    'Close search',
  dropHint:    'Drop a file to open',            // UI-070（4.75.0。種類を名指ししない）
  outsideTree: '(outside tree)',
  treeMore:    (n) => `… and ${n} more`,          // DSP-112

  // ファイルツリーのフィルター（UI-033。4.75.0）。拡張子は ExtensionsDTO から渡す（FR-037）
  filterTitle:    'Show in tree',
  filterMarkdown: (exts) => `Markdown (${exts})`,
  filterDiagrams: (exts) => `Diagrams (${exts})`,
  filterImages:   (exts) => `Images (${exts})`,
  kindMarkdown:   'Markdown',
  kindDiagrams:   'Diagrams',
  kindImages:     'Images',

  // ファイルツリーの右クリックメニュー（UI-032。4.75.0）
  menuOpen:              'Open',
  menuOpenInEditor:      'Open in editor...',
  menuOpenContaining:    'Open containing folder',
  menuOpenInFileManager: 'Open in file manager',
  menuSetTreeRoot:       'Set as tree root',
  menuSetParentRoot:     'Set parent as tree root',
  menuCopyAbsolutePath:  'Copy absolute path',   // 4.101.0。v1.2.0-rc.2 までは menuCopyPath: 'Copy path'
  menuCopyRelativePath:  'Copy relative path',   // 4.101.0

  // ファイルツリーの並べ替えの枚と、項目のツールチップ（UI-034。4.116.0）
  sortTitle:      'Sort by',
  sortName:       'Name',
  sortCreated:    'Date created',
  sortModified:   'Date modified',
  sortAscending:  'Ascending',
  sortDescending: 'Descending',
  treeCreated:    (t) => `Created:  ${t}`,      // t はローカルの時刻の YYYY-MM-DD HH:mm（IMP-247）。Created: の後は空白 2 つ（UI-034）
  treeModified:   (t) => `Modified: ${t}`,
  treeCreatedUnknown:  'Created:  not available',
  treeModifiedUnknown: 'Modified: not available',   // UI-034（4.116.0。利用者の判断）

  // Front Matter を読めない理由（UI-057。4.116.0）。行が分からなければ括弧を付けない。YAML は行が手前にずれうるので near
  fmErrorYaml: (line) => (line ? `Cannot read the front matter as YAML (near line ${line}).` : 'Cannot read the front matter as YAML.'),
  fmErrorToml: (line) => (line ? `Cannot read the front matter as TOML (line ${line}).` : 'Cannot read the front matter as TOML.'),

  // 図の PNG 保存（UI-053, UI-058, UI-060, UI-104。4.116.0）。英語だけ（UI-024）
  tipSavePng:     'Save as PNG',               // 本文の図のボタン。拡大画面は expandbar.js のキーの表から `Save as PNG (S)` に組み立てる
  pngTitle:       'Save as PNG',               // 枚の見出しと aria-label
  pngScale:       'Scale',
  pngScaleValue:  (n) => `${n}x`,
  pngColors:      'Colors',
  pngLight:       'Light',
  pngDark:        'Dark',
  pngBackground:  'Background',
  pngFill:        'Fill',
  pngTransparent: 'Transparent',
  pngSave:        'Save...',
  pngSize:        (w, h) => `${w.toLocaleString("en-US")} × ${h.toLocaleString("en-US")} px`,  // 出来上がりの画素数（UI-058 の例 `1,580 × 380 px`。ツールチップと同じく 3 桁ごとに区切る。4.116.0。利用者の判断。ステータス領域の statusImageSize は区切らないまま）
  pngTooLargeAt:  (n, w, h) => `Too large at ${n}x (${w.toLocaleString("en-US")} × ${h.toLocaleString("en-US")} px).`, // UI-058 の例のとおり桁区切りを付ける（枚の行と同じ）
  pngTooLarge:    'Too large to save as PNG.',
  pngPreparing:   'Preparing the PNG...',      // 情報。保存ダイアログを出すまで消さない（UI-060）
  pngSaved:       (name) => `Saved ${name}`,   // 情報（UI-060）

  // 図の見た目の枚（UI-028。4.169.0）。英語だけ（UI-024）
  styleTitle:    'Diagram style',
  styleMermaid:  'Mermaid',
  stylePlantUML: 'PlantUML',
  styleWaveDrom: 'WaveDrom',
  styleDefault:  'Default',
  styleMono:     'Mono',
  styleClassic:  'Classic',
  styleGitHub:   'GitHub',
  styleColor:    'Color',
  styleNone:     'None',                       // 色を選ばない
  styleIndigo: 'Indigo', styleEmerald: 'Emerald', styleRose: 'Rose', styleAmber: 'Amber', styleMidnight: 'Midnight',

  // コメント（UI-059。4.169.0）。英語だけ（UI-024）
  commentButton:  'Comment',                   // 文字を選ぶと浮かぶボタン
  commentAdd:     'Add comment',               // 右クリックメニューと、吹き出しの下のボタン
  commentEdit:    'Edit',
  commentDelete:  'Delete',
  commentMenu:    'Comment actions',           // 上端のボタンのツールチップと aria-label（FR-162。4.170.0）
  commentMoveAll: 'Move all to end',
  commentDeleteAll: 'Delete all',
  commentsMoved:  (n) => `Moved ${n} ${n === 1 ? 'comment' : 'comments'} to the end. Press Ctrl+Z to undo.`,   // UI-060
  commentsDeleted:(n) => `Deleted ${n} ${n === 1 ? 'comment' : 'comments'}. Press Ctrl+Z to undo.`,
  commentsUpdated: 'Updated the line numbers and colors of the comments. Press Ctrl+Z to undo.',
  commentsInPlace: 'All comments are already at the end.',
  commentLine:    (line) => `Line ${line}`,
  commentQuote:   (text, more) => `"${text}${more ? '…' : ''}"`,   // 控えた文字。more は行の頭だけを控えたもの（4.179.0）
  commentDot:     (n, line) => (n === 1 ? `Comment on line ${line}` : `${n} comments on line ${line}`),  // ●の aria-label
  commentPlaceholder: 'Write a comment',
  commentLost:    'The commented text was not found. Showing the line it was on.',

  // 図のファイル（FR-025, FR-026。4.75.0）
  noDiagrams:  'No diagrams found.',

  // コードブロック（DSP-251）。アイコンだけのボタンに読み上げ名を与える（IMP-295）
  copy:        'Copy',

  // 図と画像・表のボタン（UI-053, UI-054）。ツールチップは英語だけ（UI-024）
  tipActualSize: 'Actual size',
  tipExpand:     'Expand',
  tipSort:       'Sort',
  tipEditBlock:  'Edit',              // コードブロックと図の編集のボタン（UI-053。4.75.0）

  // 拡大画面（UI-104, DSP-173）。キーの表記は expandbar.js のキーの表から足す（IMP-253）
  expandTitle:   'Expanded view',   // #expand-view の aria-label
  expandFit:     'Fit',
  expandActual:  '1:1',
  tipExpandFit:    'Fit',           // ツールチップは `Fit (F)` の形に組み立てる
  tipExpandActual: 'Actual size',
  tipZoomOut:      'Zoom out',
  tipZoomIn:       'Zoom in',
  tipExpandClose:  'Close',
  expandZoom:    (z) => `${z}%`,

  // 右クリックメニュー（FR-063, UI-085）
  menuCut:       'Cut',
  menuCopy:      'Copy',
  menuPaste:     'Paste',
  menuSelectAll: 'Select all',
  menuCopyLink:  'Copy link address',
  menuStrikethrough: 'Strikethrough',   // FR-146（4.75.0）
  menuTextColor:     'Text color',      // FR-147。サブメニューを持つ

  // 文字色の一覧（FR-147, DSP-141。4.75.0）。名前と順は FR-147 の表
  colorRed: 'Red', colorOrange: 'Orange', colorYellow: 'Yellow', colorGreen: 'Green',
  colorBlue: 'Blue', colorPurple: 'Purple', colorGray: 'Gray', colorDefault: 'Default',

  // 編集モード（UI-055, DSP-126）
  editModeBadge: 'Edit mode',
  save:          'Save',                // 編集欄（UI-055。4.75.0）。Cancel は下の cancel を使う

  // 見出しのアンカー（IMP-227, DSP-023）。アイコンだけのリンクに読み上げ名を与える
  headingAnchor: 'Link to this section',

  // ステータス領域（DSP-150）
  statusLines: (n) => `${n} lines`,
  statusZoom:  (z) => `${z}%`,
  statusEditor:(name) => `Opened in ${name}`,   // FR-090, DSP-151
  statusImageSize: (w, h) => `${w} × ${h} px`,  // 画像ファイル（UI-060, DSP-150。4.75.0）
  statusFileSize:  (bytes) => formatSize(bytes),      // util.js。1024 未満は B、1 MB 未満は整数の KB、それ以上は確認画面と同じ MB（DSP-150, DSP-181）

  // 状態画面（DSP-181）
  welcomeTitle:   'Open a file',                 // UI-052（4.75.0。種類を名指ししない）
  welcomeHintOpen:'Press Ctrl+O to choose a file',
  welcomeHintDrop:'Or drop a file onto this window',
  welcomeHintTree:'Use the file tree to browse documents',
  openAnyway:     'Open anyway',
  rendering:      'Rendering...',                // Open anyway を押した後（FR-016, UI-052。4.81.0）
  largeTitle:     'This file is large.',
  largeHint:      'Rendering may take a while.',
  tooLarge:       (limit) => `Maximum size is ${limit}.`,
  renderError:    'Failed to render this document.',

  // PlantUML の図を描かなかった理由（FR-024, DSP-272）。図の代わりに本文中へ併記する
  pumlInclude:     'Include directives are not supported.',
  pumlUnsupported: (maxPx) => `PlantUML could not render this diagram. It may be unsupported or larger than ${maxPx.toLocaleString("en-US")} px.`, // 上限は puml.js の定数（4.96.0。BUG-030）
  pumlFailed:      'PlantUML rendering did not complete.',

  // WaveDrom の図を描けなかった理由（FR-150, MD-088, DSP-274。4.131.0）
  waveSyntax:   (message) => `WaveDrom: ${message}. JavaScript expressions are not supported.`,  // message は JSON5 の文言（行と桁を含む）
  waveKind:     'WaveDrom needs "signal", "reg" or "assign".',
  waveTooLarge: 'This diagram is too large to draw.',
  waveFailed:   'This diagram could not be drawn.',
  waveAlt:      'WaveDrom diagram',            // 図の img の alt

  // 情報ダイアログ（DSP-171）
  appName:      'MarkView',                    // 見出し。固有名だが画面に出る
  aboutVersion: (v, c) => (c ? `Version ${v} (${c})` : `Version ${v}`),  // コミットが空なら括弧を省く
  aboutVendor:  (name, version) => `${name} ${version}`,  // Bundled 行の 1 項目
  aboutAuthor:     'Author',
  aboutRepository: 'Repository',
  aboutLicense:    'License',
  aboutEnvironment:'Environment',
  aboutBundled:    'Bundled',
  aboutLicenses:   'Third-party licenses',
  close:           'Close',

  // エディタ選択ダイアログ（UI-103, DSP-172）
  editorTitle:  'Choose an editor',
  editorOther:  'Other...',
  editorMissing:'(not installed)',
  editorNone:   '(no file chosen)',
  editorBrowse: 'Browse',
  editorOpen:   'Open',
  cancel:       'Cancel',

  // エラー（IMP-315 の Kind に対応）
  errNotFound:    (p) => `File not found: ${p}`,
  errPermission:  (p) => `Cannot access: ${p}`,
  errNotSupported:(p) => `Not a supported file: ${p}`,   // not-supported（4.75.0。v1.1.0 の errNotMarkdown）
  errLinkNotFound:(h) => `Link target not found: ${h}`,
  errClipboard:   'Failed to copy.',
  errDialogFailed:'Cannot open the file dialog.',   // dialog-failed（FR-010。4.130.0。BUG-067）
  errRemoved:     (p) => `File was deleted: ${p}`,
  errEditorFailed:'Failed to start the editor.',
  errEditorSelf:  'MarkView cannot be used as an editor.',
  errEditConflict:'The file changed on disk and was not saved.',   // IMP-315 の edit-conflict
  errEditFailed:  (p) => `Failed to save: ${p}`,                    // edit-failed
  errPaste:       'Failed to paste.',                               // paste
  errOpenFailed:  (h) => `Cannot open: ${h}`,                       // open-failed（FR-050, FR-036。BUG-013）
  // 4.75.0。いずれも警告（UI-060, DSP-151）
  errEditRejected:  'This change would alter the document structure and was not saved.', // edit-rejected
  errCodeLocked:    'This code block cannot be edited in MarkView.',                      // code-locked
  errFormatRejected:'This formatting cannot be applied here.',                            // format-rejected
  errCommentRejected:'Comments cannot be added here: the document ends inside an unclosed block.', // comment-rejected（FR-161。4.169.0）
  warnFormatWidened:'The whole strikethrough was removed.',                               // format-widened
  warnEditBusy:     'Save or cancel the open edit first.',                                // edit-busy
  warnEditHeld:     'The file changed on disk. Cancel the edit to see the changes.',      // edit-held
  warnEditRemoved:  'The file was deleted. The edit cannot be saved.',                    // edit-removed
  warnRemovedEditing: (p, editMode) => `File was deleted: ${p}. ${editMode ? 'Edit mode ends when you close the edit.' : 'Your comment cannot be saved.'}`, // removed-editing（FR-110。編集モードでないときの 2 文目は 4.171.0）
  warnEncodingEditing: (editMode) => `Some characters were replaced. ${editMode ? 'Edit mode ends when you close the edit.' : 'Your comment cannot be saved.'}`, // encoding-editing（FR-110。同じ）
  warnEncoding:   'Some characters were replaced.',
  // 図の PNG 保存（IMP-315。4.116.0）。いずれもエラー（UI-060）。name はベース名（Go はパスを返さない。FR-123）
  errPngCreate:     'Cannot save the PNG: the image could not be created.',        // png-create（フロントエンドだけで決める。IMP-255）
  errPngInvalid:    'Cannot save the PNG: the image is not valid.',               // png-invalid
  errPngExists:     (name) => `Cannot save the PNG: ${name} already exists.`,      // png-exists
  errPngPermission: (name) => `Cannot save the PNG: cannot write to ${name}.`,     // png-permission
  errPngSameFile:   (name) => `Cannot save the PNG: ${name} is the open document.`, // png-same-file
  errPngFailed:     'Cannot save the PNG: the file could not be written.',        // png-failed
};
```

- **文言は、配布物（`frontend/js/strings.js`）・利用者向け文書（`docs/troubleshooting.md`）・描画スモーク（`scripts/smoke`）と一致させる。** PlantUML の 2 つの理由（`pumlUnsupported` / `pumlFailed`）と `aboutVersion` は、v1.0.0 から実物とこの節が食い違っていたため、4.44.0 で実物に合わせた。**この節の文言を変えるときは、実物・文書・`scripts/smoke` を同じ変更で直す。**

- **`errNotMarkdown` を残さない**（4.75.0）。種別の名前ごと `not-supported` / `errNotSupported` へ改めた（IMP-315）。古いキーを参照する箇所が残っていれば、読み込みの時点で気づける。
- **`tipEdit` を残さない。** v1.0.0 の `Edit / 編集` は、編集モード（`tipEditMode`）と並ぶと区別がつかない（UI-024 の NOTE）。キーの名前ごと `tipOpenInEditor` へ改め、古いキーを参照する箇所が残っていれば読み込みの時点で気づけるようにする。
- **図の PNG 保存の文言は Claude の案である**（`Preparing the PNG...` と `png-*` の 6 つ。4.116.0。UI-058 と UI-060 の例の文言はそのまま採った）。`png-exists` / `png-permission` / `png-same-file` の名前は `ErrorDTO.path` から採る（Go が入れるのはベース名だけ。IMP-315）。

- **どこからも参照されていない文言を残さない**（4.130.0。[BUG-044](../bugs/2026-12-13-bug-044-open-anyway-rendering-label.md)）。文言を足す作業と使う処理を書く作業が分かれると、文言だけが用意されて使われない形が残る（`rendering` がそうだった）。CI が確かめる（BR-052。このファイルの中の種別の対応表からの参照も、使われているうちに数える）。
- 引数を取る文言は関数として定義し、呼び出し側で文字列を組み立てない。表示文言の全体像がこのファイルだけで読める状態を保つ。
- `IMP-315` の `Kind` と、ここのキーを 1 対 1 で対応させる。未知の `Kind` を受け取った場合は `ErrorDTO.message` をそのまま表示する。
- `DocumentDTO.warnings`（IMP-302）も同じ `Kind` の並びであり、同じ対応表で文言を選ぶ。こちらにはフォールバックの `Message` がないため、未知の `Kind` は無視する。
- **ツールチップのキー表記だけは例外とし、この定義に含めない。** ショートカットの割り当ては `shortcuts.js` の 1 箇所で管理しており（IMP-244）、キー表記を文言側にも書くと二重管理になる。ツールバーは `${S.tipOpen} (${keyLabel('open')})` の形で組み立て、UI-024 が定める `Open / 開く (Ctrl+O)` という表示結果を得る。

```js
// js/shortcuts.js — キー割り当ての唯一の定義
export const SHORTCUTS = [
  // keys の 1 文字のキーは小文字で書く（IMP-244。表を小文字で引く）。label は表示用の代表キー
  { id: 'open',     keys: ['Ctrl+o'],           label: 'Ctrl+O' },
  { id: 'reload',   keys: ['F5', 'Ctrl+r'],     label: 'F5' },      // label は代表キー
  { id: 'theme',    keys: ['Ctrl+Shift+t'],     label: 'Ctrl+Shift+T' },
  // …
];
export function keyLabel(id)  // ツールチップに載せる代表キーを返す
```

`reload` のようにキーが複数ある場合、ツールチップには `label`（代表キー）のみを載せる。すべてのキーは UI-090 の一覧で示す。**`keys` と `label` は書き方が違う**——`keys` は表を引く形（1 文字のキーは小文字。IMP-244）、`label` は画面に出す形である（4.105.0 で例の `keys` を実物どおり小文字に直した。それまでは大文字で書いており、IMP-244 の引き方では一致しなかった）。

- **すべての利用者向け文言をこのファイルに集約する。** 他のモジュールに文字列リテラルを直接書かない。
- ロケール判定・言語切り替えの仕組みを設けない（NFR-062）。
- Go 側が返すエラーメッセージも英語だが、UI に出す最終的な文言はこのファイルの定義を用いる（IMP-315。例外は、`render-error` の状態画面の副テキストに出す変換エラーの内容（IMP-250）と、知らない種別のフォールバックだけである）。

- **`fmGitHubAlias`**（4.160.0。[BUG-092](../bugs/2026-12-19-bug-092-github-view-front-matter.md)）: `Error in user YAML: Alias parsing is not enabled.`——**GitHub が出す文言をそのまま写す**（`GitHub view` で GitHub と同じに見せるため。UI-024 の英語の決まりにも合う）。
- **`fmGitHubProblem`**（4.282.0。[BUG-207](../bugs/2026-12-30-bug-207-front-matter-yaml-error-look.md)）: `Error in user YAML: <原因の語>`。原因の語は YAML の読み手のもの（Go の `data-problem`）で、`strings.js` に書くのは前の部分だけである

**4.186.0 で足した文言**

```js
  menuOpenNewWindow:     'Open in new window',        // ツリー（UI-032）
  menuOpenLinkNewWindow: 'Open link in new window',   // 本文のリンク（UI-085）
  tipShowCode:    'Show code',                        // 図のボタン（UI-053）
  tipShowDiagram: 'Show diagram',
  tipExpandTextSmaller: 'Smaller text',               // 表の拡大画面の操作バー（UI-104）
  tipExpandTextLarger:  'Larger text',
  commentColors:  { red: 'Must fix', '': 'Comment', blue: 'Question', green: 'Suggestion', gray: 'FYI' },   // FR-163。FYI は 4.317.0
  commentDone:    'Done',
  commentReopen:  'Reopen',
  commentDoneOf:  (name) => `Done (${name})`,
  commentDot:     (n, line, name, done, open) => …,   // `Must fix on line 38` / `Done: Must fix on line 38` / `Done on line 38`（name が空。灰の完了。4.317.0）/ `3 comments on line 38, 1 open`
  commentColorLabel: 'Color',                         // 入力欄の色の群の aria-label
  commentCounts:  (total, open, done) => […],         // メニューの数の表示（`Comments 8` / `Open 5` / `Done 3`。1 つ目が 1 行目、後の 2 つが 2 行目。4.317.0）
  commentNextOpen: 'Next open comment',
  commentPrevOpen: 'Previous open comment',
  commentHideDone: 'Hide done',
  commentGrayDone: 'Turn gray when done',             // 4.317.0
  commentDeleteDone: 'Delete all done',
  commentsNoOpen: 'No open comments.',
  errNewWindow:   'Failed to open a new window.',     // new-window-failed（IMP-315）
```

## 12.11 アクセシビリティ（IMP-295 系）

### IMP-295: 最低限の対応 **SHOULD**

- ツールバーの各ボタンに `aria-label` を与える。値はツールチップと同じ文字列とする。
- トグルボタンは `aria-pressed` を状態に応じて更新する（UI-021）。
- ツリーは `role="tree"` / `role="treeitem"` を用い、`aria-expanded` を更新する。**キーボードで操作できるようにする規定は IMP-248 が持つ**（UI-031）。
- フォーカスリングを消さない。`outline: none` を無条件に指定しない（DSP-016）。
- 状態画面・ダイアログの表示時に、フォーカスを内部の操作要素へ移す。
- **文書の表示時に、フォーカスを本文ペインへ移す**（UI-051）。規定は IMP-220 が持つ。**キーボードだけで操作する利用者が、開いた文書を読み進められるようにするためである。**
- **v1.1.0 で足した部品**（規定はそれぞれの ID が持つ）:
  - 原寸表示のボタンは `aria-pressed` を状態に応じて更新する（IMP-228）
  - 並べ替えている列の `th` に `aria-sort` を与える（IMP-229）
  - 右クリックメニューは `role="menu"` / `role="menuitem"`、使えない項目に `aria-disabled="true"`（IMP-249）
  - 拡大画面は `role="dialog"` / `aria-modal="true"` と `aria-label`（`S.expandTitle`）（IMP-253）
  - アイコンだけのボタン（図と画像・並べ替え・拡大画面の操作バー）は、ツールチップと同じ文字列の `aria-label` を持つ（IMP-247）
- **v1.2.0 で足した部品**（4.105.0 で書き足した。規定はそれぞれの ID が持つ）:
  - ツールバーの区切り（`.tb-sep`）は `aria-hidden="true"`（DSP-103, UI-020）。戻る・進む・取り消し線・文字色のボタンも、ツールチップと同じ文字列の `aria-label` を持つ（IMP-247）
  - 文字色のボタン（`#btn-color`）は `aria-haspopup="menu"` と、一覧の開閉に合わせた `aria-expanded`（IMP-249）
  - 修飾の項目は、`Strikethrough` が `role="menuitemcheckbox"`、色が `role="menuitemradio"` で、印を `aria-checked` で示す。`Text color` は `aria-haspopup="menu"` と `aria-expanded` を持つ（IMP-249, DSP-141）
  - コードブロックと図の編集のボタンは、ツールチップと同じ `aria-label`（`S.tipEditBlock`。IMP-264）
  - フィルターボタン（`#btn-treefilter`）は `aria-haspopup="dialog"` と、枚の開閉に合わせた `aria-expanded`。ツールチップを書き換えたら `aria-label` も書き換える。枚（`#treefilter`）は `role="dialog"` と `aria-label`（`S.filterTitle`）、閉じるボタンは `aria-label`（`S.close`）を持つ（IMP-271, IMP-247）
- **4.116.0 で足した部品**（規定はそれぞれの ID が持つ）:
  - 行番号と Front Matter のボタンは `aria-pressed`（Front Matter は表と原文で真）と、ツールチップと同じ文字列の `aria-label`（Front Matter は見せ方で変わる。IMP-247, IMP-267, IMP-268）
  - 行番号の列（`#linenumbers`）は `aria-hidden="true"`（番号を読み上げない。FR-028, IMP-267）
  - 並べ替えボタン（`#btn-treesort`）は `aria-haspopup="dialog"` と、枚の開閉に合わせた `aria-expanded`。枚（`#treesort`）は `role="dialog"` と `aria-label`（`S.sortTitle`）、基準のラジオボタンは同じ `name` の群、向きのボタンは `aria-pressed`、閉じるボタンは `aria-label`（`S.close`）を持つ（IMP-272）
  - 図の PNG 保存のボタン（本文と拡大画面）は `aria-label`（`S.tipSavePng`。拡大画面は `Save as PNG (S)`）と `aria-haspopup="dialog"`、枚の開閉に合わせた `aria-expanded`。保存の途中は `aria-disabled="true"`（IMP-228, IMP-253, IMP-254）
  - 図の保存の枚（`#pngpanel`）は `role="dialog"` と `aria-label`（`S.pngTitle`）。3 組のラジオボタンは見出しを名前に持つ `role="radiogroup"` の器に入れる。上限を超える倍率は `disabled`、`1x` でも超えるときの `Save...` は `aria-disabled="true"`（IMP-254）
- **4.131.0 で足した部品**（規定はそれぞれの ID が持つ）:
  - `GitHub view` のボタン（`#btn-githubview`）は `aria-pressed`（入れているか）と、ツールチップと同じ文字列の `aria-label`（IMP-269, IMP-247）。入れている間の Front Matter のボタンは `disabled`
  - 「上へ」のボタン（`#btn-treeup`）は、ツールチップと同じ文字列の `aria-label`（IMP-273）。根にいるときは `disabled`
  - **4.169.0 で足した部品**（規定はそれぞれの ID が持つ）: 図の見た目のボタン（`#btn-diagramstyle`）は `aria-haspopup="dialog"` と `aria-expanded`、枚（`#diagramstyle`）は `role="dialog"` と `aria-label`（`S.styleTitle`）、見た目と色の組は見出しを名前に持つ `role="radiogroup"`、**色の見本は色の名前を `aria-label` に持つ**（IMP-256）。コメントのボタン（`#btn-comments`）は `aria-pressed` と、黄色い点を出している間だけ変わる `aria-label`、●は `aria-label`（数と行）と `aria-expanded`、吹き出しは `role="dialog"` と `aria-label`（`S.commentLine(行)`）（IMP-280）。**上端のボタン（`#btn-commentmenu`。4.170.0）は `aria-label`（`S.commentMenu`）・`aria-haspopup="menu"`・開閉に合わせた `aria-expanded`、`#commentbtn` は文言そのものを名前に持つ**（4.171.0 で書き足した）
  - WaveDrom の図の `<img>` の `alt` は空でない文字列（`S.waveAlt`。`WaveDrom diagram`）とする（原文の `<pre>` は `hidden` で読み上げられないため。IMP-234）

**4.318.0 で足したもの**

- 「本文に重ねるボタン」のボタン（`#btn-overlaybuttons`）は、`aria-pressed`（表示しているか）と、ツールチップと同じ文字列の `aria-label` を持つ。消したボタンは `visibility: hidden` なので、支援技術にも出ない（IMP-274）。

**4.186.0 で足したもの**

- 図とコードの切り替えのボタンは、押下状態（`aria-pressed`）を持たず、`aria-label` を押すと出るほうの名前に替える（UI-053）。
- 重ねる横スクロールバーは `aria-hidden="true"` とし、`Tab` で止まらない（FR-125）。
- 表の拡大画面は `role="dialog"`・`aria-modal="true"`・`aria-label`（`S.tipExpand`）を持つ（図の拡大画面と同じ）。
- 入力欄の 5 色は `role="radiogroup"`（`aria-label` は `S.commentColorLabel`）と `role="radio"`・`aria-checked`、色の一覧と●のメニューの色は `menuitemradio` とする。名前には、色ではなく `Must fix` などを使う。

### IMP-296: 図の中のリンクのフォーカスの枠 **MUST**

DSP-016 の「図の中の SVG のリンク」を実装する（4.326.0。[BUG-237](../bugs/2026-12-31-bug-237-diagram-link-focus-ring-webkitgtk.md)）。配置は `js/linkring.js` と `components.css`。

```js
// js/linkring.js — 自前の他のモジュールを import しない（IMP-200）
export function initLinkRing(root)     // root（#markdown）の focusin と focusout を受ける（main.js。1 回だけ）
export function isRingOnly(records)    // MutationObserver の知らせが、枠の出し入れだけか
export function dropRings(svg)         // svg の中の枠を除く（図の PNG 保存の複製。IMP-255）
```

- **`focusin` で、SVG の `<a>`（`ownerSVGElement` のあるもの）の最後の子に `<rect class="link-ring">` を 1 つ足し、`focusout` で除く。** 大きさは `a.getBBox()` の値をそのまま使う（`<a>` の座標の中なので、図の縮小・原寸表示・位置の変化に、求め直さずに付いていく）。`getBBox()` が例外になるか、幅も高さも 0 なら足さない（`outline` が残る）。
- **見せるかどうかは CSS が決める。** 既定は `display: none` とし、`a:focus-visible > .link-ring` のときだけ出す。JS で `:focus-visible` を見て足すかを決めない——フォーカスを受けた時点では、まだ決まっていないことがある。
- 線の太さは `vector-effect: non-scaling-stroke` で、図の縮尺に左右されないようにする。色は `--accent-fg` で、テーマに追随する。押下は受け取らない（`pointer-events: none`）。
- **色・塗り・太さは CSS に書くだけでよい。** Mermaid 13 は、図の体裁（書き手の `classDef` と `style` も）を図形の 1 つ 1 つの属性に書き、図の中に CSS の規則を持たない。属性は CSS に負ける。**図の中に CSS の規則を持つ版に替わったら、枠の体裁が負けないかを見直す**（描画スモークが色と太さを見る。UT-843）。
- 枠を持つリンクだけ、`outline` を消す（`:has(> .link-ring)`）。
- 拡大画面（IMP-253）では要らない——`Tab` は操作バーの中だけを巡る（UI-104）。

## 12.12 要求一覧

| ID | 概要 | 必須度 |
| --- | --- | --- |
| IMP-200 | ファイル構成 | MUST |
| IMP-201 | モジュール方式 | MUST |
| IMP-202 | DOM の骨格 | MUST |
| IMP-203 | アイコン | MUST |
| IMP-210 | フロントエンドの状態 | MUST |
| IMP-211 | 起動順序 | MUST |
| IMP-220 | 本文の挿入 | MUST |
| IMP-221 | コピーボタン | MUST |
| IMP-222 | スクロール連動 | MUST |
| IMP-223 | リンククリックの捕捉 | MUST |
| IMP-224 | アウトラインの構築 | MUST |
| IMP-225 | GitHub Alerts のアイコン付与 | MUST |
| IMP-226 | 画像の読み込み失敗 | MUST |
| IMP-227 | 見出しのアンカー | SHOULD |
| IMP-228 | 図と画像のボタンと原寸表示 | MUST |
| IMP-229 | 表の表示上の並べ替え | SHOULD |
| IMP-230 | Mermaid・KaTeX・PlantUML・WaveDrom の遅延ロード | MUST |
| IMP-231 | Mermaid の初期化 | MUST |
| IMP-232 | KaTeX の初期化 | MUST |
| IMP-233 | PlantUML の初期化と描画 | MUST |
| IMP-234 | WaveDrom の読み取りと描画 | MUST |
| IMP-235 | Mermaid の見た目の設定 | MUST |
| IMP-236 | PlantUML の見た目と `!theme` | MUST |
| IMP-240 | ペインの開閉とリサイズ | MUST |
| IMP-241 | 検索 | MUST |
| IMP-242 | 表示倍率 | MUST |
| IMP-243 | テーマ | MUST |
| IMP-244 | ショートカット | MUST |
| IMP-245 | ドラッグ＆ドロップ | MUST |
| IMP-246 | ウィンドウ幅に応じた一時的な非表示 | MUST |
| IMP-247 | ツールチップ | MUST |
| IMP-248 | ツリーのキーボード操作 | SHOULD |
| IMP-249 | 右クリックメニュー | MUST |
| IMP-250 | 状態画面 | MUST |
| IMP-251 | 情報ダイアログ | MUST |
| IMP-252 | エディタ選択ダイアログ | MUST |
| IMP-253 | 拡大画面 | MUST |
| IMP-254 | 図の保存の枚 | MUST |
| IMP-255 | 図を PNG にする | MUST |
| IMP-256 | 図の見た目の枚 | MUST |
| IMP-257 | 図とコードの切り替え | MUST |
| IMP-258 | 重ねる横スクロールバー | MUST |
| IMP-259 | 表の拡大画面 | MUST |
| IMP-260 | 編集モードの切り替えと目印の照合 | MUST |
| IMP-261 | チェックボックスの切り替え | MUST |
| IMP-262 | セルの編集欄 | MUST |
| IMP-263 | 取り消し・やり直し | MUST |
| IMP-264 | 編集欄（共通の部品とコードブロック） | MUST |
| IMP-265 | 選んだ文字の修飾 | MUST |
| IMP-266 | 見える文字の数え方 | MUST |
| IMP-267 | 行番号の列 | MUST |
| IMP-268 | Front Matter の切り替え | MUST |
| IMP-269 | `GitHub view` の切り替え | MUST |
| IMP-270 | ファイルツリーの右クリックメニュー | MUST |
| IMP-271 | ファイルツリーのフィルター | MUST |
| IMP-272 | ファイルツリーの並べ替えの枚 | MUST |
| IMP-273 | ツリールートを 1 つ上へ移す | MUST |
| IMP-274 | 本文に重ねるボタンの表示・非表示 | MUST |
| IMP-280 | コメントペインと吹き出し | MUST |
| IMP-281 | コメントの位置とハイライト | MUST |
| IMP-282 | コメントの色と完了・未完了の移動 | MUST |
| IMP-290 | UI 文言の一元定義 | MUST |
| IMP-295 | アクセシビリティの最低限の対応 | SHOULD |
| IMP-296 | 図の中のリンクのフォーカスの枠 | MUST |
