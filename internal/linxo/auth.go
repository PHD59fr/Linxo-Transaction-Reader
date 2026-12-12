package linxo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"

	"linxo-reader/models"
)

// Linxo's web application talks GWT-RPC. These are the parts of it needed to
// log in and export, as its own client sends them.
const (
	dispatchService = "net.customware.gwt.dispatch.client.standard.StandardDispatchService"
	actionInterface = "net.customware.gwt.dispatch.shared.Action"
	sessionCookie   = "LinxoSession"

	maxBodySize = 20 << 20
)

// The identifiers below change when Linxo redeploys, so they are read from its
// public scripts on every login.
var (
	permutationRe = regexp.MustCompile(`\b[0-9A-F]{32}\b`)
	policyRe      = regexp.MustCompile(`\+'dispatch';[^}]{0,80}'([0-9A-F]{32})'`)
	loginTypeRe   = regexp.MustCompile(`'(com\.linxo\.gwt\.rpc\.client\.auth\.LoginAction/\d+)'`)
	booleanTypeRe = regexp.MustCompile(`'(java\.lang\.Boolean/\d+)'`)
	javaClassRe   = regexp.MustCompile(`com\.linxo\.[\w.$]+`)
)

// session is one authenticated exchange with Linxo; cookies live in the client.
type session struct {
	client  *http.Client
	baseURL string
}

type appInfo struct {
	permutation, policy, loginType, booleanType string
}

func newSession(baseURL string) (*session, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("cookie jar: %w", err)
	}
	return &session{client: &http.Client{Jar: jar}, baseURL: baseURL}, nil
}

// do sends a request and returns the body and content type of a 200 answer.
func (s *session) do(ctx context.Context, method, path, body string, header map[string]string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+path, strings.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "linxo-reader")
	for k, v := range header {
		req.Header.Set(k, v)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize+1))
	if err != nil {
		return nil, "", fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) > maxBodySize {
		return nil, "", fmt.Errorf("%s: answer larger than %d bytes", path, maxBodySize)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%s: HTTP %d: %.200s", path, resp.StatusCode, data)
	}
	return data, resp.Header.Get("Content-Type"), nil
}

// discover reads the current identifiers of the login application.
func (s *session) discover(ctx context.Context) (appInfo, error) {
	loader, _, err := s.do(ctx, http.MethodGet, "/auth/auth.nocache.js", "", nil)
	if err != nil {
		return appInfo{}, err
	}
	// One script per browser family; any of them carries what we need.
	for _, permutation := range permutationRe.FindAllString(string(loader), -1) {
		script, _, err := s.do(ctx, http.MethodGet, "/auth/"+permutation+".cache.js", "", nil)
		if err != nil {
			return appInfo{}, err
		}
		policy := policyRe.FindSubmatch(script)
		login := loginTypeRe.FindSubmatch(script)
		boolean := booleanTypeRe.FindSubmatch(script)
		if policy != nil && login != nil && boolean != nil {
			return appInfo{permutation, string(policy[1]), string(login[1]), string(boolean[1])}, nil
		}
	}
	return appInfo{}, errors.New("unrecognised Linxo application: the login protocol may have changed")
}

func (s *session) cookie(name string) string {
	u, err := url.Parse(s.baseURL + "/auth.page")
	if err != nil {
		return ""
	}
	for _, c := range s.client.Jar.Cookies(u) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// loginRequest serializes a LoginAction in the GWT-RPC format.
func loginRequest(moduleBase string, app appInfo, email, password, token string) string {
	escape := strings.NewReplacer(`\`, `\\`, "|", `\!`, "\x00", `\0`).Replace
	table := []string{
		moduleBase, app.policy, dispatchService, "execute", actionInterface,
		app.loginType, escape(email), escape(password), app.booleanType, escape(token),
	}
	return fmt.Sprintf("7|0|%d|%s|1|2|3|4|1|5|6|7|8|0|0|9|0|10|", len(table), strings.Join(table, "|"))
}

// login authenticates the session. A rejected password may only show later, when
// downloadCSV receives no CSV.
func (s *session) login(ctx context.Context, email, password string) error {
	// Sets the session cookies, whose value the request has to repeat.
	if _, _, err := s.do(ctx, http.MethodGet, "/auth.page", "", nil); err != nil {
		return err
	}
	app, err := s.discover(ctx)
	if err != nil {
		return err
	}
	token := s.cookie(sessionCookie)
	if token == "" {
		return fmt.Errorf("no %s cookie received", sessionCookie)
	}

	moduleBase := s.baseURL + "/auth/"
	res, _, err := s.do(ctx, http.MethodPost, "/auth/dispatch",
		loginRequest(moduleBase, app, email, password, token), map[string]string{
			"Content-Type":      "text/x-gwt-rpc; charset=UTF-8",
			"X-GWT-Permutation": app.permutation,
			"X-GWT-Module-Base": moduleBase,
			"Referer":           s.baseURL + "/auth.page",
		})
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(res, []byte("//OK")) {
		// Class names only: the rest of the answer may be personal.
		return fmt.Errorf("%w: Linxo refused the request %v", models.ErrLoginFailed, javaClassRe.FindAllString(string(res), 3))
	}
	return nil
}

// downloadCSV fetches the transaction export of an authenticated session.
func (s *session) downloadCSV(ctx context.Context) ([]byte, error) {
	form := url.Values{
		"fileName":        {"opérations"},
		"extension":       {".csv"},
		"selectedViewIds": {""}, // the default view
	}
	body, contentType, err := s.do(ctx, http.MethodPost, "/secured/transactionsReport", form.Encode(), map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"Referer":      s.baseURL + "/secured/history.page",
	})
	if err != nil {
		return nil, err
	}
	// Without a valid session Linxo answers 200 with a web page. The export is
	// always UTF-16LE with a byte order mark.
	if !bytes.HasPrefix(body, []byte{0xFF, 0xFE}) {
		return nil, fmt.Errorf("%w: expected a CSV export, got %d bytes of %q", models.ErrLoginFailed, len(body), contentType)
	}
	return body, nil
}
