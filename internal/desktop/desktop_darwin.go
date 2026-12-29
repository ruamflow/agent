package desktop

import (
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func dataDir() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "RuamFlow Agent"), err
}

func systemLanguage() string {
	out, _ := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	return strings.TrimLeft(string(out), "( \n\"")
}

// OpenURL opens the user's browser.
func OpenURL(url string) error { return exec.Command("/usr/bin/open", url).Run() }

func installedAt(exe string) bool {
	home, _ := os.UserHomeDir()
	return strings.HasPrefix(exe, "/Applications/") || (home != "" && strings.HasPrefix(exe, home+"/Applications/"))
}

// SetAutostart adds or removes the login entry.
func SetAutostart(exe string, on bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return setFile(filepath.Join(home, "Library/LaunchAgents/com.ruamflow.agent.plist"), fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.ruamflow.agent</string>
	<key>ProgramArguments</key><array><string>%s</string><string>--quiet</string></array>
	<key>RunAtLoad</key><true/>
	<key>ProcessType</key><string>Interactive</string>
	<key>LimitLoadToSessionType</key><string>Aqua</string>
</dict>
</plist>
`, html.EscapeString(exe)), on)
}

// AskQuit asks what to do with the jobs on their way. The texts are the question
// and the buttons to wait, quit now and cancel.
func AskQuit(question, wait, now, cancel string) QuitChoice {
	script := fmt.Sprintf(`display dialog %q with title "RuamFlow Agent" buttons {%q, %q, %q} default button 3 cancel button 1 with icon caution`,
		question, cancel, now, wait)
	out, err := exec.Command("/usr/bin/osascript", "-e", script).Output()
	switch {
	case err != nil:
		return QuitCancel
	case strings.Contains(string(out), wait):
		return QuitWait
	case strings.Contains(string(out), now):
		return QuitNow
	}
	return QuitCancel
}

// Install opens a downloaded installer.
func Install(path string) error { return exec.Command("/usr/bin/open", path).Run() }
