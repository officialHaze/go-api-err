package serviceerror

import (
	"errors"
	"net/http"
)

type srvcErr interface {
	GetStatus() int
	SetErr(msgs ...string) srvcErr // pass custom error messages to get them joined into one error
	Error() string
	Unwrap() error
}

// -------------------------------------------------------------
type errBadRequest struct {
	err error
}

func ErrBadRequest() errBadRequest {
	return errBadRequest{
		err: errors.New("bad request"),
	}
}

func (h errBadRequest) GetStatus() int {
	return http.StatusBadRequest
}

func (h errBadRequest) SetErr(msgs ...string) errBadRequest {
	if len(msgs) <= 0 {
		return h
	}

	errs := make([]error, len(msgs))
	for i, msg := range msgs {
		errs[i] = errors.New(msg)
	}

	h.err = errors.Join(errs...)
	return h
}

func (h errBadRequest) Error() string {
	return h.err.Error()
}

func (h errBadRequest) Unwrap() error {
	return h.err
}

// ---------------------------------------------------------------
type errInternal struct {
	err error
}

func ErrInternal() errInternal {
	return errInternal{
		err: errors.New("unexpected error"),
	}
}

func (h errInternal) GetStatus() int {
	return http.StatusInternalServerError
}

func (h errInternal) SetErr(msgs ...string) errInternal {
	if len(msgs) <= 0 {
		return h
	}

	errs := make([]error, len(msgs))
	for i, msg := range msgs {
		errs[i] = errors.New(msg)
	}

	h.err = errors.Join(errs...)
	return h
}

func (h errInternal) Error() string {
	return h.err.Error()
}

func (h errInternal) Unwrap() error {
	return h.err
}

// -----------------------------------------------------------------
type errForbidden struct {
	err error
}

func ErrForbidden() errForbidden {
	return errForbidden{
		err: errors.New("not permitted"),
	}
}

func (h errForbidden) GetStatus() int {
	return http.StatusForbidden
}

func (h errForbidden) SetErr(msgs ...string) errForbidden {
	if len(msgs) <= 0 {
		return h
	}

	errs := make([]error, len(msgs))
	for i, msg := range msgs {
		errs[i] = errors.New(msg)
	}

	h.err = errors.Join(errs...)
	return h
}

func (h errForbidden) Error() string {
	return h.err.Error()
}

func (h errForbidden) Unwrap() error {
	return h.err
}

// ---------------------------------------------------------------------
type errUnauthorized struct {
	err error
}

func ErrUnauthorized() errUnauthorized {
	return errUnauthorized{
		err: errors.New("unauthorized"),
	}
}

func (h errUnauthorized) GetStatus() int {
	return http.StatusUnauthorized
}

func (h errUnauthorized) SetErr(msgs ...string) errUnauthorized {
	if len(msgs) <= 0 {
		return h
	}

	errs := make([]error, len(msgs))
	for i, msg := range msgs {
		errs[i] = errors.New(msg)
	}

	h.err = errors.Join(errs...)
	return h
}

func (h errUnauthorized) Error() string {
	return h.err.Error()
}

func (h errUnauthorized) Unwrap() error {
	return h.err
}
