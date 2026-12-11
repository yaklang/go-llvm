package llvm

/*
#include <llvm-c/Core.h>
*/
import "C"

// CreateMemCpy builds a call to llvm.memcpy with explicit destination and
// source alignments in bytes. The alignment arguments must be powers of two.
func (b Builder) CreateMemCpy(dst, src, size Value, dstAlign, srcAlign uint) Value {
	return Value{C: C.LLVMBuildMemCpy(b.C, dst.C, C.uint(dstAlign), src.C, C.uint(srcAlign), size.C)}
}

// CreateMemMove builds a call to llvm.memmove with explicit destination and
// source alignments in bytes.
func (b Builder) CreateMemMove(dst, src, size Value, dstAlign, srcAlign uint) Value {
	return Value{C: C.LLVMBuildMemMove(b.C, dst.C, C.uint(dstAlign), src.C, C.uint(srcAlign), size.C)}
}

// CreateMemSet builds a call to llvm.memset with an explicit alignment in
// bytes. val is an i8 value.
func (b Builder) CreateMemSet(ptr, val, size Value, align uint) Value {
	return Value{C: C.LLVMBuildMemSet(b.C, ptr.C, val.C, size.C, C.uint(align))}
}

// CreateAllocaAligned builds an alloca of one element of t and sets an explicit
// alignment. The C API has no alignment argument on LLVMBuildAlloca, so the
// alignment is applied to the instruction afterwards.
func (b Builder) CreateAllocaAligned(t Type, align uint, name string) Value {
	v := b.CreateAlloca(t, name)
	v.SetAlignment(align)
	return v
}

// CreateArrayAllocaAligned builds an alloca of count elements of elemType and
// sets an explicit alignment.
func (b Builder) CreateArrayAllocaAligned(elemType Type, count Value, align uint, name string) Value {
	v := b.CreateArrayAlloca(elemType, count, name)
	v.SetAlignment(align)
	return v
}
