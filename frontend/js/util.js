// util.js — 共通ユーティリティ。
//
// 利用者に見える文言をここに書かない（IMP-290）。

const SVG_NS = "http://www.w3.org/2000/svg";
const XLINK_NS = "http://www.w3.org/1999/xlink";

// $ は ID で**画面の**要素を取る。
//
// **本文（文書）の要素を探すのに使わない。** 文書の書き手は id を自由に決められ、
// document.getElementById は文書の順で最初の要素を返す——本文に無い id が画面の要素に
// 当たり、画面の id が本文の要素に奪われる（AR-053, BUG-011）。本文は findInDocument /
// findHeading で #markdown の中だけを探す。
export function $(id) {
  return document.getElementById(id);
}

// linkHref はリンクの要素に書かれたリンク先を返す（IMP-223, IMP-249）。無ければ null。
//
// **HTML の <a> は href 属性、SVG の <a> は xlink:href 属性**（SVG 2 の href 属性があればそちらを先に読む）。
// 同梱の Mermaid は `click A "URL"` のノードを SVG の <a xlink:href> で包む（securityLevel: strict でも）。
// href 属性だけを読むとリンクに見えず、既定の動作（WebView の中での遷移）が残る（BUG-015）。
// **a.href（解決済みの URL）を使わない**——書かれた値のまま Go へ渡す（IMP-312）。
export function linkHref(anchor) {
  return anchor.getAttribute("href") ?? anchor.getAttributeNS(XLINK_NS, "href");
}

// DOC_ID_PREFIX は文書から生まれる id の接頭辞（AR-053。GitHub と同じ）。
//
// Go 側（renderer.DocumentIDPrefix。IMP-117）が見出し・脚注・生 HTML の id に付ける。
// **画面の id はこの接頭辞で始めない**（scripts/domids が検査する。BR-052）。
export const DOC_ID_PREFIX = "user-content-";

// HEADING_TAGS は見出しの要素名（findHeading）。
const HEADING_TAGS = ["h1", "h2", "h3", "h4", "h5", "h6"];

// findInDocument はリンクのフラグメントが指す本文の要素を返す。無ければ null（IMP-223, AR-053）。
//
// **リンクのフラグメントから本文の要素を探す箇所（本文のリンクと、開いた直後のアンカーの復元）は、
// すべてこの関数を通す。** 手順は IMP-223 の表のとおり。
//
//  1. 先頭の # を除く。候補は生のままの値、百分率符号化を復号した値（復号できなければ生のままだけ）の順
//  2. 各候補について、まず user-content- を前に付けた値で探し、見つからず候補が user-content- で
//     始まっていれば候補そのもので探す
//  3. #markdown の中だけを探す。重複した id は文書の順で先の要素（AR-053）
//  4. 候補ごとに、id で見つからなければ a の name で、2 と同じ順に探す（4.160.0。BUG-086）
//
// **手順 2 の順を逆にしない。** `## user-content-foo` の id は `user-content-user-content-foo` であり
// （IMP-117）、アンカーのアイコンの href は `#user-content-foo` になる（IMP-227）。候補そのものを
// 先に探すと、別の見出しに当たるか見つからない。
//
// **完全な id が分かっている見出しには使わない**（findHeading）。ここは接頭辞を補って先に探すため、
// `## foo` の完全な id を渡すと `## user-content-foo` の見出しに当たる。
export function findInDocument(fragment) {
  const markdown = document.getElementById("markdown");
  if (!markdown || typeof fragment !== "string") return null;

  const raw = fragment.startsWith("#") ? fragment.slice(1) : fragment;
  if (raw === "") return null;

  const candidates = [raw];
  try {
    const decoded = decodeURIComponent(raw);
    if (decoded !== raw) candidates.push(decoded);
  } catch {
    // 復号できない値は、生のままの候補だけで探す（IMP-223 の手順 1）。
  }

  for (const candidate of candidates) {
    const found = findNamed(markdown, candidate, findById) || findNamed(markdown, candidate, findByName);
    if (found) return found;
  }

  return null;
}

// findNamed は、候補に接頭辞を付けた値 → 候補そのもの（接頭辞で始まるときだけ）の順に、find で探す（IMP-223 の手順 2）。
function findNamed(markdown, candidate, find) {
  const prefixed = find(markdown, DOC_ID_PREFIX + candidate);
  if (prefixed) return prefixed;
  return candidate.startsWith(DOC_ID_PREFIX) ? find(markdown, candidate) : null;
}

// findByName は root の中で name が一致する最初の a を返す（IMP-223。4.160.0。BUG-086）。**id で見つからなかったときだけ
// 使う**（HTML の「示された部分」の決め方と同じ順）。生 HTML の a の name は、サニタイズの後に user-content- を付けてある（IMP-116）。
function findByName(root, name) {
  return root.querySelector(`a[name="${CSS.escape(name)}"]`);
}

// fragmentOf は、findInDocument で同じ要素に戻れる名前（id か a の name から、接頭辞を 1 つだけ除いた値）を返す。どちらも無ければ
// 空（IMP-220 の手順 9, IMP-311。4.196.0）。
export function fragmentOf(element) {
  const name = element.id || element.getAttribute("name") || "";
  return name.startsWith(DOC_ID_PREFIX) ? name.slice(DOC_ID_PREFIX.length) : name;
}

// findHeading は #markdown の中の h1〜h6 で id が完全に一致する最初の要素を返す。無ければ null
// （IMP-223, IMP-224, IMP-222）。
//
// アウトラインとスクロール連動は Heading.ID（user-content- 付き）を持っているため、これを使う。
// **生 HTML の `<div id="user-content-test">` が `## Test` の移動先を奪うこともない**——見出しの
// 要素だけを見る。
//
// **まず `#id` だけで引く**（AR-051。4.130.0。BUG-043）。選択子が id 1 つなら、ブラウザは id の索引で引ける。
// 選択子を 6 つ並べると、見つかるまで本文の先頭から 1 つずつ調べ、見出し 1,000 個の文書では 1 巡に 2 秒を超える。
// `#id` が返すのは文書の順で最初の要素なので、それが見出しなら「最初の見出し」でもある。並べて引き直すのは、
// 生 HTML の要素が同じ id を先に持つときだけ（まれ）。
export function findHeading(id) {
  const markdown = document.getElementById("markdown");
  if (!markdown || typeof id !== "string" || id === "") return null;

  const first = findById(markdown, id);
  if (!first || HEADING_TAGS.includes(first.localName)) return first;

  const escaped = CSS.escape(id);
  return markdown.querySelector(HEADING_TAGS.map((tag) => `${tag}#${escaped}`).join(", "));
}

// findById は root の中で id が一致する最初の要素を文書の順で返す。
//
// **CSS.escape を通す。** 見出しのスラッグは日本語や記号を含み（MD-021）、生 HTML の id は
// 任意の文字列である。
function findById(root, id) {
  return root.querySelector(`#${CSS.escape(id)}`);
}

// isTabKey は Tab か Shift+Tab かを返す（IMP-244, NFR-061。4.130.0。BUG-052）。
//
// **`"Tab"` との比較を書いてよいのはこの関数だけ**（scripts/jscheck が見張る。BR-052）。WebKitGTK は Shift+Tab の key を
// "Unidentified" で届けるため、key だけを見ると L1 で Shift+Tab が働かない。code はどちらのエンジンも "Tab" である。
export function isTabKey(event) {
  return event.key === "Tab" || event.code === "Tab";
}

// isUnknownButton は、押したのに buttons が 0 の押下かを返す（IMP-244, FR-051。4.130.0。BUG-064）。
//
// **WebKitGTK は、マウスのサイドボタンを左ボタン（button が 0）として届ける。** 本物のボタンを押した時点の buttons は
// 必ず 0 以外なので、これで見分けられる（どちらのサイドボタンかは分からず、戻る・進むには使えない）。
export function isUnknownButton(event) {
  return event.buttons === 0 && (event.type === "pointerdown" || event.type === "mousedown");
}

// replaceInInput は、入力欄の start から end までを text に置き換える（IMP-264, FR-144。4.130.0。BUG-050）。
//
// **取り消しの履歴に載せるため、エンジンの編集（execCommand）で変える。** setRangeText は履歴に載らず、Chromium では
// それより前の入力の履歴も使えなくなる。input イベントは execCommand が出す。カーソルは入れた文字の後ろに残る。
//
// **改行を含む文字列は insertHTML で入れる**（4.137.0）——insertText は行の区切りごとに編集と配置の計算をやり直し、
// L1 では 200 行の置き換えで 31 秒止まった。渡す HTML は実体参照に替えた文字列を white-space: pre の span で包んだ
// ものだけであり、入力欄に入るのは文字だけで、要素は入らない。
//
// 実行できなかったとき・結果が目当ての文字列と違ったときだけ setRangeText に落とす（取り消しには載らない）。
export function replaceInInput(input, start, end, text) {
  // 確定の応答を待つ間のコメントの入力欄（readOnly）には入れない。setRangeText は readOnly でも効き、入れた文字は確定で捨てられる
  if (input.readOnly) return;
  // 入力欄の値の規則に先にそろえる（改行は \n だけ。1 行の入力欄は改行を持てない）。そろえないと結果と比べられない
  const wanted = input.localName === "textarea" ? text.replace(/\r\n?/g, "\n") : text.replace(/[\r\n]/g, "");
  // 何も変わらない。delete を呼ぶと、カーソルの前の 1 文字が消える
  if (start === end && wanted === "") return;

  const before = input.value;
  const after = before.slice(0, start) + wanted + before.slice(end);
  if (document.activeElement !== input) input.focus({ preventScroll: true });
  input.setSelectionRange(start, end);
  if (runInsert(wanted) && input.value === after) return;

  if (input.value !== before) document.execCommand("undo");
  input.setRangeText(wanted, start, end, "end");
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

// runInsert は選んだ範囲を text に置き換える編集を実行し、実行できたかを返す（replaceInInput の中だけで使う）。
function runInsert(text) {
  if (text === "") return document.execCommand("delete");
  if (!text.includes("\n")) return document.execCommand("insertText", false, text);

  const escaped = text.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
  // どちらのエンジンも末尾の改行を 1 つ落とす
  const tail = text.endsWith("\n") ? "\n" : "";
  return document.execCommand("insertHTML", false, `<span style="white-space:pre">${escaped}${tail}</span>`);
}

// openAncestorDetails は、要素を包む <details> を根まですべて開く
// （MD-026, IMP-241, IMP-223, IMP-224）。
//
// **閉じた <details> の中の要素は scrollIntoView の対象にならない。**
// getBoundingClientRect は大きさも位置も返す（実測で 723x35）のに、スクロールは
// 起きず、<details> が自動で開くこともない。例外も警告も出さない。
// ハイライトも件数も正しく作れてしまうため、「移動できた」と誤認しやすい。
// **移動の前に、移動先が見える状態を作る。**
//
// **「大きさを持っているか」で判定しない**——持っている。判定できるのは
// 「祖先に閉じた <details> があるか」だけである。
//
// **入れ子に対応する。** 1 段だけ開いても、その外側が閉じていれば見えない。
//
// **開いたものを閉じ直さない**（IMP-241）。検索を閉じた時点で畳むと、
// 利用者が中身を読んでいる最中に閉じてしまう。
//
// **検索・アンカー移動・アウトラインの 3 経路が同じ関数を使う**（IMP-241）。
// 片方だけ直すと「検索では行けるがリンクでは行けない」という、説明の付かない
// 差が残る。**search.js に置くと outline.js との循環参照になるため、ここに置く。**
export function openAncestorDetails(element) {
  if (!element) return;

  let node = element.closest("details");
  while (node) {
    node.open = true;
    node = node.parentElement ? node.parentElement.closest("details") : null;
  }
}

// clear は子要素をすべて取り除く。
//
// innerHTML = "" ではなく明示的に外す。Go を経由しない文字列を innerHTML へ
// 渡さないという規約（IMP-220）を、空文字も含めて例外なく守るため。
export function clear(node) {
  while (node.firstChild) {
    node.removeChild(node.firstChild);
  }
}

// span は文言を入れた <span> を作る。
//
// **textContent で入れる。** Go を経由しない文字列を innerHTML へ渡さない
// （IMP-220）。className を省くと class を付けない。
export function span(className, text) {
  const element = document.createElement("span");
  if (className) element.className = className;
  element.textContent = text || "";

  return element;
}

// imageUnit は、画像を動かすとき（包む・置き換える・拡大画面へ移す）の単位を返す（IMP-226, IMP-228, IMP-253。BUG-100）。
//
// **img が <picture> の直接の子なら <picture>、それ以外は img そのもの。** img だけを動かすと <source> が効かなくなり、
// 選ばれた画像ではなく img の画像に替わる。
export function imageUnit(img) {
  return img.parentElement instanceof HTMLPictureElement ? img.parentElement : img;
}

// icon は SVG シンボル（IMP-203）を参照する <svg> を作る。
//
// 絵柄の定義は index.html が 1 か所に持ち、ここでは参照だけを組み立てる。
export function icon(id, className) {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("class", className || "icon");
  svg.setAttribute("aria-hidden", "true");

  const use = document.createElementNS(SVG_NS, "use");
  use.setAttribute("href", "#" + id);
  svg.appendChild(use);

  return svg;
}

// iconSvg は、シンボルの中の path を写した <svg> を作る（IMP-203。4.186.0）。**本文とコメントペインの中では、<use> で参照する icon
// ではなく、こちらを使う**——WebKitGTK は、<use> があると、継承する変数や大きさが変わるたびに参照先を作り直す（BUG-121）。
export function iconSvg(id, className) {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("class", className || "icon");
  svg.setAttribute("aria-hidden", "true");
  drawIcon(svg, id);

  return svg;
}

// drawIcon は、iconSvg で作った <svg> の絵柄を替える（コピーの後の印・並べ替えの向き）。
export function drawIcon(svg, id) {
  const symbol = $(id);
  svg.setAttribute("viewBox", symbol.getAttribute("viewBox"));
  svg.replaceChildren(...[...symbol.children].map((child) => child.cloneNode(true)));
}

// baseName はパスの末尾の要素だけを返す。
//
// **パスの解釈ではなく表示名の切り出しである**（IMP-300）。区切りで分ける以上の
// ことはしない。結合・正規化・大文字小文字の規則は Go 側にある。
export function baseName(path) {
  if (!path) return "";
  const parts = path.split(/[\\/]/).filter(Boolean);

  return parts.length > 0 ? parts[parts.length - 1] : "";
}

// formatSize はファイルの大きさを表記にする（DSP-150, DSP-181）。
//
//	1024 バイト未満        <n> B
//	1 MB 未満              整数の <n> KB（1 KB = 1024 バイト。四捨五入）
//	それ以上               小数第 1 位の <x.y> MB（確認画面と同じ。Go 側の formatSize（errors.go）と同じ桁数）
//
// **四捨五入して 1024 KB に届くもの（1,048,064 バイト以上）は 1.0 MB と書く**（DSP-150。4.75.0）。
// 確認画面と上限超過（DSP-181）に出る大きさは 10 MB 以上であり、MB の書き方は v1.1.0 から変わらない。
// **単位記号であり文言ではない**ため strings.js には置かない。
export function formatSize(bytes) {
  if (bytes < 1024) return `${bytes} B`;

  const kb = Math.round(bytes / 1024);
  if (kb < 1024) return `${kb} KB`;

  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

// formatMinute は Unix ミリ秒を、ローカルの時刻の `YYYY-MM-DD HH:mm` にする（ツリーの項目の日時。UI-034, IMP-247）。
//
// **Intl とロケールに頼らない**（NFR-062）——Date の getFullYear などで組み立てる。書式であり文言ではないため、
// strings.js には置かない（formatSize と同じ扱い）。
export function formatMinute(ms) {
  const d = new Date(ms);
  const two = (n) => String(n).padStart(2, "0");

  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${two(d.getHours())}:${two(d.getMinutes())}`;
}

// placeUnder はツリーの枚（フィルター・並べ替え）と図の見た目の枚を、開いたボタンの下 4px に置く（DSP-115, DSP-116, DSP-175,
// IMP-271, IMP-272, IMP-256）。
//
// ツリーの枚は**右端をボタンの右端にそろえ**、左へはみ出すなら左端を 8px に寄せる（ペインの右へはみ出す）。ツールバーの枚
// （side が "left"）は**左端をボタンの左端にそろえ**、右へはみ出すなら右端から 8px に収める。幅は CSS が決める（狭いウィンドウ
// では幅 − 16px）。枚は position: fixed であり、ツリーや本文と一緒にスクロールしない。
export function placeUnder(sheet, button, side = "right") {
  const rect = button.getBoundingClientRect();
  const left = side === "left" ? Math.min(rect.left, window.innerWidth - 8 - sheet.offsetWidth) : rect.right - sheet.offsetWidth;
  sheet.style.left = `${Math.max(8, left)}px`;
  sheet.style.top = `${rect.bottom + 4}px`;
}

// overlayScrollbarWidth は、**本文の上に重なる形のスクロールバー**が、マウスを受け取る幅（px）を返す。場所を取る形なら 0（IMP-280）。
//
// WebKitGTK のスクロールバーは本文に重なり、見えていない間も、右端の 21px の押下を受け取る（L1 で測った）。右端に置く部品は、この
// 幅の分だけ左へ寄せないと押せない。**見えない試しの器を置いて、その場で測って捨てる**——エンジンの名前でも、CSS の値でも分からない。
export function overlayScrollbarWidth() {
  const size = 100;
  const box = document.createElement("div");
  box.style.cssText = `position:fixed;left:0;top:0;width:${size}px;height:${size}px;overflow-y:scroll;opacity:0;z-index:2147483647`;
  const inner = document.createElement("div");
  inner.style.height = `${size * 3}px`;
  box.appendChild(inner);
  document.body.appendChild(box);
  try {
    if (box.offsetWidth !== box.clientWidth) return 0;
    let width = 0;
    while (width < size / 2 && document.elementFromPoint(size - 0.5 - width, size / 2) === box) width += 1;
    return width;
  } finally {
    box.remove();
  }
}

// themeCanvasColor はテーマ（'light' | 'dark'）の --canvas-default の値を返す（DSP-010）。読めなければ "transparent"。
// 図の PNG 保存の地（IMP-255）と、WaveDrom の図の矢印の上の文字の下敷き（IMP-234）が使う。
export function themeCanvasColor(theme) {
  return themeColor(theme, "--canvas-default") || "transparent";
}

// themeColor は、テーマの色のトークン（name）の値を返す（DSP-010）。読めなければ空文字。**図だけを画像に読む PNG 保存では
// var() が効かない**ので、図の中に書く色（GitHub の見た目のリンク。IMP-231）もここで値にする。
//
// **#app の外**に置いた見本の要素（hidden。data-theme にテーマ）で読む——#app の中に置くと、#app の data-theme を継承して
// 選んだテーマと違う値になりうる（DSP-011）。**値を JavaScript に書き写さない。**
export function themeColor(theme, name) {
  const sample = document.createElement("div");
  sample.hidden = true;
  sample.dataset.theme = theme === "dark" ? "dark" : "light";
  document.body.appendChild(sample);
  try {
    return getComputedStyle(sample).getPropertyValue(name).trim();
  } finally {
    sample.remove();
  }
}

// withoutTransitions は change() の間だけ #app のトランジションを止める（DSP-011, IMP-243, IMP-269）。テーマと GitHub view の
// 切り替えは即時に完了させる（ツールバーの ON のトグルの背景だけが 80ms 遅れて追いつかないように。DSP-050）。
//
// クラスを外す前に offsetWidth を読み、**その時点でスタイルを確定させる。** これをしないと、追加と削除が同じフレームに
// まとまり、ブラウザからは何も起きなかったことになる。
export function withoutTransitions(change) {
  const app = $("app");
  app.classList.add("theme-switching");
  try {
    change();
  } finally {
    void app.offsetWidth;
    app.classList.remove("theme-switching");
  }
}

// formatBuildTime は RFC 3339（UTC）のビルド日時を表示形へ直す（DSP-171）。
//
//	2026-08-30T12:00:00Z  ->  2026-08-30 12:00:00 UTC
//
// **単位・書式であり文言ではない**ため strings.js には置かない（formatSize と
// 同じ扱い）。開発ビルドの "unknown" のように形が合わない値はそのまま返す。
export function formatBuildTime(value) {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})/.exec(value || "");

  return match ? `${match[1]} ${match[2]} UTC` : value || "";
}
