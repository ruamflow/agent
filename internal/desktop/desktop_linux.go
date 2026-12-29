package desktop

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func dataDir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "ruamflow-agent"), err
}

func systemLanguage() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// OpenURL opens the user's browser.
func OpenURL(url string) error { return exec.Command("xdg-open", url).Run() }

func installedAt(exe string) bool {
	return strings.HasPrefix(exe, "/usr/") || strings.HasPrefix(exe, "/opt/")
}

// SetAutostart adds or removes the login entry.
func SetAutostart(exe string, on bool) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	return setFile(filepath.Join(base, "autostart/ruamflow-agent.desktop"), fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=RuamFlow Agent
Exec=%s --quiet
TryExec=%s
Icon=ruamflow-agent
X-GNOME-Autostart-enabled=true
`, exe, exe), on)
}

// AskQuit asks what to do with the jobs on their way. The texts are the question
// and the buttons to wait, quit now and cancel.
func AskQuit(question, wait, now, cancel string) QuitChoice {
	out, err := exec.Command("zenity", "--question", "--title=RuamFlow Agent", "--text="+question,
		"--ok-label="+wait, "--extra-button="+now, "--cancel-label="+cancel).Output()
	switch {
	case err == nil, errors.Is(err, exec.ErrNotFound): // without a dialog, take the choice that loses nothing
		return QuitWait
	case strings.Contains(string(out), now):
		return QuitNow
	}
	return QuitCancel
}

// Install opens a downloaded package in the software installer.
func Install(path string) error { return exec.Command("xdg-open", path).Run() }
