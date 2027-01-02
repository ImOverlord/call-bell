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
	// than maxReasonBytes because credentials are removed before the text is cut.
	maxBodyBytes = 4096
	// minSecretBytes is the length from which a part of the URL is hidden.
	// Hiding shorter parts would garble the words around them.
	minSecretBytes = 4
	// redacted replaces a credential in logged text.
	redacted = "***"
)

// post sends the request and returns an error unless the provider answers 200. The error does not include the request URL.
func post(client *http.Client, req *http.Request, provider string) error {
	res, err := client.Do(req)
	if err != nil {
		return redactURL(err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusOK {
		return nil
	}

	// The provider chooses the text of res.Status, so it could hold the credential.
	msg := fmt.Sprintf("%s Error: %d %s", provider, res.StatusCode, http.StatusText(res.StatusCode))
	if reason := readReason(res.Body, req.URL); reason != "" {
		msg += ": " + reason
	}
	return errors.New(msg)
}

// readReason returns the start of an error response, without the credentials in the request URL.
func readReason(body io.Reader, requestURL *url.URL) string {
	raw, err := io.ReadAll(io.LimitReader(body, maxBodyBytes))
	incomplete := err != nil || len(raw) == maxBodyBytes

	reason := strings.ToValidUTF8(string(raw), "?")
	longest := 0
	for _, secret := range urlSecrets(requestURL) {
		longest = max(longest, len(secret))
		reason = redact(reason, secret)
	}
	if incomplete {
		// The text may end with the first part of a credential, which was not matched.
		reason = truncate(reason, max(0, len(reason)-longest))
	}
	return strings.TrimSpace(truncate(reason, maxReasonBytes))
}

// redact hides the secret in the text. It ignores case, as the escapes %2F and %2f are equivalent.
func redact(text, secret string) string {
	pattern := regexp.MustCompile("(?i)" + regexp.QuoteMeta(secret))
	return pattern.ReplaceAllLiteralString(text, redacted)
}

// truncate returns at most maxBytes of the text, without splitting a character.
func truncate(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	return strings.ToValidUTF8(text[:maxBytes], "")
}

// urlSecrets returns the parts of a URL that may be a credential, longest first,
// in each form that a response could repeat them. These are the path segments,
// query values and login. Parts shorter than minSecretBytes are left out, except
// for a password.
func urlSecrets(u *url.URL) []string {
	var secrets []string
	add := func(value string, minBytes int) {
		if len(value) >= minBytes && utf8.ValidString(value) {
			secrets = append(secrets, escapedForms(value)...)
		}
	}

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
		add(password, 1)
		add(base64.StdEncoding.EncodeToString([]byte(login)), 1)
	}

	slices.SortFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	return secrets
}

// escapedForms returns the value as plain text and as escaped in a URL, HTML or
// JSON, with and without escaped slashes.
func escapedForms(value string) []string {
	quoted, _ := json.Marshal(value)
	inJSON := strings.Trim(string(quoted), `"`)
	return []string{
		value, url.PathEscape(value), url.QueryEscape(value), html.EscapeString(value), inJSON,
		strings.ReplaceAll(value, "/", `\/`), strings.ReplaceAll(inJSON, "/", `\/`),
	}
}
