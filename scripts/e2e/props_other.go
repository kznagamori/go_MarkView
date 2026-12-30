//go:build !windows

package main

// readExeProps は Windows でだけ働く。2 つ目の戻り値の false は「この OS では見ない」を表す。
func readExeProps(string) (exeProps, bool, error) { return exeProps{}, false, nil }
