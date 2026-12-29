package kdstest

/*
#cgo LDFLAGS: -ldl -lm -Wl,-rpath,${SRCDIR}/bin ${SRCDIR}/bin/kdstest.dylib
#include <stdlib.h>

extern int32_t merge_from(const char* data, int32_t length);
extern char* to_string(void);
extern int32_t test(void);
*/
import "C"
import _ "unsafe"

func mergeFrom(b []byte) {
	C.merge_from(C.CString(string(b)), C.int32_t(len(b)))
}

func toString() string {
	return C.GoString(C.to_string())
}

func runTest() int32 {
	return int32(C.test())
}
