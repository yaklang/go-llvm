package llvm

import "testing"

func TestParameterAttributesAndCallConv(t *testing.T) {
	e := newTestEnv(t, "attributes")
	void := e.ctx.VoidType()
	i32 := e.ctx.Int32Type()
	i64 := e.ctx.Int64Type()
	st := e.ctx.StructCreateNamed("struct.S")
	st.StructSetBody([]Type{i32, i64}, false)
	ptr := PointerType(st, 0)

	if EnumAttributeKind("sret") == 0 {
		t.Fatal("EnumAttributeKind(sret) = 0")
	}
	if k := EnumAttributeKind("definitely-not-an-attribute"); k != 0 {
		t.Fatalf("unknown attribute kind = %d, want 0", k)
	}
	if a := e.ctx.EnumAttribute("not-an-attribute", 0); !a.IsNil() {
		t.Fatal("unknown enum attribute is not nil")
	}
	align := e.ctx.EnumAttribute("align", 8)
	if align.Kind() != EnumAttributeKind("align") || align.EnumValue() != 8 {
		t.Fatalf("align attribute: kind=%d value=%d", align.Kind(), align.EnumValue())
	}
	sretAttr := e.ctx.TypeAttribute("sret", st)
	if sretAttr.TypeValue() != st {
		t.Fatalf("sret type value = %v, want %v", sretAttr.TypeValue().Kind(), st.Kind())
	}

	calleeTy := FunctionType(void, []Type{ptr, ptr, i32}, false)
	callee := e.mod.AddFunction("takes_sret", calleeTy)
	callee.AddSRetAttribute(AttributeParamIndex(0), st)
	callee.AddByValAttribute(AttributeParamIndex(1), st)
	callee.AddAttributeAtIndex(AttributeParamIndex(1), align)
	callee.AddInRegAttribute(AttributeParamIndex(2))
	callee.SetFunctionCallConv(FastCallConv)
	if got := callee.FunctionCallConv(); got != FastCallConv {
		t.Fatalf("FunctionCallConv = %v", got)
	}

	callerTy := FunctionType(i32, []Type{ptr, ptr}, false)
	caller := e.mod.AddFunction("caller", callerTy)
	bb := e.ctx.AddBasicBlock(caller, "entry")
	e.b.SetInsertPointAtEnd(bb)
	out := e.b.CreateAlloca(st, "out")
	in := e.b.CreateAlloca(st, "in")
	call := e.b.CreateCall(calleeTy, callee, []Value{out, in, ConstInt(i32, 1, false)}, "")
	call.AddCallSiteSRetAttribute(AttributeParamIndex(0), st)
	call.AddCallSiteByValAttribute(AttributeParamIndex(1), st)
	call.AddCallSiteInRegAttribute(AttributeParamIndex(2))
	call.SetInstructionCallConv(FastCallConv)
	if got := call.InstructionCallConv(); got != FastCallConv {
		t.Fatalf("InstructionCallConv = %v", got)
	}
	if n := call.CallSiteAttributeCount(AttributeParamIndex(2)); n < 1 {
		t.Fatalf("call site attribute count = %d, want >= 1", n)
	}
	e.b.CreateRet(ConstInt(i32, 0, false))

	ir := e.verify(t)
	assertContains(t, ir,
		"declare fastcc void @takes_sret",
		"sret(%struct.S)",
		"byval(%struct.S)",
		"i32 inreg",
		"align 8",
		"call fastcc void @takes_sret",
	)
}
