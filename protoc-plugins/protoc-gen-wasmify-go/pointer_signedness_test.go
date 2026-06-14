package main

import (
	"strings"
	"testing"
)

// TestWasm2goBridgePointerSignedness guards the googlesqlite#16 fix in
// the runtime=wasm2go bridge template. Every slice of linear memory
// taken from an allocation or callback pointer must convert through
// uint32: wasm pointers are unsigned and linear memory may legitimately
// grow past 2 GiB, where a signed int32 index goes negative and panics
// the process. See runtime_wasm2go.go moduleBodyWasm2go.
func TestWasm2goBridgePointerSignedness(t *testing.T) {
	body := moduleBodyWasm2go

	// Every request/callback-allocation slice must be uint32-converted.
	for _, want := range []string{
		"copy(buf, mem[uint32(reqPtr):uint32(reqPtr)+uint32(reqLen)])",
		"copy(wasm2go.Memory(m.g)[uint32(ptr):], resp)",
		"copy(wasm2go.Memory(m.g)[uint32(reqPtr):], req)",
		"copy(wasm2go.Memory(m.g)[uint32(reqPtr):], buf)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("moduleBodyWasm2go missing uint32-converted slice: %q", want)
		}
	}

	// The raw signed forms must be gone. respPtr is derived as
	// uint32(packed>>32) and is fine, so it is not checked here.
	for _, bad := range []string{
		"mem[reqPtr:reqPtr+reqLen]",
		"wasm2go.Memory(m.g)[ptr:]",
		"wasm2go.Memory(m.g)[reqPtr:]",
	} {
		if strings.Contains(body, bad) {
			t.Errorf("moduleBodyWasm2go still has a signed linear-memory slice: %q", bad)
		}
	}
}

// TestWasm2goFinalizerDefersFrees guards that GC finalizers never enter
// the transpiled module directly. The deferral machinery must be
// present, and invoke must nudge GC and drain queued frees only at the
// top level (depth 1, no activation suspended anywhere).
func TestWasm2goFinalizerDefersFrees(t *testing.T) {
	body := moduleBodyWasm2go
	for _, want := range []string{
		"pendingFrees []pendingFree",
		"func (m *Module) enqueueFree(",
		"func (m *Module) drainPendingFrees(",
		"func (m *Module) invokeLocked(",
		"if m.depth == 1 {",
		"m.maybeNudgeGC()",
		"m.drainPendingFrees()",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("moduleBodyWasm2go missing finalizer-deferral machinery: %q", want)
		}
	}
}
