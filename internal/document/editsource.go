package document

import (
	"crypto/sha256"
	"errors"

	"github.com/kznagamori/go_MarkView/internal/mdfile"
	"github.com/kznagamori/go_MarkView/internal/renderer"
)

// editsource.go は、編集の判断（EditSession。IMP-109）のうち、編集欄の初期値を返すものを持つ（400 行の目安。IMP-011）。
// 書き込みではないので、履歴にも版にも触れない。

// CellSource は raw の中の ref のセルのソースを返す（GetCellSource。IMP-195）。
//
// Plan の 4 と同じ確かめを行う（一致しなければ ErrChanged）。ErrBadRef / ErrRefNotFound /
// ErrNotEditable は ErrStale とする（編集欄が開かないだけで済み、書き込みではないため
// 通知しない）。呼ぶ前に Check（OpCell）を通す。
func (s *EditSession) CellSource(r *renderer.Renderer, raw []byte, ref string) (string, error) {
	if !s.on || s.log == nil {
		return "", ErrStale
	}
	if sha256.Sum256(raw) != s.log.Known() {
		return "", ErrChanged
	}
	parsed, err := ParseRef(ref)
	if err != nil || parsed.Kind != RefCell {
		return "", ErrStale
	}
	src, err := CellSource(r, raw, parsed)
	if err != nil {
		return "", ErrStale
	}
	return src, nil
}

// CodeSource は raw の中の ref のコードブロック・図のソースを返す（GetCodeSource。IMP-122, IMP-195）。
//
// CellSource と同じ確かめを行い（一致しなければ ErrChanged）、document.CodeSource の結果を返す。
// ErrBadRef / ErrRefNotFound / ErrNotEditable は ErrStale とする（編集欄が開かないだけで済み、通知
// しない）。**ErrLocked はそのまま返す**（IMP-195 が code-locked の警告を出す。FR-145。UT-115 の
// ケース 31）。呼ぶ前に Check（OpCode）を通す。
func (s *EditSession) CodeSource(r *renderer.Renderer, raw []byte, kind mdfile.Kind, ref string) (string, error) {
	if !s.on || s.log == nil {
		return "", ErrStale
	}
	if sha256.Sum256(raw) != s.log.Known() {
		return "", ErrChanged
	}
	parsed, err := ParseRef(ref)
	if err != nil || !refFits(OpCode, parsed.Kind) {
		return "", ErrStale
	}
	src, err := CodeSource(r, raw, kind, parsed)
	switch {
	case err == nil:
		return src, nil
	case errors.Is(err, ErrLocked):
		return "", err
	default:
		return "", ErrStale
	}
}
