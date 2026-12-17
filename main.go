// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"os"

	"github.com/helmtrace/helmtrace/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
