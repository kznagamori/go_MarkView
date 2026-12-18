// ghlabels.js — GitHub view の Mermaid の図のラベルを、GitHub の図のページと同じ許可リストで絞る（IMP-231, MD-080, DSP-024。
// 4.160.0。BUG-091）。
//
// GitHub の図のページは、Mermaid が描いた SVG を、もう一度 DOMPurify と自前の許可リストで通している（2026-12-19 に図のページの
// コードで確かめた）。許可リストに無い HTML の要素（`u`・`s`・`del`・`sub`・`sup`・`code`・`img` など）は外れ、中身が残る。
// **要素を減らすだけで、属性を足さず、文字を変えない**。GitHub も描いた後に外すので、外した後に枠は変えない。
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

// githubLabelsText は、SVG の文字列に githubLabels を当てた文字列を返す（PNG 保存の描き直し。**画面の DOM には入れない**）。
// 読めなければそのまま返す。
export function githubLabelsText(svg) {
  const doc = new DOMParser().parseFromString(svg, "image/svg+xml");
  if (doc.querySelector("parsererror") || !doc.documentElement) return svg;
  githubLabels(doc.documentElement);
  return new XMLSerializer().serializeToString(doc.documentElement);
}
