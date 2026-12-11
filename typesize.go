package llvm

/*
#include <llvm-c/Core.h>
#include <llvm-c/Target.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// Int16Type returns the i16 type in the global context.
func Int16Type() Type {
	return Type{C: C.LLVMInt16Type()}
}

// Int16Type returns the i16 type in this context.
func (c Context) Int16Type() Type {
	return Type{C: C.LLVMInt16TypeInContext(c.C)}
}

// ArrayType returns a fixed-size array type [count x elemType].
func ArrayType(elemType Type, count uint64) Type {
	return Type{C: C.LLVMArrayType2(elemType.C, C.uint64_t(count))}
}

// Context returns the LLVM context that owns t.
func (t Type) Context() Context {
	return Context{C: C.LLVMGetTypeContext(t.C)}
}

// AlignOf returns the ABI alignment of t as an i64 constant expression.
func AlignOf(t Type) Value {
	return Value{C: C.LLVMAlignOf(t.C)}
}

// NewTargetData creates target layout data from a data-layout string such as
// "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-f80:128-n8:16:32:64-S128".
// The caller must call Dispose.
func NewTargetData(layout string) TargetData {
	clayout := C.CString(layout)
	defer C.free(unsafe.Pointer(clayout))
	return TargetData{C: C.LLVMCreateTargetData(clayout)}
}

// SizeOfTypeInBits returns the size of t in bits for this layout.
func (d TargetData) SizeOfTypeInBits(t Type) uint64 {
	if d.C == nil {
		return 0
	}
	return uint64(C.LLVMSizeOfTypeInBits(d.C, t.C))
}

// StoreSizeOfType returns the store size of t in bytes for this layout.
func (d TargetData) StoreSizeOfType(t Type) uint64 {
	if d.C == nil {
		return 0
	}
	return uint64(C.LLVMStoreSizeOfType(d.C, t.C))
}

// ABISizeOfType returns the ABI (allocation) size of t in bytes.
func (d TargetData) ABISizeOfType(t Type) uint64 {
	if d.C == nil {
		return 0
	}
	return uint64(C.LLVMABISizeOfType(d.C, t.C))
}

// ABIAlignmentOfType returns the ABI alignment of t in bytes.
func (d TargetData) ABIAlignmentOfType(t Type) uint {
	if d.C == nil {
		return 0
	}
	return uint(C.LLVMABIAlignmentOfType(d.C, t.C))
}

// CallFrameAlignmentOfType returns the call-frame alignment of t in bytes.
func (d TargetData) CallFrameAlignmentOfType(t Type) uint {
	if d.C == nil {
		return 0
	}
	return uint(C.LLVMCallFrameAlignmentOfType(d.C, t.C))
}

// PreferredAlignmentOfType returns the preferred alignment of t in bytes.
func (d TargetData) PreferredAlignmentOfType(t Type) uint {
	if d.C == nil {
		return 0
	}
	return uint(C.LLVMPreferredAlignmentOfType(d.C, t.C))
}

// PointerSize returns the pointer size in bytes for this layout.
func (d TargetData) PointerSize() uint {
	if d.C == nil {
		return 0
	}
	return uint(C.LLVMPointerSize(d.C))
}

// OffsetOfElement returns the byte offset of struct element index.
func (d TargetData) OffsetOfElement(t Type, index uint) uint64 {
	if d.C == nil {
		return 0
	}
	return uint64(C.LLVMOffsetOfElement(d.C, t.C, C.uint(index)))
}

// ElementAtOffset returns the struct element that contains the given byte offset.
func (d TargetData) ElementAtOffset(t Type, offset uint64) uint {
	if d.C == nil {
		return 0
	}
	return uint(C.LLVMElementAtOffset(d.C, t.C, C.ulonglong(offset)))
}
