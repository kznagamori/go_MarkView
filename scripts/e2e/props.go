package main

import (
	"fmt"
	"regexp"
	"strings"
)

// exeProps は、Windows の実行ファイルのプロパティに出る情報（BR-030）。
type exeProps struct {
	fileNumber     string // 数字のファイル バージョン（例: 1.2.0.0）
	fileVersion    string // 文字のファイル バージョン。無いと PowerShell からは全部が空に見える
	productVersion string
	company        string
	product        string
	copyright      string
}

var tagPattern = regexp.MustCompile(`^v(\d+\.\d+\.\d+)(-.+)?$`)

// checkExeProps は、実行ファイルのプロパティを確かめる（E2E-102 のケース 5・6。BUG-229）。
//
// **`--version` の版とは別の仕組みで入る**（Wails が wails.json から作る）ため、ケース 3 では見えない。
func checkExeProps(result *report, exe, version string) {
	const (
		nameVersion = "プロパティの版"
		nameOthers  = "プロパティの会社名・製品名・著作権"
	)

	got, ok, err := readExeProps(exe)
	if !ok {
		result.skip("E2E-102", 5, nameVersion, "Windows の実行ファイルにだけある")
		result.skip("E2E-102", 6, nameOthers, "Windows の実行ファイルにだけある")

		return
	}

	if err != nil {
		result.fail("E2E-102", 5, nameVersion, "読めない: %v", err)
		result.fail("E2E-102", 6, nameOthers, "読めない: %v", err)

		return
	}

	tag := tagPattern.FindStringSubmatch(version)
	if tag == nil {
		result.fail("E2E-102", 5, nameVersion, "タグ %q から版を読み取れない", version)
	} else {
		want := strings.TrimPrefix(version, "v")
		result.verify("E2E-102", 5, nameVersion,
			got.productVersion == want && got.fileVersion == want && got.fileNumber == tag[1]+".0",
			fmt.Sprintf("製品 %q / ファイル %q / 数字 %s（期待 %q と %s.0）",
				got.productVersion, got.fileVersion, got.fileNumber, want, tag[1]))
	}

	result.verify("E2E-102", 6, nameOthers,
		got.company == "kznagamori" && got.product == "MarkView" &&
			got.copyright == "Copyright (c) 2026 kznagamori",
		fmt.Sprintf("%q / %q / %q", got.company, got.product, got.copyright))
}
