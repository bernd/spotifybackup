package oauth

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"time"
)

// HTTPServer wraps an http.Server for the OAuth callback.
type HTTPServer struct {
	server *http.Server
	done   chan struct{}
}

// startCallbackServer starts an HTTPS server on the specified port to handle OAuth callbacks.
// It validates the state token and extracts the authorization code from the callback.
func startCallbackServer(port int, expectedState string, tlsCert tls.Certificate, codeChan chan<- string, errChan chan<- error, doneChan chan struct{}) (*HTTPServer, error) {
	mux := http.NewServeMux()

	// Register callback handler
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		// Parse query parameters
		query := r.URL.Query()

		// Check for error response
		if errorParam := query.Get("error"); errorParam != "" {
			errorDesc := query.Get("error_description")
			if errorDesc == "" {
				errorDesc = errorParam
			}
			log.Printf("Authorization error: %s", errorDesc)
			respondWithHTML(w, http.StatusBadRequest, generateErrorHTML(errorDesc))
			errChan <- fmt.Errorf("authorization denied: %s", errorDesc)
			close(doneChan)
			return
		}

		// Validate state token (CSRF protection)
		state := query.Get("state")
		if state != expectedState {
			log.Printf("Invalid state token received: expected %s, got %s", expectedState, state)
			respondWithHTML(w, http.StatusBadRequest, generateErrorHTML("Invalid state parameter (CSRF token mismatch)"))
			errChan <- fmt.Errorf("invalid state token: CSRF protection failed")
			close(doneChan)
			return
		}

		// Extract authorization code
		code := query.Get("code")
		if code == "" {
			log.Println("No authorization code received")
			respondWithHTML(w, http.StatusBadRequest, generateErrorHTML("No authorization code received"))
			errChan <- fmt.Errorf("no authorization code in callback")
			close(doneChan)
			return
		}

		// Success! Send code to channel
		log.Println("Valid authorization code received from callback")
		respondWithHTML(w, http.StatusOK, generateSuccessHTML())
		codeChan <- code
		close(doneChan)
	})

	// Configure HTTPS server
	srv := &http.Server{
		Addr:         fmt.Sprintf("127.0.0.1:%d", port),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{tlsCert},
			MinVersion:   tls.VersionTLS12,
		},
	}

	// Start server in background
	httpServer := &HTTPServer{
		server: srv,
		done:   doneChan,
	}

	go func() {
		log.Printf("Starting HTTPS callback server on https://127.0.0.1:%d", port)
		// Use empty strings for certFile and keyFile because we're using TLSConfig.Certificates
		if err := srv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("callback server error: %w", err)
		}
	}()

	// Give the server a moment to start
	time.Sleep(100 * time.Millisecond)

	return httpServer, nil
}

// respondWithHTML writes an HTML response to the client.
func respondWithHTML(w http.ResponseWriter, statusCode int, html string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	fmt.Fprint(w, html)
}

// generateSuccessHTML returns HTML for a successful authorization.
func generateSuccessHTML() string {
	return `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Authorization Successful</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        }
        .container {
            background: white;
            padding: 3rem;
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            text-align: center;
            max-width: 500px;
        }
        .success-icon {
            font-size: 4rem;
            color: #10b981;
            margin-bottom: 1rem;
        }
        h1 {
            color: #1f2937;
            margin: 0 0 1rem 0;
            font-size: 1.875rem;
        }
        p {
            color: #6b7280;
            margin: 0 0 2rem 0;
            line-height: 1.6;
        }
        .button {
            background: #667eea;
            color: white;
            border: none;
            padding: 0.75rem 2rem;
            border-radius: 5px;
            font-size: 1rem;
            cursor: pointer;
            transition: background 0.2s;
        }
        .button:hover {
            background: #5568d3;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="success-icon">✓</div>
        <h1>Authorization Successful!</h1>
        <p>You have successfully authorized the Spotify Backup application. You can now close this window and return to the terminal.</p>
        <button class="button" onclick="window.close()">Close Window</button>
    </div>
    <script>
        // Auto-close after 3 seconds (may be blocked by browser)
        setTimeout(function() {
            window.close();
        }, 3000);
    </script>
</body>
</html>`
}

// generateErrorHTML returns HTML for an authorization error.
func generateErrorHTML(errorMsg string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Authorization Failed</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            background: linear-gradient(135deg, #f093fb 0%%, #f5576c 100%%);
        }
        .container {
            background: white;
            padding: 3rem;
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            text-align: center;
            max-width: 500px;
        }
        .error-icon {
            font-size: 4rem;
            color: #ef4444;
            margin-bottom: 1rem;
        }
        h1 {
            color: #1f2937;
            margin: 0 0 1rem 0;
            font-size: 1.875rem;
        }
        p {
            color: #6b7280;
            margin: 0 0 1rem 0;
            line-height: 1.6;
        }
        .error-message {
            background: #fef2f2;
            border: 1px solid #fecaca;
            padding: 1rem;
            border-radius: 5px;
            color: #991b1b;
            margin: 1rem 0 2rem 0;
            font-family: monospace;
            font-size: 0.875rem;
        }
        .button {
            background: #ef4444;
            color: white;
            border: none;
            padding: 0.75rem 2rem;
            border-radius: 5px;
            font-size: 1rem;
            cursor: pointer;
            transition: background 0.2s;
        }
        .button:hover {
            background: #dc2626;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="error-icon">✗</div>
        <h1>Authorization Failed</h1>
        <p>There was a problem with the authorization process:</p>
        <div class="error-message">%s</div>
        <p>Please return to the terminal and try again.</p>
        <button class="button" onclick="window.close()">Close Window</button>
    </div>
</body>
</html>`, errorMsg)
}
