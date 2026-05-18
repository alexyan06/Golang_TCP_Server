package main

import "net"

type room struct { // chat room
	name    string
	members map[net.Addr]*client
}

// looops through all members and calls msg on each one except hte sender
func (r *room) broadcast(sender *client, msg string) {
	for addr, m := range r.members {
		if addr != sender.conn.RemoteAddr() {
			m.msg(msg)
		}
	}
}
