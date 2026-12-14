//go:build darwin

package main

import "golang.org/x/sys/unix"

const ioctlSetTermios = unix.TIOCSETA
