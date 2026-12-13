package serviceerror

import "errors"

type Error struct {
	srvcErr srvcErr
	appErr  error
}

func NewError(srvcErr srvcErr, appErr error) Error {
	return Error{
		srvcErr: srvcErr,
		appErr:  appErr,
	}
}

func (e Error) GetAppErr() error {
	return e.appErr
}

func (e Error) GetSrvcErr() srvcErr {
	return e.srvcErr
}

func (e Error) Error() string {
	return errors.Join(e.srvcErr.Unwrap(), e.appErr).Error()
}

func (e Error) Unwrap() error {
	return errors.Join(e.srvcErr.Unwrap(), e.appErr)
}
