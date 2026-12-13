package desktop

import (
	"errors"
	"path/filepath"

	"github.com/kznagamori/go_MarkView/internal/applog"
	"github.com/kznagamori/go_MarkView/internal/filetree"
	"github.com/kznagamori/go_MarkView/internal/opener"
	"github.com/kznagamori/go_MarkView/internal/session"
)

// 本ファイルはファイルツリーの操作のバインドメソッドを持つ（IMP-196, IMP-310, FR-030, FR-032,
// FR-033, FR-036, FR-037）。
//
// **ツリーからパスを受け取る操作は、すべて filetree.Check（IMP-135）を通す。** フロントエンドが渡す
// 値は、形が正しくても信じない（NFR-030, NFR-035）。**検査の判断は filetree が持ち、ここは錠を取り、
// 検査を呼び、結果を開く処理・起動・クリップボード・ツリールートの変更へ渡すだけにする**（IMP-012）。
//
// ツリールートと表示する種類（show）は mu の内側で読み、検査・読み込み・起動は mu の外で行う
// （IMP-196）。どれも ioMu を取らない——文書を開く OpenFromTree だけが open を通して取る。

// OpenFromTree はファイルツリーで選ばれたファイルを開く（IMP-310, IMP-196, FR-033, FR-036 の Open）。
//
// **開く前に検査を通す**（WantOpenable。4.75.0）。v1.1.0 は検査せず、document.Load が Markdown 以外を
// 拒むことで足りていた。開けるファイルが 3 種類になり、**ツリーに出していない種類（フィルターで隠した
// 画像など）をツリーの経路で開かない**ためである。**ツリールートは変更しない**（FR-030）。
//
// 検査の失敗: ErrNotInTree は何も起きなかったもの、ErrMissing は not-found、それ以外は permission
// （ステータスに出す。表示も確認待ちも変えない）。回復したパニックは文書を開くメソッドと同じに扱う。
//
// **回復で画面の対象にするのは、検査を通ったパスだけ**（IMP-300 の 3）。検査の前に落ちたら対象は
// 分からないものとする——フロントエンドから届いた値をそのまま target にすると、その後の F5 と
// 「エディタで開く」が検査を通っていないパスを使う（IMP-190）。
func (a *App) OpenFromTree(path string) (res OpenResultDTO) {
	var target string
	defer a.recoverOpen(&target, &res)

	checked, err := a.checkTree(path, filetree.WantOpenable, false)
	if err != nil {
		return OpenResultDTO{Error: newTreeCheckErrorDTO(path, err)}
	}
	target = checked

	return a.openResult(checked, openRequest{path: checked, src: openFromTree})
}

// ReadDir はディレクトリの直下を読む（IMP-310, IMP-196, FR-032, FR-035, FR-037）。
//
// 再帰しない。展開のたびに呼ばれる（FR-032 の遅延展開）。**キャッシュを持たない**（IMP-310）。
// **空文字はツリールートを読む**（検査の前に置き換える。ツリールートが未確定なら空の一覧）。
//
// **展開も検査を通す**（WantDir。ツリールートそのものも可）。ツリーに出していないディレクトリ
// （.git など）の中身をフロントエンドへ返さない（FR-036）。種別を返さない（IMP-308）ため、検査の
// 失敗は Go の error として返し、**ErrMissing の文言は File not found: <path>**、ほかの失敗は
// Cannot access: <path> とする（フロントエンドはそのままステータスに出し、展開しない。4.76.0）。
// 表示する種類は App.cfg のツリーのフィルターから作る（IMP-134）。**並び順も App.cfg の TreeSortKey /
// TreeSortDesc から作り、引数で受け取らない**（FR-038, IMP-137, IMP-196。4.116.0）。並び順を変えたら、
// フロントエンドが saveConfig の応答を待ってから読み直す（IMP-272）。戻り値に項目の作成日時と更新日時が
// 載る（IMP-304。ツールチップ。UI-034）。
//
// **ErrNotInTree（ツリーに出していないパス）は失敗にせず、空の一覧と nil を返す**（何もしない。
// 4.105.0。BUG-040）——error で返すと、フロントエンドがその文言をそのままステータスに出し、Go の
// 内部の文言（...: path is not shown in the tree）が見える。展開の途中でツリールートが変わったとき
// などの競合でだけ起きる。**この枝を下の枝とまとめない**——newTreeCheckErrorDTO は ErrNotInTree に
// nil を返す。
func (a *App) ReadDir(path string) (nodes []TreeNodeDTO, err error) {
	defer recoverBind(&err)

	if path == "" {
		path = a.GetTreeRoot()
	}
	if path == "" {
		return []TreeNodeDTO{}, nil
	}

	checked, err := a.checkTree(path, filetree.WantDir, true)
	switch {
	case errors.Is(err, filetree.ErrNotInTree):
		return []TreeNodeDTO{}, nil
	case err != nil:
		return []TreeNodeDTO{}, errors.New(newTreeCheckErrorDTO(path, err).Message)
	}

	// 表示する種類と並び順は App.cfg から作る（IMP-134, IMP-196。FR-037, FR-038）。**並び順をフロントエンド
	// から受け取らない**——並べ替えの枚で変えた値は UpdateConfig で App.cfg に写ってから、ここで効く（IMP-303）。
	// 並べるのも 1000 件で切るのも filetree.ReadDir（並べてから切る。IMP-131, IMP-137）。
	read, err := filetree.ReadDir(checked, a.treeShow(), a.treeSort())
	if err != nil {
		return nil, err
	}

	return newTreeNodeDTOs(read), nil
}

// SetTreeRoot はツリーのディレクトリをツリールートにする（IMP-310, IMP-196, FR-030, FR-036）。
//
// 検査は WantDir（**ツリールートそのものは受け付けない**）。読めなければ変えずに理由を返す（changeTreeRoot）。
// 変えた結果は戻り値で返し、**tree:root-changed は送らない**（呼び出したフロントエンドが戻り値で更新する。
// AR-061）。
func (a *App) SetTreeRoot(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	checked, err := a.checkTree(path, filetree.WantDir, false)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	return a.changeTreeRoot(checked)
}

// SetTreeRootUp はツリールートの親をツリールートにする（IMP-310, IMP-196, FR-039 の「上へ」, FR-036 の
// Set parent as tree root）。
//
// **パスを受け取らない。** いまのツリールートの親を Go 側で求める。**ファイルシステムの根・ドライブの根・共有の
// 根（filepath.Dir が自分自身を返す）では何もしない**（メニューの項目とボタンは淡色。UI-032, UI-035）。親が
// 無い・読めないときは、ツリールートを変えずに理由を返す（changeTreeRoot。v1.2.0-rc.5 までは、無いと黙って何も
// せず、読めないと空のツリーになった）。
func (a *App) SetTreeRootUp() (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	parent, ok := parentOf(a.GetTreeRoot())
	if !ok {
		return TreeActionDTO{}
	}

	return a.changeTreeRoot(parent)
}

// CanSetTreeRootUp は、ツリールートに親があるか（根でないか）を返す（IMP-310, IMP-196, UI-032）。
//
// メニューの Set parent as tree root と「上へ」のボタンの淡色に使う（UI-035。IMP-270, IMP-273）。
// **フロントエンドはパスから根かどうかを判断しない**（IMP-300 の 2）。
func (a *App) CanSetTreeRootUp() (ok bool) {
	defer recoverQuiet()

	_, ok = parentOf(a.GetTreeRoot())
	return ok
}

// OpenInFileManager はツリーのディレクトリを OS の既定のファイルマネージャで開く（IMP-310, IMP-196,
// IMP-173, FR-036, NFR-035）。
//
// 検査は WantDir（ツリールートそのものも可）。**ファイルマネージャで開くのはディレクトリだけ**——
// opener.OpenDir も起動の直前にもう一度確かめる（IMP-173）。起動の失敗は open-failed。
func (a *App) OpenInFileManager(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	checked, err := a.checkTree(path, filetree.WantDir, true)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	return openDirResult(checked)
}

// OpenContainingFolder はツリーのファイルの親ディレクトリをファイルマネージャで開く（IMP-310,
// IMP-196, FR-036 の Open containing folder）。
//
// 検査は WantOpenable（ファイル）。親はツリールートそのものでもよい。**ファイルを選んだ状態には
// しない**（IMP-173）。
func (a *App) OpenContainingFolder(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	checked, err := a.checkTree(path, filetree.WantOpenable, false)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	return openDirResult(filepath.Dir(checked))
}

// CopyTreePath はツリーの項目の絶対パスをクリップボードへ格納する（IMP-310, IMP-196, FR-036 の
// Copy absolute path）。
//
// 検査は WantAny（ツリールートそのものも可）。パスの文字列はフロントエンドも持っているが、**ツリーから
// パスを受け取る操作はすべて同じ検査を通す**（ファイルが消えていれば not-found を出す）。失敗は
// clipboard、**成功は知らせない**（UI-060 の「情報を出すのはエディタの起動だけ」）。
func (a *App) CopyTreePath(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	checked, err := a.checkTree(path, filetree.WantAny, true)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	return a.copyTreeText(checked)
}

// CopyTreeRelativePath はツリーの項目の、ツリールートからの相対パスをクリップボードへ格納する
// （IMP-310, IMP-196, FR-036 の Copy relative path, AR-062。4.101.0）。
//
// 検査は WantAny（**ツリールートそのものは受け付けない**——ツリールートの名前の行には項目が無い。
// UI-032）。**相対化は session.DisplayPath で行う**（ステータス領域の相対パスと同じ算出。IMP-191）。
// 区切り文字は OS のもの、末尾に区切り文字は付かない。**ツリールートは mu の内側で 1 回だけ読み、
// 検査と相対化の両方にその値を使う**——別々に読むと、間にツリールートが変わったとき、検査を通したのと
// 違うルートから相対化する。DisplayPath が outside を返したら（検査を通ったパスでは起きない）何も
// しない——絶対パスをコピーしない。失敗と成功の扱いは CopyTreePath と同じ。**相対化をフロントエンドに
// 任せない**（IMP-300 の 2）。
func (a *App) CopyTreeRelativePath(path string) (res TreeActionDTO) {
	defer recoverTreeAction(&res)

	root, checked, err := a.checkTreeIn(path, filetree.WantAny, false)
	if err != nil {
		return TreeActionDTO{Error: newTreeCheckErrorDTO(path, err)}
	}

	rel, outside := session.DisplayPath(root, checked)
	if outside {
		return TreeActionDTO{}
	}

	return a.copyTreeText(rel)
}

// copyTreeText は検査を通ったパスの文字列をクリップボードへ書き、TreeActionDTO を返す（IMP-196,
// AR-062）。失敗は clipboard（IMP-315）、成功は知らせない。
func (a *App) copyTreeText(text string) TreeActionDTO {
	if err := a.writeClipboard(text); err != nil {
		return TreeActionDTO{Error: &ErrorDTO{Kind: errKindClipboard, Message: "Failed to copy."}}
	}
	return TreeActionDTO{}
}

// ListEditorsForTree はツリーのファイルをエディタで開くための一覧を返す（IMP-310, IMP-196, FR-036 の
// Open in editor..., FR-091）。
//
// 検査は WantText（**画像はここで拒まれる**。エディタで開くのは文字のファイルだけ。FR-036）。通った
// ファイルを editorTarget に控え、ListEditors と同じ一覧に開くファイルの名前（FileName）を載せる。
// **検査を通らなければ一覧を空で返す**（フロントエンドはウィンドウを出さない）。ErrMissing は not-found、
// ほかの失敗は permission を Error に載せる。**控えはどちらの場合も作り直す**（前の控えを残さない）。
// 回復したパニックはエディタのメソッドと同じく editor-failed とする（IMP-310）。
func (a *App) ListEditorsForTree(path string) (res EditorListDTO) {
	defer recoverEditorList(&res)

	checked, err := a.checkTree(path, filetree.WantText, false)
	if err != nil {
		list := a.listEditorsFor("")
		list.Error = newTreeCheckErrorDTO(path, err)
		return list
	}

	return a.listEditorsFor(checked)
}

// checkTree はいまのツリールートと表示する種類で filetree.Check を呼ぶ（IMP-135, IMP-196）。
//
// ツリールートと表示する種類は mu の内側で読み、検査（ファイルシステムに触れる）は mu の外で行う。
func (a *App) checkTree(path string, want filetree.Want, allowRoot bool) (string, error) {
	_, checked, err := a.checkTreeIn(path, want, allowRoot)
	return checked, err
}

// checkTreeIn は checkTree と同じ検査を行い、検査に使ったツリールートも返す（IMP-196）。
//
// 検査の後でツリールートを使う操作（CopyTreeRelativePath の相対化）は、読み直さずにこの値を使う
// （4.101.0。読み直すと、間にツリールートが変わったとき検査と違うルートになる）。
func (a *App) checkTreeIn(path string, want filetree.Want, allowRoot bool) (root, checked string, err error) {
	a.mu.Lock()
	root, show := a.treeRoot, treeShowOf(a.cfg.TreeShowDiagrams, a.cfg.TreeShowImages)
	a.mu.Unlock()

	checked, err = filetree.Check(root, path, show, want, allowRoot)
	return root, checked, err
}

// treeShow は App.cfg のツリーのフィルターから表示する種類を作る（IMP-134, IMP-196）。
func (a *App) treeShow() filetree.Show {
	a.mu.Lock()
	defer a.mu.Unlock()

	return treeShowOf(a.cfg.TreeShowDiagrams, a.cfg.TreeShowImages)
}

// treeSort は App.cfg の TreeSortKey / TreeSortDesc から並び順を作る（IMP-137, IMP-196。FR-038）。
// treeShow と同じく、**並び順をフロントエンドから引数で受け取らない**。
func (a *App) treeSort() filetree.Sort {
	a.mu.Lock()
	defer a.mu.Unlock()

	return treeSortOf(a.cfg.TreeSortKey, a.cfg.TreeSortDesc)
}

// treeShowOf は設定のフィルター 2 つを filetree.Show へ写す（FR-037）。Markdown は常に表示する。
func treeShowOf(diagrams, images bool) filetree.Show {
	return filetree.Show{Diagrams: diagrams, Images: images}
}

// treeSortOf は設定の並べ替えの基準と向きを filetree.Sort へ写す（FR-038, IMP-137）。値は設定の文字列の
// まま渡す（config.TreeSortKey と filetree.SortName などは同じ文字列。IMP-150）。知らない基準は
// config.Normalize が name に丸め、filetree も名前として扱う。
func treeSortOf(key string, desc bool) filetree.Sort {
	return filetree.Sort{Key: key, Desc: desc}
}

// changeTreeRoot は、dir を読めることを確かめてから、ツリールートを dir へ変える（IMP-196, FR-039。4.131.0）。
// SetTreeRoot と SetTreeRootUp が使う。
//
// **確かめる前に変えない。** 先に変えると、読めないディレクトリではツリーが空になる。ファイルシステムに触れるため、
// mu の外で確かめる。失敗したらツリールートは変わらず、理由を Error に入れて返す（Root は空）。
func (a *App) changeTreeRoot(dir string) TreeActionDTO {
	if err := filetree.CanRead(dir); err != nil {
		return TreeActionDTO{Error: newTreeRootErrorDTO(dir, err)}
	}

	return a.moveTreeRoot(dir)
}

// moveTreeRoot はツリールートを root へ変え、TreeActionDTO を返す（IMP-196, FR-030）。
//
// **表示中の文書・表示履歴・編集モード・監視・target は変えない**（文書の切り替えではない。FR-030）。
// 比較は session.SamePath で行い、同じなら何もしない（setTreeRoot）。戻り値に新しいルートと、
// **画面の対象の表示用パス**（treeRootDTO。FR-052）を載せる。ツリールートは保存しない（NFR-042）。
func (a *App) moveTreeRoot(root string) TreeActionDTO {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.setTreeRoot(root) {
		return TreeActionDTO{}
	}

	moved := a.treeRootDTO()
	return TreeActionDTO{Root: moved.Root, DisplayPath: moved.DisplayPath, OutsideTree: moved.OutsideTree}
}

// treeRootDTO は、いまのツリールートと、画面の対象（target）をそこから見た表示用パスを返す（IMP-319, IMP-317。
// FR-052）。ツリールートを変えた直後に、**同じ錠の内側で**呼ぶ（tree:root-changed と TreeActionDTO が使う）。
// **パスをフロントエンドで相対化させない**（IMP-300 の 2）。**呼び出し側は mu を保持していること。**
func (a *App) treeRootDTO() TreeRootDTO {
	dto := TreeRootDTO{Root: a.treeRoot, Path: a.target}
	if a.target != "" {
		dto.DisplayPath, dto.OutsideTree = session.DisplayPath(a.treeRoot, a.target)
	}
	return dto
}

// parentOf はディレクトリの親を返す。根（filepath.Dir が自分自身を返す）と空文字では ok が偽
// （IMP-196, UI-032）。ファイルシステムに触れない。
func parentOf(dir string) (string, bool) {
	if dir == "" {
		return "", false
	}

	dir = filepath.Clean(dir)
	parent := filepath.Dir(dir)
	if parent == dir {
		return "", false
	}
	return parent, true
}

// openDirResult はディレクトリをファイルマネージャで開き、TreeActionDTO を返す（IMP-173, IMP-196）。
//
// **起動の失敗（opener.ErrNotFound / opener.ErrNotDir / 起動できない）は open-failed**（IMP-315）。
// Path には開こうとしたディレクトリの絶対パスを入れる（実行ファイルのパスは入らない）。
func openDirResult(dir string) TreeActionDTO {
	if err := opener.OpenDir(dir); err != nil {
		return TreeActionDTO{Error: newOpenFailedDTO(dir, err)}
	}
	return TreeActionDTO{}
}

// recoverTreeAction は、ツリーの操作で回復したパニックを通知せず、「何もしなかった」として返す
// （IMP-022, IMP-196, IMP-310）。
func recoverTreeAction(res *TreeActionDTO) {
	if r := recover(); r != nil {
		applog.Recovered("app.tree", r)
		*res = TreeActionDTO{}
	}
}
