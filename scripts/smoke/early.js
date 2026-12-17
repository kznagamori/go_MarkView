// early.js — 描画スモークテストのページで、**いちばん先に**動くスクリプト（BR-054, E2E-109）。起きた異常を貯める。
//
// **<head> の先頭で、ほかの何よりも先に読む**（server.go の buildPage）。モジュール（harness.js）の中で登録すると、
// 本番のモジュールを読み終えるまでに起きた読み込みの失敗——index.html が指す CSS の 404 など——が記録されず、
// 「資産の読み込み失敗が起きていない」と言えない（4.135.0。独立した照合で見つけた）。**モジュールにしない**
// （モジュールは文書を読み終えてから動く）。
//
// 合否の判断は Go 側で行う。harness.js が window.smokeErrors / window.smokeConsole を結果に入れて返す。

window.smokeErrors = [];
window.smokeConsole = [];

// smokeLost は、このページのサーバーから読めなかったファイルのパスを返す（delivery.go。BUG-080）。**通信そのものの失敗
// だけを挙げる**（responseStatus が 0。404 は 404 と出る）。import の途中で読めなかったモジュールのように、error の
// イベントが元の要素にしか届かないものも、ここには 1 つずつ出る。サーバーに届いたかは Go 側が見分ける。
performance.setResourceTimingBufferSize(4000);
window.smokeLost = () =>
  performance
    .getEntriesByType("resource")
    .filter((entry) => entry.responseStatus === 0 && entry.name.startsWith(location.origin + "/"))
    .map((entry) => new URL(entry.name).pathname);

// tellLost は、読めなかったファイルを**その場で**サーバーへ知らせる。検証のスクリプト（harness.js）や、それが最初に取る
// 値（_config）が読めないと、結果は返らず、打ち切りまで待つことになる。
const tellLost = (paths) => {
  const lost = [...paths, ...window.smokeLost()];
  if (lost.length > 0) fetch("_lost", { method: "POST", body: JSON.stringify(lost) }).catch(() => {});
};

// **キャプチャフェーズで拾う。** 資産の読み込み失敗（script / link の error）はバブルしない。
window.addEventListener(
  "error",
  (event) => {
    const target = event.target;
    if (target && target !== window && target.tagName) {
      // **画像の失敗は数えない。** 検証用文書は、読めない画像をわざと 2 枚持つ（IMP-226）。読めたかは画像の検査
      // （check.go の checkBrokenImages）が見る。数えると、応答が遅い環境でだけ「エラーがある」で落ちる。
      if (target.tagName === "IMG") return;

      window.smokeErrors.push("resource: " + target.tagName + " " + (target.src || target.href || ""));

      const own = new URL(target.src || target.href || location.href);
      tellLost(own.origin === location.origin ? [own.pathname] : []);
      return;
    }
    window.smokeErrors.push("error: " + (event.message || String(event.error)));
  },
  true,
);

window.addEventListener("unhandledrejection", (event) => {
  const reason = event.reason;
  window.smokeErrors.push("rejection: " + (reason && reason.message ? reason.message : String(reason)));
  tellLost([]);
});

// Mermaid は解析に失敗しても例外を投げずに console.error へ流すことがある。握りつぶさず記録する。
{
  const passThrough = console.error.bind(console);

  const describe = (value) => {
    if (value instanceof Error) return value.message;
    if (typeof value === "string") return value;

    try {
      return JSON.stringify(value);
    } catch {
      return String(value);
    }
  };

  console.error = (...args) => {
    window.smokeConsole.push(args.map(describe).join(" "));
    passThrough(...args);
  };
}
