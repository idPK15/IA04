// Command guiapp runs the Atlas scenario in a window.
package main

import (
	"log"

	"soldier/cmd/gui"
)

func main() {
	if err := gui.Run(); err != nil {
		log.Fatal(err)
	}
}
