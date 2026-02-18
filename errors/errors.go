package errors

import "fmt"

type EnzonaError struct{ Msg string }

func (e EnzonaError) Error() string { return e.Msg }

func New(msg string) error { return EnzonaError{Msg: msg} }

func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
