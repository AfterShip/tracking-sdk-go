package tracking

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aftership/tracking-sdk-go/v12/component"
)

const (
	testFormatKey    = "asat_FAKEKEY_000"
	testFormatSecret = "FAKESECRET_000"
)

func assertNoOptionValues(t *testing.T, label, out string) {
	t.Helper()
	if strings.Contains(out, testFormatKey) || strings.Contains(out, testFormatSecret) {
		t.Errorf("%s: output contains an option value: %q", label, out)
	}
}

func TestClientFormat(t *testing.T) {
	c, err := New(
		WithApiKey(testFormatKey),
		WithApiSecret(testFormatSecret),
		WithAuthKind("AES"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const want = "tracking.Client{[REDACTED]}"
	type holder struct{ c Client }

	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		for label, arg := range map[string]interface{}{
			"*Client": c,
			"Client":  *c,
		} {
			out := fmt.Sprintf(verb, arg)
			assertNoOptionValues(t, verb+" "+label, out)
			if out != want {
				t.Errorf("%s %s: got %q, want %q", verb, label, out, want)
			}
		}
		assertNoOptionValues(t, verb+" []Client", fmt.Sprintf(verb, []Client{*c}))
		assertNoOptionValues(t, verb+" unexported field", fmt.Sprintf(verb, holder{*c}))
	}
	assertNoOptionValues(t, "Sprint", fmt.Sprint(c))
	assertNoOptionValues(t, "Sprintln", fmt.Sprintln(*c))

	auth := component.NewAuthenticator(testFormatKey, testFormatSecret, component.Aes)
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		assertNoOptionValues(t, verb+" *Authenticator", fmt.Sprintf(verb, auth))
		assertNoOptionValues(t, verb+" Authenticator", fmt.Sprintf(verb, *auth))
	}
}
