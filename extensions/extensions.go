// Copyright 2026 Joshua Rich <joshua.rich@gmail.com>.
// SPDX-License-Identifier: 	MIT

package extensions

import (
	"encoding/xml"
	"strings"

	"github.com/immanent-tech/go-syndication/sanitization"
)

// WellKnownNamespaces is a convenience registry of namespace URIs commonly seen in RSS feeds. It's just a lookup table
// that can be used to lookup commonly used namespaces. It does not reflect all known namespaces and can be overridden.
var WellKnownNamespaces = map[string]string{
	"rdf":     "www.w3.org/1999/02/22-rdf-syntax-ns#",
	"content": "purl.org/rss/1.0/modules/content/",
	"media":   "search.yahoo.com/mrss/",
	"atom":    "www.w3.org/2005/Atom",
	"dc":      "purl.org/dc/elements/1.1/",
	"slash":   "purl.org/rss/1.0/modules/slash/",
	"syn":     "purl.org/rss/1.0/modules/syndication/",
	"itunes":  "www.itunes.com/dtds/podcast-1.0.dtd",
	"georss":  "www.georss.org/georss",
	"geo":     "www.w3.org/2003/01/geo/wgs84_pos#",
	"wfw":     "wellformedweb.org/CommentAPI/",
	"link":    "purl.org/rss/1.0/modules/link/",
	"source":  "source.scripting.com/",
}

// NewNamespace builds a Namespace. NewNamespace("content") looks up the canonical URI from the well-known registry
// above. NewNamespace("foo", "http://example.com/foo") declares an arbitrary namespace not in the registry.
func NewNamespace(prefix string, uri ...string) Namespace {
	if len(uri) > 0 {
		return Namespace{Prefix: prefix, URI: uri[0]}
	}
	return Namespace{Prefix: prefix, URI: WellKnownNamespaces[prefix]}
}

// NamespaceRewriter implements an XML token filter that renames the ambiguous namespaced elements to something
// unique before reflection-based unmarshaling ever sees it.
type NamespaceRewriter struct {
	Dec *xml.Decoder
}

// Token defines the rewrite rules for the NamespaceRewriter.
func (r *NamespaceRewriter) Token() (xml.Token, error) {
	tok, err := r.Dec.Token()
	if err != nil {
		return tok, err
	}

	switch t := tok.(type) {
	case xml.StartElement:
		if strings.HasSuffix(t.Name.Space, WellKnownNamespaces["slash"]) {
			t.Name = xml.Name{Local: "slash-" + t.Name.Local}
			return xml.CopyToken(t), nil
		}
	case xml.EndElement:
		if strings.HasSuffix(t.Name.Space, WellKnownNamespaces["slash"]) {
			t.Name = xml.Name{Local: "slash-" + t.Name.Local}
			return xml.CopyToken(t), nil
		}
	}
	return xml.CopyToken(tok), nil
}

func (e Extension) String() string {
	return sanitization.SanitizeHTML(e.Content)
}
