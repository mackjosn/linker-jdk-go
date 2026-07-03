//go:build darwin && amd64

package jdk

import _ "embed"

//go:embed embed/jre/jre_darwin_amd64.tar.gz
var jdkDarwinAMD64Data []byte

func init() {
	jdkCompressedData = jdkDarwinAMD64Data
}
