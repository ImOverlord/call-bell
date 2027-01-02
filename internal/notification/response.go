package notification

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	// maxReasonBytes limits how much of an error response is kept.
	maxReasonBytes = 200
	// maxBodyBytes limits how much of an error response is read. It is larger
	// than maxReasonBytes so that credentials are removed before the text is cut.
	maxBodyBytes = 4096
	// minSecretBytes is the length from which a part of the URL may be a
	// credential. Hiding shorter ones would garble the words around them.
	minSecretBytes = 4
	redacted       = "***"
)

// post sends the request and returns an error, safe to log, unless the provider answers 200.
func post(client *http.Client, req *http.Request, provider string) error {
	res, err := client.Do(req)
	if err != nil {
		return redactURL(err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusOK {
		return nil
	}

	// res.Status is not used because the provider chooses its text.
	msg := fmt.Sprintf("%s Error: %d %s", provider, res.StatusCode, http.StatusText(res.StatusCode))
	// The body names the cause, such as channel_not_found.
	if reason := readReason(res.Body, req.URL); reason != "" {
		msg += ": " + reason
	}
	return errors.New(msg)
}

// readReason returns the start of an error response, without the credentials held by the request URL.
func readReason(body io.Reader, requestURL *url.URL) string {
	raw, err := io.ReadAll(io.LimitReader(body, maxBodyBytes))
	incomplete := err != nil || len(raw) == maxBodyBytes

	reason := strings.ToValidUTF8(string(raw), "?")
	longest := 0
	for _, secret := range urlSecrets(requestURL) {
		longest = max(longest, len(secret))
		// Escapes such as %2F and %2f differ only by case.
		pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(secret))
		reason = pattern.ReplaceAllLiteralString(reason, redacted)
	}
	if incomplete {
		// The text may end with the first part of a credential, which was not matched.
		reason = reason[:max(0, len(reason)-longest)]
	}
	if len(reason) > maxReasonBytes {
		reason = reason[:maxReasonBytes]
	}
	// The cuts above may have split a character.
	return strings.TrimSpace(strings.ToValidUTF8(reason, ""))
}

// urlSecrets returns the parts of a URL that may be a credential, longest first.
// Providers put it in different places, so every path segment, query value and
// login counts, in each form that a response could repeat it.
func urlSecrets(u *url.URL) []string {
	var secrets []string
	add := func(value string, minBytes int) {
		if len(value) >= minBytes && utf8.ValidString(value) {
			secrets = append(secrets, escapedForms(value)...)
		}
	}

	// A part that cannot be unescaped gives an empty string, which add skips.
	for segment := range strings.SplitSeq(u.EscapedPath(), "/") {
		decoded, _ := url.PathUnescape(segment)
		add(segment, minSecretBytes)
		add(decoded, minSecretBytes)
	}
	for param := range strings.SplitSeq(u.RawQuery, "&") {
		name, value, _ := strings.Cut(param, "=")
		if value == "" {
			value = name
		}
		decoded, _ := url.QueryUnescape(value)
		add(value, minSecretBytes)
		add(decoded, minSecretBytes)
	}
	if u.User != nil {
		password, _ := u.User.Password()
		login := u.User.Username() + ":" + password
		add(u.User.Username(), minSecretBytes)
		// A password is always a credential, whatever its length.
		add(password, 1)
		add(base64.StdEncoding.EncodeToString([]byte(login)), 1)
	}

	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	return secrets
}

// escapedForms returns the value as plain text and as escaped in a URL, HTML or JSON.
func escapedForms(value string) []string {
	quoted, _ := json.Marshal(value) // Cannot fail for a string.
	inJSON := strings.Trim(string(quoted), `"`)
	return []string{
		value, url.PathEscape(value), url.QueryEscape(value), html.EscapeString(value), inJSON,
		// Some encoders also escape slashes.
		strings.ReplaceAll(value, "/", `\/`), strings.ReplaceAll(inJSON, "/", `\/`),
	}
}
