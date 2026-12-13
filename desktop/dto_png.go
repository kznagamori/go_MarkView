package desktop

// 本ファイルは図の PNG 保存（FR-123）のバインドメソッドの戻り値を定める（IMP-318。4.116.0）。
// 処理の中身は png.go（IMP-197）、エラーの種別と文言は errors.go の newPNGErrorDTO（IMP-315）にある。

// SavePNGResultDTO は SaveDiagramPNG の結果（IMP-318）。**Saved・Canceled・Error のどれか 1 つだけが立つ。**
//
// **保存先のパスを載せない**（FR-123, NFR-042）。Name はベース名だけであり、ステータス領域の `Saved <name>`
// （UI-060）に使う。**取り消しと取りやめを 1 つの Canceled にまとめる**——どちらも知らせを出さず
// （FR-123）、フロントエンドのすることが同じである。失敗（Error）と分けるのは、失敗だけを知らせるため。
type SavePNGResultDTO struct {
	Saved    bool      `json:"saved"`    // 保存した
	Canceled bool      `json:"canceled"` // 保存ダイアログで取り消した、または文書が切り替わって取りやめた（知らせを出さない）
	Name     string    `json:"name"`     // 保存したファイルのベース名（Saved <name>）。Saved のときだけ
	Error    *ErrorDTO `json:"error"`    // 失敗。Kind は png-invalid / png-exists / png-permission / png-same-file / png-failed / dialog-failed（保存ダイアログを出せない。4.130.0）
}

// pngCanceled は、保存ダイアログで取り消したか、文書が切り替わって取りやめた結果（IMP-318）。
func pngCanceled() SavePNGResultDTO {
	return SavePNGResultDTO{Canceled: true}
}
