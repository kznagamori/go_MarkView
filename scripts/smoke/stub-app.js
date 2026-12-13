// wailsjs/go/desktop/App.js の代役（BR-054）。
//
// api.js は `import * as App` で取り込むため、名前解決は参照した時点まで
// 遅れる。描画（lazy.js）は Go を呼ばないので、空のモジュールで足りる。
//
// **本物を配らない理由。** frontend/wailsjs/ は wails build が毎回生成する
// もので .gitignore の対象である（AR-050）。スモークテストがそれに依存すると
// 「ビルド済みの作業ツリーでしか動かない検証」になり、資産だけを更新した
// 直後に走らせる BR-043 の手順で成り立たない。
//
// **設定の保存だけは受ける。** GitHub view の切り替え（githubview.js。IMP-269 の手順 8）が saveConfig() を呼び、
// UpdateConfig が無いと例外になって「JavaScript のエラー」に数えられる（UT-826）。何も保存しない。
export function UpdateConfig() {
  return Promise.resolve();
}
