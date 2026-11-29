package presence

import (
	"slices"
	"testing"
)

func TestParseDesktopExec(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		want string
	}{
		{"absolute", "[Desktop Entry]\nExec=/usr/bin/notes %U\n", "notes"},
		{"quoted", "[Desktop Entry]\nExec=\"/opt/My App/bin/app\" --new-window %F\n", "app"},
		{"environment", "[Desktop Entry]\nExec=env LANG=en_US.UTF-8 /usr/bin/editor %u\n", "editor"},
		{"escaped space", "[Desktop Entry]\nExec=/opt/my\\sapp %U\n", "my app"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDesktopExec([]byte(tc.text))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("executable = %q, want %q", got, tc.want)
			}
		})
	}
	if _, err := parseDesktopExec([]byte("[Desktop Entry]\nName=Notes\n")); err == nil {
		t.Error("a desktop entry without Exec was resolved")
	}
}

func TestWindowsExecutableName(t *testing.T) {
	for _, tc := range []struct {
		path string
		want string
	}{
		{`C:\Program Files\Example\example.exe`, "example.exe"},
		{`"C:\Tools\tool.EXE"`, "tool.EXE"},
		{`shell:AppsFolder\Example.App_123!App`, ""},
		{`C:\Users\me\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Example.lnk`, ""},
	} {
		got, err := windowsExecutableName(tc.path)
		if tc.want == "" {
			if err == nil {
				t.Errorf("%q resolved to %q without an executable path", tc.path, got)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("%q resolved to %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestParseTasklist(t *testing.T) {
	got, err := parseTasklist([]byte("\"chrome.exe\",\"123\",\"Console\",\"1\",\"10,000 K\"\r\n\"My App.exe\",\"456\",\"Console\",\"2\",\"20,000 K\"\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"chrome.exe", "My App.exe"}) {
		t.Errorf("image names = %v", got)
	}
	if !processNameMatches(got, []string{"APP.EXE"}) {
		t.Error("tasklist matching is not case-insensitive")
	}
	if processNameMatches(got, []string{"missing.exe"}) {
		t.Error("a missing image matched")
	}
}
