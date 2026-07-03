//go:build windows && amd64

package jdk

import _ "embed"

//go:embed embed/jre/jre_windows_amd64.tar.gz
var jdkWindowsAMD64Data []byte

func init() {
	jdkCompressedData = jdkWindowsAMD64Data
}
