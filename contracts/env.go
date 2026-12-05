package contracts

import "os"

// Prefix is the environment namespace for every setting this software reads.
const Prefix = "OPENWEBHANDS_"

// LegacyPrefix is the prefix from before the rename.
//
// Renaming an environment variable is the quietest breaking change there is: the
// process starts, reads nothing, and behaves exactly as though the setting had
// never been made. No error, no warning, and a deployment that silently lost its
// proxy or its profile. So both names are read — the new one first, the old one
// still working — and the old one is removed on purpose, later, rather than by
// accident.
const LegacyPrefix = "PINCHTAB_"

// Env returns a configuration value by its name without the prefix.
func Env(name string) string {
	if v := os.Getenv(Prefix + name); v != "" {
		return v
	}
	return os.Getenv(LegacyPrefix + name)
}
