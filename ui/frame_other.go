//go:build !windows

package ui

// CustomFrame reports whether GoCode draws its own window frame:
// elsewhere the system draws it, in the app's colors.
const CustomFrame = false
