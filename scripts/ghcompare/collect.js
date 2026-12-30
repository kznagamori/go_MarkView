// collect.js — ghcompare のページ側（BR-055, UT-831 の element の形。element.go）。**GitHub の本文と MarkView の本文の
// 両方で同じものを動かし**、本文の要素を上から順に並べた JSON を返す。判定はしない（Go 側の pair / diff / classify）。
//
// ghcompare は、この本体の前に `const OPTIONS = { github, width };` を付けて評価する。github は GitHub のページか、
// width は MarkView の側で合わせる本文の文字の並ぶ幅（GitHub の側で測った値。px）。
//
// **見た目に関わらない包みは出さず、中身だけを並べる**（GitHub の見出しの div.markdown-heading・表の
// markdown-accessiblity-table・画像を元の画像へつなぐリンク、MarkView の画像の器など）。片方にだけある包みを並べると、
// 要素ごとに「片方にだけある」が出て、本当の違いが埋もれる。

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
async function until(fn, ms) {
  const end = performance.now() + ms;
  while (performance.now() < end) {
    if (fn()) return true;
    await sleep(100);
  }
  return false;
}

const gh = OPTIONS.github;
const PICK = gh ? "article.markdown-body" : "#markdown";

// --- 本文が落ち着き、描き終わるのを待つ ---
//
// **GitHub は、ページを読み込んだ少し後に、本文の要素を作り直すことがある**（BUG-114。2026-12-20 に 9 回開いて 5 回、
// 0.2〜0.4 秒後）。初めに見つけた要素を持ったまま集めると、その要素はもうページに無く、1 件も集まらない。同じ要素が STEADY
// ミリ秒続いてから使い、描き終わりを待つ間に作り直されたら、新しい要素で待ち直す。MarkView の本文の要素は作り直されない。
const STEADY = gh ? 1500 : 0;

// steady は、同じ要素が STEADY ミリ秒続いた本文を返す。20 秒待っても見つからないか、作り直され続けるなら null。
async function steady() {
  let el = null;
  let since = 0;
  const ok = await until(() => {
    const now = document.querySelector(PICK);
    if (now !== el) {
      el = now;
      since = performance.now();
    }
    return el !== null && performance.now() - since >= STEADY;
  }, 20000);
  return ok ? el : null;
}

// drawn は、本文の図・数式・画像が描き終わるのを待つ。待つ間に本文が作り直されたら、そこで終わる（ready が待ち直す）。
async function drawn(el) {
  const wait = (fn, ms) => until(() => !el.isConnected || fn(), ms);
  if (gh) {
    await wait(() => [...el.querySelectorAll("math-renderer")].every((m) => m.querySelector("math")), 20000);
  } else {
    await wait(() => document.getElementById("app").dataset.view === "github" && el.classList.contains("is-markdown"), 20000);
    if (OPTIONS.width) {
      // 本文の文字の並ぶ幅を GitHub に合わせる（このページの中だけ。GitHub のページは本文の幅が 1012px より狭い）
      const st = getComputedStyle(el);
      const style = document.createElement("style");
      style.textContent = `#viewer { --content-max-width: ${OPTIONS.width + parseFloat(st.paddingLeft) + parseFloat(st.paddingRight)}px !important; }`;
      document.head.appendChild(style);
    }
    await wait(() =>
      [...el.querySelectorAll(".code-block[data-mermaid]")].every((b) => b.querySelector(".mermaid-rendered svg, .mermaid-error")) &&
      [...el.querySelectorAll(":is(.math-inline, .math-block):not([data-as-text])")].every((m) => m.querySelector(".katex")), 30000);
  }
  await wait(() => [...el.querySelectorAll("img")].every((img) => img.complete), 20000);
  await sleep(800);
}

// ready は、落ち着いて描き終わった本文を返す。null なら集めない——**違い 0 件として終わらせない**（UT-831 の pair のケース 5）。
async function ready() {
  for (let tries = 0; tries < 5; tries++) {
    const el = await steady();
    if (!el) return null;
    await drawn(el);
    if (document.querySelector(PICK) === el) return el;
  }
  return null;
}

const root = await ready();
if (!root) {
  const why = document.querySelector(PICK) ? "本文が作り直され続け、落ち着かない" : "本文が見つからない";
  return JSON.stringify({ error: why + "（" + location.href + "）" });
}

// --- 集める ---
const PROPS = [
  "font-family", "font-size", "font-weight", "font-style", "line-height", "color",
  "background-color", "background-image", "background-size", // 画像で塗った地は diff.go の withGround が読み替える（BUG-182）
  "margin-top", "margin-right", "margin-bottom", "margin-left", "padding-top", "padding-right", "padding-bottom", "padding-left",
  "border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
  "border-top-color", "border-right-color", "border-bottom-color", "border-left-color", "border-top-left-radius",
  "text-decoration-line", "text-decoration-style", "text-underline-offset", "list-style-type", "display", "white-space",
  "vertical-align", "text-align", "box-shadow", "font-variant-numeric", "tab-size",
];
const WORD_PROPS = ["color", "font-size", "font-weight", "font-style"]; // 大きさは BUG-167
const TAGS = new Set(("h1 h2 h3 h4 h5 h6 p ul ol li blockquote table thead tbody tr th td hr dl dt dd details summary section figure figcaption " +
  "a strong em b i u small samp tt var q cite ins mark kbd ruby rt abbr time del s strike sub sup img input code").split(" "));
// GitHub の脚注の器（section.footnotes）は、section でも集めない（MarkView の器は div。線と間隔は footnoteRule が集める）
const isTag = (el) => TAGS.has(el.tagName.toLowerCase()) && !el.matches("section.footnotes");
// 比べないもの（図と数式の中身・アイコン・行の目印。**GitHub が数式にせず文字で出すもの（data-as-text。BUG-143）は比べる**）。
// **MarkView の脚注の区切りの hr も**——GitHub は同じ線を脚注の器の上の枠で描く（MarkView は goldmark の hr。DSP-121）。器はどちらも比べず、**線そのものは footnoteRule が集める**
const SKIP = "svg, button, script, style, template, iframe, .mermaid-rendered, section.js-render-needs-enrichment, " +
  ".code-block[data-mermaid], math-renderer, .katex, .math-inline:not([data-as-text]), .math-block:not([data-display]), .line-mark" + (gh ? "" : ", .footnotes > hr");
const INLINE_HTML = "del, s, strike, span";
// リスト・折りたたみ・セルの中の、段落の全体が $$…$$ のもの（IMP-146）。GitHub は p の中に、文の中の数式か文字で出すので、p として並べる
// （4.220.0。BUG-159）
const NESTED_MATH = ".math-block[data-display]";

const rootRect = root.getBoundingClientRect();
const rootStyle = getComputedStyle(root);
const originX = rootRect.left + parseFloat(rootStyle.paddingLeft);
const originY = rootRect.top;
const contentWidth = rootRect.width - parseFloat(rootStyle.paddingLeft) - parseFloat(rootStyle.paddingRight);
const round = (v) => Math.round(v * 10) / 10;
const boxOf = (el) => {
  const r = el.getBoundingClientRect();
  return { x: round(r.left - originX), y: round(r.top - originY), width: round(r.width), height: round(r.height) };
};
const styleOf = (el, props) => {
  const cs = getComputedStyle(el);
  return Object.fromEntries(props.map((p) => [p, cs.getPropertyValue(p)]));
};
// 読めない Front Matter のエラーは、原因の語まで見比べるので切らない（classify.go の isYAMLErrorPlace。4.282.0。BUG-207）
const squash = (text) => {
  const one = text.replace(/\s+/g, " ").trim();
  return one.startsWith("Error in user YAML: ") ? one.slice(0, 300) : one.slice(0, 40);
};

// part は部品の種類（element.go の part…）。部品でなければ ""。
function partOf(el) {
  if (gh) {
    if (el.matches("a.anchor")) return "heading-anchor";
    if (el.id === "footnote-label") return "footnote-label";
    if (el.matches(".zeroclipboard-container, clipboard-copy")) return "copy-button";
    if (el.matches("img") && el.complete && el.naturalWidth === 0) return "broken-image";
    return "";
  }
  if (el.matches(".heading-anchor")) return "heading-anchor";
  if (el.matches(".copy-btn")) return "copy-button";
  if (el.matches(".media-actions, .table-actions")) return "diagram-button";
  if (el.matches(".img-broken")) return "broken-image";
  if (el.matches(".mermaid-error, .plantuml-error, .wavedrom-error")) return "diagram-error";
  return "";
}

// codeBox は、コードブロックの箱になる要素なら、その中の見えている pre を返す。
function codeBox(el) {
  // GitHub view の、GitHub が断る YAML（別名と \'）の Front Matter の原文も、GitHub と同じくコードブロックの箱として集める（4.160.0。BUG-092）
  if (gh ? el.matches("div.highlight, div.snippet-clipboard-content") : el.matches(".code-block, .front-matter:is([data-alias], [data-escape], [data-problem]) > .front-matter-source")) {
    return [...el.querySelectorAll("pre")].find((pre) => !pre.closest("[hidden]") && pre.getClientRects().length > 0) || null;
  }
  return el.matches("pre") ? el : null;
}

// ghFrontMatter は、GitHub の側の Front Matter の表（本文の最初にある、見出しの行の無い表。無ければ null）。値の中の入れ子の表には、
// 見出しの行のあるものもある（対応の表）ので、**一番外側の表で決める**。
const firstTable = gh ? root.querySelector(":scope > markdown-accessiblity-table:first-child > table") : null;
const ghFrontMatter = firstTable && !firstTable.tHead ? firstTable : null;

// transparent は、出さずに中身だけを並べる包みか（GitHub の表の包みと、画像を元の画像へつなぐリンクと、display: contents の要素と、
// GitHub が落として文字だけを残すタグ（MD-003 の 1 つ目の表。GitHub view では体裁を付けない。DSP-024）と、行き先も目印も
// 無い a（GitHub は a ごと外す。MarkView は色も下線も付けない。DSP-121。BUG-094））。
function transparent(el) {
  if (getComputedStyle(el).display === "contents") return true;
  // GitHub は表をこの要素で包み、表の題（caption。タグは落とす）の文字を、包みの中の表の前に置く（BUG-095）
  if (gh && el.matches("markdown-accessiblity-table")) return true;
  // GitHub は、Front Matter の値の中の一覧と対応の表のセルの中身を、1 つの div で包む（4.246.0。公開ファイル 296 個で確かめた）。
  // **大きさと余白の違いは、外のセルと表の値として出る**
  if (ghFrontMatter && el.matches('table table td > div[dir="auto"]:only-child') && ghFrontMatter.contains(el)) return true;
  if (!gh && el.matches("u, small, cite, abbr, time, figure, figcaption, a:not([href], [name], [id])")) return true;
  return gh && el.matches('a[target="_blank"][rel~="noopener"]') && el.children.length === 1 && el.firstElementChild.matches("img") &&
    el.textContent.trim() === "";
}

const hidden = (el) => el.hidden || getComputedStyle(el).display === "none" || getComputedStyle(el).visibility === "hidden" || el.getClientRects().length === 0;
const isBlock = (el) => !/^inline/.test(getComputedStyle(el).display) && getComputedStyle(el).display !== "contents";

// ownText は要素の文字の頭。中のブロックと、数式・部品・画像の文字は含めない（element.go の Text）。img そのものは代替テキスト。
function ownText(el) {
  if (el.matches("img")) return el.getAttribute("alt") || "";
  let text = "";
  for (const node of el.childNodes) {
    if (node.nodeType === Node.TEXT_NODE) text += node.data;
    else if (node.nodeType === Node.ELEMENT_NODE && !node.matches("img") && !node.matches(SKIP) && !partOf(node) && !(isBlock(node) && !transparent(node))) text += ownText(node);
  }
  return text;
}

// hasBareText は、文字を直に（段落などに包まずに）持つ div か。**段落と同じく 1 つの要素として集める**（BUG-109）——生 HTML の
// `<div>文字</div>` の文字は、どの要素のものでもなく、黙って比べられずにいた。文字を持たない div（包み）は、今までどおり出さない。
function hasBareText(el) {
  return el.matches("div") && [...el.childNodes].some((node) => node.nodeType === Node.TEXT_NODE && node.data.trim() !== "");
}

function attrsOf(el) {
  const attrs = {};
  for (const a of el.attributes) {
    if (!/^(class|id|style|dir|role|tabindex|data-.*|aria-.*)$/.test(a.name)) attrs[a.name] = a.value;
  }
  const table = el.matches("td, th") ? el.closest("table") : null;
  if (table && table.hasAttribute("cellpadding")) attrs.cellpadding = table.getAttribute("cellpadding");
  return attrs;
}

// isEmoji は、大きく出す絵文字の包みか（MD-051。BUG-115）。GitHub は <g-emoji>、MarkView は <span class="emoji-lg">。要素の名前が
// 違うので、同じ名前（element.go の emojiTag）で並べる。**黙って飛ばすと、行の中の大きさの違いが出ない**（4.186.0 まで）。
const isEmoji = (el) => el.matches(gh ? "g-emoji" : ".emoji-lg");

// anchorOf は、見出しのアンカー（MD-021）を、計算後の値と並べて比べる項目にする（4.199.0。BUG-138）。GitHub は見出しの隣の
// a.anchor に、MarkView は見出しそのものに id を付ける。**画面では見えない違いだが、違うと `#…` のリンクで移れない。**
function anchorOf(el) {
  if (!el.matches("h1, h2, h3, h4, h5, h6")) return {};
  const holder = gh ? el.parentElement.querySelector(":scope > a.anchor") : el;
  return { anchor: (holder && holder.id) || "" };
}

// mathAround は、GitHub の斜体・太字・取り消し線の**始まりを含む** `$` から `$` までの文字を返す（element.go の Math）。前か後ろに
// `$` が無ければ ""。判定はしない——それが式かどうかは、MarkView の側が文字で出している式と突き合わせて pair が決める。
// 描いた数式・コード・中のブロックは、式の文字に続かないので、式には現れない 1 文字に置き換える。
const EMPHASIS = "em, strong, del";
const squashAll = (text) => text.replace(/\s+/g, " ").trim();
function mathAround(el) {
  let block = el.parentElement;
  while (block !== root && !isBlock(block)) block = block.parentElement;
  let text = "";
  let at = 0;
  const walk = (node) => {
    if (node === el) at = text.length;
    if (node.nodeType === Node.TEXT_NODE) text += node.data;
    else if (node.nodeType !== Node.ELEMENT_NODE) return;
    else if (node !== block && (node.matches("math-renderer, code") || isBlock(node))) text += "\u0000";
    else node.childNodes.forEach(walk);
  };
  walk(block);
  const start = text.slice(0, at).lastIndexOf("$");
  const end = text.indexOf("$", at);
  return start < 0 || end < 0 ? "" : squashAll(text.slice(start + 1, end));
}

const out = [];
const emit = (el, ins, part, extra) =>
  out.push(Object.assign({ tag: el.tagName.toLowerCase(), text: part ? "" : squash(ownText(el)), box: boxOf(el), style: part ? {} : Object.assign(styleOf(el, PROPS), anchorOf(el)),
    in: ins, attrs: attrsOf(el), part, math: gh && el.matches(EMPHASIS) ? mathAround(el) : "" }, extra || {}));

// alignedImage は、MarkView の左右に寄せた画像の器（DSP-121）の外側の余白を、中の画像の内側の余白と大きさに数えた値を
// 返す（BR-055。BUG-078）。GitHub は文字との間の余白を画像そのもの（img[align] の padding）に付け、MarkView は器に付ける。
// 器は比べない包みである。固有の大きさを持たない画像の器は回り込まないが、余白は持つ。
// 文字との縦の位置を書いた画像（is-align-inline。BUG-096）も、行の中に並ぶのは器である。中の画像は器の高さを合わせる
// ためのブロックなので、器が行の中に並んでいれば、画像の display を inline と数える。どちらでもなければ null。
function alignedImage(el) {
  const wrap = !gh && el.matches("img") ? el.closest(".media-image") : null;
  if (!wrap) return null;
  const ws = getComputedStyle(wrap);
  if (wrap.matches(".is-align-inline") && ws.display === "inline-block") return { style: Object.assign(styleOf(el, PROPS), { display: "inline" }), box: boxOf(el) };
  if (!wrap.matches(".is-align-left, .is-align-right")) return null;
  const left = parseFloat(ws.marginLeft);
  const right = parseFloat(ws.marginRight);
  const style = styleOf(el, PROPS);
  style["padding-left"] = `${parseFloat(style["padding-left"]) + left}px`;
  style["padding-right"] = `${parseFloat(style["padding-right"]) + right}px`;
  const box = boxOf(el);
  box.x = round(box.x - left);
  box.width = round(box.width + left + right);
  return { style, box };
}

// footnoteRule は、脚注の区切り線と、その上下の間隔を並べる（element.go の ruleTag。BUG-116）。上は直前のブロックの下端から、下は
// 最初の脚注の上端までの距離で、大きさ（高さ）として比べる。**線の作り方が違っても、画面に見える線は同じ所に出るはずである。**
function footnoteRule(el) {
  if (!el.matches(gh ? "section.footnotes" : ".footnotes")) return;
  let before = el.previousElementSibling;
  while (before && hidden(before)) before = before.previousElementSibling;
  const line = gh ? el : el.querySelector(":scope > hr");
  const item = el.querySelector("li");
  if (!before || !line || !item) return;

  const cs = getComputedStyle(line);
  const top = line.getBoundingClientRect().top;
  const thick = gh ? parseFloat(cs.borderTopWidth) : line.getBoundingClientRect().height;
  const style = { "border-top-width": `${thick}px`, "border-top-color": gh ? cs.borderTopColor : cs.backgroundColor };
  const gap = (text, height, st) => out.push({ tag: "#footnote-rule", text, box: { x: 0, y: 0, width: 0, height: round(height) }, style: st, in: [], attrs: {}, part: "" });
  gap("線の上", top - before.getBoundingClientRect().bottom, style);
  gap("線の下", item.getBoundingClientRect().top - top - thick, {});
}

// isUncolored は、MarkView が、1 行がとても長いために全体に色を付けなかったコードブロックかを返す（MD-030。BUG-184。4.307.0）。色付けの
// 部品が 1 つも無いことだけでは決めない——色付けが丸ごと壊れたときも同じ形になり、その違いを受け入れてしまう。
const LONG_LINE = 2000;
const isUncolored = (pre) => !gh && !pre.querySelector(".cl > span") && pre.textContent.split("\n").some((line) => line.length >= LONG_LINE);

function code(boxEl, pre, ins) {
  const inner = ins.concat(["code-block"]);
  const plantuml = gh ? boxEl.matches(".highlight-source-wsd") : boxEl.matches(".code-block[data-plantuml], .code-block[data-puml-error]");
  if (plantuml) inner.push("plantuml");
  if (boxEl.matches(gh ? ".highlight-text-md" : '[data-lang="markdown" i], [data-lang="md" i], [data-lang="mkd" i]')) inner.push("markdown-code");
  if (isUncolored(pre)) inner.push("uncolored-code");

  // 箱: 地の色と角丸は塗っている要素から、外側の余白は外側の要素から、ほかは pre から。リストの中の生の pre は、画面が包んだ器
  // （.raw-pre。IMP-220 の手順 5）が余白を持つので、器から採る（4.307.0。GitHub は pre が持つ。画面の間隔は同じ）
  const style = styleOf(pre, PROPS);
  const paint = [pre, boxEl].find((e) => getComputedStyle(e).backgroundColor !== "rgba(0, 0, 0, 0)") || pre;
  Object.assign(style, styleOf(paint, ["background-color", "border-top-left-radius"]), styleOf(!gh && boxEl.parentElement.matches(".raw-pre") ? boxEl.parentElement : boxEl, ["margin-top", "margin-bottom"]));
  out.push({ tag: "pre", text: squash(pre.textContent), box: boxOf(boxEl), style, in: inner, attrs: {}, part: "" });

  // 単語: 文字の種類（空白・文字と数字・それ以外）の変わり目と空白で区切る。色などは最初の文字の親から
  const kind = (ch) => (/\s/.test(ch) ? 0 : /[\p{L}\p{N}_]/u.test(ch) ? 1 : 2);
  let current = null;
  const walker = document.createTreeWalker(pre, NodeFilter.SHOW_TEXT);
  while (walker.nextNode()) {
    const node = walker.currentNode;
    for (const ch of node.data) {
      const k = kind(ch);
      if (k === 0) {
        current = null;
        continue;
      }
      if (current && current.k === k) {
        current.word.text += ch;
        continue;
      }
      current = { k, word: { tag: "#word", text: ch, box: { x: 0, y: 0, width: 0, height: 0 }, style: styleOf(node.parentElement, WORD_PROPS), in: inner, attrs: {}, part: "" } };
      out.push(current.word);
    }
  }
}

// bareTexts は、どの要素にも包まれていない文字を、比べる単位に分ける（element.go の textTag。BUG-079）。**1 行を 1 件とし、
// 文字として見えているタグ（<script>…</script> など。終わりが無ければ末尾まで）は、前後の文字と分けて 1 件とする。**
// GitHub は figure などのタグを落として中の文字を本文の直下に並べるため、続けて書いた別のものの文字が 1 つの文字に
// つながる。分けないと、画面には同じに見えるのに対応しない。
const TAG_TEXT = /<([a-z][a-z0-9]*)(?=[\s/>])[\s\S]*?(?:<\/\1\s*>|$)/gi;
function bareTexts(data) {
  const texts = [];
  const lines = (text) => texts.push(...text.split("\n").map(squash).filter(Boolean));
  let at = 0;
  for (const tag of data.matchAll(TAG_TEXT)) {
    lines(data.slice(at, tag.index));
    texts.push(squash(tag[0]));
    at = tag.index + tag[0].length;
  }
  lines(data.slice(at));
  return texts;
}

// visit は parent の中身を上から順に集める。bare は、本文の直下か、本文の直下から**出さない包みだけを通って**来たか
// （中の文字は、どの要素にも包まれていない文字として見えている）。
function visit(parent, ins, bare) {
  for (const node of parent.childNodes) {
    if (node.nodeType === Node.TEXT_NODE) {
      if (bare) for (const text of bareTexts(node.data)) out.push({ tag: "#text", text, box: { x: 0, y: 0, width: 0, height: 0 }, style: {}, in: ins, attrs: {}, part: "" });
      continue;
    }
    if (node.nodeType !== Node.ELEMENT_NODE) continue;
    const el = node;

    const part = partOf(el);
    if (part) {
      if (part === "footnote-label" || !hidden(el)) emit(el, ins, part);
      continue;
    }
    if (el.matches(SKIP)) continue;
    // GitHub は $$…$$ の数式を段落で包む（MarkView は段落の外の div.math-block。HTML で書いた <p>$$…$$</p> は、どちらも段落）。数式の
    // 中身は比べないので、独立した行の数式だけの段落も比べない。画面に出ないもの（GitHub が消す br。BUG-172）は数えない
    const shown = el.matches("p") ? [...el.children].filter((child) => !hidden(child)) : [];
    const only = shown.length === 1 ? shown[0] : null;
    if (only && only.matches(gh ? "math-renderer.js-display-math" : '.math-inline[data-display="block"]') && el.textContent.trim() === only.textContent.trim()) continue;
    if (transparent(el)) {
      visit(el, ins, bare);
      continue;
    }
    if (hidden(el)) continue;
    if (isEmoji(el)) {
      emit(el, ins, "", { tag: "#emoji", style: styleOf(el, [...PROPS, "min-width"]) });
      continue;
    }
    footnoteRule(el);

    const pre = codeBox(el);
    if (pre) {
      code(el, pre, ins);
      continue;
    }

    const inner = ins.slice();
    if (el.matches("table") && !inner.includes("table")) inner.push("table");
    if ((gh ? el === ghFrontMatter : el.matches(".front-matter-table")) && !inner.includes("front-matter")) inner.push("front-matter");
    if (el.matches(INLINE_HTML) && !inner.includes("inline-html")) inner.push("inline-html");

    // 要素そのものには、表と Front Matter の印を付け（その中にある）、行内のタグの印は付けない（中にあるのは子孫）
    if (el.matches(NESTED_MATH)) emit(el, inner, "", { tag: "p" });
    else if (isTag(el) || el.matches("div.markdown-alert") || hasBareText(el)) emit(el, inner.filter((c) => c !== "inline-html" || ins.includes(c)), "", alignedImage(el));
    visit(el, inner, false);
  }
}

visit(root, [], true);

// MarkView が文字で出している式（element.go の mathTextTag）。`$$…$$` も、間の文字だけを出す
if (!gh) {
  for (const el of root.querySelectorAll("[data-as-text]")) {
    for (const math of el.textContent.split("$").map(squashAll).filter(Boolean)) {
      out.push({ tag: "#math-text", text: "", box: { x: 0, y: 0, width: 0, height: 0 }, style: {}, in: ["math"], attrs: {}, part: "", math });
    }
  }
}
return JSON.stringify({ contentWidth: round(contentWidth), elements: out });
