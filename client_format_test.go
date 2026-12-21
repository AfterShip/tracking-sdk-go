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

type testWrapper struct{ *Client }

func (testWrapper) String() string { return "testWrapper" }

func TestClientFormat(t *testing.T) {
	c, err := New(
		WithApiKey(testFormatKey),
		WithApiSecret(testFormatSecret),
		WithAuthKind("AES"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	type holder struct{ c Client }

	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		for label, arg := range map[string]interface{}{
			"*Client": c,
			"Client":  *c,
		} {
			assertNoOptionValues(t, verb+" "+label, fmt.Sprintf(verb, arg))
		}
		assertNoOptionValues(t, verb+" []Client", fmt.Sprintf(verb, []Client{*c}))
		assertNoOptionValues(t, verb+" unexported field", fmt.Sprintf(verb, holder{*c}))
	}
	assertNoOptionValues(t, "Sprint", fmt.Sprint(c))
	assertNoOptionValues(t, "Sprintln", fmt.Sprintln(*c))

	// A user type that embeds *Client keeps its own String method.
	w := testWrapper{Client: c}
	if got := fmt.Sprint(w); got != "testWrapper" {
		t.Errorf("embedding type: got %q, want %q", got, "testWrapper")
	}

	auth := component.NewAuthenticator(testFormatKey, testFormatSecret, component.Aes)
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		assertNoOptionValues(t, verb+" *Authenticator", fmt.Sprintf(verb, auth))
		assertNoOptionValues(t, verb+" Authenticator", fmt.Sprintf(verb, *auth))
	}
}
