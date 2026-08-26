package rotationtxn

type Session struct {
	commitErr   error
	rollbackErr error
}

func NewSession(commitErr, rollbackErr error) *Session {
	return &Session{commitErr: commitErr, rollbackErr: rollbackErr}
}

func (s *Session) Commit() error   { return s.commitErr }
func (s *Session) Rollback() error { return s.rollbackErr }

func (s *Session) Finish(operationErr error) error {
	if operationErr != nil {
		if rollbackErr := s.Rollback(); rollbackErr != nil {
			return rollbackErr
		}
		return operationErr
	}
	if err := s.Commit(); err != nil {
		if rollbackErr := s.Rollback(); rollbackErr != nil {
			return rollbackErr
		}
		return err
	}
	return nil
}
