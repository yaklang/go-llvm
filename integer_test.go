package llvm

import "testing"

func TestUnsignedDivRem(t *testing.T) {
	e := newTestEnv(t, "unsigned_divrem")
	i32 := e.ctx.Int32Type()
	fnTy := FunctionType(i32, []Type{i32, i32}, false)

	udiv := e.mod.AddFunction("udiv_fn", fnTy)
	bb := e.ctx.AddBasicBlock(udiv, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p := udiv.Params()
	e.b.CreateRet(e.b.CreateUDiv(p[0], p[1], "r"))

	urem := e.mod.AddFunction("urem_fn", fnTy)
	bb = e.ctx.AddBasicBlock(urem, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = urem.Params()
	e.b.CreateRet(e.b.CreateURem(p[0], p[1], "r"))

	// Signed counterparts for contrast: same operands, different result.
	sdiv := e.mod.AddFunction("sdiv_fn", fnTy)
	bb = e.ctx.AddBasicBlock(sdiv, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = sdiv.Params()
	e.b.CreateRet(e.b.CreateSDiv(p[0], p[1], "r"))

	srem := e.mod.AddFunction("srem_fn", fnTy)
	bb = e.ctx.AddBasicBlock(srem, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = srem.Params()
	e.b.CreateRet(e.b.CreateSRem(p[0], p[1], "r"))

	ir := e.verify(t)
	assertContains(t, ir, "udiv i32", "urem i32", "sdiv i32", "srem i32")

	ee := e.engine(t)

	// Unsigned view of -100 on i32.
	neg100 := uint64(uint32(0xFFFFFF9C))
	for _, tc := range []struct {
		fn   Value
		a, b uint64
		want uint64
	}{
		{udiv, neg100, 7, neg100 / 7},
		{urem, neg100, 7, neg100 % 7},
	} {
		if got := runInt(t, ee, tc.fn, intArg(i32, tc.a), intArg(i32, tc.b)); got != tc.want {
			t.Fatalf("%s(%d,%d) = %d, want %d", tc.fn.Name(), tc.a, tc.b, got, tc.want)
		}
	}
	if got := int64(runInt(t, ee, sdiv, intArg(i32, neg100), intArg(i32, 7))); got != -14 {
		t.Fatalf("sdiv(-100,7) = %d, want -14", got)
	}
	if got := int64(runInt(t, ee, srem, intArg(i32, neg100), intArg(i32, 7))); got != -2 {
		t.Fatalf("srem(-100,7) = %d, want -2", got)
	}
}

func TestFloatIntConversions(t *testing.T) {
	e := newTestEnv(t, "fp_convert")
	i32 := e.ctx.Int32Type()
	f64 := e.ctx.DoubleType()

	si := e.mod.AddFunction("si_to_fp", FunctionType(f64, []Type{i32}, false))
	bb := e.ctx.AddBasicBlock(si, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateSIToFP(si.Params()[0], f64, "r"))

	ui := e.mod.AddFunction("ui_to_fp", FunctionType(f64, []Type{i32}, false))
	bb = e.ctx.AddBasicBlock(ui, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateUIToFP(ui.Params()[0], f64, "r"))

	fp2si := e.mod.AddFunction("fp_to_si", FunctionType(i32, []Type{f64}, false))
	bb = e.ctx.AddBasicBlock(fp2si, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateFPToSI(fp2si.Params()[0], i32, "r"))

	fp2ui := e.mod.AddFunction("fp_to_ui", FunctionType(i32, []Type{f64}, false))
	bb = e.ctx.AddBasicBlock(fp2ui, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateFPToUI(fp2ui.Params()[0], i32, "r"))

	ext := e.mod.AddFunction("fp_ext", FunctionType(f64, []Type{e.ctx.FloatType()}, false))
	bb = e.ctx.AddBasicBlock(ext, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateFPExt(ext.Params()[0], f64, "r"))

	trunc := e.mod.AddFunction("fp_trunc", FunctionType(e.ctx.FloatType(), []Type{f64}, false))
	bb = e.ctx.AddBasicBlock(trunc, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateFPTrunc(trunc.Params()[0], e.ctx.FloatType(), "r"))

	ir := e.verify(t)
	assertContains(t, ir, "sitofp i32", "uitofp i32", "fptosi double", "fptoui double", "fpext float", "fptrunc double")

	ee := e.engine(t)
	if got := runFloat(t, ee, si, f64, intArg(i32, uint64(uint32(0xFFFFFF9C)))); got != -100 {
		t.Fatalf("sitofp(-100) = %v", got)
	}
	if got := runFloat(t, ee, ui, f64, intArg(i32, uint64(uint32(0xFFFFFF9C)))); got != 4294967196 {
		t.Fatalf("uitofp(-100 as u32) = %v", got)
	}
	if got := int64(runInt(t, ee, fp2si, NewGenericValueFromFloat(f64, -3.75))); got != -3 {
		t.Fatalf("fptosi(-3.75) = %d", got)
	}
	if got := runInt(t, ee, fp2ui, NewGenericValueFromFloat(f64, 3.75)); got != 3 {
		t.Fatalf("fptoui(3.75) = %d", got)
	}
	if got := runFloat(t, ee, ext, f64, NewGenericValueFromFloat(e.ctx.FloatType(), 1.5)); got != 1.5 {
		t.Fatalf("fpext(1.5) = %v", got)
	}
	if got := runFloat(t, ee, trunc, e.ctx.FloatType(), NewGenericValueFromFloat(f64, 1.5)); got != 1.5 {
		t.Fatalf("fptrunc(1.5) = %v", got)
	}
}
