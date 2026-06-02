package parser

import (
	"testing"
)

var rss2Sample = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <channel>
    <title>Test Feed</title>
    <item>
      <title>Article One</title>
      <link>https://example.com/one</link>
      <dc:creator>Jane Doe</dc:creator>
      <pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate>
      <description><![CDATA[<p>Summary of article one.</p>]]></description>
    </item>
    <item>
      <title>Article Two</title>
      <link>https://example.com/two</link>
      <author>John Smith</author>
      <pubDate>Tue, 03 Jan 2006 10:00:00 +0000</pubDate>
      <description>Plain text summary.</description>
    </item>
  </channel>
</rss>`)

var atomSample = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Atom Feed</title>
  <entry>
    <title>Atom Article</title>
    <link rel="alternate" href="https://example.com/atom-one"/>
    <author><name>Alice</name></author>
    <published>2024-03-15T12:00:00Z</published>
    <summary>Atom summary text.</summary>
  </entry>
</feed>`)

// youtubeSample mirrors the real YouTube Atom feed structure. Description lives
// in <media:description> inside <media:group> — not in <summary> or <content>.
var youtubeSample = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015"
      xmlns:media="http://search.yahoo.com/mrss/"
      xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>Dylan Harper's incredible potential</title>
    <link rel="alternate" href="https://www.youtube.com/watch?v=SSoqvKr-9jA"/>
    <author><name>Thinking Basketball</name></author>
    <published>2026-05-31T03:59:51+00:00</published>
    <updated>2026-05-31T08:07:55+00:00</updated>
    <media:group>
      <media:title>Dylan Harper's incredible potential</media:title>
      <media:description>A deep dive into Dylan Harper's ceiling.</media:description>
    </media:group>
  </entry>
</feed>`)

var malformedSample = []byte(`not xml at all <<<`)

func TestParseRSS2(t *testing.T) {
	p := New()
	articles, err := p.Parse(rss2Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(articles) != 2 {
		t.Fatalf("expected 2 articles, got %d", len(articles))
	}

	a := articles[0]
	if a.Title != "Article One" {
		t.Errorf("title: got %q", a.Title)
	}
	if a.Link != "https://example.com/one" {
		t.Errorf("link: got %q", a.Link)
	}
	if a.Author != "Jane Doe" {
		t.Errorf("author (dc:creator): got %q", a.Author)
	}
	if a.PublishedAt == nil {
		t.Error("expected non-nil PublishedAt")
	}
	if a.Summary == "" {
		t.Error("expected non-empty summary")
	}

	if articles[1].Author != "John Smith" {
		t.Errorf("second article author: got %q", articles[1].Author)
	}
}

func TestParseAtom(t *testing.T) {
	p := New()
	articles, err := p.Parse(atomSample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(articles) != 1 {
		t.Fatalf("expected 1 article, got %d", len(articles))
	}

	a := articles[0]
	if a.Title != "Atom Article" {
		t.Errorf("title: got %q", a.Title)
	}
	if a.Link != "https://example.com/atom-one" {
		t.Errorf("link: got %q", a.Link)
	}
	if a.Author != "Alice" {
		t.Errorf("author: got %q", a.Author)
	}
	if a.PublishedAt == nil {
		t.Error("expected non-nil PublishedAt")
	}
	if a.Summary != "Atom summary text." {
		t.Errorf("summary: got %q", a.Summary)
	}
}

func TestParseYouTubeAtom(t *testing.T) {
	p := New()
	articles, err := p.Parse(youtubeSample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(articles) != 1 {
		t.Fatalf("expected 1 article, got %d", len(articles))
	}
	a := articles[0]
	if a.Title != "Dylan Harper's incredible potential" {
		t.Errorf("title: got %q", a.Title)
	}
	if a.Link != "https://www.youtube.com/watch?v=SSoqvKr-9jA" {
		t.Errorf("link: got %q", a.Link)
	}
	if a.Author != "Thinking Basketball" {
		t.Errorf("author: got %q", a.Author)
	}
	if a.Summary != "A deep dive into Dylan Harper's ceiling." {
		t.Errorf("summary from media:description: got %q", a.Summary)
	}
}

func TestMalformedXML(t *testing.T) {
	p := New()
	_, err := p.Parse(malformedSample)
	if err == nil {
		t.Fatal("expected error for malformed XML")
	}
	var pe *ParseError
	if !isParseError(err, &pe) {
		t.Errorf("expected *ParseError, got %T: %v", err, err)
	}
}

func isParseError(err error, target **ParseError) bool {
	if pe, ok := err.(*ParseError); ok {
		*target = pe
		return true
	}
	return false
}
