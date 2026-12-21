// Copyright 2025 Joshua Rich <joshua.rich@gmail.com>.
// SPDX-License-Identifier: 	MIT

package atom

import (
	"encoding/xml"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/immanent-tech/go-syndication/extensions"
	"github.com/immanent-tech/go-syndication/extensions/media"
	"github.com/immanent-tech/go-syndication/types"
	"github.com/immanent-tech/go-syndication/validation"
)

var (
	// DefaultFeedUpdateInterval defines the update interval for feeds that do not define an update interval or where
	// one cannot be calculated based off item frequency.
	DefaultFeedUpdateInterval = time.Hour
)

var _ types.FeedSource = (*Feed)(nil)

// GetTitle retrieves the <title> of the Feed.
func (f Feed) GetTitle() string {
	return f.Title.String()
}

// GetDescription retrieves the <description> (if any) of the Feed.
func (f Feed) GetDescription() string {
	switch {
	case f.Subtitle != nil && f.Subtitle.String() != "":
		return f.Subtitle.String()
	case f.DcDescription.String() != "":
		return f.DcDescription.String()
	default:
		return ""
	}
}

// GetSourceURL retrieves the URL that links to the Atom file for the Feed. This will be any <link> element
// present with a "rel" attribute of "self" and ideally with a mime-type indicating Atom content.
func (f Feed) GetSourceURL() string {
	for link := range slices.Values(f.Links) {
		if link.Rel != nil && *link.Rel == LinkRelSelf {
			if link.Type != nil && slices.Contains(MimeTypes, *link.Type) {
				return link.String()
			}
		}
	}
	return ""
}

// SetSourceURL will set a source URL, indicating the URL of the Atom document, in the Feed.
func (f *Feed) SetSourceURL(url string) {
	rel := LinkRelSelf
	f.Links = append(f.Links, Link{Href: url, Rel: &rel, Type: &MimeTypes[0]})
}

// GetLink retrieves the <link> of the Feed. This is the link to the website associated with the Atom feed. Even the
// spec is ambiguous about what link attributes constitute the correct combination to indicate the site, so we apply
// some guesses here.
func (f Feed) GetLink() string {
	for link := range slices.Values(f.Links) {
		switch {
		case link.Rel != nil && *link.Rel == LinkRelSelf:
			if linkType := link.Type; linkType != nil {
				// If there is a rel=self link that does not point to an atom document, use that.
				if !slices.Contains(MimeTypes, *link.Type) {
					return link.String()
				}
			}
		case link.Rel != nil && *link.Rel == LinkRelAlternate:
			// If there is a rel=alt, use that.
			return link.String()
		}
	}
	// Use the first link found.
	if len(f.Links) > 0 {
		return f.Links[0].String()
	}
	return ""
}

// GetAuthors retrieves the authors (if any) of the Feed. This will be the list of values from any <author> and
// <dc:creator> elements.
func (f Feed) GetAuthors() []string {
	var authors []string
	if len(f.Authors) > 0 {
		for author := range slices.Values(f.Authors) {
			authors = append(authors, author.String())
		}
	}
	if len(f.DcCreator) > 0 {
		authors = append(authors, f.DcCreator...)
	}
	if len(f.DcPublisher) > 0 {
		authors = append(authors, f.DcPublisher...)
	}
	slices.Sort(authors)
	return slices.Compact(authors)
}

// GetContributors retrieves the contributors (if any) of the Feed. This will be the list of values from any
// <contributor> and <dc:contributor> elements.
func (f Feed) GetContributors() []string {
	var contributors []string
	if len(f.Contributors) > 0 {
		for contributor := range slices.Values(f.Contributors) {
			contributors = append(contributors, contributor.String())
		}
	}
	if len(f.DcContributor) > 0 {
		contributors = append(contributors, f.DcContributor...)
	}
	slices.Sort(contributors)
	return slices.Compact(contributors)
}

// GetRights retrieves the rights (copyright) of the Feed. This will be the first value found from either <dc:rights>
// or <rights> elements.
func (f Feed) GetRights() *string {
	if f.Rights != nil {
		return new(f.Rights.String())
	}
	if rights := f.DcRights.String(); rights != "" {
		return &rights
	}
	return nil
}

// GetLanguage retrieves the language of the Feed. This will be the first value found from either <dc:language>
// or <lang> elements.
func (f Feed) GetLanguage() *string {
	switch {
	case f.Lang != nil:
		return f.Lang
	case f.DcLanguage.String() != "":
		lang := f.DcLanguage.String()
		return &lang
	default:
		return nil
	}
}

// GetCategories retrieves the categories (if any) of the [Feed]. Case insensitive duplicate categories are collapsed. The
// categories are returned as strings.
func (f Feed) GetCategories() []string {
	categories := make([]string, 0, len(f.Categories))
	for category := range slices.Values(f.Categories) {
		if str := strings.TrimSpace(category.String()); str != "" {
			categories = append(categories, str)
		}
	}
	// Treat <dc:subject> values as categories.
	if len(f.DcSubject) > 0 {
		categories = append(categories, f.DcSubject...)
	}
	slices.Sort(categories)
	return slices.CompactFunc(categories, func(a, b string) bool {
		return strings.EqualFold(a, b)
	})
}

// GetImage retrieves the image (if any) for the Feed. The image is returned as a types.Image object. The value will be
// the first found of <media:thumbnail> element.
func (f Feed) GetImage() *types.Image {
	switch {
	case f.Logo != nil:
		title := f.GetTitle()
		if title != "" {
			return &types.Image{
				URL:   f.Logo.String(),
				Title: &title,
			}
		}
		return &types.Image{
			URL: f.Logo.String(),
		}

	case f.Icon != nil:
		title := f.GetTitle()
		if title != "" {
			return &types.Image{
				URL:   f.Icon.Value,
				Title: &title,
			}
		}
		return &types.Image{
			URL: f.Icon.Value,
		}
	case len(f.MediaThumbnails) > 0:
		thumbnail := f.MediaThumbnails[0]
		title := f.GetTitle()
		if title != "" {
			return &types.Image{
				URL:   thumbnail.URL,
				Title: &title,
			}
		}
		return &types.Image{
			URL: thumbnail.URL,
		}
	default:
		return nil
	}
}

// SetImage sets an image for the Channel.
func (f *Feed) SetImage(image *types.Image) {
	f.MediaThumbnails = media.MediaThumbnails{
		media.MediaThumbnail{URL: image.GetURL()},
	}
}

// GetPublishedDate returns the <published> element of the Feed. If there is no <published> element, it uses <dc:date>
// (if any). Otherwise it returns nil.
func (f Feed) GetPublishedDate() *time.Time {
	if f.Published != nil {
		return new(f.Published.Value)
	}
	if len(f.DcDate) > 0 {
		v := (f.DcDate)[0].Value
		return &v
	}
	return nil
}

// GetUpdatedDate returns the <updated> for the feed. If there is no <updated> element, it tries to calculate an updated
// date from the timestamps of any entries. If that fails, it uses the <published> element. Otherwise, it returns nil.
func (f Feed) GetUpdatedDate() *time.Time {
	if updated := f.Updated.Value; !updated.IsZero() {
		return &updated
	}
	if len(f.Entries) > 0 {
		slices.SortFunc(f.Entries, func(a, b Entry) int {
			switch {
			case a.GetUpdatedDate() == nil && b.GetUpdatedDate() != nil:
				// Assume a < b when a does not have a published date.
				return -1
			case a.GetUpdatedDate() != nil && b.GetUpdatedDate() == nil:
				// Assume a > b when b does not have a published date.
				return 1
			case a.GetUpdatedDate() == nil && b.GetUpdatedDate() == nil:
				// Assume a == b when both a and b do not have a published date.
				return 0
			default:
				return a.GetUpdatedDate().Compare(*b.GetUpdatedDate())
			}
		})
		slices.Reverse(f.Entries)
		// Return the first non-nil item updated date.
		for entry := range slices.Values(f.Entries) {
			if entry.GetUpdatedDate() != nil {
				return entry.GetUpdatedDate()
			}
		}
		return nil
	}
	if published := f.GetPublishedDate(); published != nil {
		return published
	}
	return nil
}

// GetUpdateInterval calculates how often entries are updated for the channel. It uses any <sy:*> elements, otherwise it
// will calculate an update interval based on the median interval between entry published dates. If there are no <sy:*>
// elements and a entry median interval cannot be calculated, it uses [DefaultFeedUpdateInterval].
func (f Feed) GetUpdateInterval() time.Duration {
	if f.SYUdatePeriod != nil {
		return f.SYUdatePeriod.Interval(f.SYUpdateFrequency)
	}
	if items := f.GetItems(); len(items) > 2 {
		var intervals []time.Duration
		for idx := range items {
			if idx < len(items)-1 {
				if items[idx].GetUpdatedDate() != nil && items[idx+1].GetUpdatedDate() != nil {
					intervals = append(
						intervals,
						items[idx].GetUpdatedDate().Sub(*items[idx+1].GetUpdatedDate()).Abs(),
					)
				}
			}
		}
		if len(intervals) > 0 {
			return types.GetMedianInterval(intervals)
		}
	}
	return DefaultFeedUpdateInterval
}

// GetItems returns a slice of Entry values for the Feed.
func (f Feed) GetItems() []types.ItemSource {
	items := make([]types.ItemSource, 0, len(f.Entries))
	for item := range slices.Values(f.Entries) {
		items = append(items, &item)
	}
	return items
}

func feedCustomValidation(sl validator.StructLevel) {
	f := sl.Current().Interface().(Feed)
	// Check for all entries having authors.
	var missingEntryAuthors bool
	for entry := range slices.Values(f.GetItems()) {
		if len(entry.GetAuthors()) == 0 {
			missingEntryAuthors = true
			break
		}
	}
	// All entries must have unique IDs.
	if !hasUniqueIDs(f.Entries) {
		sl.ReportError(f.Entries, "Entries", "Entries", "unique", "contains duplicate entry IDs")
	}
	// All links must be unique.
	if !hasUniqueLinkRels(f.Links) {
		sl.ReportError(f.Links, "Links", "Links", "unique", "contains duplicate link rel types")
	}
	if !hasUniqueLinkTypes(f.Links) {
		sl.ReportError(f.Links, "Links", "Links", "unique", "contains duplicate link types")
	}
	// atom:feed elements MUST contain one or more atom:author elements, unless all of the atom:feed element's child
	// atom:entry elements  contain at least one atom:author element.
	//
	// https://www.rfc-editor.org/rfc/rfc4287#page-11
	if len(f.GetAuthors()) == 0 && missingEntryAuthors {
		sl.ReportError(
			f.Authors,
			"Authors",
			"Authors",
			"unique",
			"must have at least one author or all entries with authors",
		)
	}
}

// Validate applies custom validation to an feed.
func (f Feed) Validate() error {
	return validation.ValidateStruct(f)
}

// MarshalXML builds the dynamic xmlns attribute list, then delegates everything else to ordinary tag-driven marshaling
// via the type-alias idiom.
func (f Feed) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	start.Name = xml.Name{Local: "feed"}
	defaultNS := f.DefaultNamespace
	if defaultNS == nil {
		defaultNS = new(atomNS)
	}
	start.Attr = []xml.Attr{{Name: xml.Name{Local: "xmlns"}, Value: *defaultNS}}

	seen := map[string]bool{}
	namespaces := make([]extensions.Namespace, 0, len(f.Namespaces))
	for _, ns := range f.Namespaces {
		if ns.Prefix == "" || ns.URI == "" || seen[ns.Prefix] {
			continue
		}
		seen[ns.Prefix] = true
		namespaces = append(namespaces, ns)
	}
	sort.Slice(namespaces, func(i, j int) bool { return namespaces[i].Prefix < namespaces[j].Prefix })
	for _, ns := range namespaces {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "xmlns:" + ns.Prefix}, Value: ns.URI})
	}

	type feedAlias Feed // sheds Feed's MarshalXML method, breaking recursion
	if err := enc.EncodeElement(feedAlias(f), start); err != nil {
		return fmt.Errorf("feed: marshal: %w", err)
	}
	return nil
}

func (f *Feed) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var defaultNS string
	var namespaces []extensions.Namespace
	for attr := range slices.Values(start.Attr) {
		switch {
		case attr.Name.Local == "xmlns" && attr.Name.Space == "":
			defaultNS = attr.Value
		case attr.Name.Space == "xmlns":
			namespaces = append(namespaces, extensions.NewNamespace(attr.Name.Local, attr.Value))
		case strings.HasPrefix(attr.Name.Local, "xmlns:"):
			namespaces = append(
				namespaces,
				extensions.NewNamespace(strings.TrimPrefix(attr.Name.Local, "xmlns:"), attr.Value),
			)
		}
	}
	type feedAlias Feed
	var alias feedAlias
	if err := dec.DecodeElement(&alias, &start); err != nil {
		return fmt.Errorf("feed: unmarshal: %w", err)
	}
	*f = Feed(alias)
	f.DefaultNamespace = &defaultNS
	f.Namespaces = namespaces
	for idx, entry := range f.Entries {
		if len(entry.Authors) == 0 || (entry.Source != nil && len(entry.Source.Authors) == 0) {
			entry.Authors = f.Authors
			f.Entries[idx] = entry
		}
	}
	return nil
}

// AutoDeclareNamespaces scans Feed and its entries/sources for ExtensionElement content in namespaces not yet declared.
// Known URIs get their canonical prefix (media, georss, thr, app); unknown ones get an auto-generated "extN" prefix,
// since there's no reliable way to recover an intended short name from a bare URI alone.
func (f *Feed) AutoDeclareNamespaces() {
	declared := make(map[string]bool, len(f.Namespaces))
	for namespace := range slices.Values(f.Namespaces) {
		declared[namespace.URI] = true
	}
	reverse := make(map[string]string, len(extensions.WellKnownNamespaces))
	for prefix, uri := range extensions.WellKnownNamespaces {
		reverse[uri] = prefix
	}

	var uris []string
	seenURI := map[string]bool{}
	collect := func(exts []extensions.Extension) {
		for ext := range slices.Values(exts) {
			uri := ext.XMLName.Space
			if uri == "" || uri == atomNS || declared[uri] || seenURI[uri] {
				continue
			}
			seenURI[uri] = true
			uris = append(uris, uri)
		}
	}
	collect(f.Extensions)
	for entry := range slices.Values(f.Entries) {
		collect(entry.Extensions)
		if entry.Source != nil {
			// Source has no Extensions field in this implementation's scope; skip.
		}
	}

	next := 0
	for uri := range slices.Values(uris) {
		match := strings.ReplaceAll(uri, "http://", "")
		match = strings.ReplaceAll(match, "https://", "")
		prefix, ok := reverse[match]
		if !ok {
			for {
				candidate := fmt.Sprintf("ext%d", next)
				next++
				if !hasPrefix(f.Namespaces, candidate) {
					prefix = candidate
					break
				}
			}
		}
		f.Namespaces = append(f.Namespaces, extensions.NewNamespace(prefix, uri))
	}
}

func hasPrefix(namespaces []extensions.Namespace, prefix string) bool {
	for _, ns := range namespaces {
		if ns.Prefix == prefix {
			return true
		}
	}
	return false
}

func hasUniqueIDs(entries []Entry) bool {
	seen := make(map[string]struct{}, len(entries))
	for entry := range slices.Values(entries) {
		if _, exists := seen[entry.GetID()]; exists {
			return false
		}
		seen[entry.GetID()] = struct{}{}
	}
	return true
}

func hasUniqueLinkRels(links []Link) bool {
	seen := make(map[LinkRel]struct{}, len(links))
	for link := range slices.Values(links) {
		if link.Rel != nil {
			if _, exists := seen[*link.Rel]; exists {
				return false
			}
			seen[*link.Rel] = struct{}{}
		}
	}
	return true
}

func hasUniqueLinkTypes(links []Link) bool {
	seen := make(map[string]struct{}, len(links))
	for link := range slices.Values(links) {
		if link.Type != nil {
			if _, exists := seen[*link.Type]; exists {
				return false
			}
			seen[*link.Type] = struct{}{}
		}
	}
	return true
}
