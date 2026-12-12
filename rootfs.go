package main

import (
	"fmt"
	"os"
	"syscall"
)

// setupRootfs は / を rootfs に差し替える
func setupRootfs(rootfs string) error {
	// rootfs を新しい / にする
	if err := syscall.Chroot(rootfs); err != nil {
		return fmt.Errorf("chroot: %w", err)
	}

	// 作業ディレクトリを、新しい / に移す
	return os.Chdir("/")
}
