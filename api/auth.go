package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/nexaa-cloud/nexaa-cli/config"
)

type OAuthResponse struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
}

func Login(username, password string) error {
	data := url.Values{}
	data.Set("username", username)
	data.Set("password", password)
	data.Set("grant_type", "password")
	data.Set("client_id", config.KEYCLOAK_CLIENT_ID)

	req, err := http.NewRequest(
		http.MethodPost,
		config.KEYCLOAK_URL+"/realms/"+config.KEYCLOAK_REALM+"/protocol/openid-connect/token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return err
	}

	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("invalid credentials: unauthorized")
		}

		return fmt.Errorf("something went wrong: %v", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	var oauthResp OAuthResponse
	if err := json.Unmarshal(body, &oauthResp); err != nil {
		return fmt.Errorf("failed to parse OAuth response: %v", err)
	}

	config.AccessToken = oauthResp.AccessToken
	config.RefreshToken = oauthResp.RefreshToken
	config.ExpiresAt = time.Now().Add(time.Duration(oauthResp.ExpiresIn) * time.Second).UnixMicro()

	if err := config.SaveConfig(); err != nil {
		return fmt.Errorf("failed to store config: %v", err)
	}

	return nil
}

func LoginApiKey(apiKey string) error {
	config.ApiKey = apiKey

	err := generateAccessToken()
	if err != nil {
		return fmt.Errorf("failed to generate access token: %v", err)
	}

	err = config.SaveApiConfig()
	if err != nil {
		return fmt.Errorf("failed to store API key config: %v", err)
	}

	return nil
}

func Logout() error {
	err := os.Remove(config.TOKEN_FILE)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove %s: %v", config.TOKEN_FILE, err)
	}

	config.AccessToken = ""
	config.RefreshToken = ""
	config.ApiKey = ""
	config.AuthMethod = ""
	config.ExpiresAt = 0

	return nil
}

func generateAccessToken() error {
	token, err := ApiKeyClient().AccessTokenCreate()
	if err != nil {
		return err
	}

	config.AccessToken = token
	config.ExpiresAt = time.Now().Add(time.Duration(5) * time.Minute).UnixMicro()

	return nil
}

func RefreshAKToken() error {
	if !config.IsTokenExpired() {
		return nil
	}

	if config.ApiKey == "" {
		if err := config.LoadApiConfig(); err != nil {
			return fmt.Errorf("failed to load config: %v", err)
		}
	}

	if config.ApiKey == "" {
		return fmt.Errorf("api key missing, please run 'nexaa login'")
	}

	fmt.Fprintln(os.Stderr, "Access token expired, refreshing token...")

	if err := generateAccessToken(); err != nil {
		return fmt.Errorf("failed to generate access token: %v", err)
	}

	if err := config.SaveApiConfig(); err != nil {
		return fmt.Errorf("failed to store new access token: %v", err)
	}

	return nil
}

// ValidateOAuthToken returns an error if the OAuth access token has expired.
// OAuth tokens are not refreshed automatically; the user must log in again.
func ValidateOAuthToken() error {
	if config.IsTokenExpired() {
		return fmt.Errorf("access token expired, please run 'nexaa login'")
	}

	return nil
}

func (client *Client) AccessTokenCreate() (string, error) {
	resp, err := accessTokenCreate(context.Background(), *client.client)
	if err != nil {
		return "", err
	}

	return resp.GetAccessTokenCreate(), nil
}
