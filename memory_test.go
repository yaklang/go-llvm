package llvm

import "testing"

func TestMemoryIntrinsicsAndAlignedAlloca(t *testing.T) {
	e := newTestEnv(t, "memory")
	i8 := e.ctx.Int8Type()
	i32 := e.ctx.Int32Type()
	i64 := e.ctx.Int64Type()
	arr := ArrayType(i8, 8)
	zero := ConstInt(i8, 0, false)

	roundTripTy := FunctionType(i32, nil, false)
	roundTrip := e.mod.AddFunction("mem_roundtrip", roundTripTy)
	bb := e.ctx.AddBasicBlock(roundTrip, "entry")
	e.b.SetInsertPointAtEnd(bb)
	a := e.b.CreateAllocaAligned(arr, 16, "a")
	c := e.b.CreateAllocaAligned(arr, 16, "c")
	e.b.CreateMemSet(a, zero, ConstInt(i64, 8, false), 8)
	idx := []Value{ConstInt(i32, 0, false), ConstInt(i32, 0, false)}
	a0 := e.b.CreateGEP(arr, a, idx, "a0")
	e.b.CreateStore(ConstInt(i8, 42, false), a0)
	e.b.CreateMemCpy(c, a, ConstInt(i64, 8, false), 16, 16)
	c0 := e.b.CreateGEP(arr, c, idx, "c0")
	v := e.b.CreateLoad(i8, c0, "v")
	e.b.CreateRet(e.b.CreateZExt(v, i32, "w"))

	// memmove with overlapping ranges: m[1:5] = m[0:4] must propagate 5.
	moveTy := FunctionType(i32, nil, false)
	move := e.mod.AddFunction("mem_move", moveTy)
	bb = e.ctx.AddBasicBlock(move, "entry")
	e.b.SetInsertPointAtEnd(bb)
	m := e.b.CreateAllocaAligned(arr, 8, "m")
	e.b.CreateMemSet(m, zero, ConstInt(i64, 8, false), 8)
	m0 := e.b.CreateGEP(arr, m, idx, "m0")
	e.b.CreateStore(ConstInt(i8, 5, false), m0)
	m1 := e.b.CreateGEP(arr, m, []Value{ConstInt(i32, 0, false), ConstInt(i32, 1, false)}, "m1")
	e.b.CreateMemMove(m1, m, ConstInt(i64, 4, false), 1, 1)
	mv := e.b.CreateLoad(i8, m1, "mv")
	e.b.CreateRet(e.b.CreateZExt(mv, i32, "w"))

	// Array alloca variant with an explicit runtime count.
	arrayAllocaTy := FunctionType(i32, []Type{i32}, false)
	arrayAlloca := e.mod.AddFunction("array_alloca", arrayAllocaTy)
	bb = e.ctx.AddBasicBlock(arrayAlloca, "entry")
	e.b.SetInsertPointAtEnd(bb)
	n := arrayAlloca.Params()[0]
	buf := e.b.CreateArrayAllocaAligned(i32, n, 16, "buf")
	buf0 := e.b.CreateGEP(i32, buf, []Value{ConstInt(i32, 0, false)}, "buf0")
	e.b.CreateStore(ConstInt(i32, 77, false), buf0)
	e.b.CreateRet(e.b.CreateLoad(i32, buf0, "v"))

	ir := e.verify(t)
	assertContains(t, ir,
		"call void @llvm.memset",
		"call void @llvm.memcpy",
		"call void @llvm.memmove",
		"align 16",
		"alloca [8 x i8], align 16",
	)

	ee := e.mcjit(t)
	if got := runInt(t, ee, roundTrip); got != 42 {
		t.Fatalf("mem_roundtrip() = %d, want 42", got)
	}
	if got := runInt(t, ee, move); got != 5 {
		t.Fatalf("mem_move() = %d, want 5", got)
	}
	if got := runInt(t, ee, arrayAlloca, intArg(i32, 4)); got != 77 {
		t.Fatalf("array_alloca(4) = %d, want 77", got)
	}
}
