//go:build darwin && arm64

package jdk

import _ "embed"

//go:embed embed/jre/jre_darwin_arm64.tar.gz
var jdkDarwinARM64Data []byte

func init() {
	jdkCompressedData = jdkDarwinARM64Data
}
