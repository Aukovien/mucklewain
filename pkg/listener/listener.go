package listener

// listener defines the contract for communication channels (http, tcp, etc.)
type Listener interface {
	Start() error
	Stop() error
}
