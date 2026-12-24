package harness

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// A lock removed while another handle is open stays "delete pending": creating it then fails with access denied,
// which means busy, not broken.
func TestLockWaitsOutADeletePendingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.lock")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The classic delete, without POSIX semantics, so the name stays until the handle closes.
	del := syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")
	d, err := syscall.CreateFile(name, 0x00010000 /* DELETE */, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	flag := byte(1)
	if r, _, e := del.Call(uintptr(d), 4 /* FileDispositionInfo */, uintptr(unsafe.Pointer(&flag)), 1); r == 0 {
		t.Fatal(e)
	}
	syscall.CloseHandle(d)
	if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm); err == nil {
		f.Close()
		t.Fatal("the file is not delete pending")
	} else if !os.IsPermission(err) {
		t.Fatalf("want access denied, got %v", err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		syscall.CloseHandle(h)
	}()
	release, err := lockNamed(dir, "x.lock")
	if err != nil {
		t.Fatal(err)
	}
	release()
}
