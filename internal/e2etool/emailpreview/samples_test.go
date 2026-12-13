package emailpreview

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

func TestEverySampleRendersHTMLAndText(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	for _, s := range samples {
		t.Run(s.file, func(t *testing.T) {
			content, err := email.BuildPreview(s.message, s.args)
			require.NoError(t, err)
			assert.True(t, strings.HasPrefix(content.HTML, "<!DOCTYPE html>"), "html does not start with a doctype")
			assert.NotEqual(t, "", strings.TrimSpace(content.Text), "empty text or subject")
			assert.NotEqual(t, "", content.Subject, "empty text or subject")
		})
	}
}
