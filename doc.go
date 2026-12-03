// Package console describes a command tree and checks an invocation against it.
//
// A command declares its flags, its subcommands, its exit codes and whether a
// flag exists only to gather interactive input. Checking an invocation is pure:
// it reads no environment and no terminal, so a machine-mode caller cannot be
// surprised by a prompt, and a test can assert the exact exit code a bad command
// produces.
package console
