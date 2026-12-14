package kit

import "fmt"

// Scan parses line with a fmt.Sscanf format ("%d-%d", "x=%d, y=%d..%d", "Step %s must ...")
// and panics, quoting both, if it does not match. A %s verb takes a whole word, so trailing
// punctuation stays in it: leave the final '.' out of the format and trim it.
func Scan(line, format string, ptrs ...any) {
	if !TryScan(line, format, ptrs...) {
		panic(fmt.Sprintf("kit: %q does not match %q", line, format))
	}
}

// TryScan is Scan returning false instead of panicking, for inputs with several line
// formats. Pointers may be partly assigned when it returns false.
func TryScan(line, format string, ptrs ...any) bool {
	n, err := fmt.Sscanf(line, format, ptrs...)
	return err == nil && n == len(ptrs)
}
