package llvm

import "testing"

func TestGEPStructIndexing(t *testing.T) {
	e := newTestEnv(t, "gep")
	i32 := e.ctx.Int32Type()
	i64 := e.ctx.Int64Type()

	inner := e.ctx.StructCreateNamed("struct.Inner")
	inner.StructSetBody([]Type{i64, i64}, false)
	outer := e.ctx.StructCreateNamed("struct.Outer")
	outer.StructSetBody([]Type{i32, inner}, false)

	init := ConstNamedStruct(outer, []Value{
		ConstInt(i32, 1, false),
		ConstNamedStruct(inner, []Value{
			ConstInt(i64, 41, false),
			ConstInt(i64, 42, false),
		}),
	})
	g := e.mod.AddGlobal(outer, "g")
	g.SetInitializer(init)
	g.SetGlobalConstant(true)

	// Explicit GEP indices on a runtime pointer: [0, 1, 1].
	chainTy := FunctionType(i64, nil, false)
	chain := e.mod.AddFunction("gep_chain", chainTy)
	bb := e.ctx.AddBasicBlock(chain, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p := e.b.CreateAlloca(outer, "p")
	field := e.b.CreateGEP(outer, p, []Value{
		ConstInt(i32, 0, false),
		ConstInt(i32, 1, false),
		ConstInt(i32, 1, false),
	}, "field")
	e.b.CreateStore(ConstInt(i64, 42, false), field)
	e.b.CreateRet(e.b.CreateLoad(i64, field, "v"))

	// Struct GEP helpers: Outer::1 then Inner::1.
	sgTy := FunctionType(i64, nil, false)
	sg := e.mod.AddFunction("struct_gep", sgTy)
	bb = e.ctx.AddBasicBlock(sg, "entry")
	e.b.SetInsertPointAtEnd(bb)
	p = e.b.CreateAlloca(outer, "p")
	ip := e.b.CreateStructGEP(outer, p, 1, "ip")
	sp := e.b.CreateStructGEP(inner, ip, 1, "sp")
	e.b.CreateStore(ConstInt(i64, 42, false), sp)
	e.b.CreateRet(e.b.CreateLoad(i64, sp, "v"))

	ir := e.verify(t)
	assertContains(t, ir,
		"getelementptr inbounds %struct.Outer, ptr %p",
		"getelementptr inbounds %struct.Inner, ptr %ip",
		"@g = constant %struct.Outer { i32 1, %struct.Inner { i64 41, i64 42 } }",
	)

	ee := e.engine(t)
	if got := runInt(t, ee, chain); got != 42 {
		t.Fatalf("gep_chain() = %d, want 42", got)
	}
	if got := runInt(t, ee, sg); got != 42 {
		t.Fatalf("struct_gep() = %d, want 42", got)
	}
}
