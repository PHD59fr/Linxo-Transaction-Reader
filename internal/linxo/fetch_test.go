package linxo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"linxo-reader/models"
)

const (
	testPermutation = "0123456789ABCDEF0123456789ABCDEF"
	testPolicy      = "FEDCBA9876543210FEDCBA9876543210"
)

// fakeLinxo serves the few pages the client uses and accepts one password.
func fakeLinxo(t *testing.T, password string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /auth.page", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "ABCDEF0123", Path: "/"})
	})
	mux.HandleFunc("GET /auth/auth.nocache.js", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "var p='"+testPermutation+"';")
	})
	mux.HandleFunc("GET /auth/"+testPermutation+".cache.js", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "function m(a,b){this.b=a+'dispatch';this.e=b;this.d='"+testPolicy+"'}"+
			"var x='com.linxo.gwt.rpc.client.auth.LoginAction/1',y='java.lang.Boolean/2';")
	})
	mux.HandleFunc("POST /auth/dispatch", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		ok := strings.Contains(string(body), "|"+testPolicy+"|") &&
			strings.Contains(string(body), "|"+password+"|") &&
			strings.Contains(string(body), "|ABCDEF0123|1|2|") &&
			r.Header.Get("X-GWT-Permutation") == testPermutation
		if !ok {
			_, _ = io.WriteString(w, `//EX[1,["com.linxo.gwt.dispatch.shared.SecuredActionException/1"],0,7]`)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "authenticated", Value: "yes", Path: "/"})
		_, _ = io.WriteString(w, `//OK[1,[],0,7]`)
	})
	mux.HandleFunc("POST /secured/transactionsReport", func(w http.ResponseWriter, r *http.Request) {
		if _, err := r.Cookie("authenticated"); err != nil {
			_, _ = io.WriteString(w, "<html>please log in</html>")
			return
		}
		_, _ = w.Write(makeTabCSV("Date\tLibellé\tMontant", "25/03/2026\tSHOP\t-1,50"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFetch(t *testing.T) {
	srv := fakeLinxo(t, `pa\!ss`)

	rows, err := fetch(context.Background(), srv.URL, "user@test.com", "pa|ss")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].From != "SHOP" {
		t.Errorf("unexpected transactions: %+v", rows)
	}
}

func TestFetch_Rejected(t *testing.T) {
	srv := fakeLinxo(t, "right")

	_, err := fetch(context.Background(), srv.URL, "user@test.com", "wrong")
	if !errors.Is(err, models.ErrLoginFailed) {
		t.Errorf("expected ErrLoginFailed, got %v", err)
	}
}
