package store

// Event describes a committed store mutation or a do_action request.
// Action is empty for plain create/update/delete changes.
type Event struct {
	Collection string
	RecordID   string
	Action     string
}

type EventHandler func(Event) error

func (s *Store) OnEvent(fn EventHandler) {
	if fn == nil {
		return
	}
	s.handlersMu.Lock()
	s.handlers = append(s.handlers, fn)
	s.handlersMu.Unlock()
}

func (s *Store) emit(ev Event) error {
	s.handlersMu.RLock()
	handlers := append([]EventHandler(nil), s.handlers...)
	s.handlersMu.RUnlock()
	for _, fn := range handlers {
		if err := fn(ev); err != nil {
			return err
		}
	}
	return nil
}
