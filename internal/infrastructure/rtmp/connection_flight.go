// Per-connection flight state tracking guarded by Connection.mutex.
package rtmp

func (c *Connection) IsFlying() bool {
	if c == nil {
		return false
	}
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.isFlying
}

func (c *Connection) SetFlying(flying bool) {
	if c == nil {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.isFlying = flying
}
