// drawing.js — 図の描画が共有する状態・描き直しの間の高さ・資産の読み込み（IMP-230, IMP-231, IMP-233, DSP-370）。
//
// lazy.js（Mermaid・KaTeX）と puml.js（PlantUML）と wave.js（WaveDrom。4.131.0）が使う。**このモジュールは他の自前の
// モジュールを import しない**（葉。循環を作らない）。

// 図の器の id の連番。**Mermaid と PlantUML で共有し、ページを読み込んでから数える**
// （IMP-231, IMP-233 の 2）。文書を切り替えても衝突させない。WaveDrom の図は img で出し、id を振らない（IMP-234）。
let sequence = 0;

// 描画の世代（IMP-230）。描画を始めるたびに 1 つ進める。
let generation = 0;

// nextDiagramId は図の器の id を返す（`mermaid-svg-<n>` / `plantuml-svg-<n>`）。
//
// **user-content- で始めない**（AR-053）。描画スモーク（BR-054）はこの名前で図の器を見分ける。
export function nextDiagramId(kind) {
  const id = `${kind}-svg-${sequence}`;
  sequence += 1;
  return id;
}

// startDrawing は描画の世代を 1 つ進め、その番号を返す（IMP-230）。
//
// **呼ぶのは描画を始める 2 か所だけとする**——文書の描画（IMP-220 の手順 8）と、テーマの切り替えに
// よる描き直し（IMP-231, IMP-233）。Mermaid と PlantUML と WaveDrom は同じ番号を受け取る。**それぞれで進めると、
// 同時に走っている相手の描画を自分で止めてしまう。**
export function startDrawing() {
  generation += 1;
  return generation;
}

// isCurrentDrawing は gen が今の世代かを返す（IMP-230）。
//
// **図を 1 つ描き終えるたびに（待ちから戻るたびに）確かめ、違えば残りを描かず、DOM にも触らない。**
// PlantUML は 1 枚に数秒かかりうるため、外部エディタで保存を繰り返すと、前の描画の知らせが新しい
// 描画の後に届く。区別しないと、描き直した図の上に前の描画の失敗の理由を書いたり、DOM から外れた
// 古い要素へ差し替えたりする（FR-122, UC-03）。
export function isCurrentDrawing(gen) {
  return gen === generation;
}

// holdHeight は描き直す図のブロックの高さを、描き終えるまで保つ（DSP-370, IMP-231, IMP-233）。
//
// テーマの切り替えは描画済みの図を原文へ戻してから描き直す。そのままでは、描き終えるまで（Graphviz を要する
// PlantUML は 1 枚 1 秒近く）図より下の本文が原文の高さの分だけ動く。**戻す直前の高さを CSS 変数で渡し、
// is-redrawing の間はその高さに固定する**（components.css）。
export function holdHeight(block) {
  block.style.setProperty("--diagram-height", `${block.getBoundingClientRect().height}px`);
  block.classList.add("is-redrawing");
  // 描き直しの間は PNG 保存のボタンを押せなくする（描画を待っている図は対象にしない。FR-123, IMP-228。4.116.0）。
  // 外すのは描けたとき（mediabuttons.js の diagramButtons）
  for (const button of block.querySelectorAll(".media-btn-png")) button.setAttribute("aria-disabled", "true");
}

// sourcePre は図の原文の <pre>（className は `wavedrom-source` など）を作り直す（IMP-234, IMP-269。4.131.0）。描き直す
// ために描いた図を原文へ戻すときに使う。
//
// **行の包み（span.line > span.cl）を Go の出力と同じ形で付ける**（IMP-115 の「行の包みと行番号の目印」）——行番号
// （IMP-267）が各行の位置を要素から読む。行の終わりの改行は cl の中に入れ、中身の空行も 1 行として包む。
// **textContent で入れる**（Go を経由しない文字列を innerHTML に渡さない。IMP-220）。
export function sourcePre(className, source) {
  const pre = document.createElement("pre");
  pre.className = className;
  for (const text of source.match(/[^\n]*\n|[^\n]+$/g) || []) {
    const line = document.createElement("span");
    line.className = "line";
    const content = document.createElement("span");
    content.className = "cl";
    content.textContent = text;
    line.appendChild(content);
    pre.appendChild(line);
  }
  return pre;
}

// isCodeShown は、図のブロックがコードの表示か（FR-124。codeview.js が付ける印。IMP-257）。原文の pre が見えていて、描いた図の器は後ろに
// 隠れている。
export function isCodeShown(block) {
  return block.classList.contains("is-code-shown");
}

// takeDown は、描き直すために、描いた図の器 rendered を外して原文を見せる（IMP-230, IMP-231）。make(block) は原文の pre を作る関数。
//
// **原文が既に見えていれば、器を外すだけにする**——コードの表示（FR-124）と、PlantUML の描きかけ（BUG-030）。入れ替えると原文が 2 つ
// 並び、コードを読んでいる間に高さを固定することにもなる。
export function takeDown(block, rendered, make) {
  if (block.querySelector(":scope > pre")) {
    rendered.remove();
    return;
  }
  holdHeight(block);
  rendered.replaceWith(make(block));
}

// putUp は、描いた図の器 holder を、原文の pre と入れ替えて見せる。**コードの表示の間は、原文を残し、器は隠したまま後ろに置く**
// （FR-124, IMP-230）。編集欄を開いている間は、置き換える原文と同じく隠したままにする（IMP-264。取り消したら codeedit.js が見せる）。
export function putUp(pre, holder) {
  if (isCodeShown(pre.parentElement)) {
    holder.hidden = true;
    pre.after(holder);
    return;
  }
  holder.hidden = pre.hidden;
  pre.replaceWith(holder);
}

// releaseHeight は holdHeight を解く。**図の知らせ（media.js の onDiagramSettled）より前に呼ぶ**——原寸表示の
// 判定と当て直しは、図の本来の配置で測る（IMP-228）。保っていなければ何もしない。
export function releaseHeight(block) {
  block.classList.remove("is-redrawing");
  block.style.removeProperty("--diagram-height");
}

// 資産の読み込みの約束（IMP-230）。キーは src / href。
//
// **同じ資産の読み込みを二重に始めない。** 読み込みの途中で文書の描画やテーマの切り替えによる描き直しが
// 重なると、それぞれが <script> を挿し、同じ資産が 2 度実行される（viz-global.js の Graphviz を含む）。
// 読み込み中の約束を共有し、読み込めた約束はページの間ずっと返す。**読み込めなかった約束は忘れる**——
// error になった <script> は実行されておらず、次に描くときに読み直してよい。
const loads = new Map();

// loadScript は <script> を挿して読み込みを待つ。
export function loadScript(src) {
  return loadOnce(src, () => {
    const element = document.createElement("script");
    element.src = src;
    return element;
  });
}

// loadStyle は <link rel="stylesheet"> を挿して読み込みを待つ。
export function loadStyle(href) {
  return loadOnce(href, () => {
    const element = document.createElement("link");
    element.rel = "stylesheet";
    element.href = href;
    return element;
  });
}

// loadOnce は key の資産を読み込む要素を 1 度だけ挿し、その約束を返す。
function loadOnce(key, create) {
  const known = loads.get(key);
  if (known) return known;

  const promise = new Promise((resolve, reject) => {
    const element = create();
    element.addEventListener("load", () => resolve());
    element.addEventListener("error", () => {
      // 読めなかった要素は使い回せない。次に読み直すときは新しい要素を挿す
      loads.delete(key);
      element.remove();
      reject(new Error(`cannot load ${key}`));
    });
    document.head.appendChild(element);
  });
  loads.set(key, promise);
  return promise;
}
