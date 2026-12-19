//go:build linux

package cli

import "golang.org/x/sys/unix"

const ioctlSetTermios = unix.TCSETS
