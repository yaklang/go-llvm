package llvm

import "testing"

const x86_64DataLayout = "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"

func TestTypeSizeAndAlignment(t *testing.T) {
	e := newTestEnv(t, "typesize")
	i8 := e.ctx.Int8Type()
	i16 := Int16Type()
	i32 := e.ctx.Int32Type()
	i64 := e.ctx.Int64Type()

	if i16.IntTypeWidth() != 16 {
		t.Fatalf("Int16Type width = %d", i16.IntTypeWidth())
	}

	d := NewTargetData(x86_64DataLayout)
	defer d.Dispose()

	if got := d.PointerSize(); got != 8 {
		t.Fatalf("PointerSize = %d, want 8", got)
	}
	if got := d.ABISizeOfType(i32); got != 4 {
		t.Fatalf("i32 ABI size = %d", got)
	}
	if got := d.SizeOfTypeInBits(i32); got != 32 {
		t.Fatalf("i32 size in bits = %d", got)
	}
	if got := d.StoreSizeOfType(i32); got != 4 {
		t.Fatalf("i32 store size = %d", got)
	}
	if got := d.ABIAlignmentOfType(i64); got != 8 {
		t.Fatalf("i64 ABI alignment = %d", got)
	}

	st := StructType([]Type{i8, i32, i64}, false)
	if got := d.ABISizeOfType(st); got != 16 {
		t.Fatalf("struct ABI size = %d, want 16", got)
	}
	if got := d.ABIAlignmentOfType(st); got != 8 {
		t.Fatalf("struct ABI alignment = %d, want 8", got)
	}
	for i, want := range []uint64{0, 4, 8} {
		if got := d.OffsetOfElement(st, uint(i)); got != want {
			t.Fatalf("offset of element %d = %d, want %d", i, got, want)
		}
	}
	if got := d.ElementAtOffset(st, 5); got != 1 {
		t.Fatalf("element at offset 5 = %d, want 1", got)
	}

	packed := StructType([]Type{i8, i32, i64}, true)
	if got := d.ABISizeOfType(packed); got != 13 {
		t.Fatalf("packed struct size = %d, want 13", got)
	}
	if got := d.ABIAlignmentOfType(packed); got != 1 {
		t.Fatalf("packed struct alignment = %d, want 1", got)
	}
	for i, want := range []uint64{0, 1, 5} {
		if got := d.OffsetOfElement(packed, uint(i)); got != want {
			t.Fatalf("packed offset of element %d = %d, want %d", i, got, want)
		}
	}

	arr := ArrayType(i32, 3)
	if got := d.ABISizeOfType(arr); got != 12 {
		t.Fatalf("array size = %d, want 12", got)
	}
	if got := d.ABIAlignmentOfType(arr); got != 4 {
		t.Fatalf("array alignment = %d, want 4", got)
	}

	// AlignOf must produce a usable i64 constant expression. LLVM 18 prints it
	// as a folded ptrtoint/GEP expression rather than "alignof", so execute a
	// load of the initialized global to check the value.
	av := AlignOf(i64)
	if av.Type() != i64 {
		t.Fatalf("AlignOf(i64) type = %v, want i64", av.Type().Kind())
	}
	g := e.mod.AddGlobal(i64, "align_i64")
	g.SetInitializer(av)

	getAlignTy := FunctionType(i64, nil, false)
	getAlign := e.mod.AddFunction("get_align", getAlignTy)
	bb := e.ctx.AddBasicBlock(getAlign, "entry")
	e.b.SetInsertPointAtEnd(bb)
	e.b.CreateRet(e.b.CreateLoad(i64, g, "v"))

	ir := e.verify(t)
	assertContains(t, ir, "@align_i64 = global i64", "define i64 @get_align")

	ee := e.mcjit(t)
	if got := runInt(t, ee, getAlign); got != 8 {
		t.Fatalf("AlignOf(i64) = %d, want 8", got)
	}
}
