//go:build !windows

package main

import "bytes"

func protectConfig(plain []byte) ([]byte, error) {
	return append([]byte(nil), plain...), nil
}

func unprotectConfig(protected []byte) ([]byte, error) {
	return bytes.Clone(protected), nil
}
