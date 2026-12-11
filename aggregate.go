package llvm

/*
#include <llvm-c/Core.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// CreateExtractValue extracts one element of a struct or array value by index.
func (b Builder) CreateExtractValue(agg Value, index uint, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildExtractValue(b.C, agg.C, C.uint(index), cname)}
}

// CreateInsertValue inserts elt into a struct or array value at index and
// returns the new aggregate.
func (b Builder) CreateInsertValue(agg, elt Value, index uint, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildInsertValue(b.C, agg.C, elt.C, C.uint(index), cname)}
}

// IsOpaqueStruct reports whether t is a named struct without a body. Opaque
// structs cannot be used as function parameters or return types by value until
// StructSetBody is called.
func (t Type) IsOpaqueStruct() bool {
	return t.C != nil && C.LLVMIsOpaqueStruct(t.C) != 0
}

// IsPackedStruct reports whether t is a packed struct.
func (t Type) IsPackedStruct() bool {
	return t.C != nil && C.LLVMIsPackedStruct(t.C) != 0
}

// StructElementCount returns the number of body elements of a struct type.
func (t Type) StructElementCount() uint {
	if t.C == nil {
		return 0
	}
	return uint(C.LLVMCountStructElementTypes(t.C))
}

// StructElementType returns the type of body element index.
func (t Type) StructElementType(index uint) Type {
	return Type{C: C.LLVMStructGetTypeAtIndex(t.C, C.uint(index))}
}

// StructElementTypes returns every body element type of a struct type.
func (t Type) StructElementTypes() []Type {
	n := int(t.StructElementCount())
	if n == 0 {
		return nil
	}
	out := make([]Type, n)
	for i := 0; i < n; i++ {
		out[i] = t.StructElementType(uint(i))
	}
	return out
}

func valueRefSlice(vals []Value) []C.LLVMValueRef {
	if len(vals) == 0 {
		return nil
	}
	out := make([]C.LLVMValueRef, len(vals))
	for i, v := range vals {
		out[i] = v.C
	}
	return out
}

func firstValueRef(refs []C.LLVMValueRef) *C.LLVMValueRef {
	if len(refs) == 0 {
		return nil
	}
	return &refs[0]
}

// ConstStruct creates an anonymous constant struct in ctx.
func (c Context) ConstStruct(vals []Value, packed bool) Value {
	refs := valueRefSlice(vals)
	return Value{C: C.LLVMConstStructInContext(c.C, firstValueRef(refs), C.uint(len(refs)), llvmBool(packed))}
}

// ConstStruct creates an anonymous constant struct in the global context.
func ConstStruct(vals []Value, packed bool) Value {
	return Value{C: C.LLVMConstStruct(firstValueRef(valueRefSlice(vals)), C.uint(len(vals)), 0)}
}

// ConstNamedStruct creates a constant of an identified (named) struct type.
func ConstNamedStruct(t Type, vals []Value) Value {
	refs := valueRefSlice(vals)
	return Value{C: C.LLVMConstNamedStruct(t.C, firstValueRef(refs), C.uint(len(refs)))}
}

// ConstArray creates a constant array with the given element type.
func ConstArray(elemType Type, vals []Value) Value {
	refs := valueRefSlice(vals)
	return Value{C: C.LLVMConstArray2(elemType.C, firstValueRef(refs), C.uint64_t(len(refs)))}
}
