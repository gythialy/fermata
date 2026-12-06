package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/gythialy/fermata/internal/settings"
)

// copyFile is the site's single copy source. The page is rendered from it, so a
// number that is wrong there is wrong everywhere the page is read.
const copyFile = "../../docs/landing/copy.json"

// landedCopy is the part of copy.json these checks read.
type landedCopy struct {
	En struct {
		Behaviour struct {
			WaitBody string `json:"waitBody"`
		} `json:"behaviour"`
	} `json:"en"`
	Zh struct {
		Behaviour struct {
			WaitBody string `json:"waitBody"`
		} `json:"behaviour"`
	} `json:"zh-Hans"`
}

func readCopy(t *testing.T) landedCopy {
	t.Helper()
	b, err := os.ReadFile(filepath.Clean(copyFile))
	if err != nil {
		t.Fatalf("read copy: %v", err)
	}
	var c landedCopy
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatalf("parse copy: %v", err)
	}
	return c
}

// The page states how long each hold lasts. Those two numbers come from this
// package's own constants, and the prose around them has been wrong before: it
// described the typing wait as something that is on by default, and spelled out
// limits nothing compared against hold.go. This reads the number out of the
// sentence and compares it with the constant that actually enforces it.
func TestTheSiteStatesTheRealHoldLimits(t *testing.T) {
	c := readCopy(t)
	for _, tc := range []struct {
		lang  string
		body  string
		unit  string
		limit time.Duration
	}{
		{"en", c.En.Behaviour.WaitBody, "seconds", TypingHoldLimit},
		{"zh-Hans", c.Zh.Behaviour.WaitBody, "秒", TypingHoldLimit},
		{"en", c.En.Behaviour.WaitBody, "hour", FullscreenHoldLimit},
		{"zh-Hans", c.Zh.Behaviour.WaitBody, "小时", FullscreenHoldLimit},
	} {
		want := int(tc.limit / unitOf(tc.unit))
		if got := firstNumber(t, tc.lang+" waitBody", tc.body, tc.unit); got != want {
			t.Errorf("%s says the hold is %d %s, the constant holds for %d", tc.lang, got, tc.unit, want)
		}
	}
}

// unitOf is a second or an hour, the two units the sentence uses.
func unitOf(unit string) time.Duration {
	if unit == "hour" || unit == "小时" {
		return time.Hour
	}
	return time.Second
}

// The typing wait is opt-in. The page claimed otherwise for a while, so the
// sentence that mentions it has to say the user turns it on, in both languages,
// and the default has to still be off.
func TestTheSiteSaysTheTypingWaitIsOptIn(t *testing.T) {
	if settings.Default().Presence.WaitWhileTyping {
		t.Fatal("WaitWhileTyping is now on by default: the site's wording assumes the user turns it on")
	}
	c := readCopy(t)
	for lang, body := range map[string]string{"en": c.En.Behaviour.WaitBody, "zh-Hans": c.Zh.Behaviour.WaitBody} {
		if !optIn.MatchString(body) {
			t.Errorf("%s does not say the typing wait is opt-in: %q", lang, body)
		}
	}
}

// optIn matches either language's way of saying the user turns the wait on.
var optIn = regexp.MustCompile(`turn that wait on|打开的话`)

// firstNumber returns the quantity immediately before unit in s. Chinese writes
// small counts as characters ("一小时"), so a Han digit counts as a number too;
// asking the copy to switch to "1 小时" to satisfy a linter would make the
// sentence worse.
func firstNumber(t *testing.T, where, s, unit string) int {
	t.Helper()
	m := regexp.MustCompile(`(\d+|[零一二两三四五六七八九十]+)\s*` + regexp.QuoteMeta(unit)).FindStringSubmatch(s)
	if m == nil {
		t.Fatalf("%s: no number before %q in %q", where, unit, s)
	}
	if n, err := strconv.Atoi(m[1]); err == nil {
		return n
	}
	if n, ok := hanDigits[m[1]]; ok {
		return n
	}
	t.Fatalf("%s: %q is not a number", where, m[1])
	return 0
}

// hanDigits are the characters a count uses before a unit.
var hanDigits = map[string]int{
	"零": 0, "一": 1, "二": 2, "两": 2, "三": 3, "四": 4,
	"五": 5, "六": 6, "七": 7, "八": 8, "九": 9, "十": 10,
}
