package llvm

/*
#include <llvm-c/Core.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// CreateVAArg builds a va_arg instruction that fetches the next argument of
// type t from the va_list pointer list. Declare variadic functions with
// FunctionType(returnType, params, true).
func (b Builder) CreateVAArg(list Value, t Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildVAArg(b.C, list.C, t.C, cname)}
}

// IsFunctionVarArg reports whether t is a variadic function type.
func (t Type) IsFunctionVarArg() bool {
	return t.C != nil && C.LLVMIsFunctionVarArg(t.C) != 0
}

// ReturnType returns the return type of a function type.
func (t Type) ReturnType() Type {
	return Type{C: C.LLVMGetReturnType(t.C)}
}

// ParamTypes returns the declared (non-variadic) parameter types of a function
// type.
func (t Type) ParamTypes() []Type {
	n := int(C.LLVMCountParamTypes(t.C))
	if n == 0 {
		return nil
	}
	cParams := make([]C.LLVMTypeRef, n)
	C.LLVMGetParamTypes(t.C, &cParams[0])
	out := make([]Type, n)
	for i, p := range cParams {
		out[i] = Type{C: p}
	}
	return out
}
