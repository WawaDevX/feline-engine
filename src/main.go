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
	os.Exit(1)
}
