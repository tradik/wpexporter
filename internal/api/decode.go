package api

// Output printed before the document (#92).
//
// A theme or a plugin that echoes while WordPress prepares a REST response
// leaves its output in front of the JSON: a JSON-LD breadcrumb <script>, a PHP
// notice. The status is 200 and the document is whole — it just does not start
// at the first byte, and a strict parser stops there with "invalid character
// '<'". Nothing the operator can do changes what the site prints, so the client
// reads past it, and says once that it did.
//
// What follows the markup must be a complete JSON document that runs to the end
// of the body. A page of HTML never satisfies that, so a wall or a site with no
// REST API is still reported as what it is (#73).

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-resty/resty/v2"
)

const (
	// prefixScanLimit is how far into a body the document may begin.
	prefixScanLimit = 64 << 10
	// prefixAttempts bounds how many openings are tried as the document's own,
	// so a page full of braces costs a bounded amount of work.
	prefixAttempts = 256
	// bodyPeekBytes is how much of an unreadable body an error quotes.
	bodyPeekBytes = 80
)

// decodeJSON parses a REST response into target, skipping output the site
// printed before the document. A body that still does not parse is reported
// with its address and its first bytes, which is what tells a notice from a
// wall from a truncated answer.
func (c *Client) decodeJSON(resp *resty.Response, target any) error {
	body := resp.Body()

	err := json.Unmarshal(body, target)
	if err == nil {
		return nil
	}

	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		if start, ok := documentStart(body); ok {
			if err := json.Unmarshal(body[start:], target); err != nil {
				return err
			}
			c.notePrefix(requestURL(resp))

			return nil
		}
	}

	return fmt.Errorf("%w (from %s; the body starts %q)", err, requestURL(resp), peekBody(body))
}

// documentStart finds where a JSON document that runs to the end of the body
// begins, when markup was printed before it.
//
// Only an opening that directly follows a tag is tried. That is where the
// document sits after a <script> block or a PHP notice, and it is what keeps a
// truncated answer from being "repaired": cut `{"id":5,"title":{"rendered":"x"}`
// short and its inner object is still a whole document, but one that follows a
// colon, not a tag.
func documentStart(body []byte) (int, bool) {
	attempts := 0

	for i := 1; i < len(body) && i < prefixScanLimit && attempts < prefixAttempts; i++ {
		if (body[i] != '[' && body[i] != '{') || !followsTag(body[:i]) {
			continue
		}

		attempts++
		if json.Valid(body[i:]) {
			return i, true
		}
	}

	return 0, false
}

// followsTag reports whether what precedes ends, whitespace aside, in the close
// of a tag.
func followsTag(before []byte) bool {
	return bytes.HasSuffix(bytes.TrimSpace(before), []byte(">"))
}

// requestURL is the address a response answered, or a placeholder for a
// response that carries no request.
func requestURL(resp *resty.Response) string {
	if resp == nil || resp.Request == nil || resp.Request.URL == "" {
		return "an unknown address"
	}

	return resp.Request.URL
}

// peekBody is the opening of a body, short enough to print.
func peekBody(body []byte) string {
	if len(body) > bodyPeekBytes {
		body = body[:bodyPeekBytes]
	}

	return string(body)
}

// notePrefix remembers the first address whose document had output in front of
// it, so the run can say so once.
func (c *Client) notePrefix(address string) {
	c.prefixMu.Lock()
	defer c.prefixMu.Unlock()

	if c.prefixedURL == "" {
		c.prefixedURL = address
	}
}

// PrefixNotice is the sentence a site earns by printing output before its REST
// documents, or "" for a site that does not.
func (c *Client) PrefixNotice() string {
	c.prefixMu.Lock()
	defer c.prefixMu.Unlock()

	if c.prefixedURL == "" {
		return ""
	}

	return fmt.Sprintf("The site prints output before its REST documents (first seen at %s). "+
		"It was skipped and the documents were read; a theme or a plugin on the site prints it.",
		c.prefixedURL)
}
