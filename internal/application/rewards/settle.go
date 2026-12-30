// Settle and Claim keep a payment and what it buys together, and State protects the saved progress of an event.
//
//   - Settle: changes the character, saves it, then runs deliver. When deliver fails the character gets back exactly
//     what it had, so a player never pays for something that did not arrive.
//   - Claim: marks a reward as taken, pays it, and takes the mark off again when the payment failed. Marking first means
//     a reward can never be collected twice.
//   - Unread: the state to work with when the saved one could not be read. Savable refuses it, so a short database
//     failure cannot replace a player's progress and claims with an empty state.
package rewards

import (
	"context"
	"errors"
	"fmt"

	domainchar "mcgame-server/internal/domain/character"
)

const unreadKey = "_unread"

var (
	ErrCannotPay = errors.New("character cannot pay")
	errUnread    = errors.New("saved state was not read, refusing to overwrite it")
)

type CharacterStore interface {
	Update(ctx context.Context, char *domainchar.Character) error
}

func Settle(ctx context.Context, store CharacterStore, char *domainchar.Character, change func(*domainchar.Character) error, deliver func() error) error {
	before := char.Clone()
	if err := change(char); err != nil {
		*char = *before
		return fmt.Errorf("%w: %w", ErrCannotPay, err)
	}
	if err := store.Update(ctx, char); err != nil {
		*char = *before
		return err
	}
	if deliver == nil {
		return nil
	}
	err := deliver()
	if err == nil {
		return nil
	}
	*char = *before
	if undo := store.Update(ctx, before); undo != nil {
		return errors.Join(err, fmt.Errorf("character %d not restored: %w", char.ID, undo))
	}
	return err
}

func Claim(mark, pay, unmark func() error) error {
	if err := mark(); err != nil {
		return err
	}
	err := pay()
	if err == nil {
		return nil
	}
	if undo := unmark(); undo != nil {
		return errors.Join(err, fmt.Errorf("claim not given back: %w", undo))
	}
	return err
}

func Unread(state map[string]interface{}) map[string]interface{} {
	if state == nil {
		state = map[string]interface{}{}
	}
	state[unreadKey] = true
	return state
}

func Savable(state map[string]interface{}) error {
	if state[unreadKey] != nil {
		return errUnread
	}
	return nil
}

func CloneState(state map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(state))
	for k, v := range state {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		return CloneState(t)
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, item := range t {
			out[i] = cloneValue(item)
		}
		return out
	case []int:
		return append([]int(nil), t...)
	}
	return v
}
