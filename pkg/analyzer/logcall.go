package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"golang.org/x/tools/go/analysis"

	"github.com/egefr/loglint/pkg/analyzer/rules"
)

// LogCallInfo holds extracted message info from a detected log call.
type LogCallInfo struct {
	Messages []rules.MessageInfo
}

// DetectLogCall inspects a CallExpr and returns extracted message info
// if the call is a recognized logging function/method, or nil otherwise.
func DetectLogCall(pass *analysis.Pass, call *ast.CallExpr) *LogCallInfo {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := sel.Sel.Name

	pkgPath, typeName := resolveReceiver(pass, sel)
	if pkgPath == "" {
		return nil
	}

	msgIdx, ok := messageIndex(pkgPath, typeName, methodName)
	if !ok {
		return nil
	}

	if len(call.Args) <= msgIdx {
		return nil
	}

	msgs := extractMessages(call.Args[msgIdx])
	if len(msgs) == 0 {
		return nil
	}

	return &LogCallInfo{Messages: msgs}
}

// resolveReceiver determines the package path and type name for a selector expr.
// For package-level calls (e.g. slog.Info), typeName is empty.
// For method calls (e.g. logger.Info), typeName is the receiver type name.
func resolveReceiver(pass *analysis.Pass, sel *ast.SelectorExpr) (pkgPath, typeName string) {
	// Package-level function: slog.Info(...), zap.L().Info(...)
	if ident, ok := sel.X.(*ast.Ident); ok {
		if obj := pass.TypesInfo.ObjectOf(ident); obj != nil {
			if pkgName, ok := obj.(*types.PkgName); ok {
				return pkgName.Imported().Path(), ""
			}
		}
	}

	// Method call on a typed receiver
	typ := pass.TypesInfo.TypeOf(sel.X)
	if typ == nil {
		return "", ""
	}

	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}

	named, ok := typ.(*types.Named)
	if !ok {
		return "", ""
	}

	obj := named.Obj()
	if obj.Pkg() == nil {
		return "", ""
	}

	return obj.Pkg().Path(), obj.Name()
}

// messageIndex returns the argument index of the log message for the
// given package/type/method combination. The second return value is
// false if the method is not a recognized log call.
func messageIndex(pkgPath, typeName, method string) (int, bool) {
	switch {
	// log/slog package-level functions and *slog.Logger methods
	case pkgPath == "log/slog" && (typeName == "" || typeName == "Logger"):
		switch method {
		case "Debug", "Info", "Warn", "Error":
			return 0, true
		case "DebugContext", "InfoContext", "WarnContext", "ErrorContext":
			return 1, true
		case "Log":
			return 2, true
		}

	// *zap.Logger methods
	case pkgPath == "go.uber.org/zap" && (typeName == "" || typeName == "Logger"):
		switch method {
		case "Debug", "Info", "Warn", "Error", "DPanic", "Fatal", "Panic":
			return 0, true
		}

	// *zap.SugaredLogger methods
	case pkgPath == "go.uber.org/zap" && typeName == "SugaredLogger":
		switch method {
		case "Debugf", "Infof", "Warnf", "Errorf", "DPanicf", "Fatalf", "Panicf",
			"Debugw", "Infow", "Warnw", "Errorw", "DPanicw", "Fatalw", "Panicw":
			return 0, true
		}
	}
	return 0, false
}

// extractMessages recursively walks the expression tree to collect all
// string literal MessageInfo values. Handles plain literals and + concatenation.
func extractMessages(expr ast.Expr) []rules.MessageInfo {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return nil
		}
		value, err := strconv.Unquote(e.Value)
		if err != nil {
			return nil
		}
		return []rules.MessageInfo{{
			Pos:        e.Pos(),
			End:        e.End(),
			Value:      value,
			RawLiteral: e.Value,
			InConcat:   false,
		}}

	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return nil
		}
		var msgs []rules.MessageInfo
		for _, part := range extractMessages(e.X) {
			part.InConcat = true
			msgs = append(msgs, part)
		}
		for _, part := range extractMessages(e.Y) {
			part.InConcat = true
			msgs = append(msgs, part)
		}
		return msgs
	}
	return nil
}
