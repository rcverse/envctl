//go:build linux

package main

import "golang.org/x/sys/unix"

const ioctlSetTermios = unix.TCSETS
