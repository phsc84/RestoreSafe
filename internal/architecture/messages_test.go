package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// messageCalls are the functions whose first text is a message: an error, a
// line of the log, or a remedy.
var messageCalls = map[string]bool{
	"problem.New": true, "problem.Errorf": true, "problem.Format": true, "fmt.Errorf": true, "errors.New": true,
	"WithRemedy": true, "WithRemedyOnOwnLine": true, "Info": true, "Warn": true, "Error": true,
}

// badMessage are the words the rules of CONTRIBUTING section 6 replace.
var badMessage = regexp.MustCompile(`(?i)\b(failed to|cannot|could not|successful(ly)?|please)\b|Remedy:|!$`)

// TestMessagesFollowTheRules checks the texts of messages in the source
// (CONTRIBUTING section 6): the words of badMessage, and that a message that
// wraps an error is a problem.Error, which words its cause. win32 is
// exempt: its errors name the Windows function and reach no window.
func TestMessagesFollowTheRules(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	found := 0
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			slash := filepath.ToSlash(path)
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
				strings.Contains(slash, "/testutil/") || strings.Contains(slash, "/interacttest/") || strings.Contains(slash, "/gui/win32/") {
				return nil
			}
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}
				name, text := callName(call), literal(call.Args[0])
				if !messageCalls[name] || text == "" {
					return true
				}
				found++
				pos := fset.Position(call.Pos())
				if bad := badMessage.FindString(text); bad != "" {
					t.Errorf("%s: %q contains %q", pos, text, bad)
				}
				if name == "fmt.Errorf" && strings.Contains(text, "%w") && text[0] >= 'A' && text[0] <= 'Z' {
					t.Errorf("%s: %q wraps an error: use problem.Errorf, which words it", pos, text)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found < 200 {
		t.Fatalf("only %d messages found: does the test still see them?", found)
	}
}

// callName is "pkg.Func" for the packages that make errors, and the method's
// name for any other.
func callName(call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if x, ok := sel.X.(*ast.Ident); ok && (x.Name == "problem" || x.Name == "fmt" || x.Name == "errors") {
		return x.Name + "." + sel.Sel.Name
	}
	return sel.Sel.Name
}

// literal is the text of a string literal, "" for anything else.
func literal(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return ""
	}
	return s
}
