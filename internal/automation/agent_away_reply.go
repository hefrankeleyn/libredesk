package automation

import (
	"slices"
	"strings"

	"github.com/abhinavxd/libredesk/internal/automation/models"
	cmodels "github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/inbox"
)

// A reply-only rule with a required manual-away condition can run on any inbound
// live chat message. Other new-conversation rules still run only on creation.
func isAgentAwayReply(rule models.Rule) bool {
	if rule.Type != models.RuleTypeNewConversation || len(rule.Actions) != 1 ||
		rule.Actions[0].Type != models.ActionReply || len(rule.Actions[0].Value) == 0 ||
		rule.GroupOperator != models.OperatorAnd {
		return false
	}
	for _, group := range rule.Groups {
		if group.LogicalOp == models.OperatorAnd && slices.ContainsFunc(group.Rules, func(condition models.RuleDetail) bool {
			return condition.Field == models.ConversationAgentAvailability &&
				condition.Operator == models.RuleOperatorEquals && condition.Value == "all_unavailable"
		}) {
			return true
		}
	}
	return false
}

func (e *Engine) AgentAwayReply(conversation cmodels.Conversation) (string, bool) {
	if conversation.InboxChannel != inbox.ChannelLiveChat {
		return "", false
	}
	for _, rule := range e.filterRulesByType(models.RuleTypeNewConversation, "") {
		if !isAgentAwayReply(rule) || len(rule.Groups) > 2 {
			continue
		}
		var matches []bool
		for _, group := range rule.Groups {
			if len(group.Rules) > 0 {
				matches = append(matches, e.evaluateGroup(group.Rules, group.LogicalOp, conversation, nil))
			}
		}
		if content := rule.Actions[0].Value[0]; evaluateFinalResult(matches, rule.GroupOperator) && strings.TrimSpace(content) != "" {
			return content, true
		}
	}
	return "", false
}
