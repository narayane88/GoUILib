package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/narayane88/GoUILib/v3/audit"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/theme"
)

func main() {
	file := flag.String("file", "", "optional HTML file to audit")
	flag.Parse()

	var htmlDoc string
	target := fmt.Sprintf("system (%d themes + en/hi/mr i18n)", len(theme.DefaultManager.List()))
	if *file != "" {
		b, err := os.ReadFile(*file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gouilint: read %s: %v\n", *file, err)
			os.Exit(2)
		}
		htmlDoc = string(b)
		target = *file
	}

	report := audit.FullAudit(target, htmlDoc, theme.DefaultManager, i18n.DefaultCatalog)
	fmt.Print(report.FormatText())
	if !report.Pass() {
		os.Exit(1)
	}
}
