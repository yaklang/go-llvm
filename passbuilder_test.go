package llvm

import (
	"strings"
	"testing"
)

func TestRunPassesMem2Reg(t *testing.T) {
	e := newTestEnv(t, "passes_mem2reg")
	i32 := e.ctx.Int32Type()
	fnTy := FunctionType(i32, []Type{i32}, false)
	fn := e.mod.AddFunction("promote", fnTy)
	bb := e.ctx.AddBasicBlock(fn, "entry")
	e.b.SetInsertPointAtEnd(bb)
	slot := e.b.CreateAlloca(i32, "slot")
	e.b.CreateStore(fn.Params()[0], slot)
	v := e.b.CreateLoad(i32, slot, "v")
	e.b.CreateRet(v)

	before := e.verify(t)
	assertContains(t, before, "alloca i32")

	opts := NewPassBuilderOptions()
	defer opts.Dispose()
	opts.SetVerifyEach(true)
	opts.SetDebugLogging(false)
	opts.SetLoopInterleaving(true)
	opts.SetLoopVectorization(true)
	opts.SetSLPVectorization(true)
	opts.SetLoopUnrolling(true)
	opts.SetForgetAllSCEVInLoopUnroll(false)
	opts.SetLicmMssaOptCap(100)
	opts.SetLicmMssaNoAccForPromotionCap(50)
	opts.SetCallGraphProfile(true)
	opts.SetMergeFunctions(false)
	opts.SetInlinerThreshold(42)

	if err := e.mod.RunPasses(PassMem2Reg+","+PassInstCombine+","+PassDCE, TargetMachine{}, opts); err != nil {
		t.Fatalf("RunPasses: %v", err)
	}
	after := e.verify(t)
	assertNotContains(t, after, "alloca i32")
	assertContains(t, after, "define i32 @promote")

	// Semantics survive promotion.
	ee := e.engine(t)
	if got := runInt(t, ee, fn, intArg(i32, 41)); got != 41 {
		t.Fatalf("promote(41) = %d, want 41", got)
	}
}

func TestRunPassesDefaultPipelineWithTargetMachine(t *testing.T) {
	if nativeTargetErr != nil {
		t.Skipf("native target unavailable: %v", nativeTargetErr)
	}
	e := newTestEnv(t, "passes_o2")
	i32 := e.ctx.Int32Type()
	fnTy := FunctionType(i32, []Type{i32, i32}, false)
	fn := e.mod.AddFunction("add", fnTy)
	bb := e.ctx.AddBasicBlock(fn, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateAdd(fn.Params()[0], fn.Params()[1], "sum"))

	tm, err := NewTargetMachine(DefaultTargetTriple(), "", "", CodeGenLevelDefault, RelocStatic, CodeModelSmall)
	if err != nil {
		t.Fatalf("NewTargetMachine: %v", err)
	}
	defer tm.Dispose()

	if err := e.mod.RunPasses(PassPipelineO2, tm, PassBuilderOptions{}); err != nil {
		t.Fatalf("RunPasses(default<O2>): %v", err)
	}
	e.verify(t)
}

func TestRunPassesInvalidPipeline(t *testing.T) {
	e := newTestEnv(t, "passes_invalid")
	i32 := e.ctx.Int32Type()
	fn := e.mod.AddFunction("f", FunctionType(i32, nil, false))
	bb := e.ctx.AddBasicBlock(fn, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(ConstInt(i32, 0, false))

	err := e.mod.RunPasses("this-pass-does-not-exist", TargetMachine{}, PassBuilderOptions{})
	if err == nil {
		t.Fatal("RunPasses accepted an unknown pass name")
	}
	if !strings.Contains(err.Error(), "this-pass-does-not-exist") {
		t.Fatalf("error %q does not mention the unknown pass", err)
	}
}

func TestRunPassesNilModule(t *testing.T) {
	var m Module
	if err := m.RunPasses(PassMem2Reg, TargetMachine{}, PassBuilderOptions{}); err == nil {
		t.Fatal("RunPasses on a nil module returned nil error")
	}
}
