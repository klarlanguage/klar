package klardoc

import (
	"fmt"

	"github.com/klarlanguage/klar/internal/target"
	"github.com/klarlanguage/klar/internal/version"
)

// File represents a `klardoc.json` file at the root of a project or package.
type File struct {
	// From glas.pack
	// ====

	// The name of the root package. Can be empty
	// Name string `json:"name,omitempty"`
	// The version of the project. Can be nil
	// Version *version.Version `json:"version,omitempty"`
	// The description of the project. Can be empty
	// Description string `json:"description,omitempty"`

	// The subpackages in the project, in the 'pkg' folder
	Packages []*Package `json:"packages,omitempty"`
	*Package            // Top-level package, in the 'src' folder
	// Modules in the 'shared' folder of the project. The 'shared'
	// folder itself may be a module.
	Shared []*Module `json:"shared,omitempty"`
}

type Package struct {
	// The name of the root package.
	Name string `json:"name"`
	// The version of the package.
	Version version.Version `json:"version"`
	// The description of the package.
	Description string `json:"description"`
	// The targets the package supports.
	Targets []target.Target `json:"target,omitzero"`
	// All modules in the package, including ones in the 'src' and 'cmd' folders.
	// Keys are import paths.
	Modules map[string]*Module `json:"modules,omitempty"`

	// TODO: We may need to store URLs to the source code of dependency packages
	// when they're linked to via symbols.
}

type Module struct {
	// The import path of the module. The name of the module is the last part of this.
	// ImportPath string `json:"importPath"`

	// Path to the module on the filesystem. Relative to the package root
	SourcePath string `json:"sourcePath"`
	// Basenames of all Klar files in the module, including those without declarations
	Files []string `json:"files"`
	// Module-level documentation comment (///)
	Doc string `json:"doc"`
	// The objects declared in the module
	Declarations []*Declaration `json:"declarations"`
}

// Declaration Info
// ========

type Declaration struct {
	Name string `json:"name"`
	// Line and column position of the declaration in the source file
	Location        Location        `json:"location"`
	Kind            DeclarationKind `json:"type"`
	Public          bool            `json:"public"` // Whether the object was exported
	DeclarationData `json:"data"`
	Doc             string      `json:"doc"` // Documentation comment for the declaration
	Attributes      *Attributes `json:"attributes,omitempty"`
}

type Location struct {
	File     uint      `json:"file"`     // Index in [Module.Files]
	Position [2]uint32 `json:"position"` // Line and column position. 1-based
}

type Attributes struct {
	Deprecated *Deprecation             `json:"deprecated,omitzero"`
	Target     []target.Target          `json:"target,omitzero"`
	Added      *version.Version         `json:"added,omitzero"`
	External   *ExternalAttribute       `json:"external,omitzero"`
	Name       map[target.Target]string `json:"name,omitzero"`
}

type Deprecation struct {
	// Same as [analysis.Deprecation]

	Reason string          `json:"reason,omitzero"`
	Since  version.Version `json:"since,omitzero"`
	Use    string          `json:"use,omitzero"` // What users should use instead
	// Specific targets this is deprecated on. If not specified, the
	// deprecation applies to all targets.
	On *[]target.Target `json:"on,omitempty"`
}

type ExternalAttribute struct {
	// Targets the object is externally implemented on
	Targets []target.Target `json:"targets"`
}

// Declaration kinds
// ===========

type DeclarationKind uint8

const (
	KindVariable DeclarationKind = iota
	KindConstant
	KindFunction
	KindFunctionAlias
	KindStruct
	KindTypeAlias
	KindEnum
	KindInterface
	KindTag
)

func (kind DeclarationKind) String() string {
	return map[DeclarationKind]string{
		KindVariable:      "variable",
		KindConstant:      "constant",
		KindFunction:      "function",
		KindFunctionAlias: "functionAlias",
		KindStruct:        "struct",
		KindTypeAlias:     "typeAlias",
		KindEnum:          "enum",
		KindInterface:     "interface",
		KindTag:           "tag",
	}[kind]
}

func (kind *DeclarationKind) UnmarshalText(b []byte) error {
	kindMap := map[string]DeclarationKind{
		"variable":      KindVariable,
		"constant":      KindConstant,
		"function":      KindFunction,
		"functionAlias": KindFunctionAlias,
		"struct":        KindStruct,
		"typeAlias":     KindTypeAlias,
		"enum":          KindEnum,
		"interface":     KindInterface,
		"tag":           KindTag,
	}
	var ok bool
	if *kind, ok = kindMap[string(b)]; ok {
		return nil
	}
	return fmt.Errorf("invalid DeclarationKind: %q", b)
}

func (kind DeclarationKind) MarshalText() ([]byte, error) {
	return []byte(kind.String()), nil
}

type DeclarationData interface {
	decl()
}

type VariableDeclaration struct {
	// Explicit or inferred type of the variable/constant
	Type Type `json:"type,omitzero"`
	// Formatted value of the variable/constant
	Value Value `json:"value"`
}

type ConstantDeclaration VariableDeclaration

type FunctionDeclaration struct {
	Parameters []*FunctionParameter `json:"parameters"`
	Returns    Type                 `json:"returns"`
}

type FunctionParameter struct {
	// A label and variable name may be separated by a space.
	Name    string `json:"name"`
	Type    Type   `json:"type"` // Variadic type allowed
	Default *Value `json:"default,omitzero"`
	Doc     string `json:"doc,omitempty"`
}

type FunctionAliasDeclaration struct {
	Target Symbol `json:"target"`
}

type StructDeclaration struct {
	// Struct types the struct inherits
	Inherits *[]Symbol `json:"inherits,omitempty"`
	// Interface types the struct publicly implements
	Implements *[]Symbol      `json:"implements,omitempty"`
	Fields     []*StructField `json:"fields"`
	Methods    []*Method      `json:"methods,omitempty"`
}

type StructField struct {
	Name string `json:"name"` // If Name begins with '_', the field isn't public
	// Line and column position of the declaration in the source file
	Location   Location    `json:"location"`
	Readonly   bool        `json:"readonly,omitzero"`
	Doc        string      `json:"doc,omitempty"` // Documentation comment for the declaration
	Attributes *Attributes `json:"attributes,omitempty"`
	Type       Type        `json:"type"`
	Default    *Value      `json:"default,omitempty"`
}

type Method struct {
	Name string `json:"name"`
	// Line and column position of the declaration in the source file
	Location   Location    `json:"location"`
	Public     bool        `json:"public"`        // Whether the object was exported
	Doc        string      `json:"doc,omitempty"` // Documentation comment for the declaration
	Attributes *Attributes `json:"attributes,omitempty"`
	FunctionDeclaration
}

type TypeAliasDeclaration struct {
	Type Type `json:"type"`
}

type EnumDeclaration struct {
	Items []*EnumItem `json:"items"`
}

type EnumItem struct {
	Name   string              `json:"name"`
	Doc    string              `json:"doc,omitzero"`
	Params []EnumItemParameter `json:"params,omitempty"`
}

type EnumItemParameter struct {
	Name string `json:"name,omitempty"`
	Type Type   `json:"type"`
	Doc  string `json:"doc,omitzero"`
}

type InterfaceDeclaration struct {
	// Struct types the struct inherits
	Inherits *[]Symbol `json:"inherits,omitempty"`
	// Interface types the struct publicly implements
	Implements *[]Symbol       `json:"implements,omitempty"`
	Fields     []InterfaceItem `json:"fields"`
}

// Implemented by [*InterfaceField] and [*Method]
type InterfaceItem interface {
	intfItem()
}

func (*InterfaceField) intfItem() {}
func (*Method) intfItem()         {}

type InterfaceField struct {
	Name string `json:"name"` // If Name begins with '_', the field isn't public
	// Line and column position of the declaration in the source file
	Location   Location    `json:"location"`
	Doc        string      `json:"doc,omitempty"` // Documentation comment for the declaration
	Attributes *Attributes `json:"attributes,omitempty"`
	Default    *Value      `json:"default,omitempty"`
}

type TagDeclaration struct {
	Implements *[]Symbol `json:"implements"`
}

func (*VariableDeclaration) decl()      {}
func (*ConstantDeclaration) decl()      {}
func (*FunctionDeclaration) decl()      {}
func (*FunctionAliasDeclaration) decl() {}
func (*StructDeclaration) decl()        {}
func (TypeAliasDeclaration) decl()      {}
func (*InterfaceDeclaration) decl()     {}
func (TagDeclaration) decl()            {}

// Other Info
// =======

// A Type represents a Klar type.
type Type struct {
	Type string `json:"type"` // Formatted Klar syntax
	// Links (values) to symbols (keys) used in Type. Values are symbol references.
	References map[string]string `json:"references,omitempty"`
}

// A Value represents a Klar expression.
type Value struct {
	Expression string `json:"expression"` // Formatted Klar syntax
	// Links (values) to symbols (keys) used in Expression.
	References map[string]Symbol `json:"references,omitempty"`
}

// Symbol represents a symbol reference.
type Symbol string
