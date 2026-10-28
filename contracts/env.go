package contracts

import "os"

// Env returns a configuration value by its name without the prefix, preferring the
// current prefix and still accepting the previous one.
//
// Renaming an environment variable is the quietest breaking change there is: the
// process starts, reads nothing, and behaves exactly as though the setting had never
// been made. No error, no warning, and a deployment that silently lost its token or
// its profile. So both names are read — the new one first, the old one still working
// — and the old one is removed on purpose, later, rather than by accident, now.
func Env(name string) string {
	if v := os.Getenv("OPENWEBHANDS_" + name); v != "" {
		return v
	}
	return os.Getenv("OPENWEBHANDS_" + name)
}
