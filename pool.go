package main

import "net"

type Pool struct {
	addr  string
	conns chan net.Conn
}

func NewPool(addr string, size int) *Pool {
	return &Pool{
		addr:  addr,
		conns: make(chan net.Conn),
	}
}

func (p *Pool) Get() (net.Conn, error) {
	select {
	case conn := <-p.conns:
		return conn, nil
	default:
		return net.Dial("tcp", p.addr)
	}
}

func (p *Pool) Put(conn net.Conn) {
	select {
	case p.conns <- conn:
	default:
		conn.Close()
	}
}
