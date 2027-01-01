// Mermaid の中のものの照合に対するテスト（UT-818 のケース 15〜20。根拠: BR-042, BR-043 の表の 5, NFR-051。4.168.0）。
//
// **止めるケース（16・17・19）と、正しい組み合わせで止めないケース（15・18・20）の両方を置く**（UT-033）。
package main

import (
	"strings"
	"testing"
)

// mermaidNotices は、@mermaid-js/mermaid-max 13.0.0 の THIRD_PARTY_NOTICES と同じ形の、短くした告知。見出しの付け方
// （下の線の長さは見出しと同じ）と、ライセンスの書き方 4 通りを残してある。
const mermaidNotices = `Third-party notices for @mermaid-js/mermaid-max
===============================================

This package's own code is MIT-licensed (see LICENSE).

mermaid-ascii
-------------

Bundled via @mermaid-js/core (ascii/), ported from mermaid-ascii at commit 5a9df15.

MIT License

Copyright (c) 2023 Alexander Grooff

dompurify
---------

Bundled via @mermaid-js/plugin-html-labels (chunks/plugin-html-labels.mjs): DOMPurify 3.5.0
(https://github.com/cure53/DOMPurify).

DOMPurify is dual-licensed under the Mozilla Public License 2.0 and the Apache License 2.0.

  SPDX-License-Identifier: Apache-2.0

elkjs
-----

Bundled via @mermaid-js/layout-elk (chunks/layout-elk-adapter.mjs): elkjs 0.12.0
(https://github.com/kieler/elkjs), the JavaScript build of the Eclipse Layout Kernel.

  SPDX-License-Identifier: EPL-2.0 OR GPL-3.0-or-later

d3-sankey
---------

re-implements d3-sankey's layout (https://github.com/d3/d3-sankey, release 0.12.3) under the
BSD 3-Clause License:

Copyright 2015, Mike Bostock
`

// mermaidEntries は、上の告知に合う vendor.json の記録。
func mermaidEntries() []entry {
	return []entry{
		{Name: "Mermaid", Version: "13.0.0", SPDX: "MIT", License: "mermaid/LICENSE"},
		{Name: "mermaid-ascii", SPDX: "MIT", License: "mermaid/THIRD_PARTY_NOTICES", BundledIn: "Mermaid"},
		{Name: "dompurify", Version: "3.5.0", SPDX: "Apache-2.0", License: "mermaid/THIRD_PARTY_NOTICES", BundledIn: "Mermaid"},
		{Name: "elkjs", Version: "0.12.0", SPDX: "EPL-2.0", License: "mermaid/licenses/elkjs-EPL-2.0.txt", BundledIn: "Mermaid"},
		{Name: "d3-sankey", SPDX: "BSD-3-Clause", License: "mermaid/THIRD_PARTY_NOTICES", BundledIn: "Mermaid"},
		{Name: "KaTeX", Version: "0.19.1", SPDX: "MIT", License: "katex/LICENSE"},
	}
}

func TestCollateMermaid(t *testing.T) {
	updated := []result{{name: "Mermaid", before: "13.0.0", after: "13.1.0", spdx: "MIT"}}

	swap := func(old, new string) string {
		t.Helper()
		if !strings.Contains(mermaidNotices, old) {
			t.Fatalf("書き換える所 %q が無い", old)
		}
		return strings.Replace(mermaidNotices, old, new, 1)
	}

	stops := []struct {
		name    string
		notices string
		entries []entry
		wantErr string // エラーに含まれるべき断片
	}{
		{"16 見出しが 1 つ増えている", mermaidNotices + "\nlodash\n------\n\nMIT License\n", mermaidEntries(), "lodash"},
		{"16 見出しが 1 つ消えている", mermaidNotices[:strings.Index(mermaidNotices, "d3-sankey\n---")], mermaidEntries(), "d3-sankey"},
		{"16 名前が変わっている（数は同じ）", swap("mermaid-ascii\n-------------", "mermaid-asciis\n--------------"), mermaidEntries(), "mermaid-asciis"},
		{"17 SPDXの行がGPLだけになった", swap("EPL-2.0 OR GPL-3.0-or-later", "GPL-3.0-or-later"), mermaidEntries(), "elkjs"},
		{"17 MITの全文が別のライセンスになった", swap("MIT License\n", "GNU General Public License\n"), mermaidEntries(), "mermaid-ascii"},
		{"19 見出しを読み取れず、記録も無い（0件どうしで一致して通らない）", "Third-party notices\n", mermaidEntries()[5:], "見出し"},
		{"19 告知を渡し忘れた", "", mermaidEntries(), "見出し"},
	}

	for _, tt := range stops {
		t.Run(tt.name, func(t *testing.T) {
			_, err := collateMermaid(updated, []byte(tt.notices), tt.entries)
			if err == nil {
				t.Fatal("collateMermaid がエラーを返さなかった（notice-mismatch を期待）")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("collateMermaid のエラー = %q, want %q を含む", err, tt.wantErr)
			}
		})
	}

	// versions は、通ったときの版の記録を名前の順で返す。
	versions := func(t *testing.T, results []result, notices string) map[string]string {
		t.Helper()

		got, err := collateMermaid(results, []byte(notices), mermaidEntries())
		if err != nil {
			t.Fatalf("collateMermaid がエラーを返した（リリースを止めた）: %v", err)
		}
		if len(got) != 6 {
			t.Fatalf("記録が %d 件（6 件のまま残ることを期待）", len(got))
		}

		out := map[string]string{}
		for _, e := range got {
			out[e.Name] = e.Version
		}
		return out
	}

	t.Run("15 正しい組み合わせは通る（2 つから選べるものは、選んだ側が行にあればよい）", func(t *testing.T) {
		v := versions(t, updated, mermaidNotices)
		if v["dompurify"] != "3.5.0" || v["elkjs"] != "0.12.0" || v["KaTeX"] != "0.19.1" {
			t.Errorf("版 = %v（変わらないことを期待）", v)
		}
	})

	t.Run("18 版が上がっていれば書き戻す（書かれていないものは空のまま）", func(t *testing.T) {
		v := versions(t, updated, swap("DOMPurify 3.5.0", "DOMPurify 3.6.0"))
		if v["dompurify"] != "3.6.0" || v["mermaid-ascii"] != "" || v["d3-sankey"] != "" {
			t.Errorf("版 = %v（dompurify は 3.6.0、mermaid-ascii と d3-sankey は空を期待）", v)
		}
	})

	t.Run("20 Mermaid を更新していなければ見ない", func(t *testing.T) {
		v := versions(t, []result{{name: "Mermaid", before: "13.0.0", after: "13.0.0"}, {name: "WaveDrom", before: "3.11.0", after: "3.11.1"}}, "")
		if v["dompurify"] != "3.5.0" {
			t.Errorf("版 = %v（触れないことを期待）", v)
		}
	})
}
