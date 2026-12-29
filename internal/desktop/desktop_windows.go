package desktop

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func dataDir() (string, error) {
	base, err := os.UserCacheDir() // %LocalAppData%: printers differ per machine, so settings do not roam
	return filepath.Join(base, "RuamFlow Agent"), err
}

func systemLanguage() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(langs) == 0 {
		return ""
	}
	return langs[0]
}

// OpenURL opens the user's browser.
func OpenURL(url string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	target, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
}

func installedAt(exe string) bool {
	_, err := os.Stat(filepath.Join(filepath.Dir(exe), "unins000.exe"))
	return err == nil
}

// SetAutostart adds or removes the login entry.
func SetAutostart(exe string, on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		return k.SetStringValue("RuamFlow Agent", `"`+exe+`" --quiet`)
	}
	if err := k.DeleteValue("RuamFlow Agent"); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func protect(b []byte) ([]byte, error)   { return dpapi(b, true) }
func unprotect(b []byte) ([]byte, error) { return dpapi(b, false) }

func dpapi(b []byte, seal bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("dpapi: empty input")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}

// Lock makes sure only one agent runs per user. ok is false when another holds it.
func Lock(dir string) (release func(), ok bool, err error) {
	path, err := windows.UTF16PtrFromString(filepath.Join(dir, "lock"))
	if err != nil {
		return nil, false, err
	}
	// No sharing: a second open fails for as long as this handle lives.
	h, err := windows.CreateFile(path, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return func() { windows.CloseHandle(h) }, true, nil
}

var job windows.Handle

// Tie makes Windows end the child when this process ends, even if a printer
// driver has hung it.
func Tie(cmd *exec.Cmd) error {
	if job == 0 {
		h, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return err
		}
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
			windows.CloseHandle(h)
			return err
		}
		job = h
	}
	p, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(p)
	return windows.AssignProcessToJobObject(job, p)
}

// Hide keeps a console window from flashing up.
func Hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// AskQuit asks what to do with the jobs on their way. The texts are the question
// and the buttons to wait, quit now and cancel. A Windows message box has fixed
// buttons, so the text explains them.
func AskQuit(question, wait, now, cancel string) QuitChoice {
	text, _ := windows.UTF16PtrFromString(strings.Join([]string{question, "", "Yes = " + wait, "No = " + now, "Cancel = " + cancel}, "\n"))
	title, _ := windows.UTF16PtrFromString("RuamFlow Agent")
	answer, _ := windows.MessageBox(0, text, title, windows.MB_YESNOCANCEL|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
	switch answer {
	case 6: // IDYES
		return QuitWait
	case 7: // IDNO
		return QuitNow
	}
	return QuitCancel
}

// Install starts a downloaded installer, which ends this program itself.
func Install(path string) error { return exec.Command(path, "/SILENT").Start() }
