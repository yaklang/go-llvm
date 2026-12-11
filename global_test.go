package llvm

import "testing"

func TestGlobalVariables(t *testing.T) {
	e := newTestEnv(t, "globals")
	i32 := e.ctx.Int32Type()

	g := e.mod.AddGlobal(i32, "g")
	g.SetInitializer(ConstInt(i32, 7, false))
	g.SetVisibility(HiddenVisibility)
	g.SetAlignment(16)
	g.SetSection(".data.custom")
	g.SetUnnamedAddress(LocalUnnamedAddr)

	h := e.mod.AddGlobal(i32, "h")
	h.SetInitializer(ConstInt(i32, 9, false))
	h.SetLinkage(InternalLinkage)
	h.SetGlobalConstant(true)

	tls := e.mod.AddGlobal(i32, "tls")
	tls.SetInitializer(ConstInt(i32, 0, false))
	tls.SetThreadLocal(true)
	tls.SetThreadLocalMode(InitialExecTLSModel)

	if !g.IsGlobalVariable() || !h.IsGlobalVariable() {
		t.Fatal("IsGlobalVariable is false for a global")
	}
	if g.Linkage() != ExternalLinkage {
		t.Fatalf("g.Linkage() = %v, want external", g.Linkage())
	}
	if g.Visibility() != HiddenVisibility {
		t.Fatalf("g.Visibility() = %v, want hidden", g.Visibility())
	}
	if g.UnnamedAddress() != LocalUnnamedAddr {
		t.Fatalf("g.UnnamedAddress() = %v, want local", g.UnnamedAddress())
	}
	if g.Alignment() != 16 {
		t.Fatalf("g.Alignment() = %d, want 16", g.Alignment())
	}
	if g.Section() != ".data.custom" {
		t.Fatalf("g.Section() = %q", g.Section())
	}
	if !h.IsGlobalConstant() {
		t.Fatal("h.IsGlobalConstant() = false")
	}
	if !tls.IsThreadLocal() {
		t.Fatal("tls.IsThreadLocal() = false")
	}
	if tls.ThreadLocalMode() != InitialExecTLSModel {
		t.Fatalf("tls.ThreadLocalMode() = %v", tls.ThreadLocalMode())
	}

	// Enumerate every global through the C list API.
	count := 0
	for v := e.mod.FirstGlobal(); !v.IsNil(); v = v.NextGlobal() {
		count++
	}
	if count != 3 {
		t.Fatalf("global count = %d, want 3", count)
	}

	ir := e.verify(t)
	assertContains(t, ir,
		"@g = ", "hidden", "i32 7", `section ".data.custom"`, "align 16", "unnamed_addr",
		"@h = ", "internal", "constant i32 9",
		"@tls = ", "thread_local(initialexec)",
	)

	// Read both ordinary globals back through the interpreter.
	loadG := e.mod.AddFunction("load_g", FunctionType(i32, nil, false))
	bb := e.ctx.AddBasicBlock(loadG, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateLoad(i32, g, "gv"))

	loadH := e.mod.AddFunction("load_h", FunctionType(i32, nil, false))
	bb = e.ctx.AddBasicBlock(loadH, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateLoad(i32, h, "hv"))
	e.verify(t)

	ee := e.engine(t)
	if got := runInt(t, ee, loadG); got != 7 {
		t.Fatalf("load_g() = %d, want 7", got)
	}
	if got := runInt(t, ee, loadH); got != 9 {
		t.Fatalf("load_h() = %d, want 9", got)
	}
}
