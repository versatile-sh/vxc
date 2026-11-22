// Package schema is the declarative description of the vxc_parser node kinds, and the generator that turns it into the
// node store's kinds, constructors, accessors and visitors and into the go/ast converter.
package schema

// FieldType says how a field is stored in its 32-bit word and what it means.
type FieldType uint8

// The field types.
const (
	// Node is a child node id; 0 means none.
	Node FieldType = iota
	// List is an index into File.Extra holding a length and that many node ids.
	List
	// Token is a token index; NoTok means none.
	Token
	// Group is a comment group number; 0 means none, n means File.Groups[n-1].
	Group
	// Flag is a small integer converted to the go/ast field's type.
	Flag
	// Pos is a source offset plus one; 0 means no position.
	Pos
)

// Field is one 32-bit field of a node kind.
type Field struct {
	// Name is the accessor name.
	Name string
	// Type is the storage type.
	Type FieldType
	// Go is the go/ast field it converts to; empty when the converter does not map it.
	Go string
	// GoType is the go/ast type of a Node field or of a List element ("Expr", "*Ident"), or the type of a Flag field
	// ("bool", "ChanDir").
	GoType string
	// Op names the go/ast field that gets this Token field's kind as a token.Token, ILLEGAL when absent.
	Op string
}

// Kind is one node kind.
type Kind struct {
	// Name is the kind's name, the go/ast type it converts to unless Custom is set.
	Name string
	// Iface is the go/ast interface the converted node satisfies: "Expr", "Decl", "Spec" or "Stmt"; empty for others.
	Iface string
	// Tok names the go/ast field that gets the position of the node's main token; empty when it maps to none.
	Tok string
	// Op names the go/ast field that gets the main token's kind as a token.Token.
	Op string
	// Text names the go/ast field that gets the main token's text.
	Text string
	// End names the go/ast field that gets the position just after the main token.
	End string
	// Fields are the stored fields after the main token.
	Fields []Field
	// Custom marks a kind whose conversion is written by hand.
	Custom bool
	// Doc describes the kind and its main token.
	Doc string
}

// Kinds is the schema: every node kind, in the order of their numeric values (0 is reserved for "no node").
var Kinds = []Kind{
	{Name: "Root", Custom: true, Doc: "the source file, node 1; the main token is the package keyword",
		Fields: []Field{{Name: "Doc", Type: Group}, {Name: "Name", Type: Node, GoType: "*Ident"}, {Name: "Decls", Type: List, GoType: "Decl"}}},
	{Name: "Ident", Iface: "Expr", Custom: true, Doc: "an identifier; the main token is the identifier, or none for a name the parser made up at Pos",
		Fields: []Field{{Name: "NameID", Type: Flag}, {Name: "Pos", Type: Pos}}},
	{Name: "BasicLit", Iface: "Expr", Tok: "ValuePos", Op: "Kind", Text: "Value", End: "ValueEnd", Doc: "a literal; the main token is the literal"},
	{Name: "EmptyPath", Iface: "Expr", Custom: true, Doc: "the empty path of an import without one; the main token is where the path was expected"},
	{Name: "BadExpr", Iface: "Expr", Doc: "a syntax error in an expression; no main token",
		Fields: []Field{{Name: "From", Type: Pos, Go: "From"}, {Name: "To", Type: Pos, Go: "To"}}},
	{Name: "Ellipsis", Iface: "Expr", Tok: "Ellipsis", Doc: "an ellipsis in a parameter list or an array length; the main token is the ellipsis",
		Fields: []Field{{Name: "Elt", Type: Node, Go: "Elt", GoType: "Expr"}}},
	{Name: "FuncLit", Iface: "Expr", Doc: "a function literal; the main token is the func keyword",
		Fields: []Field{{Name: "Type", Type: Node, Go: "Type", GoType: "*FuncType"}, {Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "CompositeLit", Iface: "Expr", Tok: "Lbrace", Doc: "a composite literal; the main token is the opening brace",
		Fields: []Field{{Name: "Type", Type: Node, Go: "Type", GoType: "Expr"}, {Name: "Elts", Type: List, Go: "Elts", GoType: "Expr"},
			{Name: "Rbrace", Type: Token, Go: "Rbrace"}}},
	{Name: "ParenExpr", Iface: "Expr", Tok: "Lparen", Doc: "a parenthesized expression; the main token is the opening parenthesis",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Rparen", Type: Token, Go: "Rparen"}}},
	{Name: "SelectorExpr", Iface: "Expr", Doc: "a selector; the main token is the period",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Sel", Type: Node, Go: "Sel", GoType: "*Ident"}}},
	{Name: "IndexExpr", Iface: "Expr", Tok: "Lbrack", Doc: "an index or a single type argument; the main token is the opening bracket",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Index", Type: Node, Go: "Index", GoType: "Expr"},
			{Name: "Rbrack", Type: Token, Go: "Rbrack"}}},
	{Name: "IndexListExpr", Iface: "Expr", Tok: "Lbrack", Doc: "several type arguments; the main token is the opening bracket",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Indices", Type: List, Go: "Indices", GoType: "Expr"},
			{Name: "Rbrack", Type: Token, Go: "Rbrack"}}},
	{Name: "SliceExpr", Iface: "Expr", Tok: "Lbrack", Doc: "a slice expression; the main token is the opening bracket",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Low", Type: Node, Go: "Low", GoType: "Expr"},
			{Name: "High", Type: Node, Go: "High", GoType: "Expr"}, {Name: "Max", Type: Node, Go: "Max", GoType: "Expr"},
			{Name: "Slice3", Type: Flag, Go: "Slice3", GoType: "bool"}, {Name: "Rbrack", Type: Token, Go: "Rbrack"}}},
	{Name: "TypeAssertExpr", Iface: "Expr", Tok: "Lparen", Doc: "a type assertion; the main token is the opening parenthesis",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Type", Type: Node, Go: "Type", GoType: "Expr"},
			{Name: "Rparen", Type: Token, Go: "Rparen"}}},
	{Name: "CallExpr", Iface: "Expr", Tok: "Lparen", Doc: "a call or a conversion; the main token is the opening parenthesis",
		Fields: []Field{{Name: "Fun", Type: Node, Go: "Fun", GoType: "Expr"}, {Name: "Args", Type: List, Go: "Args", GoType: "Expr"},
			{Name: "Ellipsis", Type: Token, Go: "Ellipsis"}, {Name: "Rparen", Type: Token, Go: "Rparen"}}},
	{Name: "StarExpr", Iface: "Expr", Tok: "Star", Doc: "a pointer type or an indirection; the main token is the star",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}}},
	{Name: "UnaryExpr", Iface: "Expr", Tok: "OpPos", Op: "Op", Doc: "a unary expression; the main token is the operator",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}}},
	{Name: "BinaryExpr", Iface: "Expr", Tok: "OpPos", Op: "Op", Doc: "a binary expression; the main token is the operator",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Y", Type: Node, Go: "Y", GoType: "Expr"}}},
	{Name: "MisplacedAssign", Iface: "Expr", Custom: true, Doc: "an = where an expression continues, which go/parser reads as ==; the main token is the =",
		Fields: []Field{{Name: "X", Type: Node, GoType: "Expr"}, {Name: "Y", Type: Node, GoType: "Expr"}}},
	{Name: "KeyValueExpr", Iface: "Expr", Tok: "Colon", Doc: "a key-value pair of a composite literal; the main token is the colon",
		Fields: []Field{{Name: "Key", Type: Node, Go: "Key", GoType: "Expr"}, {Name: "Value", Type: Node, Go: "Value", GoType: "Expr"}}},
	{Name: "ArrayType", Iface: "Expr", Tok: "Lbrack", Doc: "an array or slice type; the main token is the opening bracket",
		Fields: []Field{{Name: "Len", Type: Node, Go: "Len", GoType: "Expr"}, {Name: "Elt", Type: Node, Go: "Elt", GoType: "Expr"}}},
	{Name: "StructType", Iface: "Expr", Tok: "Struct", Doc: "a struct type; the main token is the struct keyword",
		Fields: []Field{{Name: "Fields", Type: Node, Go: "Fields", GoType: "*FieldList"}}},
	{Name: "FuncType", Iface: "Expr", Tok: "Func", Doc: "a function type; the main token is the func keyword, or none in a method or a function declaration without one",
		Fields: []Field{{Name: "TypeParams", Type: Node, Go: "TypeParams", GoType: "*FieldList"}, {Name: "Params", Type: Node, Go: "Params", GoType: "*FieldList"},
			{Name: "Results", Type: Node, Go: "Results", GoType: "*FieldList"}}},
	{Name: "InterfaceType", Iface: "Expr", Tok: "Interface", Doc: "an interface type; the main token is the interface keyword",
		Fields: []Field{{Name: "Methods", Type: Node, Go: "Methods", GoType: "*FieldList"}}},
	{Name: "MapType", Iface: "Expr", Tok: "Map", Doc: "a map type; the main token is the map keyword",
		Fields: []Field{{Name: "Key", Type: Node, Go: "Key", GoType: "Expr"}, {Name: "Value", Type: Node, Go: "Value", GoType: "Expr"}}},
	{Name: "ChanType", Iface: "Expr", Tok: "Begin", Doc: "a channel type; the main token is the chan keyword or the leading arrow",
		Fields: []Field{{Name: "Value", Type: Node, Go: "Value", GoType: "Expr"}, {Name: "Arrow", Type: Token, Go: "Arrow"},
			{Name: "Dir", Type: Flag, Go: "Dir", GoType: "ChanDir"}}},
	{Name: "Field", Doc: "a field, parameter, result or method; no main token",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Names", Type: List, Go: "Names", GoType: "*Ident"},
			{Name: "Type", Type: Node, Go: "Type", GoType: "Expr"}, {Name: "Tag", Type: Node, Go: "Tag", GoType: "*BasicLit"},
			{Name: "Comment", Type: Group, Go: "Comment"}}},
	{Name: "FieldList", Tok: "Opening", Doc: "a list of fields; the main token is the opening bracket, or none for an unparenthesized result",
		Fields: []Field{{Name: "List", Type: List, Go: "List", GoType: "*Field"}, {Name: "Closing", Type: Token, Go: "Closing"}}},
	{Name: "ImportSpec", Iface: "Spec", Doc: "an import; no main token",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Name", Type: Node, Go: "Name", GoType: "*Ident"},
			{Name: "Path", Type: Node, Go: "Path", GoType: "*BasicLit"}, {Name: "Comment", Type: Group, Go: "Comment"}}},
	{Name: "ValueSpec", Iface: "Spec", Doc: "a constant or variable spec; no main token",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Names", Type: List, Go: "Names", GoType: "*Ident"},
			{Name: "Type", Type: Node, Go: "Type", GoType: "Expr"}, {Name: "Values", Type: List, Go: "Values", GoType: "Expr"},
			{Name: "Comment", Type: Group, Go: "Comment"}}},
	{Name: "TypeSpec", Iface: "Spec", Doc: "a type spec; no main token",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Name", Type: Node, Go: "Name", GoType: "*Ident"},
			{Name: "TypeParams", Type: Node, Go: "TypeParams", GoType: "*FieldList"}, {Name: "Assign", Type: Token, Go: "Assign"},
			{Name: "Type", Type: Node, Go: "Type", GoType: "Expr"}, {Name: "Comment", Type: Group, Go: "Comment"}}},
	{Name: "BadDecl", Iface: "Decl", Doc: "a syntax error in a declaration; no main token",
		Fields: []Field{{Name: "From", Type: Pos, Go: "From"}, {Name: "To", Type: Pos, Go: "To"}}},
	{Name: "GenDecl", Iface: "Decl", Tok: "TokPos", Op: "Tok", Doc: "an import, const, type or var declaration; the main token is the keyword",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Lparen", Type: Token, Go: "Lparen"},
			{Name: "Specs", Type: List, Go: "Specs", GoType: "Spec"}, {Name: "Rparen", Type: Token, Go: "Rparen"}}},
	{Name: "FuncDecl", Iface: "Decl", Doc: "a function or method declaration; the main token is the func keyword",
		Fields: []Field{{Name: "Doc", Type: Group, Go: "Doc"}, {Name: "Recv", Type: Node, Go: "Recv", GoType: "*FieldList"},
			{Name: "Name", Type: Node, Go: "Name", GoType: "*Ident"}, {Name: "Type", Type: Node, Go: "Type", GoType: "*FuncType"},
			{Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "BadStmt", Iface: "Stmt", Doc: "a syntax error in a statement; no main token",
		Fields: []Field{{Name: "From", Type: Pos, Go: "From"}, {Name: "To", Type: Pos, Go: "To"}}},
	{Name: "DeclStmt", Iface: "Stmt", Doc: "a declaration in a block; no main token",
		Fields: []Field{{Name: "Decl", Type: Node, Go: "Decl", GoType: "Decl"}}},
	{Name: "EmptyStmt", Iface: "Stmt", Tok: "Semicolon", Doc: "an empty statement; the main token is the semicolon or the closing brace",
		Fields: []Field{{Name: "Implicit", Type: Flag, Go: "Implicit", GoType: "bool"}}},
	{Name: "LabeledStmt", Iface: "Stmt", Tok: "Colon", Doc: "a labeled statement; the main token is the colon",
		Fields: []Field{{Name: "Label", Type: Node, Go: "Label", GoType: "*Ident"}, {Name: "Stmt", Type: Node, Go: "Stmt", GoType: "Stmt"}}},
	{Name: "ExprStmt", Iface: "Stmt", Doc: "an expression statement; no main token",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}}},
	{Name: "SendStmt", Iface: "Stmt", Tok: "Arrow", Doc: "a send; the main token is the arrow",
		Fields: []Field{{Name: "Chan", Type: Node, Go: "Chan", GoType: "Expr"}, {Name: "Value", Type: Node, Go: "Value", GoType: "Expr"}}},
	{Name: "IncDecStmt", Iface: "Stmt", Tok: "TokPos", Op: "Tok", Doc: "an increment or decrement; the main token is the operator",
		Fields: []Field{{Name: "X", Type: Node, Go: "X", GoType: "Expr"}}},
	{Name: "AssignStmt", Iface: "Stmt", Tok: "TokPos", Op: "Tok", Doc: "an assignment or short variable declaration; the main token is the operator",
		Fields: []Field{{Name: "Lhs", Type: List, Go: "Lhs", GoType: "Expr"}, {Name: "Rhs", Type: List, Go: "Rhs", GoType: "Expr"}}},
	{Name: "GoStmt", Iface: "Stmt", Tok: "Go", Doc: "a go statement; the main token is the go keyword",
		Fields: []Field{{Name: "Call", Type: Node, Go: "Call", GoType: "*CallExpr"}}},
	{Name: "DeferStmt", Iface: "Stmt", Tok: "Defer", Doc: "a defer statement; the main token is the defer keyword",
		Fields: []Field{{Name: "Call", Type: Node, Go: "Call", GoType: "*CallExpr"}}},
	{Name: "ReturnStmt", Iface: "Stmt", Tok: "Return", Doc: "a return statement; the main token is the return keyword",
		Fields: []Field{{Name: "Results", Type: List, Go: "Results", GoType: "Expr"}}},
	{Name: "BranchStmt", Iface: "Stmt", Tok: "TokPos", Op: "Tok", Doc: "a break, continue, goto or fallthrough; the main token is the keyword",
		Fields: []Field{{Name: "Label", Type: Node, Go: "Label", GoType: "*Ident"}}},
	{Name: "BlockStmt", Iface: "Stmt", Tok: "Lbrace", Doc: "a block; the main token is the opening brace; Lazy is set while a function body is not parsed",
		Fields: []Field{{Name: "List", Type: List, Go: "List", GoType: "Stmt"}, {Name: "Rbrace", Type: Token, Go: "Rbrace"},
			{Name: "Lazy", Type: Flag}}},
	{Name: "IfStmt", Iface: "Stmt", Tok: "If", Doc: "an if statement; the main token is the if keyword",
		Fields: []Field{{Name: "Init", Type: Node, Go: "Init", GoType: "Stmt"}, {Name: "Cond", Type: Node, Go: "Cond", GoType: "Expr"},
			{Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}, {Name: "Else", Type: Node, Go: "Else", GoType: "Stmt"}}},
	{Name: "CaseClause", Iface: "Stmt", Tok: "Case", Doc: "a case of a switch; the main token is the case or default keyword",
		Fields: []Field{{Name: "List", Type: List, Go: "List", GoType: "Expr"}, {Name: "Colon", Type: Token, Go: "Colon"},
			{Name: "Body", Type: List, Go: "Body", GoType: "Stmt"}}},
	{Name: "SwitchStmt", Iface: "Stmt", Tok: "Switch", Doc: "an expression switch; the main token is the switch keyword",
		Fields: []Field{{Name: "Init", Type: Node, Go: "Init", GoType: "Stmt"}, {Name: "Tag", Type: Node, Go: "Tag", GoType: "Expr"},
			{Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "TypeSwitchStmt", Iface: "Stmt", Tok: "Switch", Doc: "a type switch; the main token is the switch keyword",
		Fields: []Field{{Name: "Init", Type: Node, Go: "Init", GoType: "Stmt"}, {Name: "Assign", Type: Node, Go: "Assign", GoType: "Stmt"},
			{Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "CommClause", Iface: "Stmt", Tok: "Case", Doc: "a case of a select; the main token is the case or default keyword",
		Fields: []Field{{Name: "Comm", Type: Node, Go: "Comm", GoType: "Stmt"}, {Name: "Colon", Type: Token, Go: "Colon"},
			{Name: "Body", Type: List, Go: "Body", GoType: "Stmt"}}},
	{Name: "SelectStmt", Iface: "Stmt", Tok: "Select", Doc: "a select statement; the main token is the select keyword",
		Fields: []Field{{Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "ForStmt", Iface: "Stmt", Tok: "For", Doc: "a for statement; the main token is the for keyword",
		Fields: []Field{{Name: "Init", Type: Node, Go: "Init", GoType: "Stmt"}, {Name: "Cond", Type: Node, Go: "Cond", GoType: "Expr"},
			{Name: "Post", Type: Node, Go: "Post", GoType: "Stmt"}, {Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
	{Name: "RangeStmt", Iface: "Stmt", Tok: "For", Doc: "a for range statement; the main token is the for keyword",
		Fields: []Field{{Name: "Key", Type: Node, Go: "Key", GoType: "Expr"}, {Name: "Value", Type: Node, Go: "Value", GoType: "Expr"},
			{Name: "TokPos", Type: Token, Go: "TokPos", Op: "Tok"}, {Name: "Range", Type: Token, Go: "Range"},
			{Name: "X", Type: Node, Go: "X", GoType: "Expr"}, {Name: "Body", Type: Node, Go: "Body", GoType: "*BlockStmt"}}},
}
