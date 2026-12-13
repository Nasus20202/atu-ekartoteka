// Package emailpreview prints a rendered e-mail as JSON for the E2E suite.
package emailpreview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

const (
	usage   = "usage: email <message> [json arguments] | email --all <directory>"
	allFlag = "--all"
)

type output struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
	Text    string `json:"text"`
}

// Run prints {subject, html, text} of the message named by args[0], built from
// the JSON arguments in args[1] (default {}). The links use APP_URL.
// "--all <directory>" writes every message with sample data as .html and .txt
// files instead, for opening in a browser.
func Run(args []string, stdout io.Writer) error {
	if len(args) == 2 && args[0] == allFlag {
		if err := writeAll(args[1]); err != nil {
			return err
		}
		_, err := fmt.Fprintf(stdout, "wrote %d messages to %s\n", len(samples), args[1])
		return err
	}
	if len(args) < 1 || len(args) > 2 {
		return errors.New(usage)
	}
	raw := []byte("{}")
	if len(args) == 2 {
		raw = []byte(args[1])
	}
	content, err := email.PreviewMessage(args[0], raw)
	if err != nil {
		return fmt.Errorf("email preview: %w", err)
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(output{Subject: content.Subject, HTML: content.HTML, Text: content.Text}); err != nil {
		return fmt.Errorf("email preview: %w", err)
	}
	return nil
}
