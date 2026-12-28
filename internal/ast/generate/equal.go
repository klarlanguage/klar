package main

import "bytes"

const equalTemplate = Header + `
import "slices"

{{ range .}}
{{- if eq .Name "Identifier" "Operator" "BaseNode" }} {{continue}} {{end -}}
func (a *{{.Name}}) Equal(b2 Node) bool {
	b, ok := b2.(*{{.Name}})
	if !ok {
		return false
	}
	if a == nil || b == nil {
		return a == b
	}
{{- range (ToStruct .).Fields}}
	{{- if eq .Name "BaseNode"}}
	{{- else if IsPointerNamed .Type "ast.Identifier" }}
	if !equalNodePointers(a.{{.Name}}, b.{{.Name}}) {
		return false
	}
	{{- else if or (HasName .Type "ast.Identifier") (HasName .Type "ast.Operator") }}
	if !a.{{.Name}}.Equal(b.{{.Name}}) {
		return false
	}
	{{- else if IsNode .Type}}
	if !a.{{.Name}}.Equal(b.{{.Name}}) {
		return false
	}
	{{- else if IsNodeSlice .Type}}
	if !EqualNodeSlices(a.{{.Name}}, b.{{.Name}}) {
		return false
	}
	{{- else if IsOperatorSlice .Type}}
	if !slices.EqualFunc(a.{{.Name}}, b.{{.Name}}, Operator.Equal) {
		return false
	}
	{{- else if Is2DNodeSlice .Type}}
	if !slices.EqualFunc(a.{{.Name}}, b.{{.Name}}, EqualNodeSlices) {
		return false
	}
	{{- else if Is2DSlice .Type}}
	if !slices.EqualFunc(a.{{.Name}}, b.{{.Name}}, slices.Equal) {
		return false
	}
	{{- else if IsSlice .Type}}
	if !slices.Equal(a.{{.Name}}, b.{{.Name}}) {
		return false
	}
	{{- else if IsPointerToSlice .Type -}}
		{{- $slice := PointerElem .Type -}}
		{{- if IsNodeSlice $slice }}
		if !equalPointers(a.{{.Name}}, b.{{.Name}}, EqualNodeSlices) {
			return false
		}
		{{- else if IsOperatorSlice $slice }}
		if !equalSlicePointers(a.{{.Name}}, b.{{.Name}}, Operator.Equal) {
			return false
		}
		{{- else if Is2DNodeSlice $slice }}
		if !equalSlicePointers(a.{{.Name}}, b.{{.Name}}, EqualNodeSlices) {
			return false
		}
		{{- else if Is2DSlice $slice }}
		if !equalSlicePointers(a.{{.Name}}, b.{{.Name}}, slices.Equal) {
			return false
		}
		{{- else if IsSlice $slice }}
		if !equalPointers(a.{{.Name}}, b.{{.Name}}, slices.Equal) {
			return false
		}
		{{- end -}}
	{{- else}}
	if a.{{.Name}} != b.{{.Name}} {
		return false
	}
	{{- end}}
{{- end}}
	return true
}
	
{{end -}}
`

func GenerateEqual(b *bytes.Buffer, nodes NodeList, pkg Package) error {
	return newTemplate("equal", equalTemplate).Execute(b, nodes)
}
