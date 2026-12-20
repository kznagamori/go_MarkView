// strings.js — UI 文言の一元定義（IMP-290）。
//
// 利用者に見える文言はすべてここに置く。他のモジュールに文字列リテラルを書かない。
// ツールチップのみ英日併記とし、キー表記は shortcuts.js から組み立てる（UI-024）。
// ロケール判定・言語切り替えの仕組みは持たない（NFR-062）。
//
// 引数を取る文言は関数として定義し、呼び出し側で文字列を組み立てない。
// 表示文言の全体像がこのファイルだけで読める状態を保つ。

import { formatSize } from "./util.js";

export const S = {
  // ツールチップのみ英日併記（UI-024）。
  // キー表記は含めない。shortcuts.js の定義から組み立てる（IMP-244）
  tipBack: "Back / 戻る", // UI-024（4.75.0）
  tipForward: "Forward / 進む",
  tipOpen: "Open / 開く",
  tipReload: "Reload / 再読み込み",
  tipThemeDark: "Dark theme / ダークテーマ",
  tipThemeLight: "Light theme / ライトテーマ",
  tipOutline: "Outline / アウトライン",
  tipFileTree: "File tree / ファイルツリー",
  // エディタで開く（UI-024）。**tipEdit を残さない**——v1.0.0 の `Edit / 編集` は編集モードと
  // 並ぶと区別がつかない（IMP-290）。キーの名前ごと改め、古いキーの参照が残れば気づけるようにした
  tipOpenInEditor: "Open in editor / エディタで開く",
  tipEditMode: "Edit mode / 編集モード", // UI-024, FR-140
  tipStrike: "Strikethrough / 取り消し線", // UI-024, FR-146（4.75.0）
  tipColor: "Text color / 文字色", // UI-024, FR-147（ショートカットを持たない）
  tipAbout: "About / アプリケーション情報",
  tipLineNumbers: "Line numbers / 行番号", // UI-024, FR-028（4.116.0）。状態で変えない
  // Front Matter のボタン（UI-024, FR-029。4.116.0）。**いまの見せ方を示す**（押したときの次の状態ではない）
  tipFrontMatterHidden: "Front matter: Hidden / Front Matter: 非表示",
  tipFrontMatterTable: "Front matter: Table / Front Matter: 表",
  tipFrontMatterSource: "Front matter: Source / Front Matter: 原文",
  tipComments: "Comments / コメント", // UI-024, FR-160（4.169.0）。状態で変えない
  tipCommentsMarked: "Comments / コメント (this document has comments)", // 黄色い点を出している間の aria-label（UI-021）
  tipGitHubView: "GitHub view / GitHub の表示", // UI-024, FR-072（4.131.0）。状態で変えない
  tipDiagramStyle: "Diagram style / 図の見た目", // UI-024, FR-073（4.169.0）。状態で変えない。ショートカットを持たない

  // ファイルツリーペインの見出しのボタンとフィルターの選択肢も英日併記（UI-024。4.75.0）。
  // kinds は下の kind* の並び（表示している種類）
  tipFilter: (kinds) => `Filter / フィルター (${kinds.join(", ")})`,
  tipFilterMarkdown: "Markdown / マークダウン (always shown)",
  tipFilterDiagrams: "Diagrams / 図 (PlantUML, Mermaid, WaveDrom)", // WaveDrom は 4.131.0（FR-151）
  tipFilterImages: "Images / 画像",

  // ファイルツリーの並べ替えのボタンと選択肢も英日併記（UI-024, UI-034。4.116.0）。ボタンはいまの並び順を示す。
  // key は sortName / sortCreated / sortModified、dir は sortAsc / sortDesc
  tipTreeUp: "Up / 上へ", // 「上へ」のボタン（UI-024, UI-035。4.131.0）
  tipTreeSort: (key, dir) => `Sort / 並べ替え (${key}, ${dir})`,
  sortAsc: "ascending",
  sortDesc: "descending",
  tipSortName: "Name / 名前",
  tipSortCreated: "Date created / 作成日時",
  tipSortModified: "Date modified / 更新日時",
  tipSortAscending: "Ascending / 昇順",
  tipSortDescending: "Descending / 降順",

  // それ以外はすべて英語（UI-024）
  paneFiles: "Files",
  paneOutline: "Outline",
  noHeadings: "No headings",
  searchPlaceholder: "Find in document",
  searchNoResults: "No results",
  searchCount: (i, n) => `${i} / ${n}`, // DSP-160
  searchPrevious: "Previous match",
  searchNext: "Next match",
  searchClose: "Close search",
  dropHint: "Drop a file to open", // UI-070（4.75.0。種類を名指ししない）
  outsideTree: "(outside tree)",
  treeMore: (n) => `… and ${n} more`, // DSP-112

  // ファイルツリーのフィルター（UI-033。4.75.0）。拡張子は ExtensionsDTO から渡す（FR-037）
  filterTitle: "Show in tree",
  filterMarkdown: (exts) => `Markdown (${exts})`,
  filterDiagrams: (exts) => `Diagrams (${exts})`,
  filterImages: (exts) => `Images (${exts})`,
  kindMarkdown: "Markdown",
  kindDiagrams: "Diagrams",
  kindImages: "Images",

  // ファイルツリーの右クリックメニュー（UI-032。4.75.0）
  menuOpen: "Open",
  menuOpenInEditor: "Open in editor...",
  menuOpenContaining: "Open containing folder",
  menuOpenInFileManager: "Open in file manager",
  menuSetTreeRoot: "Set as tree root",
  menuSetParentRoot: "Set parent as tree root",
  // パスの項目は絶対パスと相対パスの 2 つ（FR-036, UI-032。4.101.0）。どちらのパスかを項目名で分かるようにする
  menuCopyAbsolutePath: "Copy absolute path",
  menuCopyRelativePath: "Copy relative path",

  // 図の見た目の枚（UI-028。4.169.0）。英語だけ（UI-024）
  styleTitle: "Diagram style",
  styleMermaid: "Mermaid",
  stylePlantUML: "PlantUML",
  styleWaveDrom: "WaveDrom",
  styleDefault: "Default",
  styleMono: "Mono",
  styleClassic: "Classic",
  styleGitHub: "GitHub",
  styleColor: "Color",
  styleNone: "None", // 色を選ばない
  styleIndigo: "Indigo", styleEmerald: "Emerald", styleRose: "Rose", styleAmber: "Amber", styleMidnight: "Midnight",

  // コメント（UI-059。4.169.0）。英語だけ（UI-024）
  commentButton: "Comment", // 文字を選ぶと浮かぶボタン
  commentAdd: "Add comment", // 右クリックメニューと、吹き出しの下のボタン
  commentEdit: "Edit", commentDelete: "Delete",
  commentMenu: "Comment actions", // 上端のボタン（FR-162）
  commentMoveAll: "Move all to end", commentDeleteAll: "Delete all",
  commentsMoved: (n) => `Moved ${n} ${n === 1 ? "comment" : "comments"} to the end. Press Ctrl+Z to undo.`, // UI-060
  commentsDeleted: (n) => `Deleted ${n} ${n === 1 ? "comment" : "comments"}. Press Ctrl+Z to undo.`,
  commentsRenumbered: "Updated the line numbers of the comments. Press Ctrl+Z to undo.",
  commentsInPlace: "All comments are already at the end.",
  commentLine: (line) => `Line ${line}`,
  commentQuote: (text, more) => `"${text}${more ? "…" : ""}"`, // 控えた文字。more は、行の頭だけを控えたもの
  commentDot: (n, line) => (n === 1 ? `Comment on line ${line}` : `${n} comments on line ${line}`), // ●の aria-label
  commentPlaceholder: "Write a comment",
  commentLost: "The commented text was not found. Showing the line it was on.",

  // ファイルツリーの並べ替えの枚と、項目のツールチップ（UI-034。4.116.0）。t はローカルの時刻の YYYY-MM-DD HH:mm
  // （util.js の formatMinute。IMP-247）。**Created: の後は空白 2 つ**（2 行の日時の頭をそろえる。UI-034）
  sortTitle: "Sort by",
  sortName: "Name",
  sortCreated: "Date created",
  sortModified: "Date modified",
  sortAscending: "Ascending",
  sortDescending: "Descending",
  treeCreated: (t) => `Created:  ${t}`,
  treeModified: (t) => `Modified: ${t}`,
  treeCreatedUnknown: "Created:  not available",
  treeModifiedUnknown: "Modified: not available", // UI-034（4.116.0。利用者の判断）

  // 図の PNG 保存（UI-053, UI-058, UI-060, UI-104。4.116.0）。英語だけ（UI-024）。画素数は 3 桁ごとに区切る（UI-058）
  tipSavePng: "Save as PNG", // 本文の図のボタン。拡大画面は expandbar.js のキーの表から `Save as PNG (S)` に組み立てる
  pngTitle: "Save as PNG", // 枚の見出しと aria-label
  pngScale: "Scale",
  pngScaleValue: (n) => `${n}x`,
  pngColors: "Colors",
  pngLight: "Light",
  pngDark: "Dark",
  pngBackground: "Background",
  pngFill: "Fill",
  pngTransparent: "Transparent",
  pngSave: "Save...",
  pngSize: (w, h) => `${w.toLocaleString("en-US")} × ${h.toLocaleString("en-US")} px`,
  pngTooLargeAt: (n, w, h) => `Too large at ${n}x (${w.toLocaleString("en-US")} × ${h.toLocaleString("en-US")} px).`,
  pngTooLarge: "Too large to save as PNG.",
  pngPreparing: "Preparing the PNG...", // 情報。保存ダイアログを出すまで消さない（UI-060）
  pngSaved: (name) => `Saved ${name}`, // 情報（UI-060）

  // 図のファイル（FR-025, FR-026。4.75.0）。図が 1 つも無いとき、noDiagrams を見てフロントエンドが出す
  noDiagrams: "No diagrams found.",

  // Front Matter を読めない理由（UI-057。4.116.0）。**文言は Go が書かない**（IMP-125, IMP-268）。行が分からなければ
  // 括弧を付けない。YAML は解釈器が崩れた行の手前を報告することがあるため near を付ける（FR-029）
  fmErrorYaml: (line) => (line ? `Cannot read the front matter as YAML (near line ${line}).` : "Cannot read the front matter as YAML."),
  fmErrorToml: (line) => (line ? `Cannot read the front matter as TOML (line ${line}).` : "Cannot read the front matter as TOML."),
  // GitHub view の間の、別名を使った YAML の理由の行。**GitHub が出す文言をそのまま写す**（IMP-268, IMP-290。4.160.0。BUG-092）
  fmGitHubAlias: "Error in user YAML: Alias parsing is not enabled.",

  // コードブロック（DSP-251）
  copy: "Copy",

  // 図と画像・表のボタン（UI-053, UI-054）。ツールチップは英語だけ（UI-024）
  tipActualSize: "Actual size",
  tipExpand: "Expand",
  tipSort: "Sort",
  tipEditBlock: "Edit", // コードブロックと図の編集のボタン（UI-053。4.75.0）

  // 拡大画面（UI-104, DSP-173）。キーの表記は expandbar.js のキーの表から足す（IMP-253）
  expandTitle: "Expanded view", // #expand-view の aria-label
  expandFit: "Fit",
  expandActual: "1:1",
  tipExpandFit: "Fit", // ツールチップは `Fit (F)` の形に組み立てる
  tipExpandActual: "Actual size",
  tipZoomOut: "Zoom out",
  tipZoomIn: "Zoom in",
  tipExpandClose: "Close",
  expandZoom: (z) => `${z}%`,

  // 右クリックメニュー（FR-063, UI-085）
  menuCut: "Cut",
  menuCopy: "Copy",
  menuPaste: "Paste",
  menuSelectAll: "Select all",
  menuCopyLink: "Copy link address",
  menuStrikethrough: "Strikethrough", // FR-146（4.75.0）
  menuTextColor: "Text color", // FR-147。サブメニューを持つ

  // 文字色の一覧（FR-147, DSP-141。4.75.0）。名前と順は FR-147 の表。**色の値はここに書かない**
  // （ファイルへ書く値は Go 側、画面の色は CSS のトークンが決める。IMP-265）
  colorRed: "Red",
  colorOrange: "Orange",
  colorYellow: "Yellow",
  colorGreen: "Green",
  colorBlue: "Blue",
  colorPurple: "Purple",
  colorGray: "Gray",
  colorDefault: "Default",

  // 編集モード（UI-055, DSP-126）
  editModeBadge: "Edit mode",
  save: "Save", // 編集欄（UI-055。4.75.0）。Cancel は下の cancel を使う

  // 見出しのアンカー（IMP-227, DSP-023）。アイコンだけのリンクに
  // 読み上げ名を与える（IMP-295）
  headingAnchor: "Link to this section",

  // ステータス領域（DSP-150）
  statusLines: (n) => `${n} lines`,
  statusZoom: (z) => `${z}%`,
  // エディタの起動に成功したときだけ出す（FR-090, DSP-151）。**背面の
  // ウィンドウで開くことがあり、何も出ないと「押しても無反応」に見える**
  statusEditor: (name) => `Opened in ${name}`,
  // 画像ファイルの右（UI-060, DSP-150。4.75.0）。寸法は読み込みの後に足す（IMP-228）
  statusImageSize: (w, h) => `${w} × ${h} px`,
  // 1024 未満は B、1 MB 未満は整数の KB、それ以上は確認画面と同じ MB（util.js の formatSize。DSP-150）
  statusFileSize: (bytes) => formatSize(bytes),

  // 状態画面（DSP-181）
  welcomeTitle: "Open a file", // UI-052（4.75.0。種類を名指ししない）
  welcomeHintOpen: "Press Ctrl+O to choose a file",
  welcomeHintDrop: "Or drop a file onto this window",
  welcomeHintTree: "Use the file tree to browse documents",
  openAnyway: "Open anyway",
  rendering: "Rendering...", // Open anyway を押した後（FR-016, UI-052。4.81.0）
  largeTitle: "This file is large.",
  largeHint: "Rendering may take a while.",
  tooLarge: (limit) => `Maximum size is ${limit}.`,
  renderError: "Failed to render this document.",

  // 情報ダイアログ（DSP-171）
  appName: "MarkView", // 見出し。固有名だが画面に出るためここに置く
  aboutVersion: (version, commit) => (commit ? `Version ${version} (${commit})` : `Version ${version}`),
  aboutVendor: (name, version) => `${name} ${version}`, // Bundled 行の 1 項目
  aboutAuthor: "Author",
  aboutRepository: "Repository",
  aboutLicense: "License",
  aboutEnvironment: "Environment",
  aboutBundled: "Bundled",
  aboutLicenses: "Third-party licenses",
  close: "Close",

  // エディタ選択ダイアログ（UI-103, DSP-172）
  //
  // **エディタ名をここに置かない。** 一覧に出る名前は固有名詞であり、
  // Go 側のプリセット表（IMP-172）から EditorDTO.name で届く。写すと
  // 定義が 2 か所になり、片方だけ増えたときに一覧から名前が消える
  editorTitle: "Choose an editor",
  editorOther: "Other...",
  editorMissing: "(not installed)", // 検出できなかった行に添える
  editorNone: "(no file chosen)", // Other... をまだ選んでいないとき
  editorBrowse: "Browse",
  editorOpen: "Open", // ダイアログのボタン。tipOpen とは別物
  cancel: "Cancel",

  // エラー（IMP-315 の Kind に対応）
  errNotFound: (p) => `File not found: ${p}`,
  errPermission: (p) => `Cannot access: ${p}`,
  // not-supported（4.75.0。v1.1.0 の「Markdown でない」種別とそのキーを、名前ごと改めた。**古いキーを
  // 残さない**——参照が残れば読み込みの時点で気づける。IMP-290）
  errNotSupported: (p) => `Not a supported file: ${p}`,
  errLinkNotFound: (h) => `Link target not found: ${h}`,
  // リンク先を OS の既定のハンドラへ渡せなかった（open-failed。FR-050, FR-053, IMP-315）。
  // **ステータスに出す種別であり、状態画面にしない**——本文を残す（BUG-013）。h はリンクの生値
  errOpenFailed: (h) => `Cannot open: ${h}`,
  errClipboard: "Failed to copy.",
  errDialogFailed: "Cannot open the file dialog.", // dialog-failed（FR-010, FR-091, FR-123。BUG-067）
  errRemoved: (p) => `File was deleted: ${p}`,
  // パスを伴う上の文言と違い、**どちらもパスを含めない。** ここに載せられる対象は
  // エディタの実行ファイルのパスしかなく、画面へ出してはならない（NFR-035 の 3）
  // PlantUML を描かなかった理由の 3 種（DSP-272, IMP-233）。
  // **図が出ていない**ときにだけ添える。構文エラーは PlantUML 自身が
  // 行番号付きのエラー図を返すため、こちらでは何も書かない（FR-024）。
  pumlInclude: "Include directives are not supported.",
  // 図種別に対応していないか、上限（MD-083）を超えた。**どちらかは区別しない**——処理系の英文で
  // 見分けることになり、その文言は版で変わる（IMP-233）。上限の値は puml.js の定数を渡す（BUG-030）
  pumlUnsupported: (maxPx) =>
    `PlantUML could not render this diagram. It may be unsupported or larger than ${maxPx.toLocaleString("en-US")} px.`,
  pumlFailed: "PlantUML rendering did not complete.",

  // WaveDrom の図を描けなかった理由の 4 種（FR-150, MD-088, DSP-274。4.131.0）。message は JSON5 の解析器の文言から
  // 頭の「JSON5: 」を除いたもの（行と桁を含む。IMP-234）
  waveSyntax: (message) => `WaveDrom: ${message}. JavaScript expressions are not supported.`,
  waveKind: 'WaveDrom needs "signal", "reg" or "assign".',
  waveTooLarge: "This diagram is too large to draw.",
  waveFailed: "This diagram could not be drawn.",
  // 図の img の alt（IMP-295）。原文の <pre> は置き換わって読み上げられないため、空にしない
  waveAlt: "WaveDrom diagram",

  errEditorFailed: "Failed to start the editor.",
  errEditorSelf: "MarkView cannot be used as an editor.",
  // 編集モードの書き込み（FR-143, IMP-315）。どちらもステータスに出す
  errEditConflict: "The file changed on disk and was not saved.", // edit-conflict
  errEditFailed: (p) => `Failed to save: ${p}`, // edit-failed
  // 右クリックメニューの Paste でクリップボードを読めなかった（FR-063, IMP-315 の paste）
  errPaste: "Failed to paste.",
  // 4.75.0。いずれも警告（UI-060, DSP-151。下の WARNING_KINDS）
  errEditRejected: "This change would alter the document structure and was not saved.", // edit-rejected
  errCodeLocked: "This code block cannot be edited in MarkView.", // code-locked
  errFormatRejected: "This formatting cannot be applied here.", // format-rejected
  errCommentRejected: "Comments cannot be added here: the document ends inside an unclosed block.", // comment-rejected（FR-161。4.169.0）
  warnFormatWidened: "The whole strikethrough was removed.", // format-widened
  warnEditBusy: "Save or cancel the open edit first.", // edit-busy
  warnEditHeld: "The file changed on disk. Cancel the edit to see the changes.", // edit-held
  warnEditRemoved: "The file was deleted. The edit cannot be saved.", // edit-removed
  // removed-editing と encoding-editing（FR-110）。編集モードでない間は、後ろの文を替える（4.171.0）
  warnRemovedEditing: (p, editMode) => `File was deleted: ${p}. ${editMode ? "Edit mode ends when you close the edit." : "Your comment cannot be saved."}`,
  warnEncodingEditing: (editMode) => `Some characters were replaced. ${editMode ? "Edit mode ends when you close the edit." : "Your comment cannot be saved."}`,
  warnEncoding: "Some characters were replaced.",
  // 図の PNG 保存（IMP-315。4.116.0）。いずれもエラー（UI-060）。name はベース名（Go はパスを返さない。FR-123）
  errPngCreate: "Cannot save the PNG: the image could not be created.", // png-create（フロントエンドだけで決める。IMP-255）
  errPngInvalid: "Cannot save the PNG: the image is not valid.",
  errPngExists: (name) => `Cannot save the PNG: ${name} already exists.`,
  errPngPermission: (name) => `Cannot save the PNG: cannot write to ${name}.`,
  errPngSameFile: (name) => `Cannot save the PNG: ${name} is the open document.`,
  errPngFailed: "Cannot save the PNG: the file could not be written.",
};

// IMP-315 の Kind と上の定義を 1 対 1 で対応させる表。
//
// **ステータス領域に 1 行で出す種別だけをここに置く。** 状態画面へ出す
// needs-confirm / too-large / render-error は、サイズなどの要素を伴って
// overlay.js が組み立てる（IMP-250, DSP-181）。
const statusText = {
  "not-found": (e) => S.errNotFound(e.path),
  permission: (e) => S.errPermission(e.path),
  "not-supported": (e) => S.errNotSupported(e.path),
  "link-not-found": (e) => S.errLinkNotFound(e.path),
  "open-failed": (e) => S.errOpenFailed(e.path),
  clipboard: () => S.errClipboard,
  "dialog-failed": () => S.errDialogFailed,
  removed: (e) => S.errRemoved(e.path),
  "editor-failed": () => S.errEditorFailed,
  "editor-self": () => S.errEditorSelf,
  "edit-conflict": () => S.errEditConflict,
  "edit-failed": (e) => S.errEditFailed(e.path),
  paste: () => S.errPaste,
  encoding: () => S.warnEncoding,
  "edit-rejected": () => S.errEditRejected,
  "code-locked": () => S.errCodeLocked,
  "format-rejected": () => S.errFormatRejected,
  "comment-rejected": () => S.errCommentRejected,
  "format-widened": () => S.warnFormatWidened,
  "edit-busy": () => S.warnEditBusy,
  // 以下の 4 つはフロントエンドだけが作る（編集欄はフロントエンドにしか無い。IMP-315）
  "edit-held": () => S.warnEditHeld,
  "edit-removed": () => S.warnEditRemoved,
  "removed-editing": (e) => S.warnRemovedEditing(e.path, e.editMode),
  "encoding-editing": (e) => S.warnEncodingEditing(e.editMode),
  // 図の PNG 保存（IMP-315。4.116.0）。png-create だけはフロントエンドが作る（IMP-254）
  "png-create": () => S.errPngCreate,
  "png-invalid": () => S.errPngInvalid,
  "png-exists": (e) => S.errPngExists(e.path),
  "png-permission": (e) => S.errPngPermission(e.path),
  "png-same-file": (e) => S.errPngSameFile(e.path),
  "png-failed": () => S.errPngFailed,
};

// WARNING_KINDS は警告の色（DSP-151）で出す種別（IMP-315 の「ステータス（警告）」。UI-060。4.75.0。
// 利用者の判断）。拒んだ知らせはすべて警告とする。ここに無い種別は "error" で出す。
const WARNING_KINDS = new Set([
  "edit-rejected",
  "code-locked",
  "format-rejected",
  "format-widened",
  "comment-rejected",
  "edit-busy",
  "edit-held",
  "edit-removed",
  "removed-editing",
  "encoding-editing",
]);

// errorText は ErrorDTO（IMP-307）をステータス領域の 1 行に変える。
//
// **未知の Kind は ErrorDTO.message をそのまま出す**（IMP-290, IMP-315）。
// Go 側も英語で組み立てており、文言が空欄になるより理由が読めるほうがよい。
export function errorText(dto) {
  if (!dto) return "";
  const make = statusText[dto.kind];
  return make ? make(dto) : dto.message;
}

// errorLevel は ErrorDTO を出す一時メッセージの種類（"warning" / "error"。DSP-151）を返す（IMP-315）。
// **種別と文言の対応（上の表）と同じ場所で決める**——呼び出し側ごとに決めると、同じ種別が経路によって
// 違う色で出る。
export function errorLevel(dto) {
  return dto && WARNING_KINDS.has(dto.kind) ? "warning" : "error";
}

// warningText は DocumentDTO.warnings の Kind を文言に変える（IMP-302）。
//
// **未知の Kind は無視する。** warnings にはフォールバックの message がない。
export function warningText(kind) {
  const make = statusText[kind];
  return make ? make({ kind }) : "";
}
