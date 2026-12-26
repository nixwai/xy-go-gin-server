package content

import (
	"errors"

	"github.com/nixwai/xy-go-gin-server/app/response"
	"golang.org/x/net/html"
)

func attrValue(node *html.Node, key string) (string, bool) {
	for _, attr := range node.Attr {
		if attr.Key == key {
			return attr.Val, true
		}
	}
	return "", false
}

func replaceAttrValue(node *html.Node, key, value string) {
	for index := range node.Attr {
		if node.Attr[index].Key == key {
			node.Attr[index].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}
func setAttr(node *html.Node, key, value string) {
	removeAttr(node, key)
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

func removeAttr(node *html.Node, key string) {
	attrs := node.Attr[:0]
	for _, attr := range node.Attr {
		if attr.Key != key {
			attrs = append(attrs, attr)
		}
	}
	node.Attr = attrs
}

func removeNode(node *html.Node) {
	if node.Parent != nil {
		node.Parent.RemoveChild(node)
	}
}

func responseNotFound(message string) error {
	err := response.New(response.CodeNotFound, message)
	err.Status = 404
	return err
}

func isNotFound(err error) bool { return errors.Is(err, gormErrRecordNotFound) }

var gormErrRecordNotFound = errors.New("record not found")
