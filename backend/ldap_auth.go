package auth

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"

	ldapv3 "github.com/go-ldap/ldap/v3"
	"github.com/user-management/domain/entity"
)

// LDAPConfig holds LDAP connection configuration
type LDAPConfig struct {
	URL           string
	BaseDN        string
	BindDN        string
	BindPassword  string
	UserFilter    string
	GroupFilter   string
	Attributes    []string
	TLSEnabled    bool
	TLSConfig     *tls.Config
	GroupBaseDN   string
	DefaultRoleDN string
	AdminRoleDN   string
}

// LDAPAuth implements LDAP authentication
type LDAPAuth struct {
	config LDAPConfig
}

// NewLDAPAuth creates a new LDAP authenticator
func NewLDAPAuth(config LDAPConfig) *LDAPAuth {
	// Set default attributes if not provided
	if len(config.Attributes) == 0 {
		config.Attributes = []string{"dn", "cn", "givenName", "sn", "mail", "uid", "objectClass"}
	}
	
	// Set default filter if not provided
	if config.UserFilter == "" {
		config.UserFilter = "(&(objectClass=inetOrgPerson)(uid=%s))"
	}
	
	return &LDAPAuth{
		config: config,
	}
}

// Connect establishes a connection to the LDAP server
func (a *LDAPAuth) Connect() (*ldapv3.Conn, error) {
	// Connect to the LDAP server
	l, err := ldapv3.DialURL(a.config.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LDAP server: %w", err)
	}
	
	// Apply TLS if enabled
	if a.config.TLSEnabled {
		err = l.StartTLS(a.config.TLSConfig)
		if err != nil {
			l.Close()
			return nil, fmt.Errorf("failed to start TLS: %w", err)
		}
	}
	
	return l, nil
}

// Authenticate authenticates a user with LDAP
func (a *LDAPAuth) Authenticate(ctx context.Context, username, password string) (*entity.User, error) {
	// Connect to LDAP server
	l, err := a.Connect()
	if err != nil {
		return nil, err
	}
	defer l.Close()
	
	// Bind as the service account to search for the user
	if err := l.Bind(a.config.BindDN, a.config.BindPassword); err != nil {
		return nil, fmt.Errorf("service account bind failed: %w", err)
	}
	
	// Search for the user
	filter := fmt.Sprintf(a.config.UserFilter, ldapv3.EscapeFilter(username))
	searchRequest := ldapv3.NewSearchRequest(
		a.config.BaseDN,
		ldapv3.ScopeWholeSubtree, 
		ldapv3.NeverDerefAliases, 
		0, 0, false,
		filter,
		a.config.Attributes,
		nil,
	)
	
	result, err := l.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("LDAP search failed: %w", err)
	}
	
	if len(result.Entries) == 0 {
		return nil, errors.New("user not found")
	}
	
	if len(result.Entries) > 1 {
		return nil, errors.New("too many entries returned")
	}
	
	entry := result.Entries[0]
	userDN := entry.DN
	
	// Bind as the user to verify credentials
	if err := l.Bind(userDN, password); err != nil {
		return nil, errors.New("invalid credentials")
	}
	
	// Bind back as the service account to fetch additional information
	if err := l.Bind(a.config.BindDN, a.config.BindPassword); err != nil {
		return nil, fmt.Errorf("failed to rebind as service account: %w", err)
	}
	
	// Create user entity
	user := &entity.User{
		Username:     username,
		Email:        entry.GetAttributeValue("mail"),
		FirstName:    entry.GetAttributeValue("givenName"),
		LastName:     entry.GetAttributeValue("sn"),
		Provider:     "ldap",
		IsActive:     true,
		ExternalID:   &userDN,
	}
	
	// Get user's full name if available
	if fullName := entry.GetAttributeValue("cn"); fullName != "" {
		user.FullName = fullName
	} else {
		user.FullName = user.GetFullName()
	}
	
	// Get user's group memberships if group filter is configured
	if a.config.GroupFilter != "" && a.config.GroupBaseDN != "" {
		groups, err := a.getUserGroups(l, userDN)
		if err != nil {
			// Non-critical error, we can continue with authentication
			// But log the error in a real application
		}
		
		// Store groups in user.ExternalData or process them as needed
		if len(groups) > 0 {
			// In a real application, map these groups to roles
		}
	}
	
	return user, nil
}

// getUserGroups retrieves the groups a user belongs to
func (a *LDAPAuth) getUserGroups(l *ldapv3.Conn, userDN string) ([]string, error) {
	filter := fmt.Sprintf(a.config.GroupFilter, ldapv3.EscapeFilter(userDN))
	searchRequest := ldapv3.NewSearchRequest(
		a.config.GroupBaseDN,
		ldapv3.ScopeWholeSubtree,
		ldapv3.NeverDerefAliases,
		0, 0, false,
		filter,
		[]string{"dn", "cn"},
		nil,
	)
	
	result, err := l.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("LDAP group search failed: %w", err)
	}
	
	groups := make([]string, 0, len(result.Entries))
	for _, entry := range result.Entries {
		groups = append(groups, entry.GetAttributeValue("cn"))
	}
	
	return groups, nil
}

// IsAdmin checks if a user is an admin based on LDAP group membership
func (a *LDAPAuth) IsAdmin(ctx context.Context, userDN string) (bool, error) {
	if a.config.AdminRoleDN == "" {
		return false, errors.New("admin role DN not configured")
	}
	
	l, err := a.Connect()
	if err != nil {
		return false, err
	}
	defer l.Close()
	
	// Bind as the service account
	if err := l.Bind(a.config.BindDN, a.config.BindPassword); err != nil {
		return false, fmt.Errorf("service account bind failed: %w", err)
	}
	
	// Check if user is a member of the admin group
	filter := fmt.Sprintf("(&(objectClass=groupOfNames)(member=%s))", ldapv3.EscapeFilter(userDN))
	searchRequest := ldapv3.NewSearchRequest(
		a.config.AdminRoleDN,
		ldapv3.ScopeWholeSubtree,
		ldapv3.NeverDerefAliases,
		0, 0, false,
		filter,
		[]string{"dn"},
		nil,
	)
	
	result, err := l.Search(searchRequest)
	if err != nil {
		return false, fmt.Errorf("LDAP admin check failed: %w", err)
	}
	
	return len(result.Entries) > 0, nil
}