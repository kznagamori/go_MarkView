package renderer

import (
	"regexp"
	"strings"
)

// 本ファイルは、読めない YAML の Front Matter に、GitHub がエラーに書くのと同じ原因の語を付ける（MD-073, IMP-125。4.282.0。BUG-207）。
//
// go.yaml.in/yaml/v3 は、GitHub が使う読み手（libyaml）を移したもので、原因の語（problem）は同じである。**位置は使わない**——桁を
// 返さず、行も libyaml と違うことがある（公開ファイルで見た。MD-003 の 2 つ目の表）。

// yamlErrorHead は yaml.v3 の誤りの文の頭（"yaml: line 2: …" の、原因の前）に当たる。
var yamlErrorHead = regexp.MustCompile(`^yaml: (?:line [0-9]+: )?`)

// yamlProblemPattern は器の data-problem に出す原因の語の形（サニタイズの許可と同じ。IMP-116）。
var yamlProblemPattern = regexp.MustCompile(`^[A-Za-z][ -~]{0,99}$`)

// yamlProblem は yaml.v3 の誤り err から、GitHub がエラーに書く原因の語を返す。GitHub が書かないものは空文字。
//
// alias は、錨の無い別名（`*name`）か。libyaml はこれを断らず、GitHub は別名を読む所で断るので、原因の語ではなく別名のエラーにする
// （読み手の作りからの見込み。公開ファイルに例が無い）。
func yamlProblem(err error) (problem string, alias bool) {
	msg := yamlErrorHead.ReplaceAllString(err.Error(), "")
	switch {
	case strings.HasPrefix(msg, "unknown anchor "):
		return "", true
	case strings.HasPrefix(msg, "exceeded max depth"), !yamlProblemPattern.MatchString(msg):
		return "", false // yaml.v3 だけが持つ上限と、形の分からない文。今までどおり、行だけの理由を出す
	}
	return msg, false
}
