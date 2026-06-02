package parser

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"
	"time"
)

type ParsedArticle struct {
	Title       string
	Link        string
	Author      string
	PublishedAt *time.Time
	Summary     string
}

type ParseError struct {
	Cause error
}

func (e *ParseError) Error() string { return "parse error: " + e.Cause.Error() }
func (e *ParseError) Unwrap() error { return e.Cause }

type Parser interface {
	Parse(data []byte) ([]ParsedArticle, error)
}

func New() Parser { return &FeedParser{} }

type FeedParser struct{}

func (p *FeedParser) Parse(data []byte) ([]ParsedArticle, error) {
	feedType, err := detectFeedType(data)
	if err != nil {
		return nil, &ParseError{Cause: err}
	}
	switch feedType {
	case "rss", "rdf":
		return parseRSS(data)
	case "atom":
		return parseAtom(data)
	default:
		return nil, &ParseError{Cause: fmt.Errorf("unrecognized feed type %q", feedType)}
	}
}

func detectFeedType(data []byte) (string, error) {
	dec := newDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return "", fmt.Errorf("empty or non-XML document")
		}
		if err != nil {
			return "", fmt.Errorf("XML token error: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "rss":
			return "rss", nil
		case "RDF":
			return "rdf", nil
		case "feed":
			return "atom", nil
		}
		return "", fmt.Errorf("unexpected root element %q", se.Name.Local)
	}
}

// AutoClose is omitted intentionally: xml.HTMLAutoClose includes <link>, a core
// RSS element. Enabling it silently drops feed items by self-closing <link> tags.
func newDecoder(r io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(r)
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	return dec
}

func xmlDecode(data []byte, v any) error {
	return newDecoder(bytes.NewReader(data)).Decode(v)
}

func pickFirst(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

var htmlTagRE = regexp.MustCompile(`<[^>]+>`)

func stripHTML(s string) string {
	s = htmlTagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}
