package payments

import (
	"os"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dates"
)

func TestMain(m *testing.M) {
	time.Local = dates.AppLocation()
	os.Exit(m.Run())
}
