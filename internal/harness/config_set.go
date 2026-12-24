package harness

import (
	"fmt"
	"strings"
)

// ConfigKeys are the scalar keys `dh config` can read and write, in display order.
var ConfigKeys = []string{"mode", "worktree", "ai_mention_guard"}

// SetConfigValue sets (or, with value "" and unset, clears) one scalar key of <home>/config.yaml.
// The load-modify-save runs under config.lock like Link; an invalid existing file is an error and
// is never overwritten.
func SetConfigValue(home, key, value string, unset bool) error {
	switch key {
	case "reviewers":
		return fmt.Errorf("reviewers não é editável aqui: edite config.yaml ou .harness/project.yaml à mão")
	case "projects":
		return fmt.Errorf("projects não é editável aqui: use dh link")
	case "mode", "worktree", "ai_mention_guard":
	default:
		// `language` and `dashboard.sprites` land here like any nonexistent key: the options are gone (ADR-011, ADR-016).
		return fmt.Errorf("chave desconhecida %q (%s)", key, strings.Join(ConfigKeys, ", "))
	}
	if unset {
		value = ""
	} else if err := validConfigValue(key, value); err != nil {
		return err
	}
	unlock, err := lock(home)
	if err != nil {
		return err
	}
	defer unlock()
	c, err := LoadConfig(home)
	if err != nil {
		return err
	}
	switch key {
	case "mode":
		c.Mode = value
	case "worktree":
		c.Worktree = value
	default:
		c.AIMentionGuard = value
	}
	return SaveConfig(home, c)
}

func validConfigValue(key, v string) error {
	switch key {
	case "mode":
		if v != "repo" && v != "global" {
			return fmt.Errorf("mode inválido %q (repo, global)", v)
		}
	case "worktree":
		if v != "always" && v != "on-request" {
			return fmt.Errorf("worktree inválido %q (always, on-request)", v)
		}
	case "ai_mention_guard":
		if v != "on" && v != "off" {
			return fmt.Errorf("ai_mention_guard inválido %q (on, off)", v)
		}
	}
	return nil
}
