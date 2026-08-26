package rotationflow

import "secretsvault/internal/rotationtxn"

type Publisher interface {
	Publish(event string) error
}

func Rotate(session *rotationtxn.Session, publisher Publisher) error {
	if err := publishWithRetry(publisher, "secret.rotated"); err != nil {
		return err
	}
	if err := session.Finish(nil); err != nil {
		return err
	}
	return nil
}

func publishWithRetry(publisher Publisher, event string) error {
	if err := publisher.Publish(event); err != nil {
		return publisher.Publish(event)
	}
	return nil
}
