package linxo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"

	"linxo-reader/models"
)

const (
	loginURL = "https://wwws.linxo.com/auth.page#Login"

	loginWait = 20 * time.Second
)

// Login authenticates on the Linxo login page. It returns an error wrapping
// models.ErrLoginFailed when the login form stays on screen. A vanished form is
// no proof of success: DownloadCSV checks that the session is accepted.
func Login(page *rod.Page, email, password string) error {
	log.Println("Starting login")
	ctx := page.GetContext()

	emailEl, err := findFirst(page, 5*time.Second,
		`input[name="username"]`,
		`input[type="email"]`,
		`input[type="text"]`,
	)
	if err != nil {
		return fmt.Errorf("email field not found: %w", err)
	}
	if err := emailEl.Input(email); err != nil {
		return fmt.Errorf("email input: %w", err)
	}
	if err := sleep(ctx, 500*time.Millisecond); err != nil {
		return err
	}

	passEl, err := findFirst(page, 8*time.Second,
		`input[name="password"]`,
		`input[type="password"]`,
	)
	if err != nil {
		return fmt.Errorf("password field not found: %w", err)
	}
	if err := passEl.Input(password); err != nil {
		return fmt.Errorf("password input: %w", err)
	}
	if err := sleep(ctx, 500*time.Millisecond); err != nil {
		return err
	}

	if err := submit(page); err != nil {
		return fmt.Errorf("submit login form: %w", err)
	}
	if err := waitFormGone(page, loginWait); err != nil {
		return err
	}

	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("wait load: %w", err)
	}
	// Leave the application time to set its cookies.
	if err := sleep(ctx, 4*time.Second); err != nil {
		return err
	}
	log.Println("Login completed")
	return nil
}

// submit clicks the submit button, falling back to the Enter key.
func submit(page *rod.Page) error {
	btn, err := findFirst(page, 3*time.Second, `button[type="submit"]`, `button`)
	if err == nil {
		if err = btn.Click(proto.InputMouseButtonLeft, 1); err == nil {
			return nil
		}
		log.Printf("warning: click on submit button failed, pressing Enter: %v", err)
	}
	return page.Keyboard.Press(input.Enter)
}

// waitFormGone polls until the password field has left the page. The address is
// not a usable signal: it can stay on /auth.page after a successful login.
func waitFormGone(page *rod.Page, timeout time.Duration) error {
	ctx := page.GetContext()
	deadline := time.Now().Add(timeout)

	for {
		if err := sleep(ctx, 500*time.Millisecond); err != nil {
			return fmt.Errorf("waiting for login: %w", err)
		}
		present, _, err := page.Has(`input[type="password"]`)
		if err == nil && !present {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: the login form is still shown after %v (wrong credentials or captcha?)",
				models.ErrLoginFailed, timeout)
		}
	}
}

// sleep waits for d unless ctx is done first.
func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func findFirst(page *rod.Page, timeout time.Duration, selectors ...string) (*rod.Element, error) {
	for _, sel := range selectors {
		el, err := page.Timeout(timeout).Element(sel)
		if err == nil && el != nil {
			return el, nil
		}
	}
	return nil, errors.New("no selector matched")
}
