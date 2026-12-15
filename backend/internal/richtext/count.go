package richtext

// Count returns the character count of the document matching
// @tiptap/extension-character-count's default textSize mode:
// node.textBetween(0, node.content.size, undefined, ' ').length.
func (d *Document) Count() int {
	if d == nil {
		return 0
	}

	total := 0
	for _, n := range d.Content {
		total += n.count()
	}
	return total
}

func (n *Node) count() int {
	if n == nil {
		return 0
	}

	switch n.Type {
	case "text":
		return utf16Len(n.Text)
	case "hardBreak", "horizontalRule", "twemoji":
		// Non-text leaf nodes receive leafText = " " (1 UTF-16 code unit).
		return 1
	case "doc", "paragraph", "heading", "bulletList", "orderedList", "listItem", "blockquote":
		total := 0
		for _, child := range n.Content {
			total += child.count()
		}
		return total
	default:
		return 0
	}
}

// utf16Len counts UTF-16 code units to match JavaScript's string.length.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}
