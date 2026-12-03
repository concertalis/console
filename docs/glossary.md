# Glossary

## Command

A named entry in the console tree that carries a summary, its flags and any subcommands nested beneath it.

## Subcommand

A command reached by naming its parent's path before it, so `db migrate` resolves to the `migrate` command inside `db`.

## Flag

A declared option of one command, with a usage line, a default and the intent that decides how a check treats it.

## Destructive flag

A flag that changes or removes state and is refused unless the invocation carries an explicit authorization.

## Interactive-only flag

A flag that exists only to gather input from a person, so machine mode refuses it instead of prompting.

## Machine mode

An invocation mode for callers that cannot answer a prompt, in which an interactive-only flag is reported as a problem rather than asked as a question.

## Exit code

The process status a check returns: `ExitOK` for a valid invocation, `ExitFailure` for a command that ran and failed, `ExitUsage` for a bad invocation, and `ExitUnauthorized` for a destructive flag without authorization.

## Problem

One named invocation failure, carrying a kind, the subject it concerns and a detail sentence.

## Check

The pure function that resolves an invocation against the command tree and returns the exit code it deserves with every problem it found.
