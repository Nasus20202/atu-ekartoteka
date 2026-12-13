package emailpreview

import (
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

func TestEverySampleRendersHTMLAndText(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	for _, s := range samples {
		t.Run(s.file, func(t *testing.T) {
			content, err := email.BuildPreview(s.message, s.args)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(content.HTML, "<!DOCTYPE html>") {
				t.Errorf("html does not start with a doctype")
			}
			if strings.TrimSpace(content.Text) == "" || content.Subject == "" {
				t.Errorf("empty text or subject")
			}
		})
	}
}
