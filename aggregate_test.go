package llvm

import "testing"

func TestStructByValueAndAggregateOps(t *testing.T) {
	e := newTestEnv(t, "aggregates")
	i32 := e.ctx.Int32Type()
	i64 := e.ctx.Int64Type()

	opaque := e.ctx.StructCreateNamed("struct.Opaque")
	if !opaque.IsOpaqueStruct() {
		t.Fatal("fresh named struct is not opaque")
	}
	if n := opaque.StructElementCount(); n != 0 {
		t.Fatalf("opaque struct element count = %d", n)
	}
	opaque.StructSetBody([]Type{i32, i64}, false)
	if opaque.IsOpaqueStruct() {
		t.Fatal("struct with a body is still opaque")
	}
	if opaque.StructElementCount() != 2 || opaque.StructElementTypes()[0] != i32 || opaque.StructElementTypes()[1] != i64 {
		t.Fatalf("unexpected element types: %v", opaque.StructElementTypes())
	}

	pair := e.ctx.StructCreateNamed("struct.Pair")
	pair.StructSetBody([]Type{i32, i64}, false)

	// Build a pair by value from two scalars.
	makePairTy := FunctionType(pair, []Type{i32, i64}, false)
	makePair := e.mod.AddFunction("make_pair", makePairTy)
	bb := e.ctx.AddBasicBlock(makePair, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p := makePair.Params()
	agg := e.b.CreateInsertValue(ConstNull(pair), p[0], 0, "a")
	agg = e.b.CreateInsertValue(agg, p[1], 1, "b")
	e.b.CreateRet(agg)

	// Consume a pair by value.
	sumPairTy := FunctionType(i64, []Type{pair}, false)
	sumPair := e.mod.AddFunction("sum_pair", sumPairTy)
	bb = e.ctx.AddBasicBlock(sumPair, "entry")
	e.b.SetInsertPointAtEnd(bb)
	arg := sumPair.Params()[0]
	lo := e.b.CreateExtractValue(arg, 0, "lo")
	hi := e.b.CreateExtractValue(arg, 1, "hi")
	lo64 := e.b.CreateSExt(lo, i64, "lo64")
	e.b.CreateRet(e.b.CreateAdd(lo64, hi, "sum"))

	// Runtime check that insertvalue/extractvalue round-trip.
	roundTripTy := FunctionType(i64, nil, false)
	roundTrip := e.mod.AddFunction("round_trip", roundTripTy)
	bb = e.ctx.AddBasicBlock(roundTrip, "entry")
	e.b.SetInsertPointAtEnd(bb)
	v := e.b.CreateInsertValue(ConstNull(pair), ConstInt(i32, 41, false), 0, "v0")
	v = e.b.CreateInsertValue(v, ConstInt(i64, 42, false), 1, "v1")
	a := e.b.CreateExtractValue(v, 0, "a")
	b := e.b.CreateExtractValue(v, 1, "b")
	e.b.CreateRet(e.b.CreateAdd(e.b.CreateSExt(a, i64, "a64"), b, "s"))

	// Constant named struct stored in a global, loaded and read back.
	cval := ConstNamedStruct(pair, []Value{
		ConstInt(i32, 7, false),
		ConstInt(i64, 9, false),
	})
	g := e.mod.AddGlobal(pair, "pair_const")
	g.SetInitializer(cval)
	g.SetGlobalConstant(true)

	loadPairTy := FunctionType(i64, nil, false)
	loadPair := e.mod.AddFunction("load_pair", loadPairTy)
	bb = e.ctx.AddBasicBlock(loadPair, "entry")
	e.b.SetInsertPointAtEnd(bb)
	lv := e.b.CreateLoad(pair, g, "p")
	la := e.b.CreateExtractValue(lv, 0, "a")
	lb := e.b.CreateExtractValue(lv, 1, "b")
	e.b.CreateRet(e.b.CreateAdd(e.b.CreateSExt(la, i64, "a64"), lb, "s"))

	// Anonymous struct and array constants.
	anonTy := StructType([]Type{i32, i64}, false)
	anon := e.mod.AddGlobal(anonTy, "anon_const")
	anon.SetInitializer(ConstStruct([]Value{ConstInt(i32, 1, false), ConstInt(i64, 2, false)}, false))

	arrTy := ArrayType(i32, 3)
	arr := e.mod.AddGlobal(arrTy, "arr_const")
	arr.SetInitializer(ConstArray(i32, []Value{ConstInt(i32, 1, false), ConstInt(i32, 2, false), ConstInt(i32, 3, false)}))

	ir := e.verify(t)
	assertContains(t, ir,
		"define %struct.Pair @make_pair(i32",
		"define i64 @sum_pair(%struct.Pair",
		"insertvalue %struct.Pair",
		"extractvalue %struct.Pair",
		"@pair_const = constant %struct.Pair { i32 7, i64 9 }",
		"@anon_const = global { i32, i64 } { i32 1, i64 2 }",
		"@arr_const = global [3 x i32] [i32 1, i32 2, i32 3]",
	)

	ee := e.mcjit(t)
	if got := runInt(t, ee, roundTrip); got != 83 {
		t.Fatalf("round_trip() = %d, want 83", got)
	}
	if got := runInt(t, ee, loadPair); got != 16 {
		t.Fatalf("load_pair() = %d, want 16", got)
	}
}
