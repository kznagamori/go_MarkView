// collectstale.js — Mermaid が描く間の測定を、古い形から守る対策の事実を集める（IMP-231, UT-833。BUG-082）。
//
// 一部の Windows の PC の WebView2 は、属性を変えた SVG の要素を同じフレームの中で測ると、変える前の形を返した
// （getBBox の約束が破れた）。lazy.js は、描く間だけ getBBox を「作ったばかりの複製」でも測り（1 段目。freshmeasure.js
// の withFreshBBox）、描画が済んだ後に枠と中身がそろっているかを確かめる（2 段目。viewBoxMatchesContent）。
// 壊れたエンジンは手元に無いため、**その振る舞いをページの中で模擬し、本番の lazy.js で描く。** 判定は Go 側（stale.go）。
//
// 模擬: 一度測った（getBBox / getBoundingClientRect でレイアウトさせた）SVG の要素の width / height を変えると、変える前の
// 形をインラインの CSS に残し（SVG 2 では width / height は CSS のプロパティで、属性より強い）、形だけを古いままにする。
//   A: 複製（cloneNode）には古い形を写さない——作ったばかりの要素は正しく測れる（壊れる PC で確かめた事実）。1 段目が効く
//   B: 複製にも古い形を写す——作ったばかりの要素も古い（1 段目でも防げない、別の破れ方）。2 段目が崩れた図を止める

// pristineFlowchart は、描く前の鍵の合う flowchart のブロックの写しを返す（描くと原文の pre が図に置き換わる）。
export function pristineFlowchart(refs, root) {
  if (!refs || typeof refs.isOwnRef !== "function") return null;
  const block = [...root.querySelectorAll(".code-block[data-mermaid]")].find(
    (candidate) => refs.isOwnRef(candidate, "mermaid") && (candidate.dataset.source || "").trim().startsWith("flowchart"),
  );
  return block ? { block, copy: block.cloneNode(true) } : null;
}

// collectStaleNormal は、既定の表示で文書を描き終えた後の 1 段目と 2 段目の数を集める（正常なエンジンでの事実）。
export function collectStaleNormal(fresh, pristine, report) {
  const out = report.stale;
  out.substituted = fresh.stats.substituted;
  out.checked = fresh.stats.checked;
  out.mismatched = fresh.stats.mismatched;
  const svg = pristine && pristine.block.querySelector(":scope > .mermaid-rendered > svg");
  out.normalViewBox = svg ? svg.getAttribute("viewBox") || "" : "";
}

// collectStale は模擬 A と B で描き、結果を集める。**文書の事実を集め終えてから呼ぶ**（本文に一時的に図を足す）。
export async function collectStale(lazy, fresh, root, pristine, report) {
  const out = report.stale;
  try {
    const { S } = await import("./js/strings.js");
    out.expected = S.mermaidMisLaid || "";
  } catch (error) {
    out.missing = "strings.js を読めない: " + message(error);
    return;
  }
  if (!pristine) {
    out.missing = "鍵の合う flowchart の図が文書に無い";
    return;
  }
  out.a = await drawStale(lazy, fresh, root, pristine.copy.cloneNode(true), true);
  out.b = await drawStale(lazy, fresh, root, pristine.copy.cloneNode(true), false);
}

async function drawStale(lazy, fresh, root, block, freshClones) {
  const result = { viewBox: "", error: "", rendered: 0, source: 0, substituted: 0, failure: "" };
  const host = document.createElement("div");
  host.className = "smoke-stale";
  host.appendChild(block);
  root.appendChild(host);

  const before = fresh.stats.substituted;
  const undo = emulateStaleLayout(freshClones);
  try {
    await lazy.drawMermaid(host);
  } catch (error) {
    result.failure = "drawMermaid: " + message(error);
  } finally {
    undo();
  }
  result.substituted = fresh.stats.substituted - before;
  // 模擬の跡（古い形を残したインラインの CSS）は、描いた SVG の文字列に混じって本文へ入る。**本物の壊れたエンジンは
  // 形が古いだけで跡を残さない**——2 段目が描画の後に測る前に消す（2 段目はフレームを 2 回待つため、ここで間に合う）
  for (const element of host.querySelectorAll("[data-emu-stale]")) clearStale(element);
  await lazy.whenLayoutVerified();

  const svg = block.querySelector(":scope > .mermaid-rendered > svg");
  const line = block.querySelector(":scope > .mermaid-error");
  result.viewBox = svg ? svg.getAttribute("viewBox") || "" : "";
  result.error = line ? line.textContent : "";
  result.rendered = block.querySelectorAll(":scope > .mermaid-rendered").length;
  result.source = block.querySelectorAll(":scope > pre").length;
  host.remove();
  return result;
}

// emulateStaleLayout は壊れたエンジンを模擬する。戻り値は元に戻す関数。
function emulateStaleLayout(freshClones) {
  const laidOut = new WeakSet();
  const bbox = SVGGraphicsElement.prototype.getBBox;
  const rect = Element.prototype.getBoundingClientRect;
  const set = Element.prototype.setAttribute;
  const clone = Node.prototype.cloneNode;

  SVGGraphicsElement.prototype.getBBox = function (...args) {
    laidOut.add(this);
    for (const element of this.querySelectorAll("*")) laidOut.add(element);
    return bbox.apply(this, args);
  };
  Element.prototype.getBoundingClientRect = function () {
    for (let element = this; element; element = element.parentElement) if (element instanceof SVGElement) laidOut.add(element);
    return rect.call(this);
  };
  Element.prototype.setAttribute = function (name, value) {
    if ((name === "width" || name === "height") && this instanceof SVGGraphicsElement && this.isConnected && laidOut.has(this)) {
      const old = bbox.call(this); // 変える前の形
      this.style.setProperty(name, `${name === "width" ? old.width : old.height}px`);
      this.dataset.emuStale = "1";
    }
    return set.call(this, name, value);
  };
  if (freshClones) {
    Node.prototype.cloneNode = function (deep) {
      const copy = clone.call(this, deep);
      if (copy.nodeType === Node.ELEMENT_NODE) {
        if (copy.dataset && copy.dataset.emuStale) clearStale(copy);
        for (const element of copy.querySelectorAll("[data-emu-stale]")) clearStale(element);
      }
      return copy;
    };
  }
  return () => {
    SVGGraphicsElement.prototype.getBBox = bbox;
    Element.prototype.getBoundingClientRect = rect;
    Element.prototype.setAttribute = set;
    Node.prototype.cloneNode = clone;
  };
}

function clearStale(element) {
  element.style.removeProperty("width");
  element.style.removeProperty("height");
  delete element.dataset.emuStale;
  if (!element.getAttribute("style")) element.removeAttribute("style");
}

function message(error) {
  return error && error.message ? error.message : String(error);
}
