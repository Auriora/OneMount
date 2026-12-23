package graph

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	mountconfig "github.com/auriora/onemount/internal/config"
	"github.com/coreos/go-systemd/v22/unit"
	"github.com/stretchr/testify/require"
)

func TestUT_ReleaseAuthRedirect(t *testing.T) {
	code, err := parseAuthCode("https://fixture.invalid/return?code=part%2Btwo%2Fthree%3D%26end&state=x")
	require.NoError(t, err)
	require.Equal(t, "part+two/three=&end", code)
	for _, s := range []string{"?notcode=x", "?code=x&code=y", "?code=%ZZ", "?error=denied&code=x"} {
		_, err := parseAuthCode("https://fixture.invalid/" + s)
		require.Error(t, err)
	}
}

func TestUT_ReleaseAuthRotation(t *testing.T) {
	dir := t.TempDir()
	const identity = "one@example.invalid"
	const value = "a+b/c=&tail"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() != nil || r.PostForm.Get("redirect_uri") != "https://fixture.invalid/?a=x&b=y" {
			w.WriteHeader(400)
			return
		}
		switch r.PostForm.Get("grant_type") {
		case "authorization_code":
			if r.PostForm.Get("code") != value {
				w.WriteHeader(400)
				return
			}
			fmt.Fprint(w, `{"access_token":"initial","refresh_token":"a+b/c=&tail","expires_in":3600}`)
		case "refresh_token":
			if r.PostForm.Get("refresh_token") != value {
				w.WriteHeader(400)
				return
			}
			fmt.Fprint(w, `{"access_token":"next","refresh_token":"rotated","expires_in":3600}`)
		default:
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	cfg := AuthConfig{ClientID: "local", TokenURL: server.URL, RedirectURL: "https://fixture.invalid/?a=x&b=y"}
	auth, err := getAuthTokens(context.Background(), cfg, value)
	require.NoError(t, err)
	auth.Account = identity
	auth.ExpiresAt = 1
	old := GetAuthTokensPath(dir, "instance")
	require.NoError(t, auth.ToFile(old))
	path, err := FindAuthTokens(dir, "instance", identity)
	require.NoError(t, err)
	loaded, err := LoadAuthTokens(path)
	require.NoError(t, err)
	require.Equal(t, path, loaded.Path)
	require.NoError(t, loaded.Refresh(context.Background()))
	next, err := LoadAuthTokens(path)
	require.NoError(t, err)
	require.Equal(t, "rotated", next.RefreshToken)
	require.Greater(t, next.ExpiresAt, time.Now().Unix())
	backup, err := LoadAuthTokens(old)
	require.NoError(t, err)
	require.Equal(t, "initial", backup.AccessToken)
}

func TestUT_ReleaseAuthSelection(t *testing.T) {
	dir := t.TempDir()
	old := GetAuthTokensPath(dir, "instance")
	a := Auth{Account: "one@example.invalid", AccessToken: "fixture"}
	require.NoError(t, a.ToFile(old))
	_, err := FindAuthTokens(dir, "instance", "two@example.invalid")
	require.Error(t, err)
	require.NoFileExists(t, GetAuthTokensPathByAccount(dir, "two@example.invalid"))
	path := filepath.Join(dir, "login")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0600))
	require.NoError(t, os.Chmod(path, 0644))
	require.NoError(t, a.ToFile(path))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestUT_ReleaseAuthCancelled(t *testing.T) {
	dir := t.TempDir()
	original := Auth{Account: "one@example.invalid", AccessToken: "original", RefreshToken: "mock", ExpiresAt: time.Now().Add(time.Hour).Unix()}
	paths := []string{GetAuthTokensPath(dir, "instance"), GetAuthTokensPathFromCacheDir(dir), GetAuthTokensPathByAccount(dir, original.Account)}
	for _, path := range paths {
		require.NoError(t, original.ToFile(path))
	}
	_, err := replaceLogin(dir, original.Account, func() (*Auth, error) { return nil, context.Canceled })
	require.ErrorIs(t, err, context.Canceled)
	_, err = replaceLogin(dir, original.Account, func() (*Auth, error) { return &Auth{Account: "two@example.invalid", AccessToken: "other"}, nil })
	require.Error(t, err)
	for _, path := range paths {
		a, err := LoadAuthTokens(path)
		require.NoError(t, err)
		require.Equal(t, "original", a.AccessToken)
	}
	require.NoFileExists(t, GetAuthTokensPathByAccount(dir, "two@example.invalid"))
}

func TestUT_ReleaseAuthRegistry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	registry, err := mountconfig.NewMountsRegistry(filepath.Join(dir, "onemount"))
	require.NoError(t, err)
	for _, account := range []string{"one", "two"} {
		mount := "/mnt/" + account
		identity := account + "@example.invalid"
		require.NoError(t, registry.SetMount(mount, identity, ""))
		path := GetAuthTokensPathByAccount(dir, identity)
		require.NoError(t, (&Auth{Account: identity, AccessToken: "fixture", ExpiresAt: time.Now().Add(time.Hour).Unix()}).ToFile(path))
	}
	for _, account := range []string{"one", "two"} {
		instance := unit.UnitNamePathEscape("/mnt/" + account)
		identity, err := GetAccountName(dir, instance)
		require.NoError(t, err)
		require.Equal(t, account+"@example.invalid", identity)
		auth, err := AuthenticateWithAccountStorage(context.Background(), AuthConfig{}, dir, instance, true)
		require.NoError(t, err)
		require.Equal(t, identity, auth.Account)
	}
}

func TestUT_ReleaseAuthUnregisteredFallback(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	const identity = "fixture@example.invalid"
	current := GetAuthTokensPathByAccount(dir, identity)
	for path, token := range map[string]string{GetAuthTokensPath(dir, "test"): "old", current: "current"} {
		require.NoError(t, (&Auth{Account: identity, AccessToken: token, ExpiresAt: time.Now().Add(time.Hour).Unix()}).ToFile(path))
	}
	auth, err := AuthenticateWithAccountStorage(context.Background(), AuthConfig{}, dir, "test", true)
	require.NoError(t, err)
	require.Equal(t, "current", auth.AccessToken)
	require.Equal(t, current, auth.Path)
}

func TestUT_ReleaseAuthBrokenRegistry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	registry := filepath.Join(dir, "onemount", "mounts.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(registry), 0700))
	legacy := GetAuthTokensPath(dir, "test")
	require.NoError(t, (&Auth{Account: "other@example.invalid", AccessToken: "fixture", ExpiresAt: time.Now().Add(time.Hour).Unix()}).ToFile(legacy))
	for _, broken := range []string{"{", "null", `{"mounts":{"/test":null}}`} {
		require.NoError(t, os.WriteFile(registry, []byte(broken), 0600))
		_, err := GetAccountName(dir, "test")
		require.Error(t, err)
		_, err = AuthenticateWithAccountStorage(context.Background(), AuthConfig{}, dir, "test", true)
		require.Error(t, err)
		_, err = Reauthenticate(context.Background(), AuthConfig{}, dir, "test", true)
		require.Error(t, err)
		got, err := os.ReadFile(registry)
		require.NoError(t, err)
		require.Equal(t, broken, string(got))
	}
}
