package main

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// readExeProps は、実行ファイルに入っている版の情報を Windows の関数で読む（起動はしない）。
//
// 無い項目は空文字のまま返す。会社名などが無いことは、呼び出し側が NG にする。
func readExeProps(exe string) (exeProps, bool, error) {
	var props exeProps

	size, err := windows.GetFileVersionInfoSize(exe, nil)
	if err != nil {
		return props, true, fmt.Errorf("版の情報が無い: %w", err)
	}

	block := make([]byte, size)
	if err := windows.GetFileVersionInfo(exe, 0, size, unsafe.Pointer(&block[0])); err != nil {
		return props, true, err
	}

	var (
		fixed  *windows.VS_FIXEDFILEINFO
		length uint32
	)

	if err := windows.VerQueryValue(unsafe.Pointer(&block[0]), `\`,
		unsafe.Pointer(&fixed), &length); err != nil {
		return props, true, err
	}

	props.fileNumber = fmt.Sprintf("%d.%d.%d.%d",
		fixed.FileVersionMS>>16, fixed.FileVersionMS&0xffff,
		fixed.FileVersionLS>>16, fixed.FileVersionLS&0xffff)

	// 文字の項目は「言語と文字コード」の表に入っている。表の名前は、組み立ての設定で変わる。
	var table *[2]uint16

	if err := windows.VerQueryValue(unsafe.Pointer(&block[0]), `\VarFileInfo\Translation`,
		unsafe.Pointer(&table), &length); err != nil {
		return props, true, err
	}

	if length < 4 {
		return props, true, errors.New("言語の表が空")
	}

	text := func(name string) string {
		var value *uint16

		path := fmt.Sprintf(`\StringFileInfo\%04x%04x\%s`, table[0], table[1], name)
		if err := windows.VerQueryValue(unsafe.Pointer(&block[0]), path,
			unsafe.Pointer(&value), &length); err != nil || length == 0 {
			return ""
		}

		return windows.UTF16PtrToString(value)
	}

	props.fileVersion = text("FileVersion")
	props.productVersion = text("ProductVersion")
	props.company = text("CompanyName")
	props.product = text("ProductName")
	props.copyright = text("LegalCopyright")

	return props, true, nil
}
