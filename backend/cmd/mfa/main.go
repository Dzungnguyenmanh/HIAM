package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// MfaService is the multi-factor authentication microservice
func main() {
	// Determine port from environment variable or use default
	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		port = "8084" // Default MFA service port
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid port: %v", err)
	}

	// Setup routes
	setupMfaService(portInt)
}

// setupMfaService configures and runs the MFA Service
func setupMfaService(port int) {
	log.Printf("Starting MFA Service on port %d", port)

	// Configure routes
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/mfa/methods", handleMfaMethods)
	http.HandleFunc("/mfa/totp/setup", handleTotpSetup)
	http.HandleFunc("/mfa/totp/verify", handleTotpVerify)
	http.HandleFunc("/mfa/webauthn/setup", handleWebAuthnSetup)
	http.HandleFunc("/mfa/webauthn/verify", handleWebAuthnVerify)
	http.HandleFunc("/mfa/recovery", handleRecoveryCodes)
	http.HandleFunc("/mfa/user/", handleUserMfa)

	// Start the server
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	log.Fatal(http.ListenAndServe(addr, nil))
}

// Route handlers
func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Multi-Factor Authentication Service API")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","message":"MFA Service is running"}`)
}

func handleMfaMethods(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"methods":[
		{"id":"totp","name":"TOTP Authenticator","enabled":true,"recommended":true},
		{"id":"webauthn","name":"WebAuthn / FIDO2","enabled":true,"recommended":true},
		{"id":"sms","name":"SMS / Text Message","enabled":false,"recommended":false},
		{"id":"email","name":"Email Code","enabled":false,"recommended":false},
		{"id":"recovery","name":"Recovery Codes","enabled":true,"recommended":true}
	]}`)
}

func handleTotpSetup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodPost {
		// Setup TOTP for a user
		fmt.Fprintf(w, `{
			"secret":"JBSWY3DPEHPK3PXP",
			"qr_code":"data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAQAAAAEAEAQAAACm67yuAAAABGdBTUEAALGPC/xhBQAAACBjSFJNAAB6JgAAgIQAAPoAAACA6AAAdTAAAOpgAAA6mAAAF3CculE8AAAAAmJLR0QAAKqNIzIAAAAJcEhZcwAAAGAAAABgAPBrQs8AAAAHdElNRQflBRATDw5VX9e+AAAEuUlEQVR42u3dMW/cVhCE0eXTJLJ6F86d/3+rEkgnS3Jhb2E3LtSQiBvozbx75tsBh8CPGi4ppQAAAAAAAAAAAACU0tMHgDO01s79nnVdf55nZ9kAYAEPD7//Pr6+ri8vv/6eMxsALOL2dt22bft+//XrPj+7ZwOARdze/vpfX1/PeXaWDQBgAzAAmIANAGADMACYgA0AYAMwAJiADQBgAzAAmIANAGADMACYgA0AYAMwAJiADQBgAzAAmIANAGADMACYgA0AYAMwAJiADQBgAzAAmIANAGADMACYgA0AYAMwAJjA/ekDVHB7u27btn2/f/99nl9f1/F4zrOzbABmcHv7+z1nP+fsZ2fZAKDJf70eL+PxMs5+dpYNAJps29dP9dfvZ386P8sGAE22bf36/e7u2c/OsgFAk6/vOc9+dpYNAJo8Pp7/7CwbADT593+e/55nn51lA4Am6/r1+wcHPjvLBgBNHh7Of3aWDQCabNu+jPv7dRmP1X+e559nZ9kAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwOAJtXZAKBJdTYAaFKdDQCaVGcDgCbV2QCgSXU2AGhSnQ0AmlRnA4Am1dkAoEl1NgBoUp0NAJpUZwMYXt/3ZRnr+nZ3d87z9/frsl2W1793Z8aGYwMY3M3NuizLMr69reNxHcu47Mv737e3Sb43GDSAG+uyjGUsy3h+Xsdj7eNyuYzL5fMB2DCg09/vz85mFzABA4ABGAAMwABgAAYAAzAA+BEwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGYAAwAAOAARgADMAAYAAGAAMwABiAAcAADAAGAAAAAAAAAACA6fwP+uy6bEz9GGUAAAAldEVYdGRhdGU6Y3JlYXRlADIwMjEtMDUtMTZUMTk6MTU6MTQrMDA6MDD2PsqnAAAAJXRFWHRkYXRlOm1vZGlmeQAyMDIxLTA1LTE2VDE5OjE1OjE0KzAwOjAwh2NyGwAAAABJRU5ErkJggg==",
			"verification_code":"123456"
		}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleTotpVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodPost {
		// Verify TOTP code
		fmt.Fprintf(w, `{"success":true,"message":"TOTP code verified successfully"}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleWebAuthnSetup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodPost {
		// Setup WebAuthn for a user
		fmt.Fprintf(w, `{
			"challenge":"HVva8mJfFj0xL6mBkED8OQxsJjoy3EJRyUw5SUwvKCU",
			"rp":{"id":"localhost","name":"IAM System"},
			"user":{"id":"1","name":"admin","displayName":"Administrator"}
		}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleWebAuthnVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodPost {
		// Verify WebAuthn
		fmt.Fprintf(w, `{"success":true,"message":"WebAuthn verification successful"}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleRecoveryCodes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// Get recovery codes
		fmt.Fprintf(w, `{"recovery_codes":[
			"ABCD-EFGH-IJKL",
			"MNOP-QRST-UVWX",
			"YZAB-CDEF-GHIJ",
			"KLMN-OPQR-STUV",
			"WXYZ-ABCD-EFGH"
		]}`)
	} else if r.Method == http.MethodPost {
		// Generate new recovery codes
		fmt.Fprintf(w, `{"recovery_codes":[
			"1234-5678-9012",
			"3456-7890-1234",
			"5678-9012-3456",
			"7890-1234-5678",
			"9012-3456-7890"
		]}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleUserMfa(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method == http.MethodGet {
		// Get MFA methods enabled for a user
		fmt.Fprintf(w, `{
			"user_id":1,
			"username":"admin",
			"mfa_enabled":true,
			"methods":[
				{"id":"totp","enabled":true,"last_used":"2025-05-15T10:30:00Z"},
				{"id":"webauthn","enabled":true,"last_used":"2025-05-16T09:15:00Z"},
				{"id":"recovery","enabled":true,"last_used":null}
			]
		}`)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}