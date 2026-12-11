package llvm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVarArgFunction(t *testing.T) {
	e := newTestEnv(t, "vararg")
	i8 := e.ctx.Int8Type()
	i32 := e.ctx.Int32Type()
	void := e.ctx.VoidType()
	ptr := PointerType(i8, 0)

	firstTy := FunctionType(i32, []Type{i32}, true)
	if !firstTy.IsFunctionVarArg() {
		t.Fatal("variadic function type reports IsFunctionVarArg = false")
	}
	if firstTy.ReturnType() != i32 {
		t.Fatalf("ReturnType = %v", firstTy.ReturnType().Kind())
	}
	if params := firstTy.ParamTypes(); len(params) != 1 || params[0] != i32 {
		t.Fatalf("ParamTypes = %v", params)
	}

	vaTy := FunctionType(void, []Type{ptr}, false)
	vaStart := e.mod.AddFunction("llvm.va_start.p0", vaTy)
	vaEnd := e.mod.AddFunction("llvm.va_end.p0", vaTy)

	fn := e.mod.AddFunction("first", firstTy)
	bb := e.ctx.AddBasicBlock(fn, "entry")
	e.b.SetInsertPointAtEnd(bb)
	// 24 bytes is sizeof(va_list) on x86_64 SysV. The alloca type only has to
	// be large enough; the backend reads the va_list through the pointer.
	ap := e.b.CreateAllocaAligned(ArrayType(i8, 24), 16, "ap")
	e.b.CreateCall(vaTy, vaStart, []Value{ap}, "")
	v := e.b.CreateVAArg(ap, i32, "v")
	e.b.CreateCall(vaTy, vaEnd, []Value{ap}, "")
	e.b.CreateRet(v)

	ir := e.verify(t)
	assertContains(t, ir,
		"define i32 @first(i32 %0, ...)",
		"va_arg ptr %ap, i32",
		"call void @llvm.va_start.p0",
		"call void @llvm.va_end.p0",
	)

	// LLVMRunFunction cannot call a variadic function through MCJIT and the
	// interpreter does not implement llvm.va_start. Exercise the backend
	// lowering of va_start/va_arg by emitting a real object file instead.
	if nativeTargetErr != nil {
		t.Skipf("native target unavailable: %v", nativeTargetErr)
	}
	tm, err := NewTargetMachine(DefaultTargetTriple(), "", "", CodeGenLevelDefault, RelocStatic, CodeModelSmall)
	if err != nil {
		t.Fatalf("NewTargetMachine: %v", err)
	}
	defer tm.Dispose()
	e.mod.ApplyTargetMachine(tm)
	obj := filepath.Join(t.TempDir(), "vararg.o")
	if err := tm.EmitToFile(e.mod, obj, ObjectFile); err != nil {
		t.Fatalf("EmitToFile: %v", err)
	}
	st, err := os.Stat(obj)
	if err != nil {
		t.Fatalf("stat object: %v", err)
	}
	if st.Size() == 0 {
		t.Fatal("emitted vararg object is empty")
	}
}
