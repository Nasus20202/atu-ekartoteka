// Package settlementsparse prints the text the server reads from a settlement
// printout as indented JSON:
//
//	bin/e2etool settlements-parse printout.pdf > pages.json
package settlementsparse

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse/pdfreader"
)

// Copied from parse-settlement-pdf.ts: the annual parser reads only these items
const (
	annualLegendHeight  = 7.5
	annualBracketHeight = 30
)

func isAnnualContent(i parse.Item) bool {
	return i.Height > annualLegendHeight && i.Height < annualBracketHeight
}

// output has the shape that print-old.mts prints.
type output struct {
	Error      bool         `json:"error"`
	Pages      []parse.Page `json:"pages"`
	Rows       []parse.Row  `json:"rows"`
	AnnualRows []parse.Row  `json:"annualRows"`
}

// Run prints the pages, the rows and the annual rows of the PDF named by
// args[0] as indented JSON. A file the reader rejects prints error: true.
func Run(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: settlements-parse <file.pdf>")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}

	out := output{Pages: []parse.Page{}, Rows: []parse.Row{}, AnnualRows: []parse.Row{}}
	pages, err := pdfreader.New().ReadPages(data)
	if err != nil {
		out.Error = true
	} else {
		out.Pages = pages
		out.Rows = parse.ToRows(pages, nil)
		out.AnnualRows = parse.ToRows(pages, isAnnualContent)
	}

	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("settlements-parse: %w", err)
	}
	return nil
}
