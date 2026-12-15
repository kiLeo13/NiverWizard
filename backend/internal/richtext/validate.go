package richtext

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
)

const defaultMaxDepth = 32

var (
	ErrInvalidRoot     = errors.New("richtext root must be doc")
	ErrUnsupportedNode = errors.New("unsupported richtext node")
	ErrUnsupportedMark = errors.New("unsupported richtext mark")
	ErrInvalidNode     = errors.New("invalid richtext node structure")
	ErrInvalidAttrs    = errors.New("invalid richtext attributes")
	ErrMaxDepth        = errors.New("richtext max nesting depth exceeded")
	ErrMaxChars        = errors.New("richtext max character count exceeded")
)

// Options configures Document.Validate behavior.
type Options struct {
	// MaxChars defines the max amount of characters.
	// <= 0 vdisables the count limit.
	MaxChars int

	// MaxDepth defines the depth limit of a document.
	// Falls back to defaultMaxDepth (32) if <= 0.
	MaxDepth int
}

type headingAttrs struct {
	Level int `json:"level"`
}

type orderedListAttrs struct {
	Start *int    `json:"start"`
	Type  *string `json:"type"`
}

type twemojiAttrs struct {
	Emoji string `json:"emoji"`
}

type linkAttrs struct {
	Href   string  `json:"href"`
	Target *string `json:"target"`
	Rel    *string `json:"rel"`
	Class  *string `json:"class"`
	Title  *string `json:"title"`
}

type textStyleAttrs struct {
	Color *string `json:"color"`
}

var cssColorRegex = regexp.MustCompile(
	`^(#[0-9a-fA-F]{3,8}|rgb\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*\)|rgba\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*(0|1|0?\.\d+)\s*\))$`,
)

// Validate enforces strict tag allowlists, ProseMirror structural nesting rules,
// per-tag attribute schemas, nesting depth bounds, and optional MaxChars limits.
func (d *Document) Validate(opts Options) error {
	if d == nil || d.Type != "doc" {
		return ErrInvalidRoot
	}

	maxDepth := opts.MaxDepth
	if maxDepth <= 0 {
		maxDepth = defaultMaxDepth
	}

	for _, child := range d.Content {
		if err := validateBlock(child, 1, maxDepth); err != nil {
			return err
		}
	}

	if opts.MaxChars > 0 && d.Count() > opts.MaxChars {
		return ErrMaxChars
	}

	return nil
}

func validateBlock(n *Node, depth, maxDepth int) error {
	if n == nil {
		return ErrInvalidNode
	}
	if depth > maxDepth {
		return ErrMaxDepth
	}
	if len(n.Marks) > 0 || n.Text != "" {
		return fmt.Errorf("%w: block node %q cannot contain text or marks", ErrInvalidNode, n.Type)
	}

	switch n.Type {
	case "paragraph":
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: paragraph takes no attributes", ErrInvalidAttrs)
		}
		return validateInlineChildren(n.Content, depth+1, maxDepth)

	case "heading":
		var attrs headingAttrs
		if err := decodeStrictAttrs(n.Attrs, &attrs); err != nil {
			return err
		}
		if attrs.Level < 1 || attrs.Level > 3 {
			return fmt.Errorf("%w: heading level must be 1-3", ErrInvalidAttrs)
		}
		return validateInlineChildren(n.Content, depth+1, maxDepth)

	case "blockquote":
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: blockquote takes no attributes", ErrInvalidAttrs)
		}
		for _, child := range n.Content {
			if err := validateBlock(child, depth+1, maxDepth); err != nil {
				return err
			}
		}
		return nil

	case "bulletList":
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: bulletList takes no attributes", ErrInvalidAttrs)
		}
		return validateListChildren(n.Content, depth+1, maxDepth)

	case "orderedList":
		if hasAttrs(n.Attrs) {
			var attrs orderedListAttrs
			if err := decodeStrictAttrs(n.Attrs, &attrs); err != nil {
				return err
			}
			if attrs.Start != nil && *attrs.Start < 1 {
				return fmt.Errorf("%w: orderedList start must be >= 1", ErrInvalidAttrs)
			}
			if attrs.Type != nil && !isAllowedListType(*attrs.Type) {
				return fmt.Errorf("%w: invalid orderedList type", ErrInvalidAttrs)
			}
		}
		return validateListChildren(n.Content, depth+1, maxDepth)

	case "horizontalRule":
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: horizontalRule takes no attributes", ErrInvalidAttrs)
		}
		if len(n.Content) > 0 {
			return fmt.Errorf("%w: horizontalRule is a leaf node", ErrInvalidNode)
		}
		return nil

	case "text", "hardBreak", "twemoji", "listItem", "doc":
		return fmt.Errorf("%w: %q is not valid in block position", ErrInvalidNode, n.Type)

	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedNode, n.Type)
	}
}

func validateListChildren(children []*Node, depth, maxDepth int) error {
	if depth > maxDepth {
		return ErrMaxDepth
	}
	for _, child := range children {
		if child == nil {
			return ErrInvalidNode
		}
		if child.Type != "listItem" {
			return fmt.Errorf("%w: list children must be listItem, got %q", ErrInvalidNode, child.Type)
		}
		if hasAttrs(child.Attrs) {
			return fmt.Errorf("%w: listItem takes no attributes", ErrInvalidAttrs)
		}
		if len(child.Marks) > 0 || child.Text != "" {
			return fmt.Errorf("%w: listItem cannot contain text or marks", ErrInvalidNode)
		}
		for _, grandChild := range child.Content {
			if err := validateBlock(grandChild, depth+1, maxDepth); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateInlineChildren(children []*Node, depth, maxDepth int) error {
	if depth > maxDepth {
		return ErrMaxDepth
	}
	for _, child := range children {
		if err := validateInline(child); err != nil {
			return err
		}
	}
	return nil
}

func validateInline(n *Node) error {
	if n == nil {
		return ErrInvalidNode
	}
	if len(n.Content) > 0 {
		return fmt.Errorf("%w: inline node %q cannot contain child nodes", ErrInvalidNode, n.Type)
	}

	switch n.Type {
	case "text":
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: text takes no attributes", ErrInvalidAttrs)
		}
		if n.Text == "" {
			return fmt.Errorf("%w: text node cannot be empty", ErrInvalidNode)
		}
		for _, m := range n.Marks {
			if err := validateMark(m); err != nil {
				return err
			}
		}
		return nil

	case "hardBreak":
		if len(n.Marks) > 0 || n.Text != "" {
			return fmt.Errorf("%w: hardBreak cannot contain text or marks", ErrInvalidNode)
		}
		if hasAttrs(n.Attrs) {
			return fmt.Errorf("%w: hardBreak takes no attributes", ErrInvalidAttrs)
		}
		return nil

	case "twemoji":
		if len(n.Marks) > 0 || n.Text != "" {
			return fmt.Errorf("%w: twemoji cannot contain text or marks", ErrInvalidNode)
		}
		var attrs twemojiAttrs
		if err := decodeStrictAttrs(n.Attrs, &attrs); err != nil {
			return err
		}
		if strings.TrimSpace(attrs.Emoji) == "" || len(attrs.Emoji) > 64 {
			return fmt.Errorf("%w: invalid twemoji emoji", ErrInvalidAttrs)
		}
		return nil

	case "doc", "paragraph", "heading", "blockquote", "bulletList", "orderedList", "listItem", "horizontalRule":
		return fmt.Errorf("%w: %q is not valid in inline position", ErrInvalidNode, n.Type)

	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedNode, n.Type)
	}
}

func validateMark(m *Mark) error {
	if m == nil {
		return ErrInvalidNode
	}

	switch m.Type {
	case "bold", "italic", "strike", "underline", "code":
		if hasAttrs(m.Attrs) {
			return fmt.Errorf("%w: mark %q takes no attributes", ErrInvalidAttrs, m.Type)
		}
		return nil

	case "link":
		var attrs linkAttrs
		if err := decodeStrictAttrs(m.Attrs, &attrs); err != nil {
			return err
		}
		if !isAllowedHref(attrs.Href) {
			return fmt.Errorf("%w: invalid link href", ErrInvalidAttrs)
		}
		return nil

	case "textStyle":
		if !hasAttrs(m.Attrs) {
			return nil
		}
		var attrs textStyleAttrs
		if err := decodeStrictAttrs(m.Attrs, &attrs); err != nil {
			return err
		}
		if attrs.Color != nil && *attrs.Color != "" && !cssColorRegex.MatchString(*attrs.Color) {
			return fmt.Errorf("%w: invalid textStyle color", ErrInvalidAttrs)
		}
		return nil

	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedMark, m.Type)
	}
}

func hasAttrs(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

func decodeStrictAttrs(raw json.RawMessage, dst any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ErrInvalidAttrs
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return ErrInvalidAttrs
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return ErrInvalidAttrs
	}
	return nil
}

func isAllowedHref(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func isAllowedListType(t string) bool {
	switch t {
	case "1", "a", "A", "i", "I":
		return true
	default:
		return false
	}
}
