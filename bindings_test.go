package llvm

import (
	"os"
	"strings"
	"testing"
)

var nativeTargetErr error

func TestMain(m *testing.M) {
	LinkInInterpreter()
	LinkInMCJIT()
	nativeTargetErr = InitializeNativeTarget()
	if nativeTargetErr == nil {
		_ = InitializeNativeAsmPrinter()
	}
	os.Exit(m.Run())
}

type testEnv struct {
	ctx Context
	mod Module
	b   Builder
}

func newTestEnv(t *testing.T, name string) *testEnv {
	t.Helper()
	ctx := NewContext()
	mod := ctx.NewModule(name)
	b := ctx.NewBuilder()
	env := &testEnv{ctx: ctx, mod: mod, b: b}
	t.Cleanup(func() {
		env.b.Dispose()
		if env.mod.C != nil {
			env.mod.Dispose()
		}
		env.ctx.Dispose()
	})
	return env
}

// verify returns the module IR after checking it.
func (e *testEnv) verify(t *testing.T) string {
	t.Helper()
	if err := VerifyModule(e.mod, ReturnStatusAction); err != nil {
		t.Fatalf("module verification failed: %v\nIR:\n%s", err, e.mod.String())
	}
	return e.mod.String()
}

// engine creates an interpreter ExecutionEngine and transfers module ownership
// to it. The module must not be used afterwards.
func (e *testEnv) engine(t *testing.T) ExecutionEngine {
	t.Helper()
	ee, err := NewExecutionEngine(e.mod)
	if err != nil {
		t.Fatalf("NewExecutionEngine: %v", err)
	}
	e.mod.C = nil
	t.Cleanup(ee.Dispose)
	return ee
}

func runInt(t *testing.T, ee ExecutionEngine, fn Value, args ...GenericValue) uint64 {
	t.Helper()
	res := ee.RunFunction(fn, args)
	defer res.Dispose()
	return res.Int(true)
}

func runFloat(t *testing.T, ee ExecutionEngine, fn Value, ty Type, args ...GenericValue) float64 {
	t.Helper()
	res := ee.RunFunction(fn, args)
	defer res.Dispose()
	return res.Float(ty)
}

func intArg(t Type, n uint64) GenericValue {
	return NewGenericValueFromInt(t, n, true)
}

func assertContains(t *testing.T, ir string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(ir, w) {
			t.Fatalf("IR does not contain %q\nIR:\n%s", w, ir)
		}
	}
}

func assertNotContains(t *testing.T, ir string, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(ir, w) {
			t.Fatalf("IR unexpectedly contains %q\nIR:\n%s", w, ir)
		}
	}
}
