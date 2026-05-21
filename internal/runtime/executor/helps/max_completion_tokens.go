// [local/custom] Rewrite max_tokens -> max_completion_tokens for OpenAI-compatibility
// providers that no longer accept the legacy "max_tokens" parameter (e.g. OpenAI
// o1/o3/gpt-5 family and some third-party gateways). The behavior is opt-in via the
// per-provider OpenAICompatibility.UseMaxCompletionTokens flag in config.
package helps

import (
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v7/internal/config"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// RewriteMaxTokensForProvider returns payload with "max_tokens" renamed to
// "max_completion_tokens" when the named OpenAI-compatibility provider opts in.
// If "max_completion_tokens" is already present, the caller's value is kept and
// "max_tokens" is just removed to avoid double-specifying the limit.
//
// Provider name matching is case-insensitive because the executor receives a
// lower-cased provider key (see sdk/cliproxy/service.go openAICompatInfoFromAuth).
func RewriteMaxTokensForProvider(cfg *config.Config, providerName string, payload []byte) []byte {
	if cfg == nil || len(payload) == 0 || strings.TrimSpace(providerName) == "" {
		return payload
	}
	if !openAICompatUsesMaxCompletionTokens(cfg, providerName) {
		return payload
	}
	rewritten := rewriteMaxTokensField(payload)
	if len(rewritten) != len(payload) {
		log.WithField("provider", providerName).Debug("rewrote max_tokens to max_completion_tokens")
	}
	return rewritten
}

func openAICompatUsesMaxCompletionTokens(cfg *config.Config, providerName string) bool {
	for i := range cfg.OpenAICompatibility {
		if strings.EqualFold(cfg.OpenAICompatibility[i].Name, providerName) {
			return cfg.OpenAICompatibility[i].UseMaxCompletionTokens
		}
	}
	return false
}

func rewriteMaxTokensField(payload []byte) []byte {
	src := gjson.GetBytes(payload, "max_tokens")
	if !src.Exists() {
		return payload
	}
	out := payload
	// Only copy when target is absent; respect any explicit max_completion_tokens
	// already supplied by the caller.
	if !gjson.GetBytes(out, "max_completion_tokens").Exists() {
		if updated, err := sjson.SetBytes(out, "max_completion_tokens", src.Value()); err == nil {
			out = updated
		}
	}
	if updated, err := sjson.DeleteBytes(out, "max_tokens"); err == nil {
		out = updated
	}
	return out
}
