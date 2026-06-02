package parser

import (
	"strings"
)

type atomFeed struct {
	Entries []atomEntry `xml:"http://www.w3.org/2005/Atom entry"`
}

type atomEntry struct {
	Title      string     `xml:"http://www.w3.org/2005/Atom title"`
	Links      []atomLink `xml:"http://www.w3.org/2005/Atom link"`
	Authors    []atomAuthor `xml:"http://www.w3.org/2005/Atom author"`
	Published  string     `xml:"http://www.w3.org/2005/Atom published"`
	Updated    string     `xml:"http://www.w3.org/2005/Atom updated"`
	Summary    string     `xml:"http://www.w3.org/2005/Atom summary"`
	Content    string     `xml:"http://www.w3.org/2005/Atom content"`
	// MediaGroup handles YouTube feeds which use <media:description> instead of <summary>.
	// A nested struct is required — Go's xml decoder does not resolve namespaced paths via >.
	MediaGroup mediaGroup `xml:"http://search.yahoo.com/mrss/ group"`
}

type mediaGroup struct {
	Description string `xml:"http://search.yahoo.com/mrss/ description"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type atomAuthor struct {
	Name string `xml:"http://www.w3.org/2005/Atom name"`
}

type atomFeedNoNS struct {
	Entries []atomEntryNoNS `xml:"entry"`
}

type atomEntryNoNS struct {
	Title     string          `xml:"title"`
	Links     []atomLinkNoNS  `xml:"link"`
	Authors   []atomAuthorNoNS `xml:"author"`
	Published string          `xml:"published"`
	Updated   string          `xml:"updated"`
	Summary   string          `xml:"summary"`
	Content   string          `xml:"content"`
}

type atomLinkNoNS struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type atomAuthorNoNS struct {
	Name string `xml:"name"`
}

func parseAtom(data []byte) ([]ParsedArticle, error) {
	var feed atomFeed
	if err := xmlDecode(data, &feed); err == nil && len(feed.Entries) > 0 {
		return convertAtomEntries(feed.Entries), nil
	}

	var noNS atomFeedNoNS
	if err := xmlDecode(data, &noNS); err != nil {
		return nil, &ParseError{Cause: err}
	}
	return convertAtomEntriesNoNS(noNS.Entries), nil
}

func convertAtomEntries(entries []atomEntry) []ParsedArticle {
	articles := make([]ParsedArticle, 0, len(entries))
	for _, e := range entries {
		a := ParsedArticle{
			Title:   strings.TrimSpace(e.Title),
			Link:    pickAtomLink(e.Links),
			Author:  firstAtomAuthor(e.Authors),
			Summary: stripHTML(pickFirst(e.Summary, e.Content, e.MediaGroup.Description)),
		}
		if t, err := parseDate(pickFirst(e.Published, e.Updated)); err == nil {
			a.PublishedAt = &t
		}
		articles = append(articles, a)
	}
	return articles
}

func convertAtomEntriesNoNS(entries []atomEntryNoNS) []ParsedArticle {
	articles := make([]ParsedArticle, 0, len(entries))
	for _, e := range entries {
		a := ParsedArticle{
			Title:   strings.TrimSpace(e.Title),
			Link:    pickAtomLinkNoNS(e.Links),
			Author:  firstAtomAuthorNoNS(e.Authors),
			Summary: stripHTML(pickFirst(e.Summary, e.Content)),
		}
		if t, err := parseDate(pickFirst(e.Published, e.Updated)); err == nil {
			a.PublishedAt = &t
		}
		articles = append(articles, a)
	}
	return articles
}

func pickAtomLink(links []atomLink) string {
	for _, l := range links {
		if (l.Rel == "alternate" || l.Rel == "") && l.Href != "" {
			return l.Href
		}
	}
	if len(links) > 0 {
		return links[0].Href
	}
	return ""
}

func pickAtomLinkNoNS(links []atomLinkNoNS) string {
	for _, l := range links {
		if (l.Rel == "alternate" || l.Rel == "") && l.Href != "" {
			return l.Href
		}
	}
	if len(links) > 0 {
		return links[0].Href
	}
	return ""
}

func firstAtomAuthor(authors []atomAuthor) string {
	if len(authors) > 0 {
		return strings.TrimSpace(authors[0].Name)
	}
	return ""
}

func firstAtomAuthorNoNS(authors []atomAuthorNoNS) string {
	if len(authors) > 0 {
		return strings.TrimSpace(authors[0].Name)
	}
	return ""
}
