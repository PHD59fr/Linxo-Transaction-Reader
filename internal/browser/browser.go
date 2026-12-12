package browser

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/launcher/flags"
	"github.com/go-rod/rod/lib/proto"
)

// Session holds a running browser instance and its active page.
type Session struct {
	Browser *rod.Browser
	Page    *rod.Page

	launcher *launcher.Launcher
}

// New launches a Chromium instance and returns a connected Session.
// The caller must call Close to stop the process and delete its profile.
func New(ctx context.Context, headless bool, chromeBin string) (*Session, error) {
	l := launcher.New().
		Context(ctx).
		Headless(headless).
		NoSandbox(true).
		Set("disable-gpu", "true")

	if chromeBin != "" {
		l = l.Bin(chromeBin)
	}

	wsURL, err := l.Launch()
	if err != nil {
		// Cleanup() would block forever if the process never started.
		_ = os.RemoveAll(l.Get(flags.UserDataDir))
		return nil, fmt.Errorf("browser launch: %w", err)
	}

	s := &Session{launcher: l}

	browser := rod.New().ControlURL(wsURL).Context(ctx)
	if err := browser.Connect(); err != nil {
		s.Close()
		return nil, fmt.Errorf("browser connect: %w", err)
	}
	s.Browser = browser

	page, err := browser.Page(proto.TargetCreateTarget{})
	if err != nil {
		s.Close()
		return nil, fmt.Errorf("page creation: %w", err)
	}
	s.Page = page

	err = page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:             1400,
		Height:            1200,
		DeviceScaleFactor: 1,
	})
	if err != nil {
		s.Close()
		return nil, fmt.Errorf("set viewport: %w", err)
	}

	return s, nil
}

// Navigate loads a URL and waits for the page to finish loading.
func (s *Session) Navigate(url string) error {
	if err := s.Page.Navigate(url); err != nil {
		return fmt.Errorf("navigate: %w", err)
	}
	if err := s.Page.WaitLoad(); err != nil {
		return fmt.Errorf("wait load: %w", err)
	}
	return nil
}

// Cookies returns all cookies for the given URL scope.
func (s *Session) Cookies(scopeURL string) ([]string, string, error) {
	cookies, err := s.Page.Cookies([]string{scopeURL})
	if err != nil {
		return nil, "", fmt.Errorf("get cookies: %w", err)
	}

	cookieStr := ""
	viewID := ""
	for _, c := range cookies {
		cookieStr += c.Name + "=" + c.Value + "; "
		if c.Name == "LinxoPViewSelection" {
			viewID = c.Value
		}
	}
	log.Printf("Got %d cookies", len(cookies))

	return []string{cookieStr}, viewID, nil
}

// UserAgent returns the browser's current user-agent string.
func (s *Session) UserAgent() (string, error) {
	res, err := s.Page.Eval(`() => navigator.userAgent`)
	if err != nil {
		return "", fmt.Errorf("eval user-agent: %w", err)
	}
	return res.Value.Str(), nil
}

// Close stops the browser process and removes its temporary profile.
// It is safe to call more than once.
func (s *Session) Close() {
	if s.launcher == nil {
		return
	}
	if s.Browser != nil {
		_ = s.Browser.Close()
	}
	// Kill covers a hung browser or an expired context.
	s.launcher.Kill()
	s.launcher.Cleanup()
	s.launcher = nil
}

func init() {
	if os.Getenv("ROD_BROWSER_PATH") == "" && os.Getenv("CHROME_BIN") != "" {
		_ = os.Setenv("ROD_BROWSER_PATH", os.Getenv("CHROME_BIN"))
	}
}
