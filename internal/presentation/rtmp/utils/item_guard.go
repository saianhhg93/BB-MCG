// Tells the player that an action was refused because the item is guarded.
package utils

import pkgerrors "mcgame-server/pkg/errors"

type noticeSender interface {
	SendCallback(method string, args ...interface{}) error
}

func NoticeGuarded(sender noticeSender, err error) bool {
	if !pkgerrors.Is(err, pkgerrors.ErrItemGuarded) {
		return false
	}
	_ = sender.SendCallback("onSystemMidMsgOrNote", pkgerrors.ErrItemGuarded.Error())
	return true
}
