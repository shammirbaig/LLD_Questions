package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

////////////////////////////////////////////////////////////////
//////////////////////// DESIGN OVERVIEW ///////////////////////
////////////////////////////////////////////////////////////////

/*
CONNECTION POOL (Low Level Design)

GOAL:
Efficiently manage reusable connections.

WHY CONNECTION POOL?

Creating connections (DB, TCP, etc.) is expensive:
- Network handshake
- Authentication
- Resource allocation

Instead of creating new connections each time,
we reuse them.

---------------------------------------------------------------

REQUIREMENTS:

1. Max open connections
2. Reuse idle connections
3. Thread-safe
4. Block when pool exhausted
5. Timeout support
6. Graceful shutdown

---------------------------------------------------------------

DESIGN COMPONENTS:

Connection interface
ConcreteConnection (example implementation)
ConnectionPool

---------------------------------------------------------------

KEY DESIGN DECISIONS:

1. Use channel for idle connections
   → Naturally thread-safe
   → Provides blocking behavior

2. Track total open connections separately
   → So we never exceed max limit

3. Use Factory pattern
   → Pool does not know how to create connection
   → Accept a create function

4. Use context for timeout support

---------------------------------------------------------------
*/

////////////////////////////////////////////////////////////////
//////////////////////// CONNECTION ////////////////////////////
////////////////////////////////////////////////////////////////

/*
Connection abstraction.

Allows this pool to work for:
- Database connections
- Redis
- HTTP clients
- TCP sockets
*/
type Connection interface {
	Close() error
	IsAlive() bool
}

////////////////////////////////////////////////////////////////
//////////////////////// MOCK CONNECTION ///////////////////////
////////////////////////////////////////////////////////////////

/*
MockConnection simulates a real connection.

In production:
Replace with actual DB or network connection.
*/
type MockConnection struct {
	id      int
	alive   bool
	created time.Time
}

func (c *MockConnection) Close() error {
	c.alive = false
	fmt.Printf("Connection %d closed\n", c.id)
	return nil
}

func (c *MockConnection) IsAlive() bool {
	return c.alive
}

////////////////////////////////////////////////////////////////
//////////////////////// CONNECTION POOL ///////////////////////
////////////////////////////////////////////////////////////////

type ConnectionPool struct {
	maxOpen int

	idleChan chan Connection

	mu         sync.Mutex
	openCount  int
	closed     bool
	createFunc func() (Connection, error)
}

////////////////////////////////////////////////////////////////
//////////////////////// CONSTRUCTOR ///////////////////////////
////////////////////////////////////////////////////////////////

/*
NewConnectionPool initializes pool.

Parameters:
- maxOpen: maximum total open connections
- createFunc: factory function to create new connections
*/
func NewConnectionPool(maxOpen int,
	createFunc func() (Connection, error)) *ConnectionPool {

	return &ConnectionPool{
		maxOpen:    maxOpen,
		idleChan:   make(chan Connection, maxOpen),
		createFunc: createFunc,
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// GET CONNECTION ////////////////////////
////////////////////////////////////////////////////////////////

/*
Get acquires connection from pool.

Logic:

1. Try to get idle connection immediately (non-blocking)
2. If none available:
  - If openCount < maxOpen → create new
  - Else → wait for available connection

3. Respect context timeout
*/
func (p *ConnectionPool) Get(ctx context.Context) (Connection, error) {

	// First try fast path: get idle connection
	select {
	case conn := <-p.idleChan:
		if conn.IsAlive() {
			return conn, nil
		}
		// If dead, reduce open count and continue
		p.mu.Lock()
		p.openCount--
		p.mu.Unlock()
	default:
		// No idle connection immediately
	}

	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil, errors.New("pool closed")
	}

	// If we can create new connection
	if p.openCount < p.maxOpen {
		p.openCount++
		p.mu.Unlock()

		conn, err := p.createFunc()
		if err != nil {
			p.mu.Lock()
			p.openCount--
			p.mu.Unlock()
			return nil, err
		}
		return conn, nil
	}

	p.mu.Unlock()

	// Otherwise wait for available connection or timeout
	select {
	case conn := <-p.idleChan:
		return conn, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// RELEASE CONNECTION ////////////////////
////////////////////////////////////////////////////////////////

/*
Put returns connection back to pool.

If pool is closed:

	→ close connection

If connection is dead:

	→ reduce openCount

Otherwise:

	→ put back into idle channel
*/
func (p *ConnectionPool) Put(conn Connection) {

	if conn == nil {
		return
	}

	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		conn.Close()
		return
	}

	if !conn.IsAlive() {
		p.openCount--
		p.mu.Unlock()
		return
	}

	p.mu.Unlock()

	select {
	case p.idleChan <- conn:
		// returned to pool
	default:
		// idle channel full (should not happen normally)
		conn.Close()
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// CLOSE POOL ////////////////////////////
////////////////////////////////////////////////////////////////

/*
Close gracefully shuts down pool.

Steps:
1. Mark pool closed
2. Close all idle connections
*/
func (p *ConnectionPool) Close() {

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	close(p.idleChan)

	for conn := range p.idleChan {
		conn.Close()
	}
}

////////////////////////////////////////////////////////////////
//////////////////////// MAIN //////////////////////////////////
////////////////////////////////////////////////////////////////

func main() {

	idCounter := 0

	// Factory function
	createFunc := func() (Connection, error) {
		idCounter++
		fmt.Println("Creating connection", idCounter)
		return &MockConnection{
			id:      idCounter,
			alive:   true,
			created: time.Now(),
		}, nil
	}

	pool := NewConnectionPool(2, createFunc)

	ctx := context.Background()

	// Get first connection
	conn1, _ := pool.Get(ctx)
	conn2, _ := pool.Get(ctx)

	// Try third (will block if no Put)
	go func() {
		time.Sleep(2 * time.Second)
		pool.Put(conn1)
	}()

	conn3, _ := pool.Get(ctx)

	fmt.Println("Got connection 3")

	pool.Put(conn2)
	pool.Put(conn3)

	pool.Close()
}
