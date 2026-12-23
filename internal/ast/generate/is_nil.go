package main

import (
	"bytes"
	"fmt"
)

func GenerateIsNil(b *bytes.Buffer, nodes NodeList, pkg Package) error {
	fmt.Fprintln(b, Header)
	for _, node := range nodes {
		if node.Name() == "Identifier" {
			continue
		}
		fmt.Fprintf(b, "func (n *%s) IsNil() bool { return n == nil }\n", node.Name())
	}
	return nil
}
