package usetesting

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const (
	bLoopMethodName = "Loop"
	resetTimerName  = "ResetTimer"
	startTimerName  = "StartTimer"
	stopTimerName   = "StopTimer"
)

func (a *analyzer) reportForStmt(pass *analysis.Pass, stmt *ast.ForStmt, block *ast.BlockStmt, fnInfo *FuncInfo) {
	loopVarObj, ok := matchForInit(pass, stmt.Init)
	if !ok {
		return
	}

	if !matchForPost(pass, stmt.Post, loopVarObj) {
		return
	}

	bNExpr, bIdent, bObj, ok := matchForCond(pass, stmt.Cond, loopVarObj)
	if !ok {
		return
	}

	if isObjectUsedInBlock(pass, stmt.Body, loopVarObj) ||
		hasTimerControlInBlock(pass, stmt.Body, bObj) ||
		hasUnsafeBNUsage(pass, block, stmt, stmt.Body, bNExpr, bObj) {
		return
	}

	reportBLoop(pass, stmt.For, stmt.Post.End(), bIdent.Name, fnInfo)
}

func (a *analyzer) reportRangeStmt(pass *analysis.Pass, stmt *ast.RangeStmt, block *ast.BlockStmt, fnInfo *FuncInfo) {
	if stmt.Value != nil {
		return
	}

	bNExpr, bIdent, bObj, ok := extractTestingBN(pass, stmt.X)
	if !ok {
		return
	}

	if stmt.Key != nil {
		keyIdent, keyOK := stmt.Key.(*ast.Ident)
		if !keyOK {
			return
		}

		if keyIdent.Name != "_" {
			if stmt.Tok != token.DEFINE {
				return
			}

			loopVarObj := pass.TypesInfo.ObjectOf(keyIdent)
			if loopVarObj == nil || isObjectUsedInBlock(pass, stmt.Body, loopVarObj) {
				return
			}
		}
	}

	if hasTimerControlInBlock(pass, stmt.Body, bObj) ||
		hasUnsafeBNUsage(pass, block, stmt, stmt.Body, bNExpr, bObj) {
		return
	}

	reportBLoop(pass, stmt.For, stmt.X.End(), bIdent.Name, fnInfo)
}

func matchForInit(pass *analysis.Pass, init ast.Stmt) (types.Object, bool) {
	assign, ok := init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil, false
	}

	lhs, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || lhs.Name == "_" {
		return nil, false
	}

	rhs, ok := assign.Rhs[0].(*ast.BasicLit)
	if !ok || rhs.Kind != token.INT || rhs.Value != "0" {
		return nil, false
	}

	obj := pass.TypesInfo.ObjectOf(lhs)
	if obj == nil {
		return nil, false
	}

	return obj, true
}

func matchForPost(pass *analysis.Pass, post ast.Stmt, loopVarObj types.Object) bool {
	inc, ok := post.(*ast.IncDecStmt)
	if !ok || inc.Tok != token.INC {
		return false
	}

	ident, ok := inc.X.(*ast.Ident)
	if !ok {
		return false
	}

	return pass.TypesInfo.ObjectOf(ident) == loopVarObj
}

func matchForCond(pass *analysis.Pass, cond ast.Expr, loopVarObj types.Object) (*ast.SelectorExpr, *ast.Ident, types.Object, bool) {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return nil, nil, nil, false
	}

	switch bin.Op {
	case token.LSS:
		ident, idOK := bin.X.(*ast.Ident)
		if !idOK || pass.TypesInfo.ObjectOf(ident) != loopVarObj {
			return nil, nil, nil, false
		}

		return extractTestingBN(pass, bin.Y)

	case token.GTR:
		ident, idOK := bin.Y.(*ast.Ident)
		if !idOK || pass.TypesInfo.ObjectOf(ident) != loopVarObj {
			return nil, nil, nil, false
		}

		return extractTestingBN(pass, bin.X)

	default:
		return nil, nil, nil, false
	}
}

func extractTestingBN(pass *analysis.Pass, expr ast.Expr) (*ast.SelectorExpr, *ast.Ident, types.Object, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil || sel.Sel.Name != "N" {
		return nil, nil, nil, false
	}

	bIdent, ok := sel.X.(*ast.Ident)
	if !ok || !isTestingBPointer(pass, bIdent) {
		return nil, nil, nil, false
	}

	bObj := pass.TypesInfo.ObjectOf(bIdent)
	if bObj == nil {
		return nil, nil, nil, false
	}

	return sel, bIdent, bObj, true
}

func isTestingBPointer(pass *analysis.Pass, ident *ast.Ident) bool {
	ptr, ok := pass.TypesInfo.TypeOf(ident).(*types.Pointer)
	if !ok {
		return false
	}

	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return false
	}

	return named.Obj().Pkg().Path() == testingPkgName && named.Obj().Name() == "B"
}

func isObjectUsedInBlock(pass *analysis.Pass, block *ast.BlockStmt, target types.Object) bool {
	if block == nil || target == nil {
		return false
	}

	used := false

	ast.Inspect(block, func(n ast.Node) bool {
		if used {
			return false
		}

		ident, ok := n.(*ast.Ident)
		if ok && pass.TypesInfo.ObjectOf(ident) == target {
			used = true
			return false
		}

		return true
	})

	return used
}

func hasTimerControlInBlock(pass *analysis.Pass, block *ast.BlockStmt, bObj types.Object) bool {
	if block == nil {
		return false
	}

	found := false

	ast.Inspect(block, func(n ast.Node) bool {
		if found {
			return false
		}

		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel == nil || !isTimerControlMethod(sel.Sel.Name) {
			return true
		}

		ident, ok := sel.X.(*ast.Ident)
		if ok && pass.TypesInfo.ObjectOf(ident) == bObj {
			found = true
			return false
		}

		return true
	})

	return found
}

func isTimerControlMethod(name string) bool {
	switch name {
	case resetTimerName, startTimerName, stopTimerName:
		return true
	default:
		return false
	}
}

func hasUnsafeBNUsage(pass *analysis.Pass, block *ast.BlockStmt, loopStmt ast.Stmt, loopBody *ast.BlockStmt, bNExpr *ast.SelectorExpr, bObj types.Object) bool {
	unsafe := false

	ast.Inspect(block, func(n ast.Node) bool {
		if unsafe {
			return false
		}

		switch node := n.(type) {
		case *ast.ForStmt:
			if node != loopStmt && (containsBN(pass, node.Init, bObj) || containsBN(pass, node.Cond, bObj) || containsBN(pass, node.Post, bObj)) {
				unsafe = true
				return false
			}

		case *ast.RangeStmt:
			if node != loopStmt && containsBN(pass, node.X, bObj) {
				unsafe = true
				return false
			}

		case *ast.SelectorExpr:
			if isUnsafeSelectorForB(pass, node, loopStmt, loopBody, bNExpr, bObj) {
				unsafe = true
				return false
			}
		}

		return true
	})

	return unsafe
}

func isUnsafeSelectorForB(pass *analysis.Pass, sel *ast.SelectorExpr, loopStmt ast.Stmt, loopBody *ast.BlockStmt, bNExpr *ast.SelectorExpr, bObj types.Object) bool {
	if sel.Sel == nil {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok || pass.TypesInfo.ObjectOf(ident) != bObj {
		return false
	}

	if sel.Sel.Name == bLoopMethodName {
		return true
	}

	if sel.Sel.Name == stopTimerName && sel.Pos() < loopStmt.Pos() {
		return true
	}

	if sel.Sel.Name != "N" || sel == bNExpr {
		return false
	}

	if sel.Pos() < loopStmt.Pos() {
		return true
	}

	return loopBody != nil && sel.Pos() >= loopBody.Pos() && sel.Pos() <= loopBody.End()
}

func containsBN(pass *analysis.Pass, node ast.Node, bObj types.Object) bool {
	if node == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel == nil || sel.Sel.Name != "N" {
			return true
		}

		ident, ok := sel.X.(*ast.Ident)
		if ok && pass.TypesInfo.ObjectOf(ident) == bObj {
			found = true
			return false
		}

		return true
	})

	return found
}

func reportBLoop(pass *analysis.Pass, start, end token.Pos, bName string, fnInfo *FuncInfo) {
	pass.Report(analysis.Diagnostic{
		Pos:     start,
		Message: fmt.Sprintf("%s.N loop could be replaced by %s.Loop() in %s", bName, bName, fnInfo.Name),
		SuggestedFixes: []analysis.SuggestedFix{{
			TextEdits: []analysis.TextEdit{{
				Pos:     start,
				End:     end,
				NewText: fmt.Appendf(nil, "for %s.%s()", bName, bLoopMethodName),
			}},
		}},
	})
}
