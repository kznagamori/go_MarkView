// collectmeasure.js — Mermaid が描く間に、SVG の要素を測らないことの事実を集める（BR-054, UT-833, MD-080, IMP-231。
// BUG-082。4.168.0）。**ここでは判定しない。**
//
// BUG-082 は、描く途中の SVG を getBBox で測り、その値で配置を決めていた Mermaid 12 が、古い形を返す描画エンジンで崩れた
// もの。Mermaid 13 は SVG を測らないので、対策を外した。**測る作りに戻ったら、その前提が崩れる**——本番の lazy.js で文書を
// 描く間の getBBox の回数を数える。

// watchMeasuring は getBBox を数え始める。戻り値の関数を、描き終えた直後に呼ぶと、数えるのをやめて事実を report に入れる。
//
// **数える仕掛けが働いていることも確かめる**（probe）。描き終えた図の要素を 1 度だけ自分で測り、その回数を返す——0 回なら、
// 「測っていない」ではなく「数えられていない」。
export function watchMeasuring(root, report) {
  const proto = SVGGraphicsElement.prototype;
  const original = proto.getBBox;
  let calls = 0;
  proto.getBBox = function (...args) {
    calls += 1;
    return original.apply(this, args);
  };

  return () => {
    const during = calls;
    const svgs = root.querySelectorAll(".mermaid-rendered > svg");
    if (svgs.length > 0) svgs[0].getBBox();
    proto.getBBox = original;
    report.measure = { drawn: svgs.length, bbox: during, probe: calls - during };
  };
}
