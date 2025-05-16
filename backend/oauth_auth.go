package auth

import (
        "context"
        "encoding/json"
        "errors"
        "fmt"
        "io"
        "net/http"
        "net/url"
        "strings"
        "time"

        "github.com/user-management/domain/entity"
)

// OAuthProviderConfig holds configuration for an OAuth provider
type OAuthProviderConfig struct {
        Name            string            // Provider name (e.g., "google", "github", "facebook")
        ClientID        string            // OAuth client ID
        ClientSecret    string            // OAuth client secret
        AuthorizeURL    string            // Authorization endpoint URL
        TokenURL        string            // Token endpoint URL
        UserInfoURL     string            // UserInfo endpoint URL
        Scopes          []string          // OAuth scopes to request
        RedirectURL     string            // Redirect URL after authentication
        UserIDKey       string            // JSON key for user ID in UserInfo response
        EmailKey        string            // JSON key for email in UserInfo response
        UsernameKey     string            // JSON key for username in UserInfo response
        FirstNameKey    string            // JSON key for first name in UserInfo response
        LastNameKey     string            // JSON key for last name in UserInfo response
        FullNameKey     string            // JSON key for full name in UserInfo response
        AttributeMapping map[string]string // Custom attribute mapping
}

// OAuthConfig holds OAuth configuration
type OAuthConfig struct {
        Providers map[string]OAuthProviderConfig // Map of provider configurations
        StateSecret string                        // Secret for state parameter encryption
        StateExpiration time.Duration             // Expiration time for state parameter
}

// DefaultOAuthConfig returns a default OAuth configuration
func DefaultOAuthConfig() OAuthConfig {
        return OAuthConfig{
                Providers: map[string]OAuthProviderConfig{
                        "google": {
                                Name:         "google",
                                AuthorizeURL: "https://accounts.google.com/o/oauth2/auth",
                                TokenURL:     "https://oauth2.googleapis.com/token",
                                UserInfoURL:  "https://www.googleapis.com/oauth2/v3/userinfo",
                                Scopes:       []string{"openid", "profile", "email"},
                                UserIDKey:    "sub",
                                EmailKey:     "email",
                                UsernameKey:  "email",
                                FullNameKey:  "name",
                                FirstNameKey: "given_name",
                                LastNameKey:  "family_name",
                        },
                        "github": {
                                Name:         "github",
                                AuthorizeURL: "https://github.com/login/oauth/authorize",
                                TokenURL:     "https://github.com/login/oauth/access_token",
                                UserInfoURL:  "https://api.github.com/user",
                                Scopes:       []string{"read:user", "user:email"},
                                UserIDKey:    "id",
                                EmailKey:     "email",
                                UsernameKey:  "login",
                                FullNameKey:  "name",
                        },
                },
                StateSecret:     "change-me-in-production",
                StateExpiration: 10 * time.Minute,
        }
}

// OAuthAuth implements OAuth authentication
type OAuthAuth struct {
        config OAuthConfig
        httpClient *http.Client
}

// NewOAuthAuth creates a new OAuth authenticator
func NewOAuthAuth(config OAuthConfig) *OAuthAuth {
        return &OAuthAuth{
                config: config,
                httpClient: &http.Client{
                        Timeout: 10 * time.Second,
                },
        }
}

// GenerateAuthURL generates an OAuth authorization URL
func (a *OAuthAuth) GenerateAuthURL(providerName, state string) (string, error) {
        provider, ok := a.config.Providers[providerName]
        if !ok {
                return "", fmt.Errorf("unknown OAuth provider: %s", providerName)
        }
        
        // Build the authorization URL
        authURL, err := url.Parse(provider.AuthorizeURL)
        if err != nil {
                return "", fmt.Errorf("invalid authorize URL: %w", err)
        }
        
        q := authURL.Query()
        q.Set("response_type", "code")
        q.Set("client_id", provider.ClientID)
        q.Set("redirect_uri", provider.RedirectURL)
        q.Set("scope", strings.Join(provider.Scopes, " "))
        q.Set("state", state)
        
        // For OpenID Connect
        if contains(provider.Scopes, "openid") {
                q.Set("nonce", fmt.Sprintf("n-%d", time.Now().UnixNano()))
        }
        
        authURL.RawQuery = q.Encode()
        
        return authURL.String(), nil
}

// ExchangeCodeForToken exchanges an authorization code for an access token
func (a *OAuthAuth) ExchangeCodeForToken(ctx context.Context, providerName, code string) (string, error) {
        provider, ok := a.config.Providers[providerName]
        if !ok {
                return "", fmt.Errorf("unknown OAuth provider: %s", providerName)
        }
        
        // Build the token request
        data := url.Values{}
        data.Set("grant_type", "authorization_code")
        data.Set("code", code)
        data.Set("client_id", provider.ClientID)
        data.Set("client_secret", provider.ClientSecret)
        data.Set("redirect_uri", provider.RedirectURL)
        
        // Make the token request
        req, err := http.NewRequestWithContext(ctx, "POST", provider.TokenURL, strings.NewReader(data.Encode()))
        if err != nil {
                return "", fmt.Errorf("failed to create token request: %w", err)
        }
        
        req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
        req.Header.Set("Accept", "application/json")
        
        resp, err := a.httpClient.Do(req)
        if err != nil {
                return "", fmt.Errorf("token request failed: %w", err)
        }
        defer resp.Body.Close()
        
        if resp.StatusCode != http.StatusOK {
                return "", fmt.Errorf("token request returned status: %s", resp.Status)
        }
        
        body, err := io.ReadAll(resp.Body)
        if err != nil {
                return "", fmt.Errorf("failed to read token response: %w", err)
        }
        
        // Parse the token response
        var tokenResponse struct {
                AccessToken string `json:"access_token"`
                TokenType   string `json:"token_type"`
                ExpiresIn   int    `json:"expires_in"`
                IDToken     string `json:"id_token"`
                Error       string `json:"error"`
        }
        
        if err := json.Unmarshal(body, &tokenResponse); err != nil {
                // Some providers (like GitHub) might return URL-encoded response
                values, parseErr := url.ParseQuery(string(body))
                if parseErr != nil {
                        return "", fmt.Errorf("failed to parse token response: %w", err)
                }
                tokenResponse.AccessToken = values.Get("access_token")
                tokenResponse.TokenType = values.Get("token_type")
                if expires := values.Get("expires_in"); expires != "" {
                        tokenResponse.ExpiresIn = parseInt(expires, 0)
                }
                tokenResponse.Error = values.Get("error")
        }
        
        if tokenResponse.Error != "" {
                return "", fmt.Errorf("token error: %s", tokenResponse.Error)
        }
        
        if tokenResponse.AccessToken == "" {
                return "", errors.New("no access token in response")
        }
        
        return tokenResponse.AccessToken, nil
}

// GetUserInfo gets user information using an access token
func (a *OAuthAuth) GetUserInfo(ctx context.Context, providerName, accessToken string) (*entity.User, error) {
        provider, ok := a.config.Providers[providerName]
        if !ok {
                return nil, fmt.Errorf("unknown OAuth provider: %s", providerName)
        }
        
        // Make the user info request
        req, err := http.NewRequestWithContext(ctx, "GET", provider.UserInfoURL, nil)
        if err != nil {
                return nil, fmt.Errorf("failed to create user info request: %w", err)
        }
        
        req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
        req.Header.Set("Accept", "application/json")
        
        resp, err := a.httpClient.Do(req)
        if err != nil {
                return nil, fmt.Errorf("user info request failed: %w", err)
        }
        defer resp.Body.Close()
        
        if resp.StatusCode != http.StatusOK {
                return nil, fmt.Errorf("user info request returned status: %s", resp.Status)
        }
        
        body, err := io.ReadAll(resp.Body)
        if err != nil {
                return nil, fmt.Errorf("failed to read user info response: %w", err)
        }
        
        // Parse the user info as a generic JSON map
        var userInfo map[string]interface{}
        if err := json.Unmarshal(body, &userInfo); err != nil {
                return nil, fmt.Errorf("failed to parse user info: %w", err)
        }
        
        // Extract user information based on the provider configuration
        userID := extractString(userInfo, provider.UserIDKey)
        if userID == "" {
                return nil, errors.New("user ID not found in response")
        }
        
        email := extractString(userInfo, provider.EmailKey)
        
        // For GitHub, email might not be in the profile (if private)
        // In a real implementation, you'd make another request to get emails
        if email == "" && providerName == "github" {
                // This is a placeholder for the actual implementation
                // email, err = fetchGitHubEmail(ctx, accessToken)
                // if err != nil {
                //     return nil, fmt.Errorf("failed to fetch GitHub email: %w", err)
                // }
        }
        
        if email == "" {
                return nil, errors.New("email not found in response")
        }
        
        username := extractString(userInfo, provider.UsernameKey)
        if username == "" {
                username = email
        }
        
        firstName := extractString(userInfo, provider.FirstNameKey)
        lastName := extractString(userInfo, provider.LastNameKey)
        fullName := extractString(userInfo, provider.FullNameKey)
        
        // If we have a full name but not first/last, try to split it
        if fullName != "" && (firstName == "" || lastName == "") {
                nameParts := strings.Split(fullName, " ")
                if len(nameParts) > 0 && firstName == "" {
                        firstName = nameParts[0]
                }
                if len(nameParts) > 1 && lastName == "" {
                        lastName = strings.Join(nameParts[1:], " ")
                }
        }
        
        // Create user entity
        externalID := userID
        user := &entity.User{
                Username:   username,
                Email:      email,
                FirstName:  firstName,
                LastName:   lastName,
                FullName:   fullName,
                Provider:   providerName,
                ExternalID: &externalID,
                IsActive:   true,
        }
        
        return user, nil
}

// extractString safely extracts a string value from a map
func extractString(data map[string]interface{}, key string) string {
        if key == "" {
                return ""
        }
        
        value, ok := data[key]
        if !ok {
                return ""
        }
        
        str, ok := value.(string)
        if !ok {
                // Try to convert numbers to strings
                switch v := value.(type) {
                case float64:
                        return fmt.Sprintf("%.0f", v)
                case int:
                        return fmt.Sprintf("%d", v)
                default:
                        return ""
                }
        }
        
        return str
}

// parseInt parses a string to an int with a default value
func parseInt(s string, defaultValue int) int {
        if s == "" {
                return defaultValue
        }
        
        var result int
        i, err := fmt.Sscanf(s, "%d", &result)
        if err != nil || i != 1 {
                return defaultValue
        }
        
        return result
}