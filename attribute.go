package llvm

/*
#include <llvm-c/Core.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// CallConv mirrors LLVMCallConv.
type CallConv C.LLVMCallConv

const (
	CCallConv             CallConv = C.LLVMCCallConv
	FastCallConv          CallConv = C.LLVMFastCallConv
	ColdCallConv          CallConv = C.LLVMColdCallConv
	GHCCallConv           CallConv = C.LLVMGHCCallConv
	HiPECallConv          CallConv = C.LLVMHiPECallConv
	AnyRegCallConv        CallConv = C.LLVMAnyRegCallConv
	PreserveMostCallConv  CallConv = C.LLVMPreserveMostCallConv
	PreserveAllCallConv   CallConv = C.LLVMPreserveAllCallConv
	SwiftCallConv         CallConv = C.LLVMSwiftCallConv
	CXXFASTTLSCallConv    CallConv = C.LLVMCXXFASTTLSCallConv
	X86StdCallConv        CallConv = C.LLVMX86StdcallCallConv
	X86FastCallConv       CallConv = C.LLVMX86FastcallCallConv
	X86ThisCallConv       CallConv = C.LLVMX86ThisCallCallConv
	X86VectorCallConv     CallConv = C.LLVMX86VectorCallCallConv
	X86_64SysVCallConv    CallConv = C.LLVMX8664SysVCallConv
	X86RegCallConv        CallConv = C.LLVMX86RegCallCallConv
	ARMAPCSCallConv       CallConv = C.LLVMARMAPCSCallConv
	ARMAAPCSCallConv      CallConv = C.LLVMARMAAPCSCallConv
	ARMAAPCSVFPCallConv   CallConv = C.LLVMARMAAPCSVFPCallConv
	MSP430INTRCallConv    CallConv = C.LLVMMSP430INTRCallConv
	MSP430BUILTINCallConv CallConv = C.LLVMMSP430BUILTINCallConv
	Win64CallConv         CallConv = C.LLVMWin64CallConv
	AMDGPUKERNELCallConv  CallConv = C.LLVMAMDGPUKERNELCallConv
)

// AttributeIndex identifies an attribute slot on a function or call: the
// return value, the function itself, or a parameter (1-based, as in the C API).
type AttributeIndex C.LLVMAttributeIndex

const (
	// AttributeReturnIndex addresses the return-value attribute slot.
	AttributeReturnIndex AttributeIndex = C.LLVMAttributeReturnIndex
	// AttributeFunctionIndex addresses the function-level attribute slot.
	AttributeFunctionIndex AttributeIndex = ^AttributeIndex(0)
)

// AttributeParamIndex maps a zero-based parameter number to the 1-based
// attribute index used by LLVM.
func AttributeParamIndex(param uint) AttributeIndex {
	return AttributeIndex(param + 1)
}

// Attribute wraps LLVMAttributeRef.
type Attribute struct {
	C C.LLVMAttributeRef
}

// IsNil reports whether a is a zero handle, e.g. after an unknown attribute
// name was resolved.
func (a Attribute) IsNil() bool {
	return a.C == nil
}

// EnumAttribute creates an enum (integer-valued) attribute such as
// "noalias", "inreg" or "align". The name is resolved in ctx. If the name is
// unknown, a zero Attribute is returned; IsNil reports it.
func (c Context) EnumAttribute(name string, value uint64) Attribute {
	kind := enumAttributeKind(name)
	if kind == 0 {
		return Attribute{}
	}
	return Attribute{C: C.LLVMCreateEnumAttribute(c.C, kind, C.uint64_t(value))}
}

// TypeAttribute creates a type attribute such as "sret" or "byval".
func (c Context) TypeAttribute(name string, t Type) Attribute {
	kind := enumAttributeKind(name)
	if kind == 0 {
		return Attribute{}
	}
	return Attribute{C: C.LLVMCreateTypeAttribute(c.C, kind, t.C)}
}

// EnumAttributeKind returns the numeric kind of name, or 0 when unknown.
func EnumAttributeKind(name string) uint {
	return uint(enumAttributeKind(name))
}

func enumAttributeKind(name string) C.unsigned {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return C.LLVMGetEnumAttributeKindForName(cname, C.size_t(len(name)))
}

// Kind returns the numeric attribute kind.
func (a Attribute) Kind() uint {
	if a.C == nil {
		return 0
	}
	return uint(C.LLVMGetEnumAttributeKind(a.C))
}

// EnumValue returns the integer value of an enum attribute (0 when absent).
func (a Attribute) EnumValue() uint64 {
	if a.C == nil {
		return 0
	}
	return uint64(C.LLVMGetEnumAttributeValue(a.C))
}

// TypeValue returns the type value of a type attribute.
func (a Attribute) TypeValue() Type {
	if a.C == nil {
		return Type{}
	}
	return Type{C: C.LLVMGetTypeAttributeValue(a.C)}
}

// AddCallSiteAttribute adds an attribute to a call instruction at index.
func (v Value) AddCallSiteAttribute(index AttributeIndex, a Attribute) {
	if v.C == nil || a.C == nil {
		return
	}
	C.LLVMAddCallSiteAttribute(v.C, C.LLVMAttributeIndex(index), a.C)
}

// AddAttributeAtIndex adds an attribute to a function at index.
func (v Value) AddAttributeAtIndex(index AttributeIndex, a Attribute) {
	if v.C == nil || a.C == nil {
		return
	}
	C.LLVMAddAttributeAtIndex(v.C, C.LLVMAttributeIndex(index), a.C)
}

// AddCallSiteSRetAttribute adds the sret(<type>) attribute to a call argument.
// index is the 1-based argument slot (use AttributeParamIndex).
func (v Value) AddCallSiteSRetAttribute(index AttributeIndex, t Type) {
	v.AddCallSiteAttribute(index, v.Type().Context().TypeAttribute("sret", t))
}

// AddCallSiteByValAttribute adds byval(<type>) to a call argument.
func (v Value) AddCallSiteByValAttribute(index AttributeIndex, t Type) {
	v.AddCallSiteAttribute(index, v.Type().Context().TypeAttribute("byval", t))
}

// AddCallSiteInRegAttribute adds the inreg attribute to a call argument.
func (v Value) AddCallSiteInRegAttribute(index AttributeIndex) {
	v.AddCallSiteAttribute(index, v.Type().Context().EnumAttribute("inreg", 0))
}

// AddSRetAttribute adds sret(<type>) to a function parameter.
func (v Value) AddSRetAttribute(index AttributeIndex, t Type) {
	v.AddAttributeAtIndex(index, v.Type().Context().TypeAttribute("sret", t))
}

// AddByValAttribute adds byval(<type>) to a function parameter.
func (v Value) AddByValAttribute(index AttributeIndex, t Type) {
	v.AddAttributeAtIndex(index, v.Type().Context().TypeAttribute("byval", t))
}

// AddInRegAttribute adds inreg to a function parameter.
func (v Value) AddInRegAttribute(index AttributeIndex) {
	v.AddAttributeAtIndex(index, v.Type().Context().EnumAttribute("inreg", 0))
}

// SetInstrParamAlignment sets the alignment attribute on a call argument.
func (v Value) SetInstrParamAlignment(index AttributeIndex, align uint) {
	if v.C == nil {
		return
	}
	C.LLVMSetInstrParamAlignment(v.C, C.LLVMAttributeIndex(index), C.uint(align))
}

// CallSiteAttributeCount returns the number of attributes in one slot.
func (v Value) CallSiteAttributeCount(index AttributeIndex) uint {
	if v.C == nil {
		return 0
	}
	return uint(C.LLVMGetCallSiteAttributeCount(v.C, C.LLVMAttributeIndex(index)))
}

// SetFunctionCallConv sets the calling convention on a function.
func (v Value) SetFunctionCallConv(cc CallConv) {
	if v.C == nil {
		return
	}
	C.LLVMSetFunctionCallConv(v.C, C.unsigned(cc))
}

// FunctionCallConv returns the calling convention of a function.
func (v Value) FunctionCallConv() CallConv {
	if v.C == nil {
		return CCallConv
	}
	return CallConv(C.LLVMGetFunctionCallConv(v.C))
}

// SetInstructionCallConv sets the calling convention on a call instruction.
func (v Value) SetInstructionCallConv(cc CallConv) {
	if v.C == nil {
		return
	}
	C.LLVMSetInstructionCallConv(v.C, C.unsigned(cc))
}

// InstructionCallConv returns the calling convention of a call instruction.
func (v Value) InstructionCallConv() CallConv {
	if v.C == nil {
		return CCallConv
	}
	return CallConv(C.LLVMGetInstructionCallConv(v.C))
}
