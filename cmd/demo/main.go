// Demo: verify linker-jdk-go integration
// Build: go build -o linkerjdk-demo ./pkg/linkerjdk/cmd/demo/
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/mackjosn/linker-jdk-go/pkg/jdk"
)

func main() {
	extractDir := ""

	// Use command-line arg or temp dir
	if len(os.Args) > 1 {
		extractDir = os.Args[1]
	}

	fmt.Println("Extracting JDK...")
	javaPath, err := jdk.Ensure(extractDir)
	if err != nil {
		log.Fatalf("Failed to ensure JDK: %v", err)
	}

	fmt.Printf("Java path: %s\n", javaPath)

	cmd := exec.Command(javaPath, "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Fatalf("java -version failed: %v\n%s", err, string(output))
	}
	fmt.Printf("Version:\n%s", string(output))
}
