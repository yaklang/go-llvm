package llvm

import (
	"math"
	"testing"
)

func TestFloatArithmetic(t *testing.T) {
	e := newTestEnv(t, "float_arith")
	f32 := e.ctx.FloatType()
	binTy := FunctionType(f32, []Type{f32, f32}, false)
	unTy := FunctionType(f32, []Type{f32}, false)

	add := e.mod.AddFunction("fadd", binTy)
	bb := e.ctx.AddBasicBlock(add, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p := add.Params()
	e.b.CreateRet(e.b.CreateFAdd(p[0], p[1], "r"))

	sub := e.mod.AddFunction("fsub", binTy)
	bb = e.ctx.AddBasicBlock(sub, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = sub.Params()
	e.b.CreateRet(e.b.CreateFSub(p[0], p[1], "r"))

	mul := e.mod.AddFunction("fmul", binTy)
	bb = e.ctx.AddBasicBlock(mul, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = mul.Params()
	e.b.CreateRet(e.b.CreateFMul(p[0], p[1], "r"))

	div := e.mod.AddFunction("fdiv", binTy)
	bb = e.ctx.AddBasicBlock(div, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = div.Params()
	e.b.CreateRet(e.b.CreateFDiv(p[0], p[1], "r"))

	rem := e.mod.AddFunction("frem", binTy)
	bb = e.ctx.AddBasicBlock(rem, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = rem.Params()
	e.b.CreateRet(e.b.CreateFRem(p[0], p[1], "r"))

	neg := e.mod.AddFunction("fneg", unTy)
	bb = e.ctx.AddBasicBlock(neg, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateFNeg(neg.Params()[0], "r"))

	ir := e.verify(t)
	assertContains(t, ir, "fadd float", "fsub float", "fmul float", "fdiv float", "frem float", "fneg float")

	ee := e.engine(t)
	cases := []struct {
		fn   Value
		a, b float64
		want float64
	}{
		{add, 6, 3, 9},
		{sub, 6, 3, 3},
		{mul, 6, 3, 18},
		{div, 6, 3, 2},
		{rem, 7, 3, 1},
	}
	for _, tc := range cases {
		got := runFloat(t, ee, tc.fn, f32,
			NewGenericValueFromFloat(f32, tc.a),
			NewGenericValueFromFloat(f32, tc.b))
		if math.Abs(got-tc.want) > 1e-5 {
			t.Fatalf("%s(%v,%v) = %v, want %v", tc.fn.Name(), tc.a, tc.b, got, tc.want)
		}
	}
	got := runFloat(t, ee, neg, f32, NewGenericValueFromFloat(f32, 6))
	if math.Abs(got-(-6)) > 1e-5 {
		t.Fatalf("fneg(6) = %v, want -6", got)
	}
}

func TestFloatComparisonPredicates(t *testing.T) {
	e := newTestEnv(t, "float_cmp")
	f64 := e.ctx.DoubleType()
	i1 := e.ctx.Int1Type()
	fnTy := FunctionType(i1, []Type{f64, f64}, false)

	cases := []struct {
		pred      FloatPredicate
		name      string
		a, b      float64
		want      bool
		irPattern string
	}{
		{FloatFalse, "false", 1, 1, false, "fcmp false"},
		{FloatOEQ, "oeq", 1, 1, true, "fcmp oeq"},
		{FloatOGT, "ogt", 2, 1, true, "fcmp ogt"},
		{FloatOGE, "oge", 1, 1, true, "fcmp oge"},
		{FloatOLT, "olt", 1, 2, true, "fcmp olt"},
		{FloatOLE, "ole", 1, 1, true, "fcmp ole"},
		{FloatONE, "one", 1, 2, true, "fcmp one"},
		{FloatORD, "ord", 1, 2, true, "fcmp ord"},
		{FloatUNO, "uno", math.NaN(), 1, true, "fcmp uno"},
		{FloatUEQ, "ueq", math.NaN(), math.NaN(), true, "fcmp ueq"},
		{FloatUGT, "ugt", math.NaN(), 1, true, "fcmp ugt"},
		{FloatUGE, "uge", math.NaN(), 1, true, "fcmp uge"},
		{FloatULT, "ult", math.NaN(), 1, true, "fcmp ult"},
		{FloatULE, "ule", math.NaN(), 1, true, "fcmp ule"},
		{FloatUNE, "une", math.NaN(), 1, true, "fcmp une"},
		{FloatTrue, "true", 1, 1, true, "fcmp true"},
	}

	fns := make([]Value, len(cases))
	for i, tc := range cases {
		fn := e.mod.AddFunction("cmp_"+tc.name, fnTy)
		bb := e.ctx.AddBasicBlock(fn, "entry")
		e.b.SetInsertPointAtEnd(bb)
		p := fn.Params()
		e.b.CreateRet(e.b.CreateFCmp(tc.pred, p[0], p[1], "c"))
		fns[i] = fn
	}

	ir := e.verify(t)
	for _, tc := range cases {
		assertContains(t, ir, tc.irPattern)
	}

	ee := e.engine(t)
	for i, tc := range cases {
		res := ee.RunFunction(fns[i], []GenericValue{
			NewGenericValueFromFloat(f64, tc.a),
			NewGenericValueFromFloat(f64, tc.b),
		})
		got := res.Int(false) != 0
		res.Dispose()
		if got != tc.want {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFloatConstants(t *testing.T) {
	e := newTestEnv(t, "float_consts")
	half := e.ctx.HalfType()
	f32 := e.ctx.FloatType()
	f64 := e.ctx.DoubleType()

	for _, tc := range []struct {
		name string
		t    Type
		want float64
	}{
		{"half", half, 1.5},
		{"float", f32, 1.5},
		{"double", f64, 1.5},
	} {
		v := ConstReal(tc.t, tc.want)
		got, loses := ConstRealGetDouble(v)
		if got != tc.want || loses {
			t.Fatalf("ConstReal(%s): got %v loses=%v", tc.name, got, loses)
		}
	}

	if got, loses := ConstRealGetDouble(ConstRealOfString(f64, "2.5")); got != 2.5 || loses {
		t.Fatalf("ConstRealOfString = %v loses=%v", got, loses)
	}
	if got, _ := ConstRealGetDouble(ConstRealOfStringAndSize(f64, "2.5xyz", 3)); got != 2.5 {
		t.Fatalf("ConstRealOfStringAndSize = %v", got)
	}

	fold := ConstFCmp(FloatOEQ, ConstReal(f64, 1), ConstReal(f64, 1))
	if fold.IsNil() {
		t.Fatal("ConstFCmp returned nil")
	}

	ch := e.mod.AddGlobal(half, "ch")
	ch.SetInitializer(ConstReal(half, 1.5))
	cf := e.mod.AddGlobal(f32, "cf")
	cf.SetInitializer(ConstReal(f32, 1.5))
	cd := e.mod.AddGlobal(f64, "cd")
	cd.SetInitializer(ConstReal(f64, 1.5))
	cc := e.mod.AddGlobal(e.ctx.Int1Type(), "cc")
	cc.SetInitializer(fold)

	ir := e.verify(t)
	assertContains(t, ir, "@ch = global half", "@cf = global float", "@cd = global double", "@cc = global i1 true")
}
