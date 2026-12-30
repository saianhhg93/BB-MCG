// Counts the accounts that are online, for the player cap. One account can hold several connections.
package rtmp

import "strings"

func (s *Server) OnlineAccountsBesides(username string) int {
	seen := make(map[string]struct{})
	s.sessions.Range(func(_, value interface{}) bool {
		conn, ok := value.(*Connection)
		if !ok {
			return true
		}
		if name := conn.username(); name != "" && !strings.EqualFold(name, username) {
			seen[strings.ToLower(name)] = struct{}{}
		}
		return true
	})
	return len(seen)
}

func (c *Connection) username() string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	if c.session == nil {
		return ""
	}
	return c.session.Username
}
