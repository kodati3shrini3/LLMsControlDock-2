// Package main tells Go that this test file belongs to the same program as modelops.go and load.go.
package main

import ( // import lists the packages this test file uses.
	// go/ast walks the parsed source code.
	"go/ast"
	// go/parser reads Go source files.
	"go/parser"
	// go/token holds the file set the parser needs.
	"go/token"
	// strconv turns the quoted import paths into plain text.
	"strconv"
	// testing runs the checks.
	"testing"
) // end of the import list

// TestBackendFileStaysFreeOfTheWebLayer checks the boundary between the backend and the UI: the backend files may import only context, net/url and time, so they can never write a page, read a cookie or use a template.
func TestBackendFileStaysFreeOfTheWebLayer(t *testing.T) {
	// The only packages the backend files may use.
	allowed := map[string]bool{"context": true, "net/url": true, "time": true}
	// Check each backend file.
	for _, name := range []string{"modelops.go", "deleteops.go", "gearops.go"} {
		// The parser needs a file set.
		fset := token.NewFileSet()
		// Read only the import lines of the backend file.
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		// The file must be readable.
		if err != nil {
			// Stop the test.
			t.Fatalf("cannot read %s: %v", name, err)
		} // end of the read check
		// Check every import.
		for _, imp := range file.Imports {
			// The import path without its quotes.
			path, err := strconv.Unquote(imp.Path.Value)
			// A path that cannot be read is a failure.
			if err != nil {
				// Report it.
				t.Errorf("odd import %s", imp.Path.Value)
				// Next import.
				continue
			} // end of the path check
			// Anything else crosses the boundary.
			if !allowed[path] {
				// Report it.
				t.Errorf("%s imports %q; the backend must not depend on the web layer", name, path)
			} // end of the allowed check
		} // end of the import loop
	} // end of the file loop
} // end of TestBackendFileStaysFreeOfTheWebLayer

// TestHandlersGoThroughTheBackend checks the other direction: the load, unload, delete and settings handler builders must not read or change Ollama themselves; they call the functions in modelops.go and draw the answer.
func TestHandlersGoThroughTheBackend(t *testing.T) {
	// The handler builders that have been split so far, with the file each lives in.
	builders := map[string]string{"loadHandlers": "load.go", "unloadHandlers": "unload.go", "deleteHandlers": "delete.go", "gearHandlers": "gear.go"}
	// Calls that belong to the backend only.
	banned := map[string]bool{
		// Reading Ollama.
		"fetchInstalled": true, "fetchLoaded": true,
		// Searching what was read.
		"findInstalled": true, "findLoaded": true,
		// Changing Ollama.
		"loadModel": true, "loadModelKeep": true, "unloadModel": true,
		// Checking the result afterwards.
		"waitUntilLoaded": true, "waitUntilGone": true,
		// Deleting, the parameter snapshot and the library check.
		"deleteModel": true, "fetchShow": true, "checkLibrary": true, "snapshotFrom": true,
		// Saving the settings.
		"createWithParams": true,
	} // end of the banned list
	// Check each builder.
	for name, file := range builders {
		// A file set per file.
		fset := token.NewFileSet()
		// Parse the whole file.
		f, err := parser.ParseFile(fset, file, nil, 0)
		// The file must be readable.
		if err != nil {
			// Stop the test.
			t.Fatalf("cannot read %s: %v", file, err)
		} // end of the read check
		// Whether the builder was found at all, so a rename cannot silently skip the check.
		found := false
		// Look at every top-level declaration.
		for _, decl := range f.Decls {
			// Only functions are of interest.
			fn, ok := decl.(*ast.FuncDecl)
			// Skip the rest, and other functions.
			if !ok || fn.Name.Name != name {
				// Next declaration.
				continue
			} // end of the function check
			// The builder exists.
			found = true
			// Walk everything inside it.
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				// Only calls matter.
				call, ok := n.(*ast.CallExpr)
				// Not a call: go on.
				if !ok {
					// Keep walking.
					return true
				} // end of the call check
				// Only plain function names are checked.
				id, ok := call.Fun.(*ast.Ident)
				// A method call or something else: go on.
				if !ok {
					// Keep walking.
					return true
				} // end of the name check
				// A backend call inside the UI builder crosses the boundary.
				if banned[id.Name] {
					// Report it with the position.
					t.Errorf("%s: %s calls %s directly; it must go through the backend files (modelops.go, deleteops.go, gearops.go)", fset.Position(call.Pos()), name, id.Name)
				} // end of the banned check
				// Keep walking.
				return true
			}) // end of the walk
		} // end of the declaration loop
		// The builder must exist.
		if !found {
			// Report it.
			t.Errorf("%s not found in %s; update the boundary test", name, file)
		} // end of the found check
	} // end of the builder loop
} // end of TestHandlersGoThroughTheBackend
