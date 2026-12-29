package settings

import (
	"bufio"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ruamflow/agent/internal/card"
	"github.com/ruamflow/agent/internal/config"
	"github.com/ruamflow/agent/internal/demo"
)

func TestTryCard(t *testing.T) {
	store, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(c *config.Config) error { c.CardFields = []string{"cid"}; return nil }); err != nil {
		t.Fatal(err)
	}
	reader := &demo.CardReader{Present: func() bool { return true }}
	s := &Server{Store: store, Cards: card.NewWith(reader.Open)}
	web := httptest.NewServer(s.Handler())
	defer web.Close()
	s.Base = web.URL

	r, err := http.Get(web.URL + "/settings/api/card-events")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if opened, _ := reader.Sessions(); r.StatusCode != http.StatusUnauthorized || opened != 0 {
		t.Fatalf("without a link from the tray: status %d, reader opened %d times", r.StatusCode, opened)
	}

	jar, _ := cookiejar.New(nil)
	inside := &http.Client{Jar: jar}
	for _, address := range []string{s.Link("card"), web.URL + "/settings/api/card-events"} {
		if r, err = inside.Get(address); err != nil {
			t.Fatal(err)
		}
		if r.StatusCode != http.StatusOK {
			t.Fatalf("status %d", r.StatusCode)
		}
		if !strings.HasSuffix(address, "card-events") {
			r.Body.Close()
		}
	}
	var data string
	for lines := bufio.NewScanner(r.Body); data == "" && lines.Scan(); {
		if lines.Text() == "event: card" && lines.Scan() {
			data = lines.Text()
		}
	}
	if want := `data: {"cid":"` + demo.First + `"}`; data != want {
		t.Errorf("got %s, want only the ticked field: %s", data, want)
	}
	r.Body.Close()
	for range 100 {
		if opened, closed := reader.Sessions(); opened == closed {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("the reader is still in use after the page closed")
}
