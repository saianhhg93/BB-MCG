//go:build !windows

// Terminals outside Windows stay open after a tool ends.
package deploytool

func OwnsConsole() bool {
	return false
}
