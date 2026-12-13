package main

// editabslink.go — generated/edit/abslink.md: 絶対パスで書いたリンク（E2E-264 の手順 8。BUG-074。4.141.0）。
//
// **実行した環境の絶対パスを書く**ため、コミットできるデータにはできない。W1 では、ドライブ文字で始まるリンクになる。

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// absLinkMD は abslink.md の中身を返す。dir は generated/edit/。リンクは 2 つ——開けるもの（table.md）と、無いもの
// （nosuch.md）。
func absLinkMD(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("絶対パスを決められない (%s): %w", dir, err)
	}

	return fmt.Sprintf(`# Absolute links

絶対パスで書いたリンクの文書です（E2E-264。BUG-074）。リンク先は、この文書を作った環境のものです。

- [絶対パスで開く](%s)
- [無い絶対パスを開く](%s)
`, linkTo(abs, "table.md"), linkTo(abs, "nosuch.md")), nil
}

// linkTo は、絶対パスのディレクトリ dir の中の name を、Markdown のリンク先の形にする。区切りは / とし、空白などは
// 百分率エンコードする（ドライブ文字の `:` は残る）。
func linkTo(dir, name string) string {
	parts := strings.Split(filepath.ToSlash(filepath.Join(dir, name)), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}

	return strings.Join(parts, "/")
}
