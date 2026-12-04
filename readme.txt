clearc64/
├── cmd/
│   └── clearc64/
│       └── main.go                 # CLI (unchanged logic, just calls compiler.Compile)
├── lexer/
│   └── lexer.go                    # token types, Lexer, keyword map
├── ast/
│   └── ast.go                      # Expr, Stmt interfaces + core node types
├── parser/
│   ├── parser.go                   # recursive descent parser, hooks
│   └── hooks.go                    # extension registries
├── symtab/
│   └── symtab.go                   # VarInfo, FuncInfo, SymbolTable, lookup
├── codegen/
│   ├── codegen.go                  # CodeGen interface, dispatch for core nodes
│   └── x86_64.go                   # full x86-64 code generator
├── compiler/
│   └── compiler.go                 # Compile() pipeline, init all extensions
└── forloop/
    ├── ast.go                      # ForStmt, Block nodes
    ├── parser.go                   # parseForLoop hook
    └── codegen.go                  # genForLoop, genBlock handlers
