package main

// editabslink.go — generated/edit/abslink.md: 絶対パスで書いたリンク（E2E-264 の手順 8。BUG-074。4.141.0）と、
// 大文字と小文字が実物と違うリンク（BUG-075。4.144.0）。
//
// **実行した環境の絶対パスを書く**ため、コミットできるデータにはできない。W1 では、ドライブ文字で始まるリンクになる。

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
)

// absLinkMD は abslink.md の中身を返す。dir は generated/edit/。リンクは 3 つ——開けるもの（table.md）、無いもの
// （nosuch.md）、綴りの違うもの（table.md を大文字と小文字を変えて指す。W1 だけで開く）。
func absLinkMD(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("絶対パスを決められない (%s): %w", dir, err)
	}

	return fmt.Sprintf(`# Absolute links

絶対パスで書いたリンクの文書です（E2E-264。BUG-074）。リンク先は、この文書を作った環境のものです。

- [絶対パスで開く](%s)
- [無い絶対パスを開く](%s)
- [綴りの違うパスで開く](../EDIT/Table.md)（大文字と小文字だけが違う相対パス。W1 だけ。BUG-075）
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
