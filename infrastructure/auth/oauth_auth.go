package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"github.com/user-management/domain/entity"
)

// OAuthProvider represents an OAuth provider configuration
type OAuthProvider struct {
	Name          string
	ClientID      string
	ClientSecret  string
	AuthURL       string
	TokenURL      string
	ProfileURL    string
	RedirectURL   string
	Scopes        []string
}

// OAuthAuth handles OAuth authentication
type OAuthAuth struct {
	providers map[string]*OAuthProvider
}

// OAuthUserInfo contains user information returned from OAuth providers
type OAuthUserInfo struct {
	ID        string
	Email     string
	Name      string
	FirstName string
	LastName  string
	Picture   string
	Provider  string
}

// NewOAuthAuth creates a new OAuthAuth instance
func NewOAuthAuth(redirectBaseURL string) *OAuthAuth {
	providers := make(map[string]*OAuthProvider)
	
	// Configure Google OAuth
	googleClientID := os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	if googleClientID != "" && googleClientSecret != "" {
		providers["google"] = &OAuthProvider{
			Name:          "google",
			ClientID:      googleClientID,
			ClientSecret:  googleClientSecret,
			AuthURL:       "https://accounts.google.com/o/oauth2/auth",
			TokenURL:      "https://oauth2.googleapis.com/token",
			ProfileURL:    "https://www.googleapis.com/oauth2/v3/userinfo",
			RedirectURL:   fmt.Sprintf("%s/api/auth/oauth/google/callback", redirectBaseURL),
			Scopes:        []string{"profile", "email"},
		}
	}
	
	// Configure Facebook OAuth
	facebookClientID := os.Getenv("FACEBOOK_CLIENT_ID")
	facebookClientSecret := os.Getenv("FACEBOOK_CLIENT_SECRET")
	if facebookClientID != "" && facebookClientSecret != "" {
		providers["facebook"] = &OAuthProvider{
			Name:          "facebook",
			ClientID:      facebookClientID,
			ClientSecret:  facebookClientSecret,
			AuthURL:       "https://www.facebook.com/v12.0/dialog/oauth",
			TokenURL:      "https://graph.facebook.com/v12.0/oauth/access_token",
			ProfileURL:    "https://graph.facebook.com/v12.0/me?fields=id,name,email,first_name,last_name,picture",
			RedirectURL:   fmt.Sprintf("%s/api/auth/oauth/facebook/callback", redirectBaseURL),
			Scopes:        []string{"email", "public_profile"},
		}
	}
	
	return &OAuthAuth{
		providers: providers,
	}
}

// GetAuthorizationURL generates the OAuth authorization URL
func (o *OAuthAuth) GetAuthorizationURL(provider string, state string) (string, error) {
	p, exists := o.providers[provider]
	if !exists {
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}
	
	authURL := fmt.Sprintf("%s?client_id=%s&redirect_uri=%s&response_type=code&state=%s&scope=%s",
		p.AuthURL, p.ClientID, p.RedirectURL, state, joinScopes(p.Scopes))
	
	return authURL, nil
}

// ExchangeCodeForToken exchanges an authorization code for an access token
func (o *OAuthAuth) ExchangeCodeForToken(provider string, code string) (string, error) {
	p, exists := o.providers[provider]
	if !exists {
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}
	
	// Create token request
	tokenURL := fmt.Sprintf("%s?client_id=%s&client_secret=%s&code=%s&redirect_uri=%s&grant_type=authorization_code",
		p.TokenURL, p.ClientID, p.ClientSecret, code, p.RedirectURL)
	
	resp, err := http.Post(tokenURL, "application/x-www-form-urlencoded", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}
	
	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return "", err
	}
	
	if tokenResponse.AccessToken == "" {
		return "", errors.New("failed to get access token")
	}
	
	return tokenResponse.AccessToken, nil
}

// GetUserInfo fetches the user's profile information from the OAuth provider
func (o *OAuthAuth) GetUserInfo(provider string, accessToken string) (*OAuthUserInfo, error) {
	p, exists := o.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
	
	// Create profile request
	req, err := http.NewRequest("GET", p.ProfileURL, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Add("Authorization", "Bearer "+accessToken)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var userInfo OAuthUserInfo
	userInfo.Provider = provider
	
	if provider == "google" {
		var googleUser struct {
			Sub       string `json:"sub"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			GivenName string `json:"given_name"`
			FamilyName string `json:"family_name"`
			Picture   string `json:"picture"`
		}
		
		if err := json.Unmarshal(body, &googleUser); err != nil {
			return nil, err
		}
		
		userInfo.ID = googleUser.Sub
		userInfo.Email = googleUser.Email
		userInfo.Name = googleUser.Name
		userInfo.FirstName = googleUser.GivenName
		userInfo.LastName = googleUser.FamilyName
		userInfo.Picture = googleUser.Picture
	} else if provider == "facebook" {
		var facebookUser struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Picture   struct {
				Data struct {
					URL string `json:"url"`
				} `json:"data"`
			} `json:"picture"`
		}
		
		if err := json.Unmarshal(body, &facebookUser); err != nil {
			return nil, err
		}
		
		userInfo.ID = facebookUser.ID
		userInfo.Email = facebookUser.Email
		userInfo.Name = facebookUser.Name
		userInfo.FirstName = facebookUser.FirstName
		userInfo.LastName = facebookUser.LastName
		userInfo.Picture = facebookUser.Picture.Data.URL
	}
	
	if userInfo.Email == "" {
		return nil, errors.New("could not get email from OAuth provider")
	}
	
	return &userInfo, nil
}

// HandleOAuthLogin processes OAuth login and creates or updates user in database
func (o *OAuthAuth) HandleOAuthLogin(provider string, code string, jwtAuth *JWTAuth, findUser func(email string) (*entity.User, error), createOrUpdateUser func(userInfo *OAuthUserInfo) (*entity.User, error)) (map[string]string, error) {
	// Exchange code for token
	accessToken, err := o.ExchangeCodeForToken(provider, code)
	if err != nil {
		return nil, err
	}
	
	// Get user info from provider
	userInfo, err := o.GetUserInfo(provider, accessToken)
	if err != nil {
		return nil, err
	}
	
	// Find existing user or create a new one
	user, err := createOrUpdateUser(userInfo)
	if err != nil {
		return nil, err
	}
	
	// Generate JWT tokens
	tokens, err := jwtAuth.GenerateTokens(user)
	if err != nil {
		return nil, err
	}
	
	return tokens, nil
}

// Helper function to join scopes
func joinScopes(scopes []string) string {
	result := ""
	for i, scope := range scopes {
		if i > 0 {
			result += " "
		}
		result += scope
	}
	return result
}