package graph

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	mountconfig "github.com/auriora/onemount/internal/config"
	"github.com/auriora/onemount/internal/logging"
	"github.com/coreos/go-systemd/v22/unit"
	"github.com/imdario/mergo"
)

// AuthTokensFileName is the name of the file where authentication tokens are stored.
// This constant ensures consistent naming across all token storage locations.
const AuthTokensFileName = "auth_tokens.json"

// GetAuthTokensPath returns the full path to the auth tokens file given a cache directory and instance name.
//
// Token Path Architecture:
// OneMount uses instance-based token isolation to support multiple simultaneous mounts.
// Each mount point gets its own token file in a separate instance directory.
//
// Path Formula: {cacheDir}/{instance}/auth_tokens.json
//
// Where:
//   - cacheDir: XDG cache directory (typically ~/.cache/onemount)
//   - instance: Escaped mount path using systemd unit name escaping
//   - AuthTokensFileName: Constant "auth_tokens.json"
//
// Example:
//
//	Mount at /home/user/OneDrive → ~/.cache/onemount/home-user-OneDrive/auth_tokens.json
//	Mount at /mnt/work → ~/.cache/onemount/mnt-work/auth_tokens.json
//
// This isolation ensures:
//  1. Different OneDrive accounts can be mounted simultaneously
//  2. Token refresh for one mount doesn't affect others
//  3. Unmounting one instance doesn't invalidate tokens for others
func GetAuthTokensPath(cacheDir, instance string) string {
	return filepath.Join(cacheDir, instance, AuthTokensFileName)
}

// GetAuthTokensPathFromCacheDir returns the full path to the auth tokens file given just a cache directory.
// This is for backward compatibility with existing code that doesn't use instance names.
//
// Note: New code should prefer GetAuthTokensPath() with an explicit instance name for better isolation.
func GetAuthTokensPathFromCacheDir(cacheDir string) string {
	return filepath.Join(cacheDir, AuthTokensFileName)
}

// SaveAuthTokens publishes the new login only after a complete private write.
func SaveAuthTokens(auth *Auth, file string) error {
	next := *auth
	next.Path = file
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err = mountconfig.WritePrivateFile(file, data); err != nil {
		return err
	}
	auth.Path = file
	return nil
}

// LoadAuthTokens loads authentication tokens from a file
func LoadAuthTokens(file string) (*Auth, error) {
	auth := &Auth{}
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(contents, auth)
	// A migrated file can contain a stale path from the previous location.
	auth.Path = file
	if err != nil {
		return nil, err
	}
	err = auth.applyDefaults()
	if err != nil {
		return nil, err
	}
	return auth, nil
}

// GetAccountName retrieves the account name for a mount point.
// It first checks the mount registry, then falls back to reading from auth tokens if needed.
// This function is primarily for backward compatibility and display purposes.
func GetAccountName(cacheDir, instance string) (string, error) {
	account, err := resolveAccountFromRegistry(instance)
	if err != nil || account != "" {
		return account, err
	}

	// Fallback: Try to find tokens in any location and read the account from there
	// This is for backward compatibility with existing installations
	tokenFile, err := FindAuthTokens(cacheDir, instance, "")
	if err != nil {
		return "", err
	}

	auth, err := LoadAuthTokens(tokenFile)
	if err != nil {
		return "", err
	}
	return auth.Account, nil
}

// these are default values if not specified
const (
	authClientID    = "3470c3fa-bc10-45ab-a0a9-2d30836485d1"
	authCodeURL     = "https://login.microsoftonline.com/common/oauth2/v2.0/authorize"
	authTokenURL    = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
	authRedirectURL = "https://login.live.com/oauth20_desktop.srf"
)

func (a *AuthConfig) applyDefaults() error {
	return mergo.Merge(a, AuthConfig{
		ClientID:    authClientID,
		CodeURL:     authCodeURL,
		TokenURL:    authTokenURL,
		RedirectURL: authRedirectURL,
	})
}

// AuthConfig configures the authentication flow
type AuthConfig struct {
	ClientID    string `json:"clientID" yaml:"clientID"`
	CodeURL     string `json:"codeURL" yaml:"codeURL"`
	TokenURL    string `json:"tokenURL" yaml:"tokenURL"`
	RedirectURL string `json:"redirectURL" yaml:"redirectURL"`
}

// Auth represents a set of oauth2 authentication tokens
type Auth struct {
	AuthConfig   `json:"config"`
	Account      string `json:"account"`
	ExpiresIn    int64  `json:"expires_in"` // only used for parsing
	ExpiresAt    int64  `json:"expires_at"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Path         string // auth tokens remember their Path for use by Refresh()
}

// AuthError is an authentication error from the Microsoft API. Generally we don't see
// these unless something goes catastrophically wrong with Microsoft's authentication
// services.
type AuthError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	ErrorCodes       []int  `json:"error_codes"`
	ErrorURI         string `json:"error_uri"`
	Timestamp        string `json:"timestamp"` // json.Unmarshal doesn't like this timestamp format
	TraceID          string `json:"trace_id"`
	CorrelationID    string `json:"correlation_id"`
}

// ToFile writes auth tokens to a file
func (a Auth) ToFile(file string) error {
	return SaveAuthTokens(&a, file)
}

// FromFile populates an auth struct from a file
func (a *Auth) FromFile(file string) error {
	auth, err := LoadAuthTokens(file)
	if err != nil {
		return err
	}
	*a = *auth
	return nil
}

// applyDefaults applies default values to the Auth struct's AuthConfig
func (a *Auth) applyDefaults() error {
	return a.AuthConfig.applyDefaults()
}

// createRefreshTokenRequest creates the HTTP request for refreshing tokens
func (a *Auth) createRefreshTokenRequest() *strings.Reader {
	return strings.NewReader(url.Values{"client_id": {a.ClientID}, "redirect_uri": {a.RedirectURL}, "refresh_token": {a.RefreshToken}, "grant_type": {"refresh_token"}}.Encode())
}

// Keep Auth copyable for persistence and test fixtures. Only the short
// publication and snapshot operations share a lock across accounts.
var renewals = struct {
	sync.Mutex
	active map[*Auth]*renewal
}{active: make(map[*Auth]*renewal)}

type renewal struct {
	done chan struct{}
	err  error
}

// Snapshot returns a consistent view while another request renews a login.
func (a *Auth) Snapshot() Auth {
	renewals.Lock()
	defer renewals.Unlock()
	return *a
}

// Refresh coalesces concurrent renewal attempts for one login. A waiting
// request can cancel without interrupting the owner or unrelated accounts.
func (a *Auth) Refresh(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	renewals.Lock()
	if a.ExpiresAt > time.Now().Unix() {
		renewals.Unlock()
		return nil
	}
	if flight := renewals.active[a]; flight != nil {
		renewals.Unlock()
		select {
		case <-flight.done:
			return flight.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	flight := &renewal{done: make(chan struct{})}
	renewals.active[a] = flight
	candidate := *a
	renewals.Unlock()
	flight.err = candidate.renew(ctx)
	renewals.Lock()
	if flight.err == nil {
		a.AccessToken, a.RefreshToken = candidate.AccessToken, candidate.RefreshToken
		a.ExpiresAt, a.ExpiresIn = candidate.ExpiresAt, candidate.ExpiresIn
	}
	delete(renewals.active, a)
	close(flight.done)
	renewals.Unlock()
	return flight.err
}

func (a *Auth) renew(ctx context.Context) error {
	if a.ExpiresAt <= time.Now().Unix() {

		postData := a.createRefreshTokenRequest()

		req, err := http.NewRequestWithContext(ctx, "POST", a.TokenURL, postData)
		if err != nil {
			return fmt.Errorf("failed to create refresh request: %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		client := getHTTPClient()
		resp, err := client.Do(req)

		if err != nil {
			return fmt.Errorf("token renewal failed: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("token refresh failed with status code %d", resp.StatusCode)
		}
		// Do not partially update a live login on an incomplete response. The
		// provider may omit refresh_token when the current one is still valid.
		var reply struct {
			Access   string `json:"access_token"`
			Refresh  string `json:"refresh_token"`
			Lifetime int64  `json:"expires_in"`
			Expiry   int64  `json:"expires_at"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
			return errors.New("invalid renewal response")
		}
		next := *a
		next.AccessToken = reply.Access
		if reply.Refresh != "" {
			next.RefreshToken = reply.Refresh
		}
		next.ExpiresIn = reply.Lifetime
		next.ExpiresAt = reply.Expiry
		if next.ExpiresAt == 0 {
			next.ExpiresAt = time.Now().Unix() + reply.Lifetime
		}
		if next.AccessToken == "" || next.RefreshToken == "" || next.ExpiresAt <= time.Now().Unix() {
			return errors.New("incomplete renewal response")
		}
		if next.Path != "" {
			if err := next.ToFile(next.Path); err != nil {
				return fmt.Errorf("persist renewed login: %w", err)
			}
		}
		*a = next
	}
	return nil
}

// Get the appropriate authentication URL for the Graph OAuth2 challenge.
func getAuthURL(a AuthConfig) string {
	return a.CodeURL + "?" + url.Values{"client_id": {a.ClientID}, "scope": {"user.read files.readwrite.all offline_access"}, "response_type": {"code"}, "redirect_uri": {a.RedirectURL}}.Encode()
}

// getAuthCodeHeadless has the user perform authentication in their own browser
// instead of WebKit2GTK and then input the auth code in the terminal.
func getAuthCodeHeadless(a AuthConfig, accountName string) (string, error) {
	fmt.Printf("Please visit the following URL:\n%s\n\n", getAuthURL(a))
	fmt.Println("Please enter the redirect URL once you are redirected to a " +
		"blank page (after \"Let this app access your info?\"):")
	var response string
	fmt.Scanln(&response)
	code, err := parseAuthCode(response)
	if err != nil {
		return "", fmt.Errorf("no validation code returned, or code was invalid: %w", err)
	}
	return code, nil
}

// parseAuthCode is used to parse the auth code out of the redirect the server gives us
// after successful authentication
func parseAuthCode(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("invalid authentication redirect")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(query["code"]) != 1 || query.Get("code") == "" || query.Has("error") {
		return "", errors.New("invalid authentication redirect")
	}
	return query.Get("code"), nil
}

// Exchange an auth code for a set of access tokens (returned as a new Auth struct).
// If ctx is nil, context.Background() will be used.
func getAuthTokens(ctx context.Context, a AuthConfig, authCode string) (*Auth, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	postData := strings.NewReader(url.Values{"client_id": {a.ClientID}, "redirect_uri": {a.RedirectURL}, "code": {authCode}, "grant_type": {"authorization_code"}}.Encode())

	req, err := http.NewRequestWithContext(ctx, "POST", a.TokenURL, postData)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := getHTTPClient()
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not POST to obtain auth tokens: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			logging.Warn().Err(err).Msg("Failed to close auth token response body")
		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read response body: %w", err)
	}

	var auth Auth
	if err := json.Unmarshal(body, &auth); err != nil {
		return nil, fmt.Errorf("could not unmarshal auth response: %w", err)
	}

	if auth.ExpiresAt == 0 {
		auth.ExpiresAt = time.Now().Unix() + auth.ExpiresIn
	}
	auth.AuthConfig = a

	if resp.StatusCode < 200 || resp.StatusCode >= 300 || auth.AccessToken == "" || auth.RefreshToken == "" {
		return nil, fmt.Errorf("authentication exchange failed (HTTP %d)", resp.StatusCode)
	}
	return &auth, nil
}

// newAuth performs initial authentication flow and saves tokens to disk. The headless
// parameter determines if we will try to auth directly in the terminal instead of
// doing it via embedded browser.
// If ctx is nil, context.Background() will be used.
func newAuth(ctx context.Context, config AuthConfig, path string, headless bool) (*Auth, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	// load the old account name
	old := Auth{}
	_ = old.FromFile(path) // Ignore error, we just want the account name if available

	config_err := config.applyDefaults()
	if config_err != nil {
		logging.Warn().Err(config_err).Msg("Failed to apply default auth config")
		return nil, config_err
	}
	var code string
	var err error

	if headless {
		code, err = getAuthCodeHeadless(config, old.Account)
		if err != nil {
			return nil, fmt.Errorf("failed to get auth code: %w", err)
		}
	} else {
		// in a build without CGO, this will be the same as above
		code, err = getAuthCode(config, old.Account)
		if err != nil {
			return nil, fmt.Errorf("failed to get auth code: %w", err)
		}
	}

	auth, err := getAuthTokens(ctx, config, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth tokens: %w", err)
	}

	user, err := GetUserWithContext(ctx, auth)
	if err != nil || strings.TrimSpace(user.UserPrincipalName) == "" {
		return nil, errors.New("could not confirm signed-in account")
	}
	auth.Account = user.UserPrincipalName
	if path != "" {
		if err := SaveAuthTokens(auth, path); err != nil {
			return nil, fmt.Errorf("persist login: %w", err)
		}
	}
	return auth, nil
}

// Reauthenticate always requests a fresh login without removing any fallback.
func Reauthenticate(ctx context.Context, config AuthConfig, cacheDir, instance string, headless bool) (*Auth, error) {
	account, err := resolveAccountFromRegistry(instance)
	if err != nil {
		return nil, err
	}
	return replaceLogin(cacheDir, account, func() (*Auth, error) { return newAuth(ctx, config, "", headless) })
}

func replaceLogin(cacheDir, expected string, signIn func() (*Auth, error)) (*Auth, error) {
	auth, err := signIn()
	if err != nil {
		return nil, err
	}
	if auth == nil || strings.TrimSpace(auth.Account) == "" || (expected != "" && !strings.EqualFold(expected, auth.Account)) {
		return nil, errors.New("signed-in account does not match mount")
	}
	if err := SaveAuthTokens(auth, GetAuthTokensPathByAccount(cacheDir, auth.Account)); err != nil {
		return nil, fmt.Errorf("persist account login: %w", err)
	}
	return auth, nil
}

// Authenticate performs authentication to Graph or load auth/refreshes it
// from an existing file. If headless is true, we will authenticate in the
// terminal.
// If ctx is nil, context.Background() will be used.
func Authenticate(ctx context.Context, config AuthConfig, path string, headless bool) (*Auth, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	auth := &Auth{}
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// no tokens found, gotta start oauth flow from beginning
		auth, err = newAuth(ctx, config, path, headless)
		if err != nil {
			return nil, fmt.Errorf("authentication failed: %w", err)
		}
	} else {
		// we already have tokens, no need to force a new auth flow
		if err := auth.FromFile(path); err != nil {
			return nil, fmt.Errorf("failed to load auth tokens: %w", err)
		}
		if err := auth.Refresh(ctx); err != nil {
			logging.Warn().Err(err).Msg("Failed to refresh auth tokens, continuing with existing tokens")
		}
	}
	return auth, nil
}

// A missing entry permits migration. An unreadable registry cannot safely
// select a fallback login for the mount.
func resolveAccountFromRegistry(instance string) (string, error) {
	registry, err := mountconfig.NewMountsRegistry("")
	if err != nil {
		return "", fmt.Errorf("load mount registry: %w", err)
	}
	account, _ := registry.GetAccount(unit.UnitNamePathUnescape(instance))
	return account, nil
}

// loadAndRefreshAuth loads auth tokens from a file path, refreshes them if needed,
// and returns the Auth object. Returns nil if loading fails.
func loadAndRefreshAuth(ctx context.Context, tokenPath string) *Auth {
	auth := &Auth{}
	if err := auth.FromFile(tokenPath); err != nil {
		logging.Warn().Err(err).Str("path", tokenPath).Msg("Failed to load auth tokens")
		return nil
	}

	logging.Info().Str("path", tokenPath).Str("account", auth.Account).
		Msg("Loaded auth tokens")

	if err := auth.Refresh(ctx); err != nil {
		logging.Warn().Err(err).Msg("Login renewal failed, preserving cached access")
	}
	return auth
}

// AuthenticateWithAccountStorage prefers a registered account over fallback
// locations and migrates an older matching login before refreshing it.
func AuthenticateWithAccountStorage(ctx context.Context, config AuthConfig, cacheDir, instance string, headless bool) (*Auth, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	logging.Debug().
		Str("cacheDir", cacheDir).
		Str("instance", instance).
		Bool("headless", headless).
		Msg("AuthenticateWithAccountStorage called")

	// Step 1: Resolve account email from the mount-account registry (if known)
	accountEmail, err := resolveAccountFromRegistry(instance)
	if err != nil {
		return nil, err
	}

	// Step 2: Use FindAuthTokens to locate existing tokens (handles migration automatically)
	tokenPath, err := FindAuthTokens(cacheDir, instance, accountEmail)
	if err != nil {
		return nil, err
	}

	// A fallback can outlive a registry entry. Resolve its identity before
	// renewal so an older refresh token never supersedes a rotated login.
	if accountEmail == "" && tokenPath != "" {
		if old, loadErr := LoadAuthTokens(tokenPath); loadErr == nil && old.Account != "" {
			tokenPath, err = FindAuthTokens(cacheDir, instance, old.Account)
			if err != nil {
				return nil, err
			}
		}
	}
	if tokenPath != "" {
		if auth := loadAndRefreshAuth(ctx, tokenPath); auth != nil {
			// Attempt cleanup of old deprecated token files
			if auth.Account != "" {
				if removed, _ := CleanupOldTokens(cacheDir, instance, auth.Account); len(removed) > 0 {
					logging.Info().Strs("cleaned", removed).Msg("Cleaned up deprecated token files during authentication")
				}
			}

			return auth, nil
		}
	}

	return Reauthenticate(ctx, config, cacheDir, instance, headless)
}
