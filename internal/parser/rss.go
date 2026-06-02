package parser

import (
	"encoding/xml"
	"strings"
)

type rss20 struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

type rdfRoot struct {
	XMLName xml.Name  `xml:"RDF"`
	Items   []rssItem `xml:"item"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Author      string `xml:"author"`
	Creator     string `xml:"http://purl.org/dc/elements/1.1/ creator"` // dc:creator, common alternative to <author>
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
	Encoded     string `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
}

func parseRSS(data []byte) ([]ParsedArticle, error) {
	var feed rss20
	if err := xmlDecode(data, &feed); err == nil && len(feed.Channel.Items) > 0 {
		return rssItemsToArticles(feed.Channel.Items), nil
	}

	var rdf rdfRoot
	if err := xmlDecode(data, &rdf); err != nil {
		return nil, &ParseError{Cause: err}
	}
	return rssItemsToArticles(rdf.Items), nil
}

func rssItemsToArticles(items []rssItem) []ParsedArticle {
	articles := make([]ParsedArticle, 0, len(items))
	for _, item := range items {
		a := ParsedArticle{
			Title:   strings.TrimSpace(item.Title),
			Link:    strings.TrimSpace(item.Link),
			Author:  pickFirst(item.Author, item.Creator),
			Summary: stripHTML(pickFirst(item.Description, item.Encoded)),
		}
		if t, err := parseDate(item.PubDate); err == nil {
			a.PublishedAt = &t
		}
		articles = append(articles, a)
	}
	return articles
}
