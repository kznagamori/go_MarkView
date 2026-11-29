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
  lazy: { mermaid: false, katex: false, plantuml: false }, // 読み込み済みか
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
};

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
export function configPatch() {
  return {
    theme: state.themeExplicit ? state.theme : "",
    outlineVisible: state.outlineVisible,
    fileTreeVisible: state.fileTreeVisible,
    outlineWidth: state.outlineWidth,
    fileTreeWidth: state.fileTreeWidth,
    treeShowDiagrams: state.treeShowDiagrams,
    treeShowImages: state.treeShowImages,
  };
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
