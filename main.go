// Command trust-demo serves the task API and offers migrate/verify helpers.
package main

import (
	"log"

	"trust-demo/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
