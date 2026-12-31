// harness.js — 描画スモークテストのページ側（BR-054, E2E-109）。
//
// **本番の lazy.js をそのまま呼ぶ。** 描画のコードを写して持つと、
// Mermaid / KaTeX 側の API が変わったときに写しだけが古くなり、
// 「資産を更新しても描画できる」という BR-054 の問いに答えられなくなる。
//
// v1.1.0 からは、本番の tablesort.js と refs.js も呼ぶ（BR-054 の「表の並べ替えの
// 比較」「目印の照合」）。本文の id の事実も集める（「文書の id の名前空間」）。
// v1.2.0 からは、本番の visible.js も呼ぶ（「見える文字の照合」。IMP-266。UT-817）。
// 4.118.0 からは、refs.js の lineOf / ownFrontMatter も呼ぶ（行番号の目印と Front Matter の器。UT-815）。
// **ここでは判定しない。** どの要素が GFM の由来かも、何を処理系の id とみなすかも、
// Go 側（scripts/smoke の ids.go / tablesort.go / refs.go）が決める。
//
// **部（BR-054。passes.go）ごとに 1 ページを開き、Go が渡す mode で分ける**（4.133.0）。どの部も、枠は本番の
// index.html そのものである（server.go の buildPage）。
//
// 結果は DOM へ書かず、Go 側へ POST で返す。描画は非同期であり、
// ヘッドレスブラウザの --dump-dom は「いつ終わったか」を知らないため、
// 終わった側から知らせるほうが待ち時間の推測を持ち込まずに済む。

// **本番の state.js を使う。** refs.js は state.doc.refKey で鍵を照合する
// （IMP-260）。同じ URL のモジュールは 1 つしか作られないため、ここで入れた値を
// lazy.js / refs.js / tablesort.js が同じく読む。
import { state } from "./js/state.js";

// **集める関数は collect.js にある**（harness.js が 400 行の目安を超えたため分けた。IMP-011）。
// 検証用のページの一部であり本番のモジュールではないため、静的に読む。
import {
  collectIds,
  collectImages,
  collectMath,
  collectMermaid,
  collectPlantUML,
  collectRefs,
  collectRejectedPlantUML,
  collectSort,
  collectVisible,
  diagramBlocks,
  settleImages,
} from "./_smoke_collect.js";

// 行番号の目印と Front Matter の器（BR-054, UT-815 のケース 26〜31。4.118.0）。collect.js が 400 行の目安に近いため分けた。
import { collectMarks } from "./_smoke_marks.js";

// 4.133.0 の検査（WaveDrom・GitHub view・処理系の動き・画面の枠・速さ。UT-825〜UT-829）。
import { collectEngine, collectLateMath, collectOverflow, collectPicture, collectScale, collectSearch, collectSpeed, themesLoaded } from "./_smoke_misc.js";
import { collectGitHub } from "./_smoke_github.js";
import { collectWave, collectWaveDark, collectWaveLimits, fillWaveProbe, hasWaveDrom, probeIsClean } from "./_smoke_wave.js";
// Mermaid が描く間に SVG を測らないこと（UT-833。BUG-082。4.168.0）。
import { watchMeasuring } from "./_smoke_measure.js";
// 図とコードの切り替え（UT-838。4.187.0）。
import { collectCodeViews, sourceLines } from "./_smoke_codeview.js";
// 画像のある文書を開いたときの位置（UT-842。4.325.0）。
import { collectPlaces } from "./_smoke_place.js";
// 図の見た目の設定（UT-835。4.172.0）。
import { collectStyle } from "./_smoke_style.js";
// コメントの位置と控え（UT-836。4.172.0）。
import { collectComments } from "./_smoke_comments.js";
// **本番のモジュールは動的に読む。** 静的 import にすると、モジュールの連結に
// 失敗したときにページごと死に、結果が POST されず「終わらない」形の失敗に
// なる。ここで捕まえれば、何が読めなかったかを Go 側へ返せる。
//
// **lazy.js を読めなければ、どの部も描けない**（puml.js・wave.js・waveskin.js のどれかが壊れても、ここに来る。
// IMP-230 の再 export）。理由だけを返し、Go 側は 1 件だけ報告する（passes.go の judge。UT-819 のケース 19）。
// **名前空間として受ける**——個別の名前で読むと、未実装の関数が 1 つあるだけで読み込みごと失敗する。
let lazy = null;
let loadError = "";
try {
  lazy = await import("./js/lazy.js");
} catch (error) {
  loadError = error && error.message ? error.message : String(error);
}

// **本番の markBrokenImages をそのまま呼ぶ**（IMP-226）。写しを持つと、
// 実装が変わったときに写しだけが古くなり、検査の意味が失われる。
let markBrokenImages = null;
let viewerError = "";
try {
  ({ markBrokenImages } = await import("./js/viewer.js"));
} catch (error) {
  viewerError = error && error.message ? error.message : String(error);
}

// **tablesort.js と refs.js も動的に読む**（BR-054）。理由は viewer.js と同じ。
// 読めなかったら、その検査だけを失敗 1 件にして他の検査は続ける（UT-814, UT-815）。
let tablesort = null;
let tablesortError = "";
try {
  tablesort = await import("./js/tablesort.js");
} catch (error) {
  tablesortError = error && error.message ? error.message : String(error);
}

let refs = null;
let refsError = "";
try {
  refs = await import("./js/refs.js");
} catch (error) {
  refsError = error && error.message ? error.message : String(error);
}

// **visible.js も動的に読む**（BR-054。4.77.0）。読めなければ、見える文字の照合だけを失敗 1 件にする（UT-817 のケース 7）。
let visible = null;
let visibleError = "";
try {
  visible = await import("./js/visible.js");
} catch (error) {
  visibleError = error && error.message ? error.message : String(error);
}

// **picturetheme.js も動的に読む**（4.172.0）。読めなければ、<picture> の検査だけを失敗 1 件にする（UT-811）。
let applyPictureTheme = null;
let pictureError = "";
try {
  ({ applyPictureTheme } = await import("./js/picturetheme.js"));
} catch (error) {
  pictureError = error && error.message ? error.message : String(error);
}

const started = performance.now();
// 描画中に起きた異常（BR-054 の「JavaScript のエラーが発生しない」）。**貯めるのは early.js**——<head> の先頭で
// 登録しないと、ここに来るまでに起きた読み込みの失敗を取りこぼす。
const errors = window.smokeErrors;
const consoleErrors = window.smokeConsole;

main();

async function main() {
  const root = document.getElementById("markdown");

  // 目印の鍵と並べ替えの入力（BR-054）。**期待値は受け取らない。** 判定は Go 側。
  const config = await (await fetch("_config")).json();

  // renderDocument（IMP-220）と同じく、描画の前に文書を state へ置く。
  // 鍵の合う図だけを描く lazy.js（IMP-230）も、この値を読む。**種類も置く**——GitHub view が図を描かないのは
  // Markdown の文書だけである（FR-072, IMP-230）。is-markdown は IMP-220 の手順 1a が付けるクラス（DSP-024）。
  state.doc = { refKey: config.refKey, kind: "markdown", needsMermaid: true };
  root.classList.add("is-markdown");

  const report = {
    mermaid: [],
    plantuml: [],
    math: { total: 0, katex: 0, failed: [] },
    plantumlRejected: [],
    images: { imgs: [], broken: [], legacy: 0, imported: false, error: viewerError },
    errors,
    console: consoleErrors,
    elapsedMs: 0,
    userAgent: navigator.userAgent,
    fatal: "",
    loadError,
    lost: [], // 読めなかったファイル（early.js。BUG-080）
    ids: { elements: [], headings: [], plantumlDone: false },
    sort: { imported: false, error: tablesortError, results: [] },
    refs: {
      imported: false,
      error: refsError,
      sortImported: false,
      checkboxes: [],
      tables: [],
      cells: [],
      links: [],
      blocks: [],
      codes: [],
      texts: [],
      // 4.118.0: 行番号の目印（lineOf）と Front Matter の器（ownFrontMatter / isOwnRef(…, 'frontmatter')）。
      marksImported: false,
      marksError: "",
      lines: [],
      frontMatters: [],
      frontMatterBody: -1,
    },
    visible: { imported: false, error: visibleError, blocks: [] },
    // 4.133.0 の検査。部ごとに、集めるものだけが入る。
    wave: { imported: false, error: "", probeBefore: probeIsClean(), probe: "", light: [], dark: [] },
    waveLimits: { imported: false, error: "", results: [] },
    overflow: { drawn: false, html: {}, body: {} },
    github: { imported: false, error: "", stages: [] },
    engine: { imported: false, results: [] },
    speed: { imported: false, error: "", headings: 0, items: 0, current: 0, renderMs: 0, observeMs: 0, syncMs: 0 },
    places: { imported: false, error: "", scenes: [] }, // 4.325.0（headings 部。UT-842）
    // 4.168.0（assets 部と limits 部）と 4.159.0（scale 部）の検査。
    measure: { drawn: 0, bbox: 0, probe: 0 },
    scale: { dpr: 0, diagrams: [], recordError: "", records: [], refused: "" }, // 後の 3 つは 4.197.0（BUG-136）
    // 4.172.0（assets 部の <picture> と themes.js、style 部）。
    picture: { imported: false, error: pictureError, stages: [] },
    themesLoaded: false,
    style: { imported: false, error: "", stages: [] },
    codeView: { imported: false, error: "", blocks: [], turns: [] }, // 4.187.0（assets 部と github 部）
    search: { imported: false, error: "", results: [] }, // 4.198.0（assets 部。BUG-137）
    overlay: { imported: false, error: "", placed: 0, images: 0, views: [], focus: [], panel: [], saved: [] }, // 4.318.0（github 部。UT-841）
    linkRing: { imported: false, error: "", links: [], changes: {}, png: {} }, // 4.326.0（github 部。UT-843）
    bodyPlace: { imported: false, error: "", column: 0, written: [], places: [] }, // 4.329.0（github 部。UT-844）
    frontMatter: { imported: false, error: "", looks: [], rows: [] }, // 4.335.0（github 部。UT-845）
    comments: {
      imported: false,
      error: "",
      lines: 0,
      drawn: 0,
      before: [],
      after: [],
      gitHub: [],
      selections: [],
      cleared: { again: [], fresh: 0, gone: [] },
      anchors: [],
      canHighlight: false,
      highlights: [],
      state: { imported: false, error: "", colors: [], heaviest: [], count: { total: 0, open: 0, done: 0, byColor: {} }, next: [], visible: [], after: [], labels: [] }, // UT-839
    },
  };

  try {
    if (!lazy) report.loadError = loadError;
    else if (config.mode === "engine") await collectEngine(lazy, root, report);
    else if (config.mode === "github") await collectGitHub({ lazy, refs, state, tablesort }, root, diagramBlocks(root), report);
    else if (config.mode === "headings") {
      await collectSpeed(root, config.headings || [], report);
      await collectPlaces(root, report.places); // 本文を差し替えるので、速さを測った後
    }
    else if (config.mode === "scale") await collectScale(lazy, root, report);
    else if (config.mode === "style") await collectStyle(lazy, state, root, config.styleStages || [], report);
    else if (config.mode === "comments") await collectComments(lazy, state, root, config.comments, report);
    else await drawDocument(root, config, report);
  } catch (error) {
    report.fatal = error && error.message ? error.message : String(error);
  }

  report.elapsedMs = Math.round(performance.now() - started);
  report.lost = window.smokeLost();

  await fetch("_result", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(report),
  });
}

// drawDocument は文書を既定の表示で描き、事実を集める（assets 部と limits 部）。
async function drawDocument(root, config, report) {

  // KaTeX は描画すると要素の中身を置き換えるため、原文を先に控える。
  const mathSources = [...root.querySelectorAll(".math-inline, .math-block")].map(
    (element) => element.textContent,
  );

  const originalLines = refs ? sourceLines(refs, root) : new Map(); // Go が出したままの、図の原文の行（UT-838）

  // <picture> をアプリのテーマに合わせる（IMP-220 の手順 1d。画像の配線より前。4.172.0）。
  if (typeof applyPictureTheme === "function") {
    report.picture.imported = true;
    applyPictureTheme(root, "light");
  } else if (!pictureError) {
    report.picture.error = "picturetheme.js に applyPictureTheme がない（IMP-226 が未実装）";
  }

  // **画像の配線は描画より前に行う**（IMP-220 の手順 6 は 8 より前）。
  // 遅らせると、配線までに読み込みが終わった画像を取りこぼす経路が
  // 通らなくなり、検査が本番と違う順序を見ることになる。
  if (typeof markBrokenImages === "function") {
    report.images.imported = true;
    markBrokenImages(root);
  } else if (!viewerError) {
    viewerError = "viewer.js に markBrokenImages がない（IMP-226 が未実装）";
    report.images.error = viewerError;
  }

  try {
    const measured = watchMeasuring(root, report); // 描く間の SVG の測定を数える（UT-833）
    try {
      await lazy.drawMermaid(root);
    } finally {
      measured();
    }
    await lazy.drawMath(root);
    report.math.late = await collectLateMath(lazy);

    // BR-054 は PlantUML も検査対象とする（E2E-109）。
    if (typeof lazy.drawPlantUML !== "function") {
      errors.push("lazy.js に drawPlantUML がない（IMP-233 が未実装）");
    } else {
      await lazy.drawPlantUML(root);
      // **id はこの後に集める。** plantuml.js はログを出すたびに #status を
      // 書き換えるため、描画の前に見ると衝突していても通る（BR-054, UT-813）。
      report.ids.plantumlDone = true;
    }

    // WaveDrom（FR-150, IMP-234。4.133.0）。**無ければ、その検査だけを失敗 1 件にする**（UT-825 のケース 13）。
    if (hasWaveDrom(lazy)) {
      report.wave.imported = true;
      await lazy.drawWaveDrom(root);
    } else {
      report.wave.error = "lazy.js に ensureWaveDrom / drawWaveDrom / redrawWaveDrom がない（IMP-234 が未実装）";
    }
  } catch (error) {
    report.fatal = error && error.message ? error.message : String(error);
  }

  // 並べ替えのボタンを付ける（renderDocument の手順 6c）。**本番の関数を呼ぶ。**
  if (tablesort && typeof tablesort.attachSortButtons === "function") {
    try {
      if (typeof tablesort.initTableSort === "function") tablesort.initTableSort({ closeSearch() {} });
      tablesort.attachSortButtons(root);
      report.refs.sortImported = true;
    } catch (error) {
      errors.push("attachSortButtons: " + (error && error.message ? error.message : String(error)));
    }
  }

  const blocks = diagramBlocks(root);

  collectMermaid(root, blocks, report);
  collectPlantUML(root, blocks, report);
  collectRejectedPlantUML(root, blocks, report);
  collectMath(root, mathSources, report);
  collectIds(root, report);
  collectSort(tablesort, config.sortCases || [], report);
  collectRefs(refs, root, blocks, report);
  collectMarks(refs, root, report);

  // 画像は非同期に読み込まれる。**結果を集める前に決着させる。**
  await settleImages(root);
  collectImages(root, report);

  // **見える文字は最後に数える。** 画像の置き換え（IMP-226）と図・数式の描画が済んだ後の DOM で数える
  // （画面で利用者が選ぶのはこの DOM である）。
  collectVisible(visible, refs, root, config.refKey, report);

  // **ここから下は、上の事実を集め終えてから行う**——WaveDrom を Dark で描き直すと、本文の図が変わる（UT-825）。
  if (config.mode === "assets") {
    if (report.wave.imported) {
      report.wave.light = collectWave(root, blocks);
      report.wave.dark = await collectWaveDark(lazy, state, root, blocks);
      fillWaveProbe(report);
      await collectWaveLimits(lazy, config.waveLimits || [], report);
    } else {
      report.waveLimits.error = report.wave.error;
    }

    // 図と数式をすべて描き終えた後の、画面の枠（UT-828）。
    collectOverflow(report);

    report.themesLoaded = themesLoaded();
    await collectSearch(config.searchCases || [], report.search);
    if (report.picture.imported) await collectPicture(applyPictureTheme, root, report);
    if (refs) await collectCodeViews(refs, root, blocks, originalLines, report.codeView);
  }
}
