package llvm

/*
#include <llvm-c/Core.h>
#include <stdlib.h>
*/
import "C"
import "unsafe"

// Linkage mirrors LLVMLinkage.
type Linkage C.LLVMLinkage

const (
	ExternalLinkage            Linkage = C.LLVMExternalLinkage
	AvailableExternallyLinkage Linkage = C.LLVMAvailableExternallyLinkage
	LinkOnceAnyLinkage         Linkage = C.LLVMLinkOnceAnyLinkage
	LinkOnceODRLinkage         Linkage = C.LLVMLinkOnceODRLinkage
	WeakAnyLinkage             Linkage = C.LLVMWeakAnyLinkage
	WeakODRLinkage             Linkage = C.LLVMWeakODRLinkage
	AppendingLinkage           Linkage = C.LLVMAppendingLinkage
	InternalLinkage            Linkage = C.LLVMInternalLinkage
	PrivateLinkage             Linkage = C.LLVMPrivateLinkage
	ExternalWeakLinkage        Linkage = C.LLVMExternalWeakLinkage
	CommonLinkage              Linkage = C.LLVMCommonLinkage
)

// Visibility mirrors LLVMVisibility.
type Visibility C.LLVMVisibility

const (
	DefaultVisibility   Visibility = C.LLVMDefaultVisibility
	HiddenVisibility    Visibility = C.LLVMHiddenVisibility
	ProtectedVisibility Visibility = C.LLVMProtectedVisibility
)

// UnnamedAddr mirrors LLVMUnnamedAddr.
type UnnamedAddr C.LLVMUnnamedAddr

const (
	NoUnnamedAddr     UnnamedAddr = C.LLVMNoUnnamedAddr
	LocalUnnamedAddr  UnnamedAddr = C.LLVMLocalUnnamedAddr
	GlobalUnnamedAddr UnnamedAddr = C.LLVMGlobalUnnamedAddr
)

// ThreadLocalMode mirrors LLVMThreadLocalMode.
type ThreadLocalMode C.LLVMThreadLocalMode

const (
	NotThreadLocal         ThreadLocalMode = C.LLVMNotThreadLocal
	GeneralDynamicTLSModel ThreadLocalMode = C.LLVMGeneralDynamicTLSModel
	LocalDynamicTLSModel   ThreadLocalMode = C.LLVMLocalDynamicTLSModel
	InitialExecTLSModel    ThreadLocalMode = C.LLVMInitialExecTLSModel
	LocalExecTLSModel      ThreadLocalMode = C.LLVMLocalExecTLSModel
)

// AddGlobal creates a global variable of type t with external linkage. The
// initializer, linkage, TLS mode, section and alignment can be set through the
// Value methods below.
func (m Module) AddGlobal(t Type, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMAddGlobal(m.C, t.C, cname)}
}

// AddGlobalInAddressSpace creates a global variable in the given address space.
func (m Module) AddGlobalInAddressSpace(t Type, addressSpace uint, name string) Value {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Value{C: C.LLVMAddGlobalInAddressSpace(m.C, t.C, cname, C.uint(addressSpace))}
}

// FirstGlobal returns the first global variable in the module, or a zero Value
// when the module has no globals.
func (m Module) FirstGlobal() Value {
	return Value{C: C.LLVMGetFirstGlobal(m.C)}
}

// NextGlobal returns the next global variable in the module, or a zero Value at
// the end of the list.
func (v Value) NextGlobal() Value {
	return Value{C: C.LLVMGetNextGlobal(v.C)}
}

// IsGlobalVariable reports whether v is a global variable.
func (v Value) IsGlobalVariable() bool {
	return v.C != nil && C.LLVMGetValueKind(v.C) == C.LLVMGlobalVariableValueKind
}

// IsGlobalConstant reports whether v is declared as a constant global.
func (v Value) IsGlobalConstant() bool {
	return v.C != nil && C.LLVMIsGlobalConstant(v.C) != 0
}

// SetGlobalConstant marks v as a constant global. The initializer must be set
// before or after this call; it must not be modified at runtime.
func (v Value) SetGlobalConstant(isConstant bool) {
	if v.C == nil {
		return
	}
	C.LLVMSetGlobalConstant(v.C, llvmBool(isConstant))
}

// Linkage returns the linkage of a global value.
func (v Value) Linkage() Linkage {
	if v.C == nil {
		return ExternalLinkage
	}
	return Linkage(C.LLVMGetLinkage(v.C))
}

// SetLinkage sets the linkage of a global value.
func (v Value) SetLinkage(linkage Linkage) {
	if v.C == nil {
		return
	}
	C.LLVMSetLinkage(v.C, C.LLVMLinkage(linkage))
}

// Visibility returns the visibility of a global value.
func (v Value) Visibility() Visibility {
	if v.C == nil {
		return DefaultVisibility
	}
	return Visibility(C.LLVMGetVisibility(v.C))
}

// SetVisibility sets the visibility of a global value.
func (v Value) SetVisibility(viz Visibility) {
	if v.C == nil {
		return
	}
	C.LLVMSetVisibility(v.C, C.LLVMVisibility(viz))
}

// UnnamedAddress returns the unnamed-address property of a global value.
func (v Value) UnnamedAddress() UnnamedAddr {
	if v.C == nil {
		return NoUnnamedAddr
	}
	return UnnamedAddr(C.LLVMGetUnnamedAddress(v.C))
}

// SetUnnamedAddress sets the unnamed-address property of a global value.
func (v Value) SetUnnamedAddress(addr UnnamedAddr) {
	if v.C == nil {
		return
	}
	C.LLVMSetUnnamedAddress(v.C, C.LLVMUnnamedAddr(addr))
}

// Initializer returns the initializer of a global variable.
func (v Value) Initializer() Value {
	if v.C == nil {
		return Value{}
	}
	return Value{C: C.LLVMGetInitializer(v.C)}
}

// SetInitializer sets the initializer of a global variable.
func (v Value) SetInitializer(constant Value) {
	if v.C == nil {
		return
	}
	C.LLVMSetInitializer(v.C, constant.C)
}

// IsThreadLocal reports whether a global is thread-local.
func (v Value) IsThreadLocal() bool {
	return v.C != nil && C.LLVMIsThreadLocal(v.C) != 0
}

// SetThreadLocal marks a global as thread-local. The default model is
// GeneralDynamicTLSModel; use SetThreadLocalMode for a specific model.
func (v Value) SetThreadLocal(isThreadLocal bool) {
	if v.C == nil {
		return
	}
	C.LLVMSetThreadLocal(v.C, llvmBool(isThreadLocal))
}

// ThreadLocalMode returns the TLS model of a global.
func (v Value) ThreadLocalMode() ThreadLocalMode {
	if v.C == nil {
		return NotThreadLocal
	}
	return ThreadLocalMode(C.LLVMGetThreadLocalMode(v.C))
}

// SetThreadLocalMode sets the TLS model of a global.
func (v Value) SetThreadLocalMode(mode ThreadLocalMode) {
	if v.C == nil {
		return
	}
	C.LLVMSetThreadLocalMode(v.C, C.LLVMThreadLocalMode(mode))
}

// Alignment returns the explicit alignment of a global or alloca in bytes, or 0
// when no explicit alignment was set.
func (v Value) Alignment() uint {
	if v.C == nil {
		return 0
	}
	return uint(C.LLVMGetAlignment(v.C))
}

// SetAlignment sets the explicit alignment in bytes. 0 clears the alignment.
func (v Value) SetAlignment(bytes uint) {
	if v.C == nil {
		return
	}
	C.LLVMSetAlignment(v.C, C.uint(bytes))
}

// Section returns the section name of a global.
func (v Value) Section() string {
	if v.C == nil {
		return ""
	}
	return C.GoString(C.LLVMGetSection(v.C))
}

// SetSection puts a global into the named section (e.g. ".rodata").
func (v Value) SetSection(section string) {
	if v.C == nil {
		return
	}
	cname := C.CString(section)
	defer C.free(unsafe.Pointer(cname))
	C.LLVMSetSection(v.C, cname)
}
