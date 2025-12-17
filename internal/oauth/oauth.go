package oauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"net"
	"time"

	"golang.org/x/oauth2"
)

// BrowserAuthFlow performs OAuth2 authorization code flow using the system browser.
// It starts an HTTPS server on localhost to receive the callback, opens the browser
// to the authorization URL, and exchanges the received code for an access token.
//
// Parameters:
//   - ctx: Context for cancellation
//   - conf: OAuth2 configuration with client ID, secret, scopes, and endpoints
//   - port: Port number for the callback server
//   - certFile: Path to TLS certificate file (empty string to auto-generate)
//   - keyFile: Path to TLS key file (empty string to auto-generate)
//
// Returns the OAuth2 token or an error if the flow fails.
func BrowserAuthFlow(ctx context.Context, conf *oauth2.Config, port int, certFile, keyFile string) (*oauth2.Token, error) {
	// Validate port
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
	}

	// Load or generate TLS certificate
	var tlsCert tls.Certificate
	var err error

	if certFile != "" && keyFile != "" {
		// Load custom certificate from files
		log.Printf("Loading TLS certificate from %s and %s", certFile, keyFile)
		tlsCert, err = tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load TLS certificate: %w", err)
		}
	} else {
		// Generate self-signed certificate
		log.Println("Generating self-signed TLS certificate for localhost")
		tlsCert, err = generateSelfSignedCert()
		if err != nil {
			return nil, fmt.Errorf("failed to generate self-signed certificate: %w", err)
		}
	}

	// Set redirect URL
	// Use 127.0.0.1 instead of localhost for better compatibility with some OAuth providers
	conf.RedirectURL = fmt.Sprintf("https://127.0.0.1:%d/callback", port)
	log.Printf("Using redirect URL: %s", conf.RedirectURL)

	// Generate random state token for CSRF protection
	stateToken, err := generateStateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate state token: %w", err)
	}

	// Create channels for communication between server and main goroutine
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)
	doneChan := make(chan struct{})

	// Start HTTPS callback server
	srv, err := startCallbackServer(port, stateToken, tlsCert, codeChan, errChan, doneChan)
	if err != nil {
		return nil, fmt.Errorf("failed to start callback server: %w", err)
	}
	defer shutdownServer(srv)

	// Build authorization URL
	authURL := conf.AuthCodeURL(stateToken, oauth2.AccessTypeOnline)
	log.Printf("Authorization URL: %s", authURL)

	// Open browser to authorization URL
	log.Println("Opening browser for Spotify authorization...")
	log.Printf("If the browser doesn't open automatically, visit: %s", authURL)
	if err := openBrowser(authURL); err != nil {
		log.Printf("Warning: Failed to open browser automatically: %v", err)
		log.Printf("Please manually open this URL in your browser: %s", authURL)
	}

	// Wait for callback with timeout
	log.Println("Waiting for authorization callback...")
	var code string
	select {
	case code = <-codeChan:
		// Successfully received authorization code
		log.Println("Authorization code received")
	case err := <-errChan:
		// Error during callback handling
		return nil, fmt.Errorf("callback error: %w", err)
	case <-time.After(5 * time.Minute):
		// Timeout
		return nil, fmt.Errorf("authorization timeout: no response received within 5 minutes")
	case <-ctx.Done():
		// Context cancelled
		return nil, fmt.Errorf("authorization cancelled: %w", ctx.Err())
	}

	// Exchange authorization code for access token
	log.Println("Exchanging authorization code for access token...")
	token, err := conf.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange authorization code for token: %w", err)
	}

	log.Println("Successfully obtained access token")
	return token, nil
}

// generateSelfSignedCert creates a self-signed TLS certificate for localhost.
// The certificate is valid for 24 hours and includes proper Subject Alternative Names.
func generateSelfSignedCert() (tls.Certificate, error) {
	// Generate RSA private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Generate random serial number
	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("failed to generate serial number: %w", err)
	}

	// Create certificate template
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: "localhost",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}

	// Create self-signed certificate
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("failed to create certificate: %w", err)
	}

	// Build tls.Certificate
	tlsCert := tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  privateKey,
	}

	return tlsCert, nil
}

// generateStateToken creates a random state token for CSRF protection.
func generateStateToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// shutdownServer gracefully shuts down the HTTP server.
func shutdownServer(srv *HTTPServer) {
	if srv == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.server.Shutdown(ctx); err != nil {
		log.Printf("Warning: Server shutdown error: %v", err)
	}
}
