// decorate.js — 本文の飾り付け（IMP-220 の手順 4〜6。IMP-225, IMP-226, IMP-227）。
//
// Go 側が出した HTML（サニタイズ済み。IMP-116）へ、フロントエンドが見た目のための要素を足す。
// **Alerts のアイコン**（インライン SVG はサニタイズで除去されるため。IMP-112）、**見出しのアンカー**、
// **読み込みに失敗した画像の置き換え**（描画をエンジン既定に委ねない。NFR-061, BUG-008）。
//
// viewer.js が 400 行の目安（IMP-011）を超えたため分けた。**呼び出しの順序は viewer.js の renderDocument が
// 決める**（IMP-220）。**このモジュールは viewer.js / overlay.js / main.js / navigate.js / docswitch.js を
// import しない。**
//
// **Go を経由しない文字列を innerHTML に渡さない**（IMP-220）。UI 文言と alt は textContent で入れる。

import { leaveExpand, onImageBroken } from "./media.js";
import { applyPictureTheme } from "./picturetheme.js";
import { syncHits } from "./search.js";
import { S } from "./strings.js";
import { DOC_ID_PREFIX, iconSvg, imageUnit } from "./util.js";

// ALERT_ICONS は Alerts のクラス名とシンボル ID の対応（IMP-203, DSP-261）。
const ALERT_ICONS = {
  "markdown-alert-note": "icon-note",
  "markdown-alert-tip": "icon-tip",
  "markdown-alert-important": "icon-important",
  "markdown-alert-warning": "icon-warning",
  "markdown-alert-caution": "icon-caution",
};

// decorateAlerts は Alerts のラベルにアイコンを挿入する（IMP-225, MD-040）。
//
// **これをフロントエンドで行うのは、Go 側が出力したインライン SVG が
// サニタイズで除去されるためである**（IMP-112, IMP-116）。Go 側は種別を
// クラス名で伝え、フロントエンドが見た目を組み立てる。
export function decorateAlerts(root) {
  for (const alert of root.querySelectorAll(".markdown-alert")) {
    const symbol = symbolFor(alert);
    if (!symbol) continue; // 未知の種別には何も挿入しない

    const title = alert.querySelector(".markdown-alert-title");
    if (!title) continue;

    title.insertBefore(iconSvg(symbol), title.firstChild);
  }
}

function symbolFor(alert) {
  for (const name of alert.classList) {
    if (ALERT_ICONS[name]) return ALERT_ICONS[name];
  }

  return "";
}

// wrapListPre は、リストの項目の中の、コードブロックの器に入っていない生の <pre>（中が文字だけのもの。すぐ中が <code> だけのものは copy.js が
// 包む）を、横に動かない器で包む（IMP-220 の手順 5。4.264.0。BUG-192）。項目の印を置く行（CSS の ::before）を、pre の外に置くためである——
// pre の中に置くと、WebKitGTK で印が切り取られる。**コピーのボタンは置かない**（.code-block にしない）。
// 下の余白を器へ移すので、markTails より前に呼ぶ。
export function wrapListPre(root) {
  for (const pre of root.querySelectorAll("li pre")) {
    if (pre.closest(".code-block")) continue;
    const box = document.createElement("div");
    box.className = "raw-pre";
    pre.replaceWith(box);
    box.append(pre);
  }
}

// markItemHeads は、リストの項目の頭にあるものを見て、項目の印（黒丸と番号）のための印を付ける（IMP-220 の手順 5。DSP-121。4.294.0。
// BUG-219。HTML の表の前の目印は 4.284.0。BUG-209）。
//
// WebKitGTK は、項目の印を、項目の中の**最初の行のある器**に置く。表の中の行は数えず、行の無い水平線は飛ばし、文字の前に中身の無い文の中の
// 要素（<a name="x"></a> や行の目印 span.line-mark）があれば、その器ごと飛ばす。そのため、印が続きの段落や子の項目の行に付くか、どこにも
// 出ない。付けるのは次の 4 つ。**印の行を足すのは CSS で、要るエンジンのときだけ効く**（initItemMarker）。
//   表の器（表のすぐ外の要素）             data-item-head="table"（その前の、行の無い p は "blank"。余白を取らせない）
//   文字の器（文字の前に、中身の無い要素） data-item-head="text"
//   水平線だけ（と、その後ろに表）の項目   data-item-head="rule"（表が続くなら、水平線にも "table"。印は表の 1 行目の横。BUG-223）
//   表の前の行の目印                       data-before-table（場所を取らせない。BUG-209。どのエンジンでも同じ）
// 文字の前の目印には付けない——行番号の高さを、その位置で測る（linerows.js の markTarget）。**hidden にしない**——見えない目印の番号は
// 出ない（同じ所）。
export function markItemHeads(root) {
  rowWatcher.disconnect();
  const items = new Set();
  for (const head of root.querySelectorAll("li :is(table, hr, .line-mark, a:empty, span:empty)")) {
    for (let item = head.closest("li"); item && !items.has(item); item = item.parentElement.closest("li")) items.add(item);
  }
  for (const item of items) markItemHead(item);
}

// ITEM_BLOCKS は、項目の中の、行を持つ器になる要素。見出しのアンカー（decorateHeadings。場所を取らない）は数えない。
const ITEM_BLOCKS = "li, p, div, section, blockquote, h1, h2, h3, h4, h5, h6, dl, dt, dd, ul, ol, details, summary, figure, figcaption, pre, hr";
const skipAnchor = (node) => (node.nodeType === Node.ELEMENT_NODE && node.classList.contains("heading-anchor") ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT);

// markItemHead は 1 つの項目を、先頭から順にたどる。行を作らないもの（空白だけの文字・目印・水平線・中身の無い a などと器）は飛ばし、文字か
// 表か、それ以外の中身の無いもの（画像・チェックボックスなど）に着いたら終わる。
function markItemHead(item) {
  const walker = document.createTreeWalker(item, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, skipAnchor);
  const marks = [];
  const blanks = [];
  let rule = null;
  let node = walker.nextNode();
  for (; node; node = walker.nextNode()) {
    if (node.nodeType === Node.TEXT_NODE) {
      if (/[^ \t\r\n\f]/.test(node.data)) break;
    } else if (node.nodeName === "TABLE") break;
    else if (node.classList.contains("line-mark")) marks.push(node);
    else if (node.nodeName === "HR") rule = rule || node;
    else if (node.nodeName === "P") blanks.push(node);
    else if (!node.firstChild && !node.matches("a, div, span")) break;
  }

  const table = node !== null && node.nodeName === "TABLE";
  if (table) for (const mark of marks) mark.dataset.beforeTable = "";
  if (rule) {
    if (node === null || table) rule.closest("li").dataset.itemHead = "rule";
  } else if (table) {
    for (const blank of blanks) blank.dataset.itemHead = "blank";
  }
  if (table) {
    const head = rule || node.parentElement;
    head.dataset.itemHead = "table";
    watchFirstRow(head, node.rows[0]);
  } else if (node !== null && !rule) {
    // 文字（か画像など）のある器の中で、その前に、中身の無い文の中の要素があるか。前にあるものは、どれも行を作らないと分かっている
    const block = node.parentElement.closest(ITEM_BLOCKS);
    let part = node;
    while (part.parentElement !== block) part = part.parentElement;
    let before = part.previousElementSibling;
    while (before && before.matches(ITEM_BLOCKS + ", .heading-anchor")) before = before.previousElementSibling;
    if (before) block.dataset.itemHead = "text";
  }
}

// firstRows は、表の 1 行目から、印の行を置く要素（表の器か、前の水平線）を引く。rowWatcher は、1 行目の高さが変わるたび（初めの 1 回・画像の
// 読み込み・折り返し・倍率・GitHub view）に、印の行を置き直す。
const firstRows = new WeakMap();
const rowWatcher = new ResizeObserver((entries) => lowerItemMarkers(entries.map((entry) => entry.target)));

// watchFirstRow は、印の行を足すエンジンのときだけ、1 行目の高さを見張る（initItemMarker）。
function watchFirstRow(head, row) {
  if (!row || !(document.getElementById("app").dataset.itemMarker || "").includes("table")) return;
  firstRows.set(row, head);
  rowWatcher.observe(row);
}

// lowerItemMarkers は、印の行を、表の 1 行目に合わせてずらす長さ（--item-head-drop）を書く（IMP-220, DSP-121。4.300.0。BUG-223）。
//
// Chromium は、印の下端を「1 行目の下端から、セルの下の余白と枠を引いた所」に置く（上下の真ん中にそろえたセルだけの行。valign="baseline" の
// セルがあれば、その 1 行目の文字）。CSS の行の高さは、文字 1 行の行が表の器の頭にあるときの値なので、それとの差だけを書く。
// **先にすべて読み、後でまとめて書く**——1 つずつ読み書きすると、表の数だけ組み直しになる。
function lowerItemMarkers(rows) {
  const drops = rows.map((row) => {
    const head = firstRows.get(row);
    // 本文から外れた後の知らせ（状態画面）と、表を拡大画面へ移している間（IMP-259）は、何もしない
    if (!row.isConnected || !head.closest("li").contains(row)) return null;
    if (row.cells.length === 0) return [head, 0];
    const cell = getComputedStyle(row.cells[0]);
    const pad = parseFloat(cell.paddingBottom);
    const line = parseFloat(getComputedStyle(head.closest(".markdown-body")).lineHeight);
    const box = row.getBoundingClientRect();
    const top = box.top - head.getBoundingClientRect().top;
    const baseline = Array.from(row.cells).some((each) => getComputedStyle(each).verticalAlign === "baseline");
    // 切り上げる: WebKitGTK は文字の行の高さを整数に切り捨てるので、文字 1 行の行では 0 をわずかに下回る
    return [head, Math.ceil(baseline ? top - pad : top + box.height - (parseFloat(cell.paddingTop) + line + pad + 1))];
  });
  for (const drop of drops) {
    // 値が変わらなければ書かない——書くと、項目の中の体裁がすべて計算し直される（IMP-246）
    if (!drop || drop[0].style.getPropertyValue("--item-head-drop") === `${drop[1]}px`) continue;
    drop[0].style.setProperty("--item-head-drop", `${drop[1]}px`);
    drop[0].toggleAttribute("data-item-low", drop[1] !== 0); // 文字 1 行の表は、描画の層を増やさない
  }
}

// initItemMarker は、項目の印を置く行を、こちらで足すかを決める（IMP-220, DSP-121, NFR-061。4.294.0。BUG-219）。起動時に 1 回だけ呼ぶ。
//
// 印の位置は DOM から読めない。**見えない試しの項目の印を大きな字にして、続きの段落の高さが伸びるか（印がそこに付いたか）を見る**——エンジンの
// 名前で決めない（NFR-061）。Chromium は表の 1 行目・文字の行・印だけの行に置く（GitHub と同じ）ので、何も変えない。1 行目の高い表では、
// 足した行のほうが印の位置を変えてしまう。
export function initItemMarker() {
  const make = (name, css, ...children) => {
    const element = document.createElement(name);
    element.style.cssText = css;
    element.append(...children);
    return element;
  };
  const small = "margin:0;border-spacing:0;font-size:10px;line-height:10px";
  const heads = {
    table: make("table", "display:block;" + small, make("tbody", "", make("tr", "", make("td", "padding:0", "0")))),
    text: make("div", small, make("span", ""), "0"),
  };
  const item = make("li", "");
  const list = make("ul", "position:fixed;left:0;top:0;margin:0;padding:0 0 0 40px;font-size:40px;line-height:1.5;visibility:hidden", item);
  document.body.appendChild(list);
  const found = [];
  for (const [name, head] of Object.entries(heads)) {
    const rest = make("p", small, "0");
    item.replaceChildren(head, rest);
    if (rest.getBoundingClientRect().height > 20) found.push(name);
  }
  item.replaceChildren(make("div", "height:1px"));
  if (item.getBoundingClientRect().height < 20) found.push("rule");
  list.remove();
  if (found.length > 0) document.getElementById("app").dataset.itemMarker = found.join(" ");
}

// markTails は、本文・引用・Alerts の、それぞれの末尾の要素に印（is-tail）を付ける（下の余白を取らない。DSP-121）。**行の目印
// （span.line-mark。IMP-129）は数えない**——後ろの生 HTML がサニタイズで丸ごと落ちると、目印だけが末尾に残る。
//
// 表のセルは、目印で終わるものだけに付ける（DSP-122。BUG-161）。空行をはさんで書いたセルでは、閉じのタグの前の目印が最後の子に
// なる。ほかのセルは CSS の :last-child で足りるので、セルの多い表で全部を見て回らない。
//
// **CSS の :nth-last-child(1 of …) で選ばない**（BUG-123）。WebKitGTK は、その選択子があるだけで、倍率を変えるたびの計算が重くなる。
// 末尾の画像が後から器に包まれるか置き換わると印は外れるが、器も置き換えた後の枠も下の余白を持たない。
export function markTails(root) {
  const cells = Array.from(root.querySelectorAll("td > .line-mark:last-child"), (mark) => mark.parentElement);
  for (const box of [root, ...root.querySelectorAll("blockquote, .markdown-alert"), ...cells]) {
    let last = box.lastElementChild;
    while (last && last.classList.contains("line-mark")) last = last.previousElementSibling;
    if (last) last.classList.add("is-tail");
  }
}

// initFoldTriangle は、リストの項目の頭に書いた折りたたみ（- <details>…）の三角を、こちらで描くかを決める（IMP-220, DSP-121。
// BUG-156）。起動時に 1 回だけ呼ぶ。
//
// WebKitGTK は、項目の記号（黒丸や番号）を、題の三角と同じ行の、三角の幅だけ右へ置く。記号が三角に重なって読めず、三角を押しても
// 項目に当たって開かない。**見えない試しの項目を置いて、三角の所を指すと項目が返るかで見分ける**——エンジンの名前で決めない
// （NFR-061）。重なるときだけ #app に印を付け、三角は CSS が描く。重ならないエンジンでは、WebView の三角のまま変えない。
export function initFoldTriangle() {
  const list = document.createElement("ul");
  list.style.cssText = "position:fixed;left:0;top:0;margin:0;padding:0 0 0 40px;font-size:16px;line-height:1.5;opacity:0;z-index:2147483647";
  const item = list.appendChild(document.createElement("li"));
  const summary = item.appendChild(document.createElement("details")).appendChild(document.createElement("summary"));
  summary.textContent = "0"; // 画面には出ない。1 行分の高さを持たせるだけ
  document.body.appendChild(list);
  try {
    const rect = summary.getBoundingClientRect();
    for (let y = rect.top + 1; y < rect.bottom; y += 2) {
      for (let x = 1; x < 12; x += 2) {
        if (document.elementFromPoint(rect.left + x, y) !== item) continue;
        document.getElementById("app").dataset.foldTriangle = "own";
        return;
      }
    }
  } finally {
    list.remove();
  }
}

// decorateHeadings は見出しにアンカーを付与する（IMP-227, MD-020, DSP-023）。
//
// **クリックの処理は書かない。** 本文中のリンクは onLinkClick が捕捉し、
// フラグメントは scrollToAnchor がスクロールに変える（IMP-223, AR-060）。
// ここで独自のハンドラを足すと経路が 2 つになる。
//
// **href は見出しの id から先頭の user-content- を除いたスラッグとする**（`#<スラッグ>`。IMP-227,
// MD-021, AR-053）。GitHub のアンカーのアイコンと同じ形であり、コピーして他の Markdown へ貼っても
// 動く。移動は findInDocument が接頭辞を補って探す。**id をそのまま使わない**——`#user-content-foo`
// は findInDocument が `user-content-user-content-foo`（`## user-content-foo` の見出し）を先に探すため、
// 両方の見出しがある文書で別の見出しへ移る。スラッグそのものは Go 側が生成したものであり、組み替えない。
export function decorateHeadings(root) {
  for (const heading of root.querySelectorAll("h1, h2, h3, h4, h5, h6")) {
    // Go 側は必ず ID を付ける（IMP-117）が、防御的に扱う。
    if (!heading.id) continue;

    const anchor = document.createElement("a");
    anchor.className = "heading-anchor";
    anchor.href = "#" + (heading.id.startsWith(DOC_ID_PREFIX) ? heading.id.slice(DOC_ID_PREFIX.length) : heading.id);
    // アイコンだけのリンクに読み上げ名を与える（IMP-295, IMP-290）。
    anchor.setAttribute("aria-label", S.headingAnchor);
    anchor.appendChild(iconSvg("icon-link"));

    heading.insertBefore(anchor, heading.firstChild);
  }
}

// markBrokenImages は読み込みに失敗した画像を、代替テキストを持つ要素へ
// 置き換える（IMP-226, DSP-123, FR-022）。
//
// **CSS だけでは実装できない。** 読み込みに失敗した img を選ぶセレクタが
// どちらのエンジンにも存在しないため、この 1 か所だけ JavaScript が要る。
//
// **代替テキストは自前で描く。ブラウザ既定の alt 表示に任せてはならない**
// （NFR-061）。既定はエンジンごとに違い、**WebKitGTK は alt を描かずに自前の
// 壊れ画像アイコンを描く**。枠（こちらが CSS で描くもの）は両環境で出ていた
// のに、中身だけが Linux で空になっていた（BUG-008）。
//
// **枠と色は CSS が与える**（DSP-123）。ここで用意するのは要素とテキストだけ
// であり、体裁を JavaScript で組み立てない。
//
// ローカル画像とリモート画像（MD-071）を区別しない。FR-022 はどちらも
// 同じ扱いと定めている。
export function markBrokenImages(root) {
  for (const img of root.querySelectorAll("img")) {
    img.addEventListener("error", () => replaceBrokenImage(img));

    // **配線した時点ですでに失敗しているものを拾う。**
    //
    // innerHTML で挿入した直後に配線しても、キャッシュ済みの失敗では
    // error がすでに発火し終えている。これを落とすと、手元では再現せず
    // 実機でだけ枠が出ないという、最も追いにくい形の不具合になる。
    //
    // **判定は decode() の拒否で行い、naturalWidth === 0 で行わない**（4.75.0）。固有の大きさを持たない
    // SVG は、読み込めても naturalWidth が 0 になりうる（画像ファイルと、版の変わらない再描画。FR-027, IMP-118）。
    //
    // **拒否されても、選ばれた画像が変わっていれば失敗とみなさず、load か error を待つ**（<picture> の選び直し。
    // BUG-100）——選び直しの途中の decode() は、読める画像でも拒否される。
    if (img.complete) {
      const chosen = img.currentSrc;
      img.decode().catch(() => {
        if (img.currentSrc === chosen) replaceBrokenImage(img);
      });
    }
  }
}

// 読めない画像の表示に置き換えた <picture>（span → { picture, img, chosen }）。本文を差し替えれば一緒に消える。
const replaced = new WeakMap();

// switchPictures はテーマの切り替えで <picture> を選び直させる（FR-022, IMP-226, IMP-243。BUG-100）。
//
// **読めない画像の表示に置き換えた <picture> は、元へ戻してから選び直させる**——もう一方の画像は読めるかもしれない。また
// 失敗すれば error で置き換わる。**選び直しが起きなかったもの**（明暗の条件が無いなど。error も来ない）は、その場で置き換え直す。
// 選ばれた画像が変わるのは、W1 ではこのタスクの終わり（マイクロタスク）、L1 ではすぐである。
export function switchPictures(root, theme) {
  const restored = [];
  for (const span of root.querySelectorAll(".img-broken")) {
    const kept = replaced.get(span);
    if (!kept) continue;
    span.replaceWith(kept.picture);
    restored.push(kept);
  }

  applyPictureTheme(root, theme);
  if (restored.length === 0) return;

  syncHits(); // 外した文字（代替テキスト）の中の検索のヒットを、件数から除く（IMP-241）
  queueMicrotask(() => {
    for (const { img, chosen } of restored) {
      if (img.currentSrc === chosen) replaceBrokenImage(img);
    }
  });
}

// replaceBrokenImage は img を .img-broken の span へ置き換える（IMP-226）。
//
// **load で元へ戻す経路は持たない。** 同じ src に対して error の後で load が
// 発火することはなく、復帰は文書の再描画（F5。FR-015）で起こる。**<picture> だけは、テーマの切り替えで戻す**（switchPictures）。
//
// **<picture> の中の img なら、<picture> の要素ごと置き換える。** 選び直した画像が読めなかったときは、もう器（.media-image）に
// 包まれているので、器ごと置き換える——ボタンだけが残らないように。
//
// **title は付けない。** すでに見えている文字と同じものを重ねるだけであり、
// 読み上げにも寄与しない。
function replaceBrokenImage(img) {
  // **二重に置き換えない。** error と「配線時にすでに失敗」の 2 経路から
  // 呼ばれる。置き換えた後の img は文書から外れるため、それを目印にする。
  //
  // **本文から外れた画像（次の描画で差し替えられた前の本文の画像）でも何もしない。** decode() の拒否と
  // error は描画の後に届く。外れた画像の番号を media.js へ知らせると、新しい本文の同じ番号の画像が
  // 対象から外れ、拡大画面が閉じる（IMP-228 の図の isConnected と同じ守り）。前の本文の画像は、
  // 外れても親（段落）を持ったままなので、親の有無では見分けられない。
  if (!img.isConnected) return;

  // 拡大画面へ移している画像（選び直しで読めなくなった）は、先に閉じて本文へ戻す（IMP-253）。戻らなければ、差し替えられた
  // 前の本文の画像なので何もしない
  if (img.closest(".expand-content") && !leaveExpand(img)) return;

  const span = document.createElement("span");
  span.className = "img-broken";
  // **textContent で入れる。** alt は文書由来の文字列であり、
  // innerHTML に渡してはならない（IMP-220）。
  span.textContent = img.alt;

  // 手順 5a で振った番号を写し、拡大画面が開いていた画像の失敗を知らせる（IMP-226, IMP-228, IMP-253）。
  const index = img.getAttribute("data-media-index");
  if (index !== null) span.setAttribute("data-media-index", index);

  const unit = imageUnit(img);
  if (unit !== img) replaced.set(span, { picture: unit, img, chosen: img.currentSrc });

  // 器ごと外すと、器の中のボタンにあったフォーカスが body へ落ちる。本文ペインへ移す（IMP-202, UI-051）
  const box = unit.closest(".media-image") || unit;
  const focused = box.contains(document.activeElement);
  box.replaceWith(span);
  onImageBroken(span, focused);
  if (unit !== img) syncHits(span); // 選び直しで出した文字も、開いている検索の対象にする（IMP-241）
}
