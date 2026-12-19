// ghlabels.js — GitHub view の Mermaid の図に、描いた後の手当てをする: ラベルを GitHub の図のページと同じ許可リストで絞り、
// 線のラベルの箱の枠を外す（IMP-231, MD-080, DSP-024。4.160.0・4.168.0。BUG-091）。
//
// GitHub の図のページは、Mermaid が描いた SVG を、もう一度 DOMPurify と自前の許可リストで通している（2026-12-19 に図のページの
// コードで確かめた）。許可リストに無い HTML の要素（`u`・`s`・`del`・`sub`・`sup`・`code`・`img` など）は外れ、中身が残る。
// **要素を減らすだけで、属性を足さず、文字を変えない**。GitHub も描いた後に外すので、外した後に枠は変えない。
// **Mermaid 13 では、ラベルを差し込んだ後（bindFunctions の後）に当てる**（lazy.js の mountDiagram。4.168.0）。
//
// **自前の他のモジュールを import しない。** 使うのは `lazy.js` だけとする（GitHub view の間だけ呼ぶ）。

// GITHUB_LABEL_TAGS は、図のページの許可リストのうち HTML の要素。h7・h8 は GitHub の一覧にあるが HTML に無いので書かない。
// **描画スモーク（scripts/smoke の githubLabelTags）と同じ一覧にする**（UT-816 のケース 15・16）。
const GITHUB_LABEL_TAGS = new Set(["a", "b", "blockquote", "br", "dd", "div", "dl", "dt", "em", "h1", "h2", "h3", "h4", "h5", "h6",
  "hr", "i", "li", "ul", "ol", "p", "pre", "span", "strike", "strong", "table", "tbody", "td", "tfoot", "th", "thead", "tr"]);

// githubLabels は、svg の foreignObject の中の要素のうち GITHUB_LABEL_TAGS に無いものを外し、中身を残す（DOMPurify と同じ。
// img は中身が無いので消える）。後ろの要素から順に外す（子を先に片付ける）。
export function githubLabels(svg) {
  for (const label of svg.querySelectorAll("foreignObject")) {
    for (const element of [...label.querySelectorAll("*")].reverse()) {
      if (GITHUB_LABEL_TAGS.has(element.localName)) continue;
      element.replaceWith(...element.childNodes);
    }
  }
}

// githubEdgeBoxes は、線のラベルの箱の枠を外す（4.168.0）。Mermaid 13 は 1px の枠を描き、設定では消せない。GitHub（12）の
// 図には無い。**既定の表示では 13 のまま枠を出す**ので、GitHub view の間だけ呼ぶ。
export function githubEdgeBoxes(svg) {
  for (const box of svg.querySelectorAll(".edgeLabel > rect")) box.setAttribute("stroke", "none");
}
