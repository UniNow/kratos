// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oidc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/ory/kratos/selfservice/strategy/oidc"
)

func TestConfigurationResourceOptions(t *testing.T) {
	var tokenRequest url.Values
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		tokenRequest = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at","token_type":"bearer"}`))
	}))
	t.Cleanup(ts.Close)

	c := &oauth2.Config{
		ClientID:    "client",
		RedirectURL: "https://ory.sh/callback",
		Endpoint:    oauth2.Endpoint{AuthURL: ts.URL + "/auth", TokenURL: ts.URL + "/token"},
	}

	t.Run("case=not configured", func(t *testing.T) {
		opts := oidc.Configuration{}.ResourceOptions()
		assert.Empty(t, opts)

		authURL, err := url.Parse(c.AuthCodeURL("state", opts...))
		require.NoError(t, err)
		assert.False(t, authURL.Query().Has("resource"))

		_, err = c.Exchange(context.Background(), "code", opts...)
		require.NoError(t, err)
		assert.False(t, tokenRequest.Has("resource"))
	})

	t.Run("case=configured", func(t *testing.T) {
		// PKCE and the resource indicator are sent together.
		verifier := oauth2.GenerateVerifier()
		opts := oidc.Configuration{Resource: "my-resource-server"}.ResourceOptions()

		authURL, err := url.Parse(c.AuthCodeURL("state", append([]oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}, opts...)...))
		require.NoError(t, err)
		assert.Equal(t, "my-resource-server", authURL.Query().Get("resource"))
		assert.NotEmpty(t, authURL.Query().Get("code_challenge"))

		_, err = c.Exchange(context.Background(), "code", append([]oauth2.AuthCodeOption{oauth2.VerifierOption(verifier)}, opts...)...)
		require.NoError(t, err)
		assert.Equal(t, "my-resource-server", tokenRequest.Get("resource"))
		assert.Equal(t, verifier, tokenRequest.Get("code_verifier"))
		assert.Equal(t, "authorization_code", tokenRequest.Get("grant_type"))
	})
}
