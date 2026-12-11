package llvm

/*
#include <llvm-c/Core.h>
#include <llvm-c/ExecutionEngine.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// FloatPredicate mirrors LLVMRealPredicate used by LLVMBuildFCmp.
type FloatPredicate C.LLVMRealPredicate

const (
	FloatFalse FloatPredicate = C.LLVMRealPredicateFalse
	FloatOEQ   FloatPredicate = C.LLVMRealOEQ
	FloatOGT   FloatPredicate = C.LLVMRealOGT
	FloatOGE   FloatPredicate = C.LLVMRealOGE
	FloatOLT   FloatPredicate = C.LLVMRealOLT
	FloatOLE   FloatPredicate = C.LLVMRealOLE
	FloatONE   FloatPredicate = C.LLVMRealONE
	FloatORD   FloatPredicate = C.LLVMRealORD
	FloatUNO   FloatPredicate = C.LLVMRealUNO
	FloatUEQ   FloatPredicate = C.LLVMRealUEQ
	FloatUGT   FloatPredicate = C.LLVMRealUGT
	FloatUGE   FloatPredicate = C.LLVMRealUGE
	FloatULT   FloatPredicate = C.LLVMRealULT
	FloatULE   FloatPredicate = C.LLVMRealULE
	FloatUNE   FloatPredicate = C.LLVMRealUNE
	FloatTrue  FloatPredicate = C.LLVMRealPredicateTrue
)

// HalfType returns the f16 type in this context.
func (c Context) HalfType() Type {
	return Type{C: C.LLVMHalfTypeInContext(c.C)}
}

// HalfType returns the f16 type in the global context.
func HalfType() Type {
	return Type{C: C.LLVMHalfType()}
}

// CreateFAdd builds a floating-point add.
func (b Builder) CreateFAdd(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFAdd(b.C, lhs.C, rhs.C, cname)}
}

// CreateFSub builds a floating-point subtract.
func (b Builder) CreateFSub(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFSub(b.C, lhs.C, rhs.C, cname)}
}

// CreateFMul builds a floating-point multiply.
func (b Builder) CreateFMul(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFMul(b.C, lhs.C, rhs.C, cname)}
}

// CreateFDiv builds a floating-point divide.
func (b Builder) CreateFDiv(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFDiv(b.C, lhs.C, rhs.C, cname)}
}

// CreateFRem builds a floating-point remainder.
func (b Builder) CreateFRem(lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFRem(b.C, lhs.C, rhs.C, cname)}
}

// CreateFNeg builds a floating-point negation.
func (b Builder) CreateFNeg(v Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFNeg(b.C, v.C, cname)}
}

// CreateFCmp builds a floating-point comparison with the given predicate.
func (b Builder) CreateFCmp(pred FloatPredicate, lhs, rhs Value, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMBuildFCmp(b.C, C.LLVMRealPredicate(pred), lhs.C, rhs.C, cname)}
}

// ConstReal builds a floating-point constant of type t (f16, float, double,
// fp128, ...) from a double. LLVM rounds it to the destination type.
func ConstReal(t Type, n float64) Value {
	return Value{C: C.LLVMConstReal(t.C, C.double(n))}
}

// ConstRealOfString parses a floating-point constant from decimal text.
func ConstRealOfString(t Type, text string) Value {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))
	return Value{C: C.LLVMConstRealOfString(t.C, ctext)}
}

// ConstRealOfStringAndSize is ConstRealOfString with an explicit text length,
// which avoids a strlen and allows embedded NUL-free prefixes.
func ConstRealOfStringAndSize(t Type, text string, size uint) Value {
	ctext := C.CString(text)
	defer C.free(unsafe.Pointer(ctext))
	return Value{C: C.LLVMConstRealOfStringAndSize(t.C, ctext, C.uint(size))}
}

// ConstRealGetDouble returns the value of a floating-point constant as a double.
// losesInfo reports whether precision was lost converting to double.
func ConstRealGetDouble(v Value) (double float64, losesInfo bool) {
	var loses C.LLVMBool
	d := C.LLVMConstRealGetDouble(v.C, &loses)
	return float64(d), loses != 0
}

// ConstFCmp folds a floating-point comparison of two constants.
func ConstFCmp(pred FloatPredicate, lhs, rhs Value) Value {
	return Value{C: C.LLVMConstFCmp(C.LLVMRealPredicate(pred), lhs.C, rhs.C)}
}

// NewGenericValueFromFloat creates a GenericValue holding a floating-point
// argument for ExecutionEngine.RunFunction.
func NewGenericValueFromFloat(t Type, n float64) GenericValue {
	return GenericValue{C: C.LLVMCreateGenericValueOfFloat(t.C, C.double(n))}
}

// Float reads a GenericValue as a floating-point value of type t.
func (g GenericValue) Float(t Type) float64 {
	return float64(C.LLVMGenericValueToFloat(t.C, g.C))
}
