package privacy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlaceholders(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "[[nazwa administratora]]", Placeholder("nazwa administratora"), "Placeholder")
	assert.Equal(t, 2, CountPlaceholders("a [[x]] b [[y z]] c"), "CountPlaceholders")
	assert.Equal(t, 2, CountPlaceholders("[[x]][[y]]"), "CountPlaceholders")
	assert.Equal(t, 0, CountPlaceholders("zwykły tekst [link](https://x.pl)"), "CountPlaceholders")
	assert.Equal(t, 0, CountPlaceholders(""), "CountPlaceholders")
	assert.True(t, HasPlaceholder("x [[y]]"), "HasPlaceholder")
	assert.False(t, HasPlaceholder("x [y]"), "HasPlaceholder")
}
