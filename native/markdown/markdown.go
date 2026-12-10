package markdown

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/r1cardohj/vuedraw/native"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Node is the JSON AST contract between the Go parser and the Vue renderer.
type Node struct {
	Kind      string `json:"kind"`
	Signature string `json:"signature,omitempty"`
	Text      string `json:"text,omitempty"`
	Level     int    `json:"level,omitempty"`
	Language  string `json:"language,omitempty"`
	URL       string `json:"url,omitempty"`
	Title     string `json:"title,omitempty"`
	Ordered   bool   `json:"ordered,omitempty"`
	Start     int    `json:"start,omitempty"`
	Tight     bool   `json:"tight,omitempty"`
	Checked   bool   `json:"checked,omitempty"`
	Alignment string `json:"alignment,omitempty"`
	Children  []Node `json:"children,omitempty"`
}

var parser = goldmark.New(goldmark.WithExtensions(extension.GFM))

// parseFull parses the whole source in one Goldmark pass. Incremental parsing
// (incremental.go) calls it for one cache group when a group misses.
func parseFull(source string) Node {
	reader := text.NewReader([]byte(source))
	document := parser.Parser().Parse(reader)
	root := convert(document, []byte(source))
	for i := range root.Children {
		encoded, _ := json.Marshal(root.Children[i])
		root.Children[i].Signature = fmt.Sprintf("%x", sha256.Sum256(encoded))
	}
	return root
}

func convert(n ast.Node, source []byte) Node {
	out := Node{Kind: kindName(n)}
	switch v := n.(type) {
	case *ast.Heading:
		out.Level = v.Level
	case *ast.Text:
		out.Text = string(v.Segment.Value(source))
	case *ast.String:
		out.Text = string(v.Value)
	case *ast.CodeBlock:
		out.Text = segmentText(v.Lines(), source)
	case *ast.FencedCodeBlock:
		out.Text = segmentText(v.Lines(), source)
		out.Language = string(v.Language(source))
	case *ast.HTMLBlock:
		out.Text = segmentText(v.Lines(), source)
		if v.HasClosure() {
			out.Text += string(v.ClosureLine.Value(source))
		}
	case *ast.RawHTML:
		out.Text = segmentText(v.Segments, source)
	case *ast.Link:
		out.URL = string(v.Destination)
		out.Title = string(v.Title)
	case *ast.Image:
		out.URL = string(v.Destination)
		out.Title = string(v.Title)
	case *ast.AutoLink:
		out.URL = string(v.URL(source))
	case *ast.Emphasis:
		out.Level = v.Level
	case *ast.List:
		out.Ordered = v.IsOrdered()
		out.Start = v.Start
		out.Tight = v.IsTight
	case *east.TaskCheckBox:
		out.Checked = v.IsChecked
	case *east.TableCell:
		out.Alignment = alignmentName(v.Alignment)
	}
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		out.Children = append(out.Children, convert(child, source))
		if t, ok := child.(*ast.Text); ok {
			if t.HardLineBreak() {
				out.Children = append(out.Children, Node{Kind: "hardBreak"})
			} else if t.SoftLineBreak() {
				out.Children = append(out.Children, Node{Kind: "softBreak"})
			}
		}
	}
	return out
}

func kindName(n ast.Node) string {
	switch n.(type) {
	case *ast.Document:
		return "document"
	case *ast.Heading:
		return "heading"
	case *ast.Paragraph:
		return "paragraph"
	case *ast.Text, *ast.String:
		return "text"
	case *ast.CodeBlock, *ast.FencedCodeBlock:
		return "codeBlock"
	case *ast.CodeSpan:
		return "codeSpan"
	case *ast.Emphasis:
		return "emphasis"
	case *ast.Link:
		return "link"
	case *ast.Image:
		return "image"
	case *ast.AutoLink:
		return "autoLink"
	case *ast.Blockquote:
		return "blockquote"
	case *ast.List:
		return "list"
	case *ast.ListItem:
		return "listItem"
	case *ast.ThematicBreak:
		return "thematicBreak"
	case *ast.HTMLBlock:
		return "htmlBlock"
	case *ast.RawHTML:
		return "rawHTML"
	case *east.Table:
		return "table"
	case *east.TableHeader:
		return "tableHeader"
	case *east.TableRow:
		return "tableRow"
	case *east.TableCell:
		return "tableCell"
	case *east.Strikethrough:
		return "strikethrough"
	case *east.TaskCheckBox:
		return "taskCheckBox"
	}
	name := n.Kind().String()
	if name == "" {
		return "unknown"
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func alignmentName(a east.Alignment) string {
	switch a {
	case east.AlignLeft:
		return "left"
	case east.AlignRight:
		return "right"
	case east.AlignCenter:
		return "center"
	}
	return ""
}

func segmentText(segments *text.Segments, source []byte) string {
	if segments == nil {
		return ""
	}
	var builder strings.Builder
	for i := 0; i < segments.Len(); i++ {
		segment := segments.At(i)
		builder.Write(segment.Value(source))
	}
	return builder.String()
}

// Register adds the markdown commands to registry.
func Register(registry *native.Registry) {
	registry.MustRegister("markdown.parse", native.StringHandler(parseCommand))
}

func parseCommand(payload string) (string, error) {
	var request struct {
		Source string `json:"source"`
	}
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		return "", fmt.Errorf("markdown.parse: %w", err)
	}
	encoded, err := json.Marshal(Parse(request.Source))
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
