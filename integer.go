package llvm

/*
#include <llvm-c/Core.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// CreateUDiv builds an unsigned integer division.
func (b Builder) CreateUDiv(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildUDiv(b.C, lhs.C, rhs.C, cname)}
}

// CreateURem builds an unsigned integer remainder.
func (b Builder) CreateURem(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildURem(b.C, lhs.C, rhs.C, cname)}
}

// CreateSIToFP converts a signed integer to floating point.
func (b Builder) CreateSIToFP(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildSIToFP(b.C, v.C, dest.C, cname)}
}

// CreateUIToFP converts an unsigned integer to floating point.
func (b Builder) CreateUIToFP(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildUIToFP(b.C, v.C, dest.C, cname)}
}

// CreateFPToSI converts floating point to a signed integer (rounding toward
// zero, poison when out of range).
func (b Builder) CreateFPToSI(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFPToSI(b.C, v.C, dest.C, cname)}
}

// CreateFPToUI converts floating point to an unsigned integer.
func (b Builder) CreateFPToUI(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFPToUI(b.C, v.C, dest.C, cname)}
}

// CreateFPExt extends a floating-point value to a wider type.
func (b Builder) CreateFPExt(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFPExt(b.C, v.C, dest.C, cname)}
}

// CreateFPTrunc truncates a floating-point value to a narrower type.
func (b Builder) CreateFPTrunc(v Value, dest Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFPTrunc(b.C, v.C, dest.C, cname)}
}
