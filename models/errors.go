package models

import "errors"

// ErrLoginFailed reports that Linxo did not accept the login attempt.
var ErrLoginFailed = errors.New("linxo login failed")
