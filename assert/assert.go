package assert

import "testing"

type Wrapper = func()

// helper to run a function and catch panic
func SafeCall(fun Wrapper) (ex any) { // you can remove panicked, it's redundant. pas
	defer func() {
		if ex = recover(); ex != nil {
			// fmt.Println(string(debug.Stack()), lib.Str(ex)) // you can print call stack
		}
	}()

	fun()

	return nil
}

// True checks that condition is true.
func Ok(t *testing.T, ex any, text string) {
	t.Helper()

	if ex != nil {
		t.Errorf("%s %v (type=%T) (panic)", text, ex, ex)
	}
}

func Panic(t *testing.T, ex any, text string) {
	t.Helper()

	if ex == nil {
		t.Error(text)
	}
}

func True(t *testing.T, condition bool, msg string) {
	t.Helper()
	if !condition {
		t.Errorf("Assertion failed: %s", msg)
	}
}

// False checks that condition is false.
func False(t *testing.T, condition bool, msg string) {
	t.Helper()
	if condition {
		t.Errorf("Assertion failed: %s", msg)
	}
}

// Equal compares expected and actual values (for comparable types).
func Equal[T comparable](t *testing.T, actual, expected T, msg string) {
	t.Helper()
	if expected != actual {
		t.Errorf("%s: expected %v, got %v", msg, expected, actual)
	}
}

// NotEqual compares expected and actual values (for comparable types).
func NotEqual[T comparable](t *testing.T, actual, expected T, msg string) {
	t.Helper()
	if expected == actual {
		t.Errorf("%s: did not expect %v", msg, actual)
	}
}

// Nil checks that value is nil.
func Nil(t *testing.T, v any, msg string) {
	t.Helper()
	if v != nil {
		t.Errorf("%s: expected nil, got %#v", msg, v)
	}
}

// NotNil checks that value is not nil.
func NotNil(t *testing.T, v any, msg string) {
	t.Helper()
	if v == nil {
		t.Errorf("%s: expected non-nil value", msg)
	}
}
