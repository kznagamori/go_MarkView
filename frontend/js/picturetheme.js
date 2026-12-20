// picturetheme.js — 生 HTML の <picture> の明暗の条件を、アプリのテーマに合わせる（FR-022, MD-072, IMP-226。BUG-100）。
//
// **どの画像を使うかは WebView に任せ、明暗の条件だけを読み替える。** prefers-color-scheme を WebView に任せると OS の設定に
// 従い、アプリの Light / Dark と食い違う（DSP-011。GitHub も、OS ではなく GitHub のテーマで選ぶ）。
//
// **自前の他のモジュールを import しない**（描画スモークが直接読む。IMP-200, BR-054）。

// 書き手の書いた media（source → 文字列）。**属性に控えを書かない**——書き手が同じ形を書ける。
const written = new WeakMap();

// 明暗の条件。値はテーマの名前（no-preference と知らない値は、成り立たない側にする）。
const SCHEME = /\(\s*prefers-color-scheme\s*:\s*([a-z-]+)\s*\)/gi;
const ALWAYS = "(min-width: 0px)";
const NEVER = "(max-width: 0px)";

// applyPictureTheme は root の中の picture > source の media を、theme（"light" | "dark"）に合わせて書き直す。
//
// **ほかの条件と `,`・`and`・`not` には触れない**（部分の置き換えなので、組み合わせた条件もそのまま働く）。いつも書き手の
// 書いた値から作り直す。media が変わると、WebView が選び直して画像を読む（W1 と L1 で確かめた）。
export function applyPictureTheme(root, theme) {
  for (const source of root.querySelectorAll("picture > source[media]")) {
    if (!written.has(source)) written.set(source, source.getAttribute("media"));

    const media = written.get(source).replace(SCHEME, (_, value) => (value.toLowerCase() === theme ? ALWAYS : NEVER));
    if (media !== source.getAttribute("media")) source.setAttribute("media", media);
  }
}
