package richtext

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Document struct {
	Type    string  `json:"type"`
	Content []*Node `json:"content,omitempty"`
}

type Node struct {
	Type    string          `json:"type"`
	Attrs   json.RawMessage `json:"attrs,omitempty"`
	Content []*Node         `json:"content,omitempty"`
	Marks   []*Mark         `json:"marks,omitempty"`
	Text    string          `json:"text,omitempty"`
}

type Mark struct {
	Type  string          `json:"type"`
	Attrs json.RawMessage `json:"attrs,omitempty"`
}

// UnmarshalJSON decodes a ProseMirror/Tiptap JSON document and requires the
// root node type to be "doc".
func (d *Document) UnmarshalJSON(data []byte) error {
	type alias Document
	var dec alias
	if err := json.Unmarshal(data, &dec); err != nil {
		return err
	}
	if dec.Type != "doc" {
		return fmt.Errorf("%w: %q", ErrInvalidRoot, dec.Type)
	}

	*d = Document(dec)
	return nil
}

// IsEmpty reports whether the document is nil or contains no visible content
// (no non-whitespace text and no visual leaf nodes such as twemoji or horizontalRule).
func (d *Document) IsEmpty() bool {
	if d == nil {
		return true
	}
	for _, n := range d.Content {
		if !n.isEmpty() {
			return false
		}
	}
	return true
}

func (n *Node) isEmpty() bool {
	if n == nil {
		return true
	}

	switch n.Type {
	case "text":
		return strings.TrimSpace(n.Text) == ""
	case "twemoji", "horizontalRule":
		return false
	case "hardBreak":
		return true
	default:
		for _, child := range n.Content {
			if !child.isEmpty() {
				return false
			}
		}
		return true
	}
}
