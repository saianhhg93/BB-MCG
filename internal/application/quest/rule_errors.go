// Shared quest rule and rollback error helpers extracted from accept_fee.go.
package quest

import (
	"errors"

	"mcgame-server/internal/application/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type QuestRuleError struct {
	Message string
	Err     error
}

func (e *QuestRuleError) Error() string {
	return e.Message
}

func (e *QuestRuleError) Unwrap() error {
	return e.Err
}

type QuestRollbackError struct {
	Err    error
	Ledger *item.Ledger
}

func (e *QuestRollbackError) Error() string {
	return e.Err.Error()
}

func (e *QuestRollbackError) Unwrap() error {
	return e.Err
}

func ExtractRollbackLedger(err error) *item.Ledger {
	var rb *QuestRollbackError
	if errors.As(err, &rb) {
		return rb.Ledger
	}
	return nil
}

func wrapRollbackErr(err error, ledger *item.Ledger) error {
	if err == nil || ledger == nil {
		return err
	}
	return &QuestRollbackError{Err: err, Ledger: ledger}
}

func RuleErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var ruleErr *QuestRuleError
	if errors.As(err, &ruleErr) && ruleErr.Message != "" {
		return ruleErr.Message
	}
	switch {
	case errors.Is(err, pkgerrors.ErrInventoryFull):
		return MsgBagFull
	case errors.Is(err, pkgerrors.ErrInsufficientFunds):
		return MsgNotEnoughSilver
	default:
		return "Không thể thực hiện yêu cầu nhiệm vụ này."
	}
}
