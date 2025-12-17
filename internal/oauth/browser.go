package oauth

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/pkg/browser"
)

// openBrowser attempts to open the specified URL in the system's default browser.
// It first tries using the github.com/pkg/browser package, then falls back to
// platform-specific commands if that fails.
func openBrowser(url string) error {
	// Try using pkg/browser first (cross-platform)
	err := browser.OpenURL(url)
	if err == nil {
		return nil
	}

	// Fallback to platform-specific commands
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		// Try common Linux desktop commands in order
		for _, command := range []string{"xdg-open", "x-www-browser", "gnome-open", "kde-open"} {
			cmd = exec.Command(command, url)
			if err := cmd.Start(); err == nil {
				return nil
			}
		}
		return fmt.Errorf("failed to open browser on Linux: no suitable command found (tried xdg-open, x-www-browser, gnome-open, kde-open)")

	case "darwin":
		// macOS
		cmd = exec.Command("open", url)

	case "windows":
		// Windows
		cmd = exec.Command("cmd", "/c", "start", url)

	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	// Execute the platform-specific command
	if cmd != nil {
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("failed to execute browser command: %w", err)
		}
		return nil
	}

	return fmt.Errorf("failed to open browser: %w", err)
}
