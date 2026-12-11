package llvm

/*
#include <llvm-c/Core.h>
#include <llvm-c/Error.h>
#include <llvm-c/TargetMachine.h>
#include <llvm-c/Transforms/PassBuilder.h>
#include <stdlib.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

// PassBuilderOptions wraps LLVMPassBuilderOptionsRef, the option bag for the
// LLVM 18 new pass manager (llvm-c/Transforms/PassBuilder.h). The zero value is
// valid: an empty set of default options is created on demand by RunPasses.
type PassBuilderOptions struct {
	C C.LLVMPassBuilderOptionsRef
}

// NewPassBuilderOptions creates an option bag owned by the caller. Call
// Dispose when done.
func NewPassBuilderOptions() PassBuilderOptions {
	return PassBuilderOptions{C: C.LLVMCreatePassBuilderOptions()}
}

// IsNil reports whether o is a zero handle.
func (o PassBuilderOptions) IsNil() bool {
	return o.C == nil
}

// Dispose frees the option bag. Disposing a zero handle is a no-op.
func (o PassBuilderOptions) Dispose() {
	if o.C != nil {
		C.LLVMDisposePassBuilderOptions(o.C)
	}
}

func llvmBool(v bool) C.LLVMBool {
	if v {
		return 1
	}
	return 0
}

// SetVerifyEach toggles running the verifier after every pass. Keep it on while
// bringing up a new pipeline; turn it off in production if pass speed matters.
func (o PassBuilderOptions) SetVerifyEach(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetVerifyEach(o.C, llvmBool(enable))
}

// SetDebugLogging toggles pass-manager debug logging to stderr.
func (o PassBuilderOptions) SetDebugLogging(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetDebugLogging(o.C, llvmBool(enable))
}

// SetLoopInterleaving toggles loop interleaving during vectorization.
func (o PassBuilderOptions) SetLoopInterleaving(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetLoopInterleaving(o.C, llvmBool(enable))
}

// SetLoopVectorization toggles the loop vectorizer.
func (o PassBuilderOptions) SetLoopVectorization(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetLoopVectorization(o.C, llvmBool(enable))
}

// SetSLPVectorization toggles the SLP vectorizer.
func (o PassBuilderOptions) SetSLPVectorization(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetSLPVectorization(o.C, llvmBool(enable))
}

// SetLoopUnrolling toggles loop unrolling.
func (o PassBuilderOptions) SetLoopUnrolling(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetLoopUnrolling(o.C, llvmBool(enable))
}

// SetForgetAllSCEVInLoopUnroll toggles discarding all SCEV analysis during loop
// unrolling (memory/speed trade-off).
func (o PassBuilderOptions) SetForgetAllSCEVInLoopUnroll(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetForgetAllSCEVInLoopUnroll(o.C, llvmBool(enable))
}

// SetLicmMssaOptCap caps the number of memory accesses considered by LICM's
// memory SSA promotion.
func (o PassBuilderOptions) SetLicmMssaOptCap(cap uint) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetLicmMssaOptCap(o.C, C.uint(cap))
}

// SetLicmMssaNoAccForPromotionCap caps the number of memory accesses allowed
// for promotion in LICM.
func (o PassBuilderOptions) SetLicmMssaNoAccForPromotionCap(cap uint) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetLicmMssaNoAccForPromotionCap(o.C, C.uint(cap))
}

// SetCallGraphProfile toggles using the call graph profile in inlining.
func (o PassBuilderOptions) SetCallGraphProfile(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetCallGraphProfile(o.C, llvmBool(enable))
}

// SetMergeFunctions toggles the merge-functions pass in the pipeline.
func (o PassBuilderOptions) SetMergeFunctions(enable bool) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetMergeFunctions(o.C, llvmBool(enable))
}

// SetInlinerThreshold sets the inlining threshold used by the inliner.
func (o PassBuilderOptions) SetInlinerThreshold(threshold int) {
	if o.C == nil {
		return
	}
	C.LLVMPassBuilderOptionsSetInlinerThreshold(o.C, C.int(threshold))
}

// RunPasses runs the new pass manager pipeline described by passes over m.
//
// The syntax is the same as opt's -passes argument: individual passes separated
// by commas ("mem2reg,sroa,instcombine,simplifycfg") or full pipelines
// ("default<O2>"). LLVM registers and enables the passes itself while parsing
// the string, so no per-pass registration calls are needed.
//
// tm may be a zero TargetMachine; target-independent pipelines and most
// optimization passes then run without target-specific additions. opts may be
// a zero PassBuilderOptions; default options are used in that case.
//
// The returned error carries the LLVM error message (unknown pass name, invalid
// pipeline, or a verifier failure when verify-each is enabled).
func (m Module) RunPasses(passes string, tm TargetMachine, opts PassBuilderOptions) error {
	if m.C == nil {
		return errors.New("llvm: RunPasses on nil module")
	}
	cpasses := C.CString(passes)
	defer C.free(unsafe.Pointer(cpasses))

	if opts.C == nil {
		opts = NewPassBuilderOptions()
		defer opts.Dispose()
	}

	// LLVMGetErrorMessage consumes the error handle.
	errRef := C.LLVMRunPasses(m.C, cpasses, tm.C, opts.C)
	if errRef == nil {
		return nil
	}
	msg := C.LLVMGetErrorMessage(errRef)
	defer C.LLVMDisposeErrorMessage(msg)
	return errors.New(C.GoString(msg))
}

// Common new pass manager pipeline strings. They are plain constants so callers
// can concatenate them, e.g. PassMem2Reg + "," + PassSROA.
const (
	// Scalar optimization passes required by the ssa2llvm memory model.
	PassMem2Reg     = "mem2reg"
	PassSROA        = "sroa"
	PassInstCombine = "instcombine"
	PassSimplifyCFG = "simplifycfg"
	PassGVN         = "gvn"
	PassDCE         = "dce"
	PassInline      = "inline"

	// Prebuilt per-module optimization pipelines.
	PassPipelineO0 = "default<O0>"
	PassPipelineO1 = "default<O1>"
	PassPipelineO2 = "default<O2>"
	PassPipelineO3 = "default<O3>"
)
