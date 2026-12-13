package apierror

import (
	"errors"

	"github.com/officialHaze/go-api-err/serviceerror"
)

type ApiErr struct {
	Status int
	Msg    string
}

func FromError(err error) ApiErr {
	var apiErr ApiErr

	var targetErr serviceerror.Error
	if errors.As(err, &targetErr) {
		apiErr.Msg = targetErr.GetSrvcErr().Error()
		apiErr.Status = targetErr.GetSrvcErr().GetStatus()
	}

	return apiErr
}
