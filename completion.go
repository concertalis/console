package console

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Shell names a shell whose completion script can be generated.
type Shell uint8

// The supported shells.
const (
	ShellBash Shell = iota + 1
	ShellZsh
	ShellFish
)

// ParseShell reads the lower-case name String renders.
func ParseShell(s string) (Shell, error) {
	switch s {
	case "bash":
		return ShellBash, nil
	case "zsh":
		return ShellZsh, nil
	case "fish":
		return ShellFish, nil
	default:
		return 0, errors.New("console: shell: want bash, zsh or fish")
	}
}

// String renders the lower-case shell name.
func (s Shell) String() string {
	switch s {
	case ShellBash:
		return "bash"
	case ShellZsh:
		return "zsh"
	case ShellFish:
		return "fish"
	default:
		return "invalid"
	}
}

type completionNode struct {
	path  []string
	words []string
}

func collectCompletionNodes(root Command, path []string, nodes *[]completionNode) {
	words := make([]string, 0, len(root.Subcommands)+len(root.Flags))
	for _, sub := range root.Subcommands {
		words = append(words, sub.Name)
	}
	for _, flag := range root.Flags {
		words = append(words, "--"+flag.Name)
	}
	sort.Strings(words)
	nodePath := append([]string(nil), path...)
	*nodes = append(*nodes, completionNode{path: nodePath, words: words})
	for _, sub := range root.Subcommands {
		collectCompletionNodes(sub, append(nodePath, sub.Name), nodes)
	}
}

// Complete generates a deterministic completion script for root and shell.
func Complete(root Command, shell Shell) (string, error) {
	if err := root.Validate(); err != nil {
		return "", err
	}
	var nodes []completionNode
	collectCompletionNodes(root, nil, &nodes)
	switch shell {
	case ShellBash:
		return bashCompletion(root.Name, nodes), nil
	case ShellZsh:
		return zshCompletion(root.Name, nodes), nil
	case ShellFish:
		return fishCompletion(root.Name, root, nil), nil
	default:
		return "", fmt.Errorf("console: completion: unknown shell %d", shell)
	}
}

// WriteCompletion writes the completion script for root and shell to w.
func WriteCompletion(w io.Writer, root Command, shell Shell) error {
	if w == nil {
		return errors.New("console: completion: nil writer")
	}
	script, err := Complete(root, shell)
	if err != nil {
		return err
	}
	if _, writeErr := io.WriteString(w, script); writeErr != nil {
		return fmt.Errorf("console: completion: write: %w", writeErr)
	}
	return nil
}

func shellIdentifier(name string) string {
	var builder strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			builder.WriteByte(c)
		default:
			builder.WriteByte('_')
		}
	}
	return builder.String()
}

func bashCompletion(rootName string, nodes []completionNode) string {
	identifier := "_console_" + shellIdentifier(rootName)
	var builder strings.Builder
	fmt.Fprintf(&builder, "# bash completion for %s\n", rootName)
	fmt.Fprintf(&builder, "%s() {\n", identifier)
	builder.WriteString("  local cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	builder.WriteString("  local path=\"\"\n")
	builder.WriteString("  local i word\n")
	builder.WriteString("  for ((i = 1; i < COMP_CWORD; i++)); do\n")
	builder.WriteString("    word=\"${COMP_WORDS[i]}\"\n")
	builder.WriteString("    case \"$word\" in\n")
	builder.WriteString("      -*) ;;\n")
	builder.WriteString("      *) path=\"${path}${path:+ }$word\" ;;\n")
	builder.WriteString("    esac\n")
	builder.WriteString("  done\n")
	builder.WriteString("  case \"$path\" in\n")
	for _, node := range nodes {
		key := strings.Join(node.path, " ")
		words := strings.Join(node.words, " ")
		fmt.Fprintf(&builder, "    %q)\n", key)
		if words == "" {
			builder.WriteString("      COMPREPLY=()\n")
		} else {
			fmt.Fprintf(&builder, "      COMPREPLY=( $(compgen -W %q -- \"$cur\") )\n", words)
		}
		builder.WriteString("      ;;\n")
	}
	builder.WriteString("  esac\n")
	builder.WriteString("}\n")
	fmt.Fprintf(&builder, "complete -F %s %s\n", identifier, rootName)
	return builder.String()
}

func zshCompletion(rootName string, nodes []completionNode) string {
	identifier := "_console_" + shellIdentifier(rootName)
	var builder strings.Builder
	fmt.Fprintf(&builder, "#compdef %s\n", rootName)
	fmt.Fprintf(&builder, "%s() {\n", identifier)
	builder.WriteString("  local joined=\"${words[1,CURRENT-1]}\"\n")
	builder.WriteString("  case \"$joined\" in\n")
	for _, node := range nodes {
		keyParts := append([]string{rootName}, node.path...)
		key := strings.Join(keyParts, " ")
		words := strings.Join(node.words, " ")
		fmt.Fprintf(&builder, "    (%q) _values 'completions' %s ;;\n", key, words)
	}
	builder.WriteString("  esac\n")
	builder.WriteString("}\n")
	fmt.Fprintf(&builder, "compdef %s %s\n", identifier, rootName)
	return builder.String()
}

func fishCompletion(rootName string, root Command, path []string) string {
	var builder strings.Builder
	condition := fishCondition(path)
	for _, sub := range root.Subcommands {
		fmt.Fprintf(&builder, "complete -c %s -f %s -a %s -d %s\n",
			rootName, condition, quoteFish(sub.Name), quoteFish(sub.Summary))
	}
	for _, flag := range root.Flags {
		fmt.Fprintf(&builder, "complete -c %s %s -l %s -d %s\n",
			rootName, condition, flag.Name, quoteFish(flag.Usage))
	}
	for _, sub := range root.Subcommands {
		builder.WriteString(fishCompletion(rootName, sub, append(append([]string(nil), path...), sub.Name)))
	}
	return builder.String()
}

func fishCondition(path []string) string {
	if len(path) == 0 {
		return "-n '__fish_use_subcommand'"
	}
	clauses := make([]string, 0, len(path))
	for _, segment := range path {
		clauses = append(clauses, "__fish_seen_subcommand_from "+segment)
	}
	return "-n '" + strings.Join(clauses, "; and ") + "'"
}

func quoteFish(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ")
	return `"` + replacer.Replace(s) + `"`
}
