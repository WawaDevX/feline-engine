/*       @@
         @@@@@@
         @@@@@@@@
@@@@@@@@@@@@@@@@@@@@@@@@@@@@
 @@@@@@@@@@@@@@@@@@@@@@@@@@@
   @@@@@@@@@@@@@@@@@@@@@@@@@
    @@@@@@@@@@@@@@@@@@@@@@@@
      @@@@@@@@@@
       @@@@@@@@@
       @@@@@@@@@
       @@@@@@@@@@@@@@@@@@@
       @@@@@@@@@@@@@@@@@@@
       @@@@@@@@@@@@@@@@@@@
       @@@@@@@@@@@@@@@@@@@
       @@@@@@@@
       @@@@@@@@
       @@@@@@@@
       @@@@@@@@
       @@@@@@@@
       @@@@@@@@        ELINE ENGINE
*/

package main

import (
	"flag"
	"fmt"
	"os"

	runtime_main "feline-engine/src/runtime"
)

func main() {
	devTest := flag.String("dev-test", "", "path to a .zip project file for dev testing")
	flag.Parse()

	if *devTest != "" {
		runtime_main.LaunchFromZip(*devTest)
		return
	}

	fmt.Println("Usage: feline-engine --dev-test=<path-to-zip>")
	fmt.Println("Note: if you just wanna test the engine you can find some examples at feline-engine/src/runtime/devtests ")
	os.Exit(1)
}
