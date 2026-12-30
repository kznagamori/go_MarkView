// state.js — フロントエンド側の状態（IMP-210）。
//
// **状態の正は Go 側にある**（IMP-190）。ここに持つのは描画のための写しであり、
// 永続化に関わる値（テーマ・倍率・ペイン幅・表示状態）を変えたときは
// Go 側へ通知する（IMP-310 の UpdateConfig）。
//
// 表示中の文書パスを localStorage 等に保存しない（NFR-042）。

import * as api from "./api.js";

export const state = {
  doc: null, // DocumentDTO（13 章）。未表示なら null
  // 状態画面が対象にしているファイル { path, displayPath, outsideTree, targetKind }（ErrorDTO。IMP-307）。
  // targetKind は状態画面の間のボタンの淡色に使う（UI-021）。
  // 文書の表示中と welcome では null（IMP-250, DSP-302）。Go 側の target の写しであり保存しない（NFR-042）
  target: null,
  treeRoot: "", // 絶対パス
  theme: "light", // 実際に適用している値。Go 側が解決済みで渡す（IMP-303）
  themeExplicit: false, // 利用者が自分で切り替えたか（FR-071）
  zoom: 100,
  outlineVisible: true,
  fileTreeVisible: false,
  outlineWidth: 240,
  fileTreeWidth: 260,
  search: { open: false, query: "", hits: [], index: -1 },
  lazy: { mermaid: false, katex: false, plantuml: false, wavedrom: false }, // 読み込み済みか（wavedrom は 4.131.0）
  // 編集モードの写し（IMP-109 が正。IMP-302, IMP-316）。configPatch には含めない（保存しない。UI-111）
  editable: false, // 編集モードを開始できるか。DocumentDTO.editable
  editMode: false, // 編集モードか。DocumentDTO.editMode / EditModeDTO.on
  editSeq: 0, // 写した編集モードの状態の版。古い値で上書きしないため（IMP-260）
  // 履歴の写し（HistoryDTO。IMP-323。4.75.0）。戻る・進むのボタンの淡色に使う。**seq が手元より小さい値は
  // 写さない**（到着順が入れ替わった古い値）。configPatch には含めない（NFR-042）
  history: { canBack: false, canForward: false, seq: 0 },
  // ツリーのフィルター（FR-037, UI-033。ConfigDTO。4.75.0）。**保存する設定であり、configPatch に含める**。
  // **起動時に init.config の値を写す**（IMP-211）——写さないと、最初の saveConfig が既定値を送って
  // 保存値を上書きする
  treeShowDiagrams: true,
  treeShowImages: false,
  // 4.116.0 の設定の 6 項目と、4.131.0 の gitHubView（UI-110。ConfigDTO）。**保存する設定であり、configPatch に
  // 含める**。**起動時に init.config の値を写す**（IMP-211。理由はツリーのフィルターと同じ）。Go の UpdateConfig は
  // そのまま写す（IMP-303）——送らないと、保存のたびに既定値へ戻る
  lineNumbers: false, // 行番号を出すか（FR-028）
  frontMatter: "hidden", // Front Matter の見せ方 "hidden" | "table" | "source"（FR-029）
  pngScale: 2, // 図の PNG 保存の倍率 1..4（FR-123）
  pngTransparent: false, // 図の PNG 保存の背景を透明にするか（FR-123）
  treeSortKey: "name", // ツリーの並べ替えの基準 "name" | "created" | "modified"（FR-038）
  treeSortDesc: false, // ツリーの並べ替えを降順にするか（FR-038）
  gitHubView: false, // GitHub と同じ見た目にするか（FR-072）
  // 4.169.0 の設定の 6 項目（UI-110。ConfigDTO）。扱いは上と同じ。値の一覧は IMP-150。**GitHub view の間も、図の見た目は
  // 利用者が選んだ値のまま持つ**（FR-073）。色は、見た目が default のときだけ使う（ほかでも値は残す）
  mermaidTheme: "default", // 図の見た目 "default" | "mono" | "classic" | "github"（FR-073）
  mermaidColor: "", // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"
  plantumlTheme: "default", // "default" | "mono" | "classic"
  plantumlColor: "",
  wavedromTheme: "default", // "default" | "mono"
  commentsVisible: false, // コメントペインを出す設定か（FR-160）
  commentGrayDone: true, // コメントを Done にしたら灰に変えるか（FR-163。4.317.0。既定は変える）
  overlayButtons: true, // 本文に重ねるボタンを出すか（FR-127。4.318.0。既定は出す）
  // 表示中の文書のコメントの写し（CommentDTO の並び）と、その版（IMP-302, IMP-324。4.169.0）。**版が手元より小さいものは写さない**
  // （コメントの書き込みの応答と document:changed の到着順は決まっていない。IMP-280）。configPatch には含めない
  comments: [],
  commentRev: 0,
};

// SAVED_KEYS は init.config から state へ写す、保存する設定の項目（IMP-211）。テーマ・ペイン（applyPanes が写す）と
// 倍率（保存しない）を除いたもの。**configPatch の項目と同じ名前**であり、ConfigDTO（IMP-303）の JSON の名前に合わせる。
const SAVED_KEYS = [
  "treeShowDiagrams", "treeShowImages", "lineNumbers", "frontMatter", "pngScale", "pngTransparent", "treeSortKey", "treeSortDesc", "gitHubView",
  "mermaidTheme", "mermaidColor", "plantumlTheme", "plantumlColor", "wavedromTheme", "commentsVisible", "commentGrayDone",
  "overlayButtons",
];

// copySavedConfig は起動時に init.config の保存する設定を state へ写す（IMP-211）。**写さないと、最初の saveConfig が
// 既定値を送って保存値を上書きする**（Go 側の ReadDir は保存値で絞り・並べる）。GetInitialState のゼロ値のときは
// 呼ばない（state の初期値＝UI-110 の既定値のまま。IMP-211）。
export function copySavedConfig(config) {
  for (const key of SAVED_KEYS) state[key] = config[key];
}

// configPatch は UpdateConfig へ渡す ConfigDTO を組み立てる（IMP-303）。
//
// **ウィンドウの大きさと最大化状態は含めない。** これらは保存の直前に
// Go 側が Wails のランタイムから読み出す（IMP-194）。
// **テーマは、利用者が自分で切り替えるまで空文字を送る**（FR-071, IMP-303）。
// state.theme は Go 側が OS 設定まで解決した値であり、それをそのまま返すと
// 「まだ選んでいない」状態が最初の保存で失われ、以後 OS 設定を変えても
// 追従しなくなる。ペイン幅の一時抑制と同じく、利用者の意思を別に持つ
// （IMP-246）。**themeExplicit は「このウィンドウで切り替えたか」であり、起動時に
// 保存値を当てても立たない。** Go 側は空文字を受け取ったら保存値を変えない
// （config.ThemeFromPatch。4.97.0。v1.2.0-rc.1 までは写しており、保存したテーマが
// ペインの開閉だけで OS 設定への追従へ戻った。BUG-031）。
// **state.zoom は含めない。** 倍率は保存しないため Go 側に対応するフィールドが
// なく、ConfigDTO にも無い（UI-111, UI-115, IMP-150, IMP-303）。
//
// **4.116.0 の 6 項目と gitHubView と、4.169.0 の 6 項目と、commentGrayDone（4.317.0）と、overlayButtons（4.318.0）も送る**（UI-110, IMP-303）。Go は受け取った値をそのまま写す（往路と復路で同じ意味）ため、
// 送らなければ JSON に無い項目がゼロ値になり、Normalize で既定値へ戻る（P41 の申し送り。課題 A20）。
export function configPatch() {
  const patch = {
    theme: state.themeExplicit ? state.theme : "",
    outlineVisible: state.outlineVisible,
    fileTreeVisible: state.fileTreeVisible,
    outlineWidth: state.outlineWidth,
    fileTreeWidth: state.fileTreeWidth,
  };
  for (const key of SAVED_KEYS) patch[key] = state[key];
  return patch;
}

// diagramLook は、図の見え方を決める設定（テーマと、図の見た目の 5 つ。FR-073）を 1 つの文字列にする（4.177.0）。**描いた器の
// data-drawn-look に控え**（lazy.js・puml.js・wave.js）、今の見え方で描かれているかを後から見分ける——編集欄を閉じたとき
// （IMP-264）と、GitHub view を切ったとき（IMP-269）。見え方が変わっても、その図だけを飛ばす場面があるためである。
export function diagramLook() {
  return [state.theme, state.mermaidTheme, state.mermaidColor, state.plantumlTheme, state.plantumlColor, state.wavedromTheme].join("/");
}

// 送信待ちの UpdateConfig。**同時に 1 つしか飛ばさない**（IMP-310）。
let sending = Promise.resolve();
let queued = false;

// このウィンドウでは設定を保存しないか（GetInitialState のゼロ値。IMP-211。4.105.0）。Go に写しの無い保存しない値は
// state に足さない（IMP-210）ため、このモジュールの変数に持つ。
let saveDisabled = false;

// disableConfigSave は、このウィンドウでの設定の保存を止める（IMP-211）。GetInitialState がパニックを回復して
// ゼロ値を返したとき、boot が 1 度だけ呼ぶ。**戻す手段は持たない**（そのウィンドウを閉じるまで保存しない）。
export function disableConfigSave() {
  saveDisabled = true;
}

// isConfigSaveDisabled は、設定を保存しないウィンドウかを返す。**コメントペインは出さない**（IMP-280）——出す設定が Go 側に届かず、
// 書き込みがすべて拒まれる。
export function isConfigSaveDisabled() {
  return saveDisabled;
}

// saveConfig は現在の状態を Go 側へ通知する（UI-114, IMP-310）。
//
// **api.updateConfig を直接呼ばず、必ずここを通す。**
//
// バインドメソッドの呼び出しは Wails がメッセージごとに処理するため、
// 立て続けに 2 つ投げると **到着順が入れ替わりうる**。実際、ペインの開閉と
// 別の設定変更を続けて行うと、先に投げたほうが後に処理され、新しい値が
// 古い値で上書きされた。前の応答を待ってから次を送ることで順序を保つ。
//
// 送信待ちが既にあるときは新たに積まない。ConfigDTO は差分ではなく状態の
// 全体であり、待っている 1 つが送信時点の最新を読めば足りる。
export function saveConfig() {
  // ゼロ値で起動したウィンドウでは UpdateConfig を送らず、解決した Promise を返す（IMP-211）。初期値で進めていても、
  // 送れば保存してある設定が既定値で上書きされる（config.SaveChanges は起動時に読んだ値と違う項目を書く。IMP-151）
  if (saveDisabled) return Promise.resolve();
  if (queued) return sending;

  queued = true;
  sending = sending.then(() => {
    queued = false;
    return api.updateConfig(configPatch());
  });

  return sending;
}
