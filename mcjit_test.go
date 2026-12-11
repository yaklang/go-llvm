package llvm

import "testing"

// mcjit compiles the module for the host and returns an MCJIT engine. It is
// used by tests that need real intrinsic lowering (memcpy/memset/va_arg),
// which the LLVM interpreter does not implement.
func (e *testEnv) mcjit(t *testing.T) ExecutionEngine {
	t.Helper()
	if nativeTargetErr != nil {
		t.Skipf("native target unavailable: %v", nativeTargetErr)
	}
	tm, err := NewTargetMachine(DefaultTargetTriple(), "", "", CodeGenLevelDefault, RelocDefault, CodeModelJITDefault)
	if err != nil {
		t.Fatalf("NewTargetMachine: %v", err)
	}
	e.mod.ApplyTargetMachine(tm)

	engine, err := NewExecutionEngineForModule(e.mod)
	if err != nil {
		tm.Dispose()
		t.Fatalf("NewExecutionEngineForModule: %v", err)
	}
	e.mod.C = nil
	t.Cleanup(func() {
		engine.Dispose()
		tm.Dispose()
	})
	return engine
}
